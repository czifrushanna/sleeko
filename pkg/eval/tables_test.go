// Copyright Project Harbor Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package eval

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/czifrushanna/sleeko/pkg/baseimage"
)

func TestRecordedTables(t *testing.T) {
	table := func(cur string, v int) *BaseChoice {
		return &BaseChoice{Table: baseimage.Table{
			Current:    baseimage.Measurement{Ref: cur, V: 50},
			Candidates: []baseimage.Measurement{{Ref: cur + "-new", V: v}},
		}}
	}
	recs := []Record{
		{Item: "a", Repetition: 1, BaseImage: table("python:3.12-slim", 10)},
		{Item: "a", Repetition: 2, BaseImage: table("python:3.12-slim", 10)},
		{Item: "b", Repetition: 1},
	}
	tables, err := LoadRecordedTables(recs)
	require.NoError(t, err)

	got, err := tables.Propose(context.Background(), "python:3.12-slim")
	require.NoError(t, err)
	require.Equal(t, table("python:3.12-slim", 10).Table, got)

	_, err = tables.Propose(context.Background(), "node:20")
	require.EqualError(t, err, "the replayed run offered no table for node:20")

	_, err = LoadRecordedTables(append(recs, Record{Item: "c", BaseImage: table("python:3.12-slim", 20)}))
	require.EqualError(t, err, "the records hold different tables for python:3.12-slim")
}

// dirSource checks out each repo as a directory holding its Dockerfile, or
// fails for a repo it has no Dockerfile for.
type dirSource struct {
	root  string
	files map[string]string
}

func (d dirSource) Checkout(_ context.Context, repo, _ string) (string, error) {
	df, ok := d.files[repo]
	if !ok {
		return "", errors.New("clone failed")
	}
	dir := filepath.Join(d.root, repo)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, os.WriteFile(filepath.Join(dir, "Dockerfile"), []byte(df), 0o644)
}

// scriptedProposer answers each base from a list of results, one per call,
// repeating the last.
type scriptedProposer struct {
	results map[string][]func() (baseimage.Table, error)
	calls   map[string]int
}

func (p *scriptedProposer) Propose(_ context.Context, base string) (baseimage.Table, error) {
	rs := p.results[base]
	i := p.calls[base]
	p.calls[base]++
	if i >= len(rs) {
		i = len(rs) - 1
	}
	return rs[i]()
}

func TestMeasureTables(t *testing.T) {
	ok := func(base string, dropped ...string) func() (baseimage.Table, error) {
		return func() (baseimage.Table, error) {
			return baseimage.Table{Current: baseimage.Measurement{Ref: base, V: 50},
				Candidates: []baseimage.Measurement{{Ref: base + "-new", V: 10}}, Dropped: dropped}, nil
		}
	}
	fail := func(err error) func() (baseimage.Table, error) {
		return func() (baseimage.Table, error) { return baseimage.Table{}, err }
	}
	// The rule's refusals, as baseimage.Proposer returns them.
	refused, err := (&baseimage.Proposer{}).Propose(context.Background(), "ghcr.io/x/y:1")
	require.Empty(t, refused.Candidates)
	require.ErrorIs(t, err, baseimage.ErrNoRule)

	src := dirSource{root: t.TempDir(), files: map[string]string{
		"flaky":    "FROM python:3.10-slim\n",
		"dropping": "FROM node:18\n",
		"refused":  "FROM ghcr.io/x/y:1\n",
		"scratch":  "FROM golang:1.22 AS b\nFROM scratch\nCOPY --from=b /x /x\n",
		"broken":   "FROM ruby:2.7\n",
	}}
	p := &scriptedProposer{calls: map[string]int{}, results: map[string][]func() (baseimage.Table, error){
		// measured on the second try
		"python:3.10-slim": {fail(errors.New("list tags of python:3.10-slim: 429 Too Many Requests")), ok("python:3.10-slim")},
		// a candidate that never measures stays dropped
		"node:18":       {ok("node:18", "node:22: manifest unknown")},
		"ghcr.io/x/y:1": {fail(err)},
		"ruby:2.7":      {fail(errors.New("measure ruby:2.7: scan failed"))},
	}}
	items := []Item{
		{ID: "flaky", Repo: "flaky", Dockerfile: "Dockerfile"},
		{ID: "dropping", Repo: "dropping", Dockerfile: "Dockerfile"},
		{ID: "refused", Repo: "refused", Dockerfile: "Dockerfile"},
		{ID: "scratch", Repo: "scratch", Dockerfile: "Dockerfile"},
		{ID: "broken", Repo: "broken", Dockerfile: "Dockerfile"},
		{ID: "unclonable", Repo: "gone", Dockerfile: "Dockerfile"},
		// a base measured already: its table, without measuring again
		{ID: "dropping-too", Repo: "dropping", Dockerfile: "Dockerfile"},
	}
	var log []string
	lines, err := MeasureTables(context.Background(), src, p, items, 2, func(f string, a ...any) { log = append(log, fmt.Sprintf(f, a...)) })
	require.NoError(t, err)
	require.Len(t, lines, 7)

	require.False(t, lines[0].Retry)
	require.Equal(t, "python:3.10-slim", lines[0].Table.Current.Ref)
	require.Equal(t, 2, p.calls["python:3.10-slim"])

	require.NotNil(t, lines[1].Table)
	require.Equal(t, []string{"node:22: manifest unknown"}, lines[1].Table.Dropped)
	require.Equal(t, 3, p.calls["node:18"], "measured again twice for its dropped candidate")

	require.False(t, lines[2].Retry, "the rule's refusal is never retried")
	require.Contains(t, lines[2].Error, "not an official image")
	require.Equal(t, 1, p.calls["ghcr.io/x/y:1"])

	require.False(t, lines[3].Retry)
	require.Equal(t, "the final stage is built FROM scratch", lines[3].Error)

	require.True(t, lines[4].Retry)
	require.Equal(t, 3, p.calls["ruby:2.7"])

	require.True(t, lines[5].Retry)
	require.Equal(t, "clone failed", lines[5].Error)
	require.Contains(t, strings.Join(log, "\n"), "flaky: measuring again (1 of 2)")

	require.Same(t, lines[1].Table, lines[6].Table)
	require.Equal(t, 3, p.calls["node:18"], "a base is measured for its first item only")
	require.NotContains(t, strings.Join(log, "\n"), "dropping-too: measuring again")

	// run --tables refuses the lines while an item failed to measure...
	file := filepath.Join(t.TempDir(), "bases.jsonl")
	write := func(ls []TableLine) {
		var b strings.Builder
		for _, l := range ls {
			data, err := json.Marshal(l)
			require.NoError(t, err)
			b.Write(append(data, '\n'))
		}
		require.NoError(t, os.WriteFile(file, []byte(b.String()), 0o644))
	}
	write(lines)
	_, err = ReadTables(file)
	require.EqualError(t, err, "measuring the table failed for broken, unclonable; run sleeko-eval bases again")

	// ...and replays them once every item has a table or never will.
	write(append(lines[:4:4], lines[6]))
	tables, err := ReadTables(file)
	require.NoError(t, err)
	got, err := tables.Propose(context.Background(), "node:18")
	require.NoError(t, err)
	require.Equal(t, *lines[1].Table, got)
	_, err = tables.Propose(context.Background(), "ghcr.io/x/y:1")
	require.EqualError(t, err, "the replayed run offered no table for ghcr.io/x/y:1")
}

func TestReadTables_Records(t *testing.T) {
	table := baseimage.Table{Current: baseimage.Measurement{Ref: "python:3.12-slim", V: 50},
		Candidates: []baseimage.Measurement{{Ref: "python:3.13-slim", V: 10}}}
	file := filepath.Join(t.TempDir(), "w2.jsonl")
	f, err := os.Create(file)
	require.NoError(t, err)
	w := NewRecordWriter(f)
	require.NoError(t, w.Write(Record{Item: "a", Pipeline: "W2", Repetition: 1, BaseImage: &BaseChoice{Table: table}}))
	require.NoError(t, w.Write(Record{Item: "b", Pipeline: "W2", Repetition: 1}))
	require.NoError(t, f.Close())

	tables, err := ReadTables(file)
	require.NoError(t, err)
	got, err := tables.Propose(context.Background(), "python:3.12-slim")
	require.NoError(t, err)
	require.Equal(t, table, got)
}
