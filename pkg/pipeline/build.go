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
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/czifrushanna/sleeko/pkg/dockerfile"
	"github.com/czifrushanna/sleeko/pkg/score"
	"github.com/czifrushanna/sleeko/pkg/verify"
)

// BuildStageName is the configuration name of the Build stage.
const BuildStageName = "build"

// DefaultMaxBuildRounds is how many times the model may repair a candidate
// that does not build.
const DefaultMaxBuildRounds = 2

// Builder builds a finished candidate (see Finish) as the image is built,
// but with placeholders for the project's files (see Placeholders): where
// Sleeko runs, next to the registry, only the image is there, not its
// sources. The model is told so. Only the evaluation harness has a Builder
// so far; the adapter has no way to build.
type Builder interface {
	// Build returns nil when the candidate built, a *BuildFailed when it did
	// not, and any other error when the build could not tell (the machine
	// broke it, the run was cancelled).
	Build(ctx context.Context, dockerfile string) error
}

// BuildFailed is a candidate that does not build. Log is the build's log,
// which ParseBuildLog reads; it is empty when the build gave no log worth
// showing (it took too long), and Reason then says why.
type BuildFailed struct {
	Log    string
	Reason string
}

func (e *BuildFailed) Error() string {
	if e.Reason != "" {
		return "the candidate does not build: " + e.Reason
	}
	return "the candidate does not build"
}

// BuildRound is one round of the build stage: round 0 builds the candidate
// it was given, round n the model's n-th repair.
type BuildRound struct {
	Round int `json:"round"`
	// Verify is a repair's static checks (the verify stage's); nil in round
	// 0, whose candidate the verify stage checked.
	Verify *verify.Result `json:"verify,omitempty"`
	// Tried: the candidate was built; a repair that fails more checks than
	// the candidate it repairs is not, and the next round asks for those.
	Tried bool `json:"tried"`
	Built bool `json:"built"`
	// Failure is why a tried candidate did not build, and Excerpt what the
	// model was shown of it; Reason is why when the build gave no log (it
	// took too long, or the machine broke it).
	Failure *BuildFailure `json:"failure,omitempty"`
	Excerpt string        `json:"excerpt,omitempty"`
	Reason  string        `json:"reason,omitempty"`
	// Dropped lists what the failing instruction of the accepted
	// candidate's build did that this repair no longer does anywhere (see
	// DroppedWork); Deleted: all of it, so the repair removed the failing
	// work rather than fixing it.
	Dropped []string `json:"dropped,omitempty"`
	Deleted bool     `json:"deleted,omitempty"`
	// Masked: the repair made the failing work ignore its failure (see
	// MaskedWork). Accepted: the repair was taken, as it built, or got past
	// the step that failed keeping that step's work, without masking or
	// deleting it; a repair not taken leaves the candidate as it was.
	Masked   bool `json:"masked,omitempty"`
	Accepted bool `json:"accepted,omitempty"`
	// Unchanged: the model gave back the candidate that last failed to
	// build, unchanged: asked to repair it, it took the failure to come from
	// the placeholders. The stage stops there, as building it again would
	// fail again.
	Unchanged bool `json:"unchanged,omitempty"`
	// DurationMS is the build's wall time.
	DurationMS int64 `json:"duration_ms,omitempty"`
}

// Build builds the candidate with placeholders for the project's files and,
// when it does not build, shows the model what failed, says some errors may
// come from the placeholders, and asks for a repair of the rest, up to
// maxRounds times. A repair returned unchanged ends the stage. A repair is
// first checked as the verify stage checks (without a verifier, every
// repair is built), and built only when it fails no more checks than the
// candidate it repairs; otherwise the next round asks for those. A repair
// built is taken when it builds, or when its build gets past the step that
// failed while keeping that step's work; one that masks the failure (|| true)
// or deletes the failing work is never taken, as its build says nothing
// about the real one. The first repair taken that builds ends the stage;
// otherwise the candidate is the last one taken, the original when none
// was. Builds that cannot tell
// (the machine broke one) stop the stage and mark the state
// BuilderUnavailable, so an evaluation does not count the attempt; a build
// that took too long stops it too, as its log says nothing to fix.
type Build struct {
	llm       LLM
	verifier  *verify.Verifier
	maxRounds int
}

func (b *Build) Name() string { return BuildStageName }

func (b *Build) Run(ctx context.Context, st *State) error {
	if st.Candidate == "" {
		return errors.New("no candidate to build: run generate first")
	}
	if st.Builder == nil {
		return errors.New("build stage has no builder: only the evaluation harness can build")
	}
	scan, _ := score.ParseHarbor([]byte(st.ScanReport)) // verify reports an unreadable one
	check := func(candidate string) verify.Result {
		if b.verifier == nil {
			return verify.Result{}
		}
		return b.verifier.Verify(ctx, verify.Input{Original: st.Original, Candidate: candidate, Scan: scan, BaseTable: st.BaseTable, FixedBase: st.FixedBase, Target: st.Target})
	}

	// current is the candidate accepted so far, tried the last one built.
	current := st.Candidate
	currentRes := check(current)
	r, stop := b.try(ctx, st, 0, current)
	r.Accepted = r.Built
	st.BuildRounds = append(st.BuildRounds, r)
	if r.Built || stop {
		return nil
	}
	finished := func(c string) string { f, _ := Finish(st, c); return f }
	tried := current
	// The accepted candidate's failed build, as built: what a repair is
	// judged against, as C would lose what it drops from there.
	ref, refFailure := finished(current), r.Failure
	message := BuildRepairMessage(r.Excerpt)

	for round := 1; round <= b.maxRounds; round++ {
		messages := append(append([]dockerfile.Message{}, st.Messages...), dockerfile.Message{Role: "user", Content: message})
		reply, usage, err := dockerfile.Chat(ctx, b.llm.APIBaseURL, b.llm.APIKey, b.llm.Model, messages, b.llm.Budget.MaxTokens, b.llm.sampling(st))
		st.LLMRounds++
		st.Usage = append(st.Usage, usage)
		if err != nil {
			st.GatewayUnreachable = st.GatewayUnreachable || dockerfile.Unreachable(err)
			st.Diagnostics = append(st.Diagnostics, Diagnostic{Stage: BuildStageName, Message: fmt.Sprintf("repair round %d failed: %v", round, err)})
			break
		}
		st.Messages = append(messages, dockerfile.Message{Role: "assistant", Content: reply})

		candidate := stripCodeFences(reply)
		// The candidate that last failed to build, given back: building it
		// again would fail again.
		if strings.TrimSpace(candidate) == strings.TrimSpace(tried) {
			st.BuildRounds = append(st.BuildRounds, BuildRound{Round: round, Unchanged: true})
			break
		}
		res := check(candidate)
		r := BuildRound{Round: round, Verify: &res}
		if refFailure != nil {
			r.Dropped, r.Deleted = DroppedWork(ref, refFailure, candidate)
			r.Masked = MaskedWork(ref, refFailure, candidate)
		}
		if res.Badness() > currentRes.Badness() {
			st.BuildRounds = append(st.BuildRounds, r)
			message = RepairMessage(res)
			continue
		}
		built, stop := b.try(ctx, st, round, candidate)
		r.Tried, r.Built, r.Failure, r.Excerpt, r.Reason, r.DurationMS = built.Tried, built.Built, built.Failure, built.Excerpt, built.Reason, built.DurationMS
		// A repair is taken when it builds, or gets past the step that
		// failed, keeping that step's work; never when it masks the failure.
		switch {
		case r.Masked || r.Deleted:
		case r.Built:
			r.Accepted = true
		case r.Failure != nil && refFailure != nil && !SameStep(ref, refFailure, finished(candidate), r.Failure):
			r.Accepted = true
		}
		st.BuildRounds = append(st.BuildRounds, r)
		if r.Accepted {
			current, currentRes = candidate, res
			ref, refFailure = finished(candidate), r.Failure
		}
		if r.Built && r.Accepted {
			st.Candidate = current
			return nil
		}
		if stop || r.Built {
			// Built only by masking or deleting the failing work: nothing
			// more to learn from building.
			break
		}
		tried = candidate
		message = BuildRepairMessage(r.Excerpt)
	}
	st.Candidate = current
	st.Diagnostics = append(st.Diagnostics, Diagnostic{Stage: BuildStageName, Message: fmt.Sprintf("no candidate built with placeholders in %d rounds", len(st.BuildRounds))})
	return nil
}

// try builds the candidate, finished as the pipeline will return it. stop
// reports a failure no repair can address: the build gave no log, or could
// not tell.
func (b *Build) try(ctx context.Context, st *State, round int, candidate string) (BuildRound, bool) {
	r := BuildRound{Round: round, Tried: true}
	finished, _ := Finish(st, candidate)
	start := time.Now()
	err := st.Builder.Build(ctx, finished)
	r.DurationMS = time.Since(start).Milliseconds()
	var failed *BuildFailed
	switch {
	case err == nil:
		r.Built = true
		return r, false
	case errors.As(err, &failed) && failed.Log != "":
		f := ParseBuildLog(failed.Log)
		r.Failure, r.Excerpt = &f, f.Excerpt()
		return r, false
	case errors.As(err, &failed):
		r.Reason = failed.Error()
		return r, true
	default:
		r.Reason = err.Error()
		st.BuilderUnavailable = true
		st.Diagnostics = append(st.Diagnostics, Diagnostic{Stage: BuildStageName, Message: "the build could not tell: " + err.Error()})
		return r, true
	}
}

// BuildRepairMessage asks the model to make the candidate build, from what
// the build said (BuildFailure.Excerpt), without giving up the work that
// failed, and to tell an error the placeholders caused from one the real
// files would give too.
func BuildRepairMessage(excerpt string) string {
	return "The Dockerfile you returned does not build.\n\n" + excerpt +
		"\nThe project's files were not available for this build: every file and directory the Dockerfile copies " +
		"from the build context was an empty placeholder. So an error may come only from that (an empty dependency list, " +
		"source code or configuration that is not there, a script with nothing in it); ignore such errors. " +
		"Fix the errors that would also happen with the real files, and return the complete corrected Dockerfile and nothing else. " +
		"If the error comes only from the placeholders, return the Dockerfile unchanged. " +
		"Never make a command ignore its failure (|| true, || exit 0, set +e) or reorder or remove steps to get past such an error. " +
		"Keep the work of the instruction that failed unless it is not needed: change how it is done " +
		"(a version, a package name, a missing tool) rather than removing it. " +
		"Keep the improvements that did not cause the failure, keep a \"# Change:\" comment above each change, " +
		"and update the comments of the instructions you fix now.\n"
}
