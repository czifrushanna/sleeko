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
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/czifrushanna/sleeko/pkg/baseimage"
	"github.com/czifrushanna/sleeko/pkg/pipeline"
)

// RecordedTables replays the base image tables an earlier run offered, so
// a later pipeline faces exactly the same choice: the rule-based baseline
// gets W2's tables, not ones measured days later. It needs no registry or
// scanner, so it cannot be skewed by a rate limit while measuring.
type RecordedTables map[string]baseimage.Table

// LoadRecordedTables reads the tables from records, keyed by their current
// base image. Two records with the same base must hold the same table:
// otherwise which one to replay would be a guess.
func LoadRecordedTables(records []Record) (RecordedTables, error) {
	t := RecordedTables{}
	for _, r := range records {
		if r.BaseImage == nil {
			continue
		}
		if err := t.add(r.BaseImage.Table); err != nil {
			return nil, err
		}
	}
	return t, nil
}

func (t RecordedTables) add(table baseimage.Table) error {
	ref := table.Current.Ref
	if prev, ok := t[ref]; ok {
		a, _ := json.Marshal(prev)
		b, _ := json.Marshal(table)
		if string(a) != string(b) {
			return fmt.Errorf("the records hold different tables for %s", ref)
		}
		return nil
	}
	t[ref] = table
	return nil
}

// TableLine is one line `sleeko-eval bases` writes: an item's base image
// table, measured before any pipeline runs so that every pipeline replays
// the same one, or why it has none.
type TableLine struct {
	Item string `json:"item"`
	Base string `json:"base,omitempty"`
	// TargetBase is the built target's base when it differs from the final
	// stage's: the table then offers the wrong image.
	TargetBase string           `json:"target_base,omitempty"`
	Table      *baseimage.Table `json:"table,omitempty"`
	Error      string           `json:"error,omitempty"`
	// Retry: measuring failed (a checkout, the registry, the scanner), which
	// another attempt may not, rather than the candidate rule making no
	// table for the image (baseimage.ErrNoRule), which it never will.
	Retry bool `json:"retry,omitempty"`
}

// ReadTables reads the tables to replay from file: the records of an
// earlier run, or the lines of `sleeko-eval bases`. It refuses the lines of
// a measurement that failed for an item (Retry), as every pipeline would
// then run that item without its table.
func ReadTables(file string) (RecordedTables, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	t := RecordedTables{}
	var failed []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 64*1024*1024)
	for line := 1; sc.Scan(); line++ {
		if len(sc.Bytes()) == 0 {
			continue
		}
		// A record has its table under base_image, a bases line under table.
		var l struct {
			TableLine
			BaseImage *BaseChoice `json:"base_image"`
		}
		if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		table := l.Table
		if l.BaseImage != nil {
			table = &l.BaseImage.Table
		}
		if l.Retry {
			failed = append(failed, l.Item)
		}
		if table == nil {
			continue
		}
		if err := t.add(*table); err != nil {
			return nil, err
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(failed) > 0 {
		return nil, fmt.Errorf("measuring the table failed for %s; run sleeko-eval bases again", strings.Join(failed, ", "))
	}
	return t, nil
}

// Propose returns the recorded table for current. A base the earlier run
// offered no table for gets none now either.
func (t RecordedTables) Propose(_ context.Context, current string) (baseimage.Table, error) {
	table, ok := t[current]
	if !ok {
		return baseimage.Table{}, fmt.Errorf("the replayed run offered no table for %s", current)
	}
	return table, nil
}

// MeasureTables measures each item's base image table, as the baseimage
// stage would. An item whose measuring failed (Retry) or dropped candidates
// is measured again, up to retries times; a dropped candidate that never
// measures stays dropped, as the table records. Each base is measured for
// its first item only, and later items with that base get the same table:
// a replay keys tables by base and refuses two different ones.
func MeasureTables(ctx context.Context, source Source, proposer pipeline.TableProposer, items []Item, retries int, logf func(string, ...any)) ([]TableLine, error) {
	measured := map[string]*baseimage.Table{}
	again := func(l TableLine) bool {
		if l.Table != nil && measured[l.Base] == l.Table {
			return false // its base's table, measured and retried already
		}
		return l.Retry || (l.Table != nil && len(l.Table.Dropped) > 0)
	}
	lines := make([]TableLine, len(items))
	for i, it := range items {
		lines[i] = measureTable(ctx, source, proposer, measured, it)
		for try := 1; try <= retries && again(lines[i]) && ctx.Err() == nil; try++ {
			logf("%s: measuring again (%d of %d)", it.ID, try, retries)
			lines[i] = measureTable(ctx, source, proposer, measured, it)
		}
		if t := lines[i].Table; t != nil {
			measured[lines[i].Base] = t
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		logf("%s: measured (%d of %d)", it.ID, i+1, len(items))
	}
	return lines, nil
}

func measureTable(ctx context.Context, source Source, proposer pipeline.TableProposer, measured map[string]*baseimage.Table, it Item) TableLine {
	line := TableLine{Item: it.ID}
	src, err := source.Checkout(ctx, it.Repo, it.Commit)
	if err != nil {
		line.Error, line.Retry = err.Error(), true
		return line
	}
	data, err := os.ReadFile(filepath.Join(src, it.Dockerfile))
	if err != nil {
		line.Error, line.Retry = err.Error(), true
		return line
	}
	// No final base (FROM scratch, unresolved variables): never a table.
	if line.Base, err = pipeline.FinalBase(string(data)); err != nil {
		line.Error = err.Error()
		return line
	}
	if it.Target != "" {
		if tb, err := pipeline.StageBase(string(data), it.Target); err == nil && tb != line.Base {
			line.TargetBase = tb
		}
	}
	if t, ok := measured[line.Base]; ok {
		line.Table = t
		return line
	}
	t, err := proposer.Propose(ctx, line.Base)
	if err != nil {
		line.Error, line.Retry = err.Error(), !errors.Is(err, baseimage.ErrNoRule)
		return line
	}
	line.Table = &t
	return line
}
