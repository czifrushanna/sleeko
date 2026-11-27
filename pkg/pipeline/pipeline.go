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

// Package pipeline turns a recovered Dockerfile and its scan report into an
// optimized candidate through a configurable sequence of stages.
//
// The adapter used to hard-code a single LLM call after extraction. Splitting
// that step out into named stages lets later workflows (verification, base-image
// candidates, rule-based rewrites) be switched on by configuration, and lets the
// evaluation harness run the exact same code in-process rather than through
// the HTTP adapter.
package pipeline

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/czifrushanna/sleeko/pkg/baseimage"
	"github.com/czifrushanna/sleeko/pkg/dockerfile"
	"github.com/czifrushanna/sleeko/pkg/secrets"
	"github.com/czifrushanna/sleeko/pkg/verify"
)

// State is what flows through the stages of one optimization. Stages read the
// inputs, replace Candidate and append to Diagnostics; they never touch
// Original or ScanReport, so every stage sees what the artifact actually holds,
// less its secrets.
type State struct {
	// Original is the Dockerfile recovered from the artifact: extracted from its
	// provenance attestation or reconstructed from image history. Run removes
	// likely secrets from it before the first stage (see Redactions), so no
	// stage, and no model, ever sees them.
	Original string
	// Redactions lists the values Run removed from Original. The values
	// themselves are not kept anywhere.
	Redactions []secrets.Redaction
	// Generated reports that Original was reconstructed from image history, so
	// it is a best-effort approximation rather than the file that was built.
	Generated bool
	// ScanReport is the raw Harbor vulnerability scan report JSON.
	ScanReport string
	// Candidate is the current optimized Dockerfile; empty until a stage
	// produces one.
	Candidate string
	// Diagnostics collects non-fatal findings. They go to the logs (and later to
	// the evaluation records), never to the Harbor report, whose contract has no
	// field for them.
	Diagnostics []Diagnostic
	// LLMRounds counts the gateway calls made for this optimization.
	LLMRounds int
	// Usage is the token usage of each gateway call, in call order, one entry
	// per round: nil where the gateway did not report it, or the call
	// failed before it could.
	Usage []*dockerfile.Usage
	// Messages is the conversation with the gateway so far, for stages that
	// follow up on it (a repair round).
	Messages []dockerfile.Message
	// Verification records each verify round: round 0 checks the generated
	// candidate, round n the n-th repair.
	Verification []VerifyRound
	// GatewayUnreachable is set when an LLM call never reached the gateway
	// (see dockerfile.Unreachable), including a repair call whose failure
	// the verify stage otherwise absorbs: an evaluation must not count such
	// a run against the pipeline.
	GatewayUnreachable bool
	// GatewayError is the first such call's error, for the record.
	GatewayError string
	// SeedOffset is added to the configured base seed for every LLM call of
	// this optimization; an evaluation sets it to the repetition number.
	SeedOffset int64
	// PromptSections are added to the generate prompt after the scan report
	// by earlier stages (the base image table).
	PromptSections []string
	// BaseTable is the base image candidate table offered, if any.
	BaseTable *baseimage.Table
	// Draft is the Dockerfile generate asks the model to improve, when an
	// earlier stage prepared one (rebase, in the hybrid: Original on the
	// base the rule chose); generate uses Original otherwise.
	Draft string
	// FixedBase is the final stage's base the rule fixed, for the verify
	// stage to hold the model to (CheckKeptBase); empty when none was.
	FixedBase string
	// Target is the stage of Original the image is built from (docker build
	// --target), when it is not the final one, for the verify stage to
	// hold the candidate to (CheckStages).
	Target string
	// Builder builds candidates for the build stage. The evaluation harness
	// sets one per optimization; the adapter has none.
	Builder Builder
	// BuildRounds records each round of the build stage.
	BuildRounds []BuildRound
	// BuilderUnavailable is set when a build could not tell whether the
	// candidate builds (the machine broke it): an evaluation must not count
	// such a run against the pipeline.
	BuilderUnavailable bool
}

// gatewayFailed marks the state when a gateway call failed for the
// gateway's reason, not the request's (see dockerfile.Unreachable).
func (st *State) gatewayFailed(err error) {
	if !dockerfile.Unreachable(err) {
		return
	}
	st.GatewayUnreachable = true
	if st.GatewayError == "" {
		st.GatewayError = err.Error()
	}
}

// VerifyRound is the verification of one candidate.
type VerifyRound struct {
	Round  int           `json:"round"`
	Result verify.Result `json:"result"`
}

// Diagnostic is a non-fatal finding recorded by a stage.
type Diagnostic struct {
	Stage   string
	Message string
}

// Stage is one step of the pipeline. Returning an error ends the run: a stage
// that can carry on despite a problem records a Diagnostic instead.
//
// One Stage value serves every optimization the adapter runs concurrently, so
// it must keep per-run data in State, never in its own fields.
type Stage interface {
	Name() string
	Run(ctx context.Context, st *State) error
}

// StageError identifies which stage ended a run. Err is kept unwrapped so
// callers can surface the stage's own message unchanged.
type StageError struct {
	Stage string
	Err   error
}

func (e *StageError) Error() string {
	return fmt.Sprintf("stage %s: %v", e.Stage, e.Err)
}

func (e *StageError) Unwrap() error {
	return e.Err
}

// Pipeline runs its stages in order.
type Pipeline struct {
	stages []Stage
}

// NewPipeline assembles a pipeline from already constructed stages.
func NewPipeline(stages ...Stage) *Pipeline {
	return &Pipeline{stages: stages}
}

// RedactStageName names the diagnostics of the secret removal Run does
// before the stages. It is not a stage: it always runs.
const RedactStageName = "redact"

// Run removes likely secrets from Original, executes every stage in order and
// stops at the first error, which is returned as a *StageError. The candidate
// is then finished (Finish).
func (p *Pipeline) Run(ctx context.Context, st *State) error {
	var found []secrets.Redaction
	st.Original, found = secrets.Redact(st.Original)
	st.Redactions = append(st.Redactions, found...)
	for _, r := range found {
		st.Diagnostics = append(st.Diagnostics, Diagnostic{Stage: RedactStageName, Message: "removed the value of " + r.String()})
	}
	for _, s := range p.stages {
		if err := s.Run(ctx, st); err != nil {
			return &StageError{Stage: s.Name(), Err: err}
		}
	}
	var fixed []string
	st.Candidate, fixed = Finish(st, st.Candidate)
	for _, m := range fixed {
		st.Diagnostics = append(st.Diagnostics, Diagnostic{Stage: DirectivesName, Message: m})
	}
	return nil
}

// Finish is what a candidate becomes once the stages are done: it gets back
// any parser directive of the original it lost (see KeepDirectives) and,
// when secrets were removed, opens with a note saying which, since the
// proposal cannot restore them (see pkg/secrets). It also returns what
// KeepDirectives restored. A stage that builds a candidate builds it
// finished, so it builds what the pipeline returns: a restored
// "# syntax=" changes the build.
func Finish(st *State, candidate string) (string, []string) {
	candidate, fixed := KeepDirectives(st.Original, candidate)
	return secrets.Annotate(candidate, st.Redactions), fixed
}

// Names returns the stage names in execution order.
func (p *Pipeline) Names() []string {
	names := make([]string, len(p.stages))
	for i, s := range p.stages {
		names[i] = s.Name()
	}
	return names
}

// Deps carries what stages need to be constructed. Each stage takes only the
// parts it uses.
type Deps struct {
	LLM LLM
	// Verifier checks candidates; the verify stage needs it.
	Verifier *verify.Verifier
	// MaxRepairRounds bounds the verify stage's repair rounds.
	MaxRepairRounds int
	// Proposer builds base image candidate tables (a *baseimage.Proposer,
	// or tables recorded by an earlier run); without one the
	// baseimage stage is skipped (the adapter has no scanner, D2).
	Proposer TableProposer
	// AvoidEOL makes the baseimage stage's tables end-of-life-aware (see
	// baseimage.Table.AvoidEOL), for the model and for rebase's rule.
	AvoidEOL bool
	// Builds says the caller gives each optimization a Builder (State), as
	// the evaluation harness does; without it New refuses the build stage,
	// so the adapter cannot be configured with one.
	Builds bool
	// MaxBuildRounds bounds the build stage's repair rounds.
	MaxBuildRounds int
}

// constructors maps every stage name accepted in configuration to its
// constructor.
var constructors = map[string]func(Deps) Stage{
	GenerateStageName:  func(d Deps) Stage { return NewGenerate(d.LLM) },
	BaseImageStageName: func(d Deps) Stage { return &BaseImage{proposer: d.Proposer, avoidEOL: d.AvoidEOL} },
	RebaseStageName:    func(Deps) Stage { return Rebase{} },
	VerifyStageName: func(d Deps) Stage {
		return &Verify{llm: d.LLM, verifier: d.Verifier, maxRounds: d.MaxRepairRounds}
	},
	BuildStageName: func(d Deps) Stage {
		return &Build{llm: d.LLM, verifier: d.Verifier, maxRounds: d.MaxBuildRounds}
	},
}

// DefaultNames returns the pipeline used when none is configured: the single
// LLM call the adapter has always made. It is a function rather than a slice
// variable so no caller can change the default for everyone else.
func DefaultNames() []string {
	return []string{GenerateStageName}
}

// ParseNames splits a comma-separated stage list and checks that every name is
// known, so a typo is caught at startup rather than on the first request.
func ParseNames(spec string) ([]string, error) {
	var names []string
	for _, n := range strings.Split(spec, ",") {
		n = strings.TrimSpace(n)
		if n == "" {
			continue
		}
		if _, ok := constructors[n]; !ok {
			return nil, fmt.Errorf("unknown stage %q (known: %s)", n, strings.Join(KnownNames(), ", "))
		}
		names = append(names, n)
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("no stages configured")
	}
	return names, nil
}

// KnownNames lists the stage names accepted by ParseNames, sorted.
func KnownNames() []string {
	names := make([]string, 0, len(constructors))
	for n := range constructors {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// New builds a pipeline from stage names, as returned by ParseNames.
func New(names []string, deps Deps) (*Pipeline, error) {
	if len(names) == 0 {
		return nil, fmt.Errorf("no stages configured")
	}
	stages := make([]Stage, 0, len(names))
	for _, n := range names {
		ctor, ok := constructors[n]
		if !ok {
			return nil, fmt.Errorf("unknown stage %q", n)
		}
		if n == BuildStageName && !deps.Builds {
			return nil, fmt.Errorf("the %s stage builds candidates, which only the evaluation harness can do", n)
		}
		stages = append(stages, ctor(deps))
	}
	return NewPipeline(stages...), nil
}
