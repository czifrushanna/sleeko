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

package pipeline

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/czifrushanna/sleeko/pkg/baseimage"
)

// RebaseStageName is the configuration name of the Rebase stage.
const RebaseStageName = "rebase"

// Rebase is the rule-based baseline for W2: it moves the final stage to the
// base image the table recommends, by the rule the prompt gives the model
// (Table.Best: the lowest V, a smaller image breaking ties, the current base
// unless a candidate is better, and with an end-of-life-aware table a
// supported release first), and changes nothing else. It makes no LLM call,
// so comparing it with W2 shows what the model adds to choosing from the
// table. It must run after baseimage. Whenever it cannot change the base, it
// says why in a diagnostic and returns the original unchanged.
//
// Followed by generate, it is the hybrid: the rule chooses the base and the
// model adapts the rest. The rebased Dockerfile becomes the model's Draft,
// the table in the prompt gives way to a section saying the base is fixed,
// and FixedBase holds the verify stage to it. With a table and no better
// candidate the current base is fixed; without a table, or when the FROM
// cannot be rewritten, nothing is, and the model sees what W2's would.
type Rebase struct{}

func (Rebase) Name() string { return RebaseStageName }

func (Rebase) Run(_ context.Context, st *State) error {
	st.Candidate = st.Original
	keep := func(format string, args ...any) error {
		st.Diagnostics = append(st.Diagnostics, Diagnostic{Stage: RebaseStageName, Message: "original kept: " + fmt.Sprintf(format, args...)})
		return nil
	}
	if st.BaseTable == nil {
		return keep("no base image table")
	}
	best, ok := st.BaseTable.Best()
	if !ok {
		fixBase(st, st.BaseTable.Current, false, st.Original)
		return keep("no candidate is better than %s", st.BaseTable.Current.Ref)
	}
	candidate, err := ReplaceFinalBase(st.Original, best.Ref)
	if err != nil {
		return keep("%v", err)
	}
	st.Candidate = candidate
	fixBase(st, best, true, candidate)
	return nil
}

// fixBase makes the rule's choice the model's starting point: draft is
// the Dockerfile on base m, and the table's prompt section gives way to the
// fixed base's.
func fixBase(st *State, m baseimage.Measurement, changed bool, draft string) {
	st.Draft, st.FixedBase = draft, m.Ref
	section := FixedBaseSection(*st.BaseTable, m, changed)
	table := st.BaseTable.Render()
	for i, s := range st.PromptSections {
		if s == table {
			st.PromptSections[i] = section
			return
		}
	}
	st.PromptSections = append(st.PromptSections, section)
}

// FixedBaseSection is the prompt section of the hybrid: the final stage's
// base is m, chosen by the rule from the measured table, and the model
// adapts the rest of the Dockerfile to it.
func FixedBaseSection(t baseimage.Table, m baseimage.Measurement, changed bool) string {
	var b strings.Builder
	if changed {
		fmt.Fprintf(&b, "\n\nThe final stage's base image is fixed: it was changed from %s to %s, chosen from measured candidates "+
			"(V = 10×critical + 5×high + 2×medium + 1×low: %d for %s, %d for %s)", t.Current.Ref, m.Ref, t.Current.V, t.Current.Ref, m.V, m.Ref)
		if t.Current.EOSL && !m.EOSL {
			fmt.Fprintf(&b, "; %s is on an end-of-life release, which no longer receives security advisories, and %s is not", t.Current.Ref, m.Ref)
		}
		fmt.Fprintf(&b, ". The Dockerfile above already uses it. Keep the final stage's FROM %s exactly as written. "+
			"Adapt the rest of the Dockerfile to it where needed: packages renamed or removed in its release, "+
			"pinned versions its package sources do not have, paths or users that differ. "+
			"Build stages do not ship and need no change.\n", m.Ref)
		return b.String()
	}
	fmt.Fprintf(&b, "\n\nThe final stage's base image is fixed: measured candidates offered none better than %s. "+
		"Keep the final stage's FROM %s exactly as written. Build stages do not ship and need no change.\n", m.Ref, m.Ref)
	return b.String()
}

// ReplaceFinalBase writes image in place of the base image of the final
// stage, as FinalBase finds it, leaving every other line as it is.
func ReplaceFinalBase(dockerfile, image string) (string, error) {
	f, ref, err := baseRef(dockerfile, "")
	if err != nil {
		return "", err
	}
	from := f.Stages[ref.Stage].From
	if from.StartLine != from.EndLine {
		return "", fmt.Errorf("the FROM on line %d spans several lines", from.StartLine)
	}
	lines := strings.SplitAfter(dockerfile, "\n")
	// The keyword, then any flags (--platform=...), then the base as written.
	re := regexp.MustCompile(`^(\s*\S+\s+(?:--\S+\s+)*)` + regexp.QuoteMeta(ref.Raw) + `(\s|$)`)
	line := lines[from.StartLine-1]
	m := re.FindStringSubmatchIndex(line)
	if m == nil {
		return "", fmt.Errorf("cannot find %s in the FROM on line %d", ref.Raw, from.StartLine)
	}
	// m[3] is where the first group ends: where the base starts.
	lines[from.StartLine-1] = line[:m[3]] + image + line[m[3]+len(ref.Raw):]
	return strings.Join(lines, ""), nil
}
