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

package baseimage

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/czifrushanna/sleeko/pkg/lookup"
	"github.com/czifrushanna/sleeko/pkg/score"
)

// Registry lists tags and resolves an image's linux/amd64 digest and
// compressed size.
type Registry interface {
	ListTags(ctx context.Context, ref string) ([]string, error)
	ImageSize(ctx context.Context, ref string) (lookup.ImageSize, error)
}

// ImageScan is a vulnerability scan of one image.
type ImageScan struct {
	Result score.ScanResult
	// EOSL: the scanner reports the image's distribution release as past
	// its end of life. Advisories stop at that date, so the findings
	// disclosed since are missing and V reads low.
	EOSL bool
}

// Scanner scans an image, identified by reference and amd64 digest.
type Scanner interface {
	ScanImage(ctx context.Context, ref, digest string) (ImageScan, error)
}

// Measurement is one measured image.
type Measurement struct {
	Ref    string                 `json:"ref"`
	Digest string                 `json:"digest"`
	Size   int64                  `json:"size"`
	Counts map[score.Severity]int `json:"counts"`
	V      int                    `json:"v"`
	// EOSL: the image's release is past its end of life. The prompt shows
	// it, and the rule avoids such rows, only when the table's AvoidEOL is
	// set; otherwise the model chooses by V alone, as in the TDK report.
	EOSL    bool `json:"eosl"`
	Current bool `json:"current,omitempty"`
}

// Table is the measured choice for one base image.
type Table struct {
	Current    Measurement   `json:"current"`
	Candidates []Measurement `json:"candidates"`
	// Dropped lists candidates that could not be measured, with why.
	Dropped []string `json:"dropped,omitempty"`
	// AvoidEOL makes the table end-of-life-aware: Render marks the rows on
	// an end-of-life release and states the rule Best applies, which
	// prefers a supported release to any end-of-life one. An end-of-life
	// image's V reads low, its advisories having stopped, so V alone keeps
	// images there.
	AvoidEOL bool `json:"avoid_eol,omitempty"`
}

// Refs lists every image in the table, the current one first.
func (t Table) Refs() []string {
	out := []string{t.Current.Ref}
	for _, c := range t.Candidates {
		out = append(out, c.Ref)
	}
	return out
}

// Best is the candidate the table recommends by the rule the prompt states:
// the lowest V, a smaller image breaking ties. It reports false when no
// candidate is better than the current base, which is then kept. With
// AvoidEOL, a supported release goes first: when the table has one, only
// supported rows are chosen from, and an end-of-life current base is left
// for the best supported candidate even at a higher V; a table that is all
// end-of-life is chosen from by V alone.
func (t Table) Best() (Measurement, bool) {
	better := func(a, b Measurement) bool {
		return a.V < b.V || a.V == b.V && a.Size < b.Size
	}
	if t.AvoidEOL && t.HasSupported() {
		var best Measurement
		found := false
		if !t.Current.EOSL {
			best = t.Current
		}
		for _, c := range t.Candidates {
			if c.EOSL {
				continue
			}
			if (t.Current.EOSL && !found) || better(c, best) {
				best, found = c, true
			}
		}
		if !found {
			return t.Current, false
		}
		return best, true
	}
	best, found := t.Current, false
	for _, c := range t.Candidates {
		if better(c, best) {
			best, found = c, true
		}
	}
	return best, found
}

// HasSupported reports whether any row of the table, the current base
// included, is on a supported release.
func (t Table) HasSupported() bool {
	if !t.Current.EOSL {
		return true
	}
	for _, c := range t.Candidates {
		if !c.EOSL {
			return true
		}
	}
	return false
}

// Find returns the table's row for ref.
func (t Table) Find(ref string) (Measurement, bool) {
	if t.Current.Ref == ref {
		return t.Current, true
	}
	for _, c := range t.Candidates {
		if c.Ref == ref {
			return c, true
		}
	}
	return Measurement{}, false
}

// Proposer builds candidate tables.
type Proposer struct {
	Registry Registry
	Scanner  Scanner
	Weights  score.Weights
	// Max bounds the candidates per table.
	Max int
}

// DefaultMaxCandidates is how many candidates a table offers besides the
// current image: enough for a choice, few enough to scan.
const DefaultMaxCandidates = 4

// Official reports an image whose tags follow the grammar ParseTag reads:
// Docker's official images and Microsoft's .NET images. Other publishers
// name tags their own way ("0.13-python3.11-trixie-slim" pins a tool
// version; "ubi9/ruby-30:9.8" is a build number), so their tags are not
// proposed.
func Official(ref lookup.ImageRef) bool {
	switch ref.Registry {
	case "registry-1.docker.io":
		return strings.HasPrefix(ref.Repository, "library/")
	case "mcr.microsoft.com":
		return strings.HasPrefix(ref.Repository, "dotnet/")
	}
	return false
}

// ErrNoRule matches the errors of a base image the candidate rule makes no
// table for, whenever it is asked (a reference it cannot read, one pinned by
// digest, not an official image, or a repository whose tags the registry
// does not list), as opposed to one it could not measure
// this time (a registry or scanner failure), which a retry may fix.
var ErrNoRule = errors.New("the candidate rule makes no table for this image")

// noRuleError keeps its own message and matches ErrNoRule.
type noRuleError struct{ err error }

func (e noRuleError) Error() string      { return e.err.Error() }
func (e noRuleError) Unwrap() error      { return e.err }
func (noRuleError) Is(target error) bool { return target == ErrNoRule }

// Propose measures the current base image and its candidates. It returns a
// table with no candidates when there is nothing to propose; an error only
// when the current image itself cannot be measured, or the rule makes no
// table for it (ErrNoRule).
func (p *Proposer) Propose(ctx context.Context, current string) (Table, error) {
	ref, err := lookup.ParseImageRef(current)
	if err != nil {
		return Table{}, noRuleError{err}
	}
	if strings.HasPrefix(ref.Reference, "sha256:") {
		return Table{}, noRuleError{fmt.Errorf("%s is pinned by digest", current)}
	}
	if !Official(ref) {
		return Table{}, noRuleError{fmt.Errorf("%s is not an official image, whose tags the candidate rule knows", current)}
	}
	cur, err := p.measure(ctx, current)
	if err != nil {
		return Table{}, fmt.Errorf("measure %s: %w", current, err)
	}
	cur.Current = true
	t := Table{Current: cur}

	tags, err := p.Registry.ListTags(ctx, current)
	if err != nil {
		if errors.Is(err, lookup.ErrNoTagList) {
			return Table{}, noRuleError{fmt.Errorf("list tags of %s: %w", current, err)}
		}
		return Table{}, fmt.Errorf("list tags of %s: %w", current, err)
	}
	max := p.Max
	if max <= 0 {
		max = DefaultMaxCandidates
	}
	// Candidates keep the image name as written ("python", "docker.io/library/python").
	name := current
	if i := strings.LastIndex(current, ":"); i > strings.LastIndex(current, "/") {
		name = current[:i]
	}
	prefix := name + ":"
	// Tags are walked in preference order until max distinct images are
	// measured: a tag that is the current image under another name, or that
	// fails, does not take a place. The digest is compared before scanning,
	// which is the expensive part.
	seen := map[string]bool{cur.Digest: true}
	for _, tag := range Candidates(ref.Repository, ref.Reference, tags, len(tags)) {
		if len(t.Candidates) == max {
			break
		}
		size, err := p.Registry.ImageSize(ctx, prefix+tag)
		if err == nil && seen[size.Digest] {
			continue // an image already in the table, under another tag
		}
		var c Measurement
		if err == nil {
			c, err = p.scan(ctx, prefix+tag, size)
		}
		if err != nil {
			t.Dropped = append(t.Dropped, fmt.Sprintf("%s: %v", prefix+tag, err))
			continue
		}
		seen[c.Digest] = true
		t.Candidates = append(t.Candidates, c)
	}
	sort.SliceStable(t.Candidates, func(i, j int) bool {
		a, b := t.Candidates[i], t.Candidates[j]
		if a.V != b.V {
			return a.V < b.V
		}
		return a.Size < b.Size
	})
	return t, nil
}

func (p *Proposer) measure(ctx context.Context, ref string) (Measurement, error) {
	size, err := p.Registry.ImageSize(ctx, ref)
	if err != nil {
		return Measurement{}, err
	}
	return p.scan(ctx, ref, size)
}

func (p *Proposer) scan(ctx context.Context, ref string, size lookup.ImageSize) (Measurement, error) {
	scan, err := p.Scanner.ScanImage(ctx, ref, size.Digest)
	if err != nil {
		return Measurement{}, err
	}
	return Measurement{Ref: ref, Digest: size.Digest, Size: size.Size, Counts: scan.Result.Counts(), V: p.Weights.V(scan.Result), EOSL: scan.EOSL}, nil
}

// Render is the table as a prompt section: what was measured, how V is
// computed, and how to choose. The model is asked to copy a tag exactly, so
// the base it writes is one that exists and was measured.
func (t Table) Render() string {
	var b strings.Builder
	b.WriteString("\n\nBase image candidates for the final stage, measured with the same vulnerability scanner " +
		"(same image, same distribution family, no older than the current base; " +
		"V = 10×critical + 5×high + 2×medium + 1×low):\n")
	if t.AvoidEOL {
		b.WriteString("| Base image | Compressed size | Critical | High | Medium | Low | V | End of life |\n|---|---:|---:|---:|---:|---:|---:|---|\n")
	} else {
		b.WriteString("| Base image | Compressed size | Critical | High | Medium | Low | V |\n|---|---:|---:|---:|---:|---:|---:|\n")
	}
	row := func(m Measurement, note string) {
		fmt.Fprintf(&b, "| %s%s | %.1f MB | %d | %d | %d | %d | %d |", m.Ref, note, float64(m.Size)/1e6,
			m.Counts[score.SeverityCritical], m.Counts[score.SeverityHigh], m.Counts[score.SeverityMedium], m.Counts[score.SeverityLow], m.V)
		if t.AvoidEOL {
			eol := "no"
			if m.EOSL {
				eol = "yes"
			}
			fmt.Fprintf(&b, " %s |", eol)
		}
		b.WriteString("\n")
	}
	row(t.Current, " (current)")
	for _, c := range t.Candidates {
		row(c, "")
	}
	if t.AvoidEOL {
		b.WriteString("To change the final stage's base image, choose one from this table and write it exactly as shown. " +
			"An end-of-life release no longer receives security advisories, so its V reads low: " +
			"when the table has an image that is not end of life, choose among those, even at a higher V, " +
			"and move off an end-of-life current base. Among them, prefer the lowest V; a smaller image breaks ties. " +
			"Keep the current base if no candidate is better. " +
			"Build stages do not ship and need no change.\n")
		return b.String()
	}
	b.WriteString("To change the final stage's base image, choose one from this table and write it exactly as shown. " +
		"Prefer the lowest V; a smaller image breaks ties. Keep the current base if no candidate is better. " +
		"Build stages do not ship and need no change.\n")
	return b.String()
}
