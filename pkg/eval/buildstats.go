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
	"fmt"
	"sort"
	"strings"

	"github.com/czifrushanna/sleeko/pkg/score"
)

// BuildStats are the build stage's own metrics. Its builds use placeholders
// for the project's files, as production would, so they are counted apart
// from G4, C's real build: how often the candidate verify kept built with
// placeholders at once, after a repair taken, or never; how often the model
// took a failure to come from the placeholders; how often a repair masked
// the failure or deleted the failing work, which is never taken, or gave up
// part of it; and how often the kept candidate's placeholder build agreed
// with its real one.
type BuildStats struct {
	// Attempts is the number of measured attempts that went through the
	// build stage.
	Attempts int `json:"attempts"`
	// AtOnce, Repaired and Never split them by whether, and when, a
	// candidate taken built with placeholders; TimedOut counts the builds
	// over the limit, which are not repaired.
	AtOnce   int `json:"at_once"`
	Repaired int `json:"repaired"`
	Never    int `json:"never"`
	TimedOut int `json:"timed_out"`
	// RepairRounds counts the repaired attempts by the round that built.
	RepairRounds map[int]int `json:"repair_rounds"`
	// Unchanged counts the attempts whose model returned the candidate
	// unchanged, taking its failure to come from the placeholders.
	Unchanged int `json:"unchanged"`
	// Changed counts the attempts whose candidate a repair taken changed,
	// and ChangedSucceeded those of them that succeeded.
	Changed          int `json:"changed"`
	ChangedSucceeded int `json:"changed_succeeded"`
	// Masked, Deleted and Dropped count the attempts with a repair that
	// made the failing work ignore its failure, that gave up all of it (both
	// never taken), and that gave up part of it.
	Masked  int `json:"masked"`
	Deleted int `json:"deleted"`
	Dropped int `json:"dropped"`
	// Agreement compares, for the candidate kept, its placeholder build with
	// its real one (G4): "built/passes", "built/fails", "failed/passes",
	// "failed/fails". Attempts that never reached G4 are left out.
	Agreement map[string]int `json:"agreement"`
}

func buildStats(recs []Record) *BuildStats {
	bs := &BuildStats{RepairRounds: map[int]int{}, Agreement: map[string]int{}}
	for _, r := range recs {
		if len(r.BuildRounds) == 0 {
			continue
		}
		bs.Attempts++
		built := -1
		changed, masked, deleted, dropped, unchanged := false, false, false, false, false
		for _, b := range r.BuildRounds {
			if b.Built && b.Accepted && built < 0 {
				built = b.Round
			}
			changed = changed || (b.Accepted && b.Round > 0)
			masked = masked || b.Masked
			deleted = deleted || b.Deleted
			dropped = dropped || (len(b.Dropped) > 0 && !b.Deleted)
			unchanged = unchanged || b.Unchanged
			if strings.Contains(b.Reason, "took longer than") {
				bs.TimedOut++
			}
		}
		switch {
		case built == 0:
			bs.AtOnce++
		case built > 0:
			bs.Repaired++
			bs.RepairRounds[built]++
		default:
			bs.Never++
		}
		for _, c := range []struct {
			yes bool
			n   *int
		}{{unchanged, &bs.Unchanged}, {masked, &bs.Masked}, {deleted, &bs.Deleted}, {dropped, &bs.Dropped}} {
			if c.yes {
				*c.n++
			}
		}
		if changed {
			bs.Changed++
			if r.Success {
				bs.ChangedSucceeded++
			}
		}
		if g4 := gateStatus(r, score.G4Build); g4 == score.Pass || g4 == score.Fail {
			verdict := "failed"
			if built >= 0 {
				verdict = "built"
			}
			real := "fails"
			if g4 == score.Pass {
				real = "passes"
			}
			bs.Agreement[verdict+"/"+real]++
		}
	}
	if bs.Attempts == 0 {
		return nil
	}
	return bs
}

func writeBuildStats(b *strings.Builder, bs *BuildStats) {
	fmt.Fprintf(b, "\n### Build feedback\n\nThe build stage builds with placeholders for the project's files, as production would; G4 is C's real build. "+
		"%d attempts went through it. The candidate verify kept built with placeholders at once in %d, "+
		"after a repair taken in %d, and never in %d (over the time limit, not repaired: %d).\n",
		bs.Attempts, bs.AtOnce, bs.Repaired, bs.Never, bs.TimedOut)
	if len(bs.RepairRounds) > 0 {
		rounds := make([]int, 0, len(bs.RepairRounds))
		for r := range bs.RepairRounds {
			rounds = append(rounds, r)
		}
		sort.Ints(rounds)
		var parts []string
		for _, r := range rounds {
			parts = append(parts, fmt.Sprintf("round %d: %d", r, bs.RepairRounds[r]))
		}
		fmt.Fprintf(b, "The repair that built: %s.\n", strings.Join(parts, ", "))
	}
	fmt.Fprintf(b, "The model took the failure to come from the placeholders, returning the candidate unchanged, in %d attempts. "+
		"A repair taken changed the candidate in %d attempts, of which %d succeeded.\n", bs.Unchanged, bs.Changed, bs.ChangedSucceeded)
	fmt.Fprintf(b, "Repairs not taken: masking the failure (|| true) in %d attempts, deleting the failing work in %d. "+
		"A repair gave up part of the failing work in %d.\n", bs.Masked, bs.Deleted, bs.Dropped)
	b.WriteString("\nThe kept candidate's placeholder build against its real build (G4):\n\n| With placeholders | G4 passes | G4 fails |\n|---|---:|---:|\n")
	fmt.Fprintf(b, "| built | %d | %d |\n| did not build | %d | %d |\n",
		bs.Agreement["built/passes"], bs.Agreement["built/fails"], bs.Agreement["failed/passes"], bs.Agreement["failed/fails"])
}
