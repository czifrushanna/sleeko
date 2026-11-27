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
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/czifrushanna/sleeko/pkg/secrets"
	"github.com/czifrushanna/sleeko/pkg/verify"
)

// fakeBuilder answers each Dockerfile it is given from a table, by the
// Dockerfile's text; one it has no answer for builds.
type fakeBuilder struct {
	mu      sync.Mutex
	answers map[string]error
	built   []string
}

func (f *fakeBuilder) Build(_ context.Context, dockerfile string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.built = append(f.built, dockerfile)
	return f.answers[dockerfile]
}

// failsAt is a build failing at the instruction on line of the file, as
// BuildKit logs it.
func failsAt(line int, instruction, output string) error {
	return &BuildFailed{Log: fmt.Sprintf("#7 [2/2] %s\n#7 0.500 %s\n#7 ERROR: process \"/bin/sh -c x\" did not complete successfully: exit code: 1\n"+
		"------\n > [2/2] %s:\n0.500 %s\n------\nDockerfile:%d\n--------------------\n   %d | >>> %s\n--------------------\n"+
		"ERROR: failed to build: failed to solve: process \"/bin/sh -c x\" did not complete successfully: exit code: 1\n",
		instruction, output, instruction, output, line, line, instruction)}
}

const (
	buildOriginal = "FROM alpine:3.20\nRUN apk add --no-cache curl=8.0.1-r0\nCMD [\"curl\"]\n"
	// The generated candidate keeps a pin the new base no longer has.
	pinned = "FROM alpine:3.22\nRUN apk add --no-cache curl=8.0.1-r0\nCMD [\"curl\"]\n"
	// Its repairs: dropping the pin, dropping the whole RUN, and inventing a
	// COPY source (which verify fails).
	unpinned      = "FROM alpine:3.22\nRUN apk add --no-cache curl\nCMD [\"curl\"]\n"
	deleted       = "FROM alpine:3.22\nCMD [\"curl\"]\n"
	inventsSource = "FROM alpine:3.22\nCOPY missing.txt /m\nRUN apk add --no-cache curl\nCMD [\"curl\"]\n"
)

var pinnedFails = failsAt(2, "RUN apk add --no-cache curl=8.0.1-r0", "ERROR: unable to select packages: curl-8.0.1-r0")

// runBuild runs generate, verify and build with the given builder and
// replies (the first is the generated candidate).
func runBuild(t *testing.T, b Builder, maxRounds int, replies ...string) (*State, *scriptedGateway, error) {
	t.Helper()
	gw := &scriptedGateway{replies: replies}
	srv := gw.serve(t)
	p, err := New([]string{GenerateStageName, VerifyStageName, BuildStageName}, Deps{
		LLM:            LLM{APIBaseURL: srv.URL, APIKey: "k", Model: "m", Prompt: "optimize:\n"},
		Verifier:       &verify.Verifier{}, // the structural checks only
		Builds:         true,
		MaxBuildRounds: maxRounds,
	})
	require.NoError(t, err)
	st := &State{Original: buildOriginal, ScanReport: `{"vulnerabilities": []}`, Builder: b}
	return st, gw, p.Run(context.Background(), st)
}

func TestBuild_BuildsFirstTime(t *testing.T) {
	b := &fakeBuilder{}
	st, gw, err := runBuild(t, b, 2, unpinned)
	require.NoError(t, err)
	require.Equal(t, unpinned, st.Candidate)
	require.Len(t, gw.sent, 1, "no repair call")
	require.Len(t, st.BuildRounds, 1)
	require.True(t, st.BuildRounds[0].Built)
	require.Equal(t, []string{unpinned}, b.built)
}

func TestBuild_RepairsFromTheBuildError(t *testing.T) {
	b := &fakeBuilder{answers: map[string]error{pinned: pinnedFails}}
	st, gw, err := runBuild(t, b, 2, pinned, unpinned)
	require.NoError(t, err)
	require.Equal(t, unpinned, st.Candidate)
	require.Equal(t, []string{pinned, unpinned}, b.built)
	require.Equal(t, 2, st.LLMRounds)
	require.Len(t, st.Usage, 2)

	// The repair resends the conversation, then what the build said.
	require.Len(t, gw.sent, 2)
	repair := gw.sent[1]
	require.Len(t, repair, 3)
	require.Equal(t, strings.TrimSpace(pinned), strings.TrimSpace(repair[1].Content))
	msg := repair[2].Content
	require.True(t, strings.HasPrefix(msg, "The Dockerfile you returned does not build.\n\nThe build failed at this instruction:\n    RUN apk add --no-cache curl=8.0.1-r0\n"), msg)
	require.Contains(t, msg, "ERROR: unable to select packages: curl-8.0.1-r0")
	require.Contains(t, msg, "rather than removing it")
	require.Contains(t, msg, "every file and directory the Dockerfile copies from the build context was an empty placeholder")
	require.Contains(t, msg, "If the error comes only from the placeholders, return the Dockerfile unchanged.")
	require.Contains(t, msg, "Never make a command ignore its failure (|| true, || exit 0, set +e)")

	require.Len(t, st.BuildRounds, 2)
	first, second := st.BuildRounds[0], st.BuildRounds[1]
	require.True(t, first.Tried)
	require.False(t, first.Built)
	require.Equal(t, 2, first.Failure.Line)
	require.Equal(t, BuildRepairMessage(first.Excerpt), msg)
	require.True(t, second.Built)
	require.NotNil(t, second.Verify)
	// Dropping the pin keeps the work.
	require.Empty(t, second.Dropped)
	require.False(t, second.Deleted)
}

func TestBuild_FlagsARepairThatDeletesTheFailingWork(t *testing.T) {
	b := &fakeBuilder{answers: map[string]error{pinned: pinnedFails}}
	st, _, err := runBuild(t, b, 2, pinned, deleted)
	require.NoError(t, err)
	require.Equal(t, pinned, st.Candidate, "built only by deleting the work: not taken")
	r := st.BuildRounds[1]
	require.True(t, r.Built)
	require.True(t, r.Deleted)
	require.False(t, r.Accepted)
	require.Equal(t, []string{"apk add", "package curl"}, r.Dropped)
	require.Len(t, st.BuildRounds, 2, "nothing more to learn")
}

func TestBuild_NoProgressKeepsTheCandidate(t *testing.T) {
	// Each repair fails at the same step: none is taken.
	stillPinned := "FROM alpine:3.22\n# Change: retry\nRUN apk add --no-cache curl=8.0.1-r0\nCMD [\"curl\"]\n"
	b := &fakeBuilder{answers: map[string]error{
		pinned:      pinnedFails,
		stillPinned: failsAt(3, "RUN apk add --no-cache curl=8.0.1-r0", "ERROR: unable to select packages"),
		unpinned:    failsAt(2, "RUN apk add --no-cache curl", "ERROR: network unreachable"),
	}}
	st, gw, err := runBuild(t, b, 2, pinned, stillPinned, unpinned)
	require.NoError(t, err)
	require.Len(t, gw.sent, 3)
	require.Len(t, st.BuildRounds, 3)
	for _, r := range st.BuildRounds {
		require.True(t, r.Tried)
		require.False(t, r.Built)
		require.False(t, r.Accepted)
	}
	require.Equal(t, pinned, st.Candidate)
	require.Contains(t, st.Diagnostics, Diagnostic{Stage: BuildStageName, Message: "no candidate built with placeholders in 3 rounds"})
	// Each repair is told its own build's error.
	require.Contains(t, gw.sent[2][4].Content, "    RUN apk add --no-cache curl=8.0.1-r0\n")
}

// A repair that fixes a real error and then fails at a later step (here,
// one the placeholders break) is taken.
func TestBuild_ProgressIsTaken(t *testing.T) {
	const pinnedMake = "FROM alpine:3.22\nRUN apk add --no-cache make=4.0-r0\nCOPY . .\nRUN make\n"
	const fixedMake = "FROM alpine:3.22\nRUN apk add --no-cache make\nCOPY . .\nRUN make\n"
	b := &fakeBuilder{answers: map[string]error{
		pinnedMake: failsAt(2, "RUN apk add --no-cache make=4.0-r0", "ERROR: unable to select packages"),
		fixedMake:  failsAt(4, "RUN make", "make: *** No targets specified and no makefile found."),
	}}
	st, _, err := runBuild(t, b, 2, pinnedMake, fixedMake, fixedMake)
	require.NoError(t, err)
	require.True(t, st.BuildRounds[1].Accepted)
	require.True(t, st.BuildRounds[2].Unchanged, "the model takes the make error to come from the placeholders")
	require.Equal(t, fixedMake, st.Candidate)

	// After a repair taken, the next is judged against it: failing at the
	// same step again is no progress.
	const fixedMakeAgain = "FROM alpine:3.22\nRUN apk add --no-cache make\nCOPY . .\n# Change: verbose\nRUN make V=1\n"
	b.answers[fixedMakeAgain] = failsAt(5, "RUN make V=1", "make: *** No targets specified and no makefile found.")
	st, _, err = runBuild(t, b, 2, pinnedMake, fixedMake, fixedMakeAgain)
	require.NoError(t, err)
	require.True(t, st.BuildRounds[1].Accepted)
	require.True(t, st.BuildRounds[2].Tried)
	require.False(t, st.BuildRounds[2].Accepted)
	require.Equal(t, fixedMake, st.Candidate)
}

// Masking the failure (|| true) makes the placeholder build pass but is
// never taken.
func TestBuild_MaskingIsNotTaken(t *testing.T) {
	const fails = "FROM golang:1.26\nCOPY go.mod ./\nRUN go mod download\n"
	const masked = "FROM golang:1.26\nCOPY go.mod ./\n# Change: ignore the placeholder\nRUN go mod download || true\n"
	b := &fakeBuilder{answers: map[string]error{fails: failsAt(3, "RUN go mod download", "go: error reading go.mod: missing module declaration")}}
	st, _, err := runBuild(t, b, 2, fails, masked)
	require.NoError(t, err)
	r := st.BuildRounds[1]
	require.True(t, r.Built)
	require.True(t, r.Masked)
	require.False(t, r.Accepted)
	require.Equal(t, fails, st.Candidate)
}

// A later repair built on an earlier deletion is judged against the
// candidate taken, so the deletion still shows and it is not taken.
func TestBuild_ADeletionCarriedOnIsNotTaken(t *testing.T) {
	const two = "FROM python:3.13-alpine\nRUN apk add --no-cache curl=8.0.1-r0\nRUN pip install flask==99.0\n"
	const noCurl = "FROM python:3.13-alpine\nRUN pip install flask==99.0\n"
	const noCurlFixedGit = "FROM python:3.13-alpine\nRUN pip install flask\n"
	b := &fakeBuilder{answers: map[string]error{
		two:    failsAt(2, "RUN apk add --no-cache curl=8.0.1-r0", "ERROR: unable to select packages"),
		noCurl: failsAt(2, "RUN pip install flask==99.0", "ERROR: No matching distribution found for flask==99.0"),
	}}
	st, _, err := runBuild(t, b, 2, two, noCurl, noCurlFixedGit)
	require.NoError(t, err)
	require.True(t, st.BuildRounds[1].Deleted)
	require.True(t, st.BuildRounds[2].Built)
	require.True(t, st.BuildRounds[2].Deleted, "curl's work is gone from the candidate taken")
	require.False(t, st.BuildRounds[2].Accepted)
	require.Equal(t, two, st.Candidate)
}

func TestBuild_ARepairFailingMoreChecksIsNotBuilt(t *testing.T) {
	b := &fakeBuilder{answers: map[string]error{pinned: pinnedFails}}
	st, gw, err := runBuild(t, b, 2, pinned, inventsSource, unpinned)
	require.NoError(t, err)
	require.Equal(t, unpinned, st.Candidate)
	require.Equal(t, []string{pinned, unpinned}, b.built, "the inventsSource COPY source is not built")
	require.Len(t, st.BuildRounds, 3)
	skipped := st.BuildRounds[1]
	require.False(t, skipped.Tried)
	require.False(t, skipped.Verify.Passed())
	// The next round asks for verify's findings, as the verify stage would.
	require.Equal(t, RepairMessage(*skipped.Verify), gw.sent[2][len(gw.sent[2])-1].Content)
	require.True(t, st.BuildRounds[2].Built)
}

func TestBuild_ATimeoutIsNotRepaired(t *testing.T) {
	b := &fakeBuilder{answers: map[string]error{pinned: &BuildFailed{Reason: "build took longer than 10m0s"}}}
	st, gw, err := runBuild(t, b, 2, pinned)
	require.NoError(t, err)
	require.Len(t, gw.sent, 1)
	require.Equal(t, pinned, st.Candidate)
	require.Len(t, st.BuildRounds, 1)
	require.Equal(t, "the candidate does not build: build took longer than 10m0s", st.BuildRounds[0].Reason)
	require.False(t, st.BuilderUnavailable)
}

func TestBuild_ABrokenMachineMarksTheState(t *testing.T) {
	b := &fakeBuilder{answers: map[string]error{pinned: errors.New("rpc error: code = Unavailable")}}
	st, gw, err := runBuild(t, b, 2, pinned)
	require.NoError(t, err)
	require.Len(t, gw.sent, 1)
	require.True(t, st.BuilderUnavailable)
	require.Equal(t, "rpc error: code = Unavailable", st.BuildRounds[0].Reason)
}

func TestBuild_AFailedRepairCallKeepsTheCandidate(t *testing.T) {
	b := &fakeBuilder{answers: map[string]error{pinned: pinnedFails}}
	st, _, err := runBuild(t, b, 2, pinned, "ERROR")
	require.NoError(t, err)
	require.Equal(t, pinned, st.Candidate)
	require.Len(t, st.BuildRounds, 1)
	require.Contains(t, st.Diagnostics[len(st.Diagnostics)-2].Message, "repair round 1 failed")
}

// The builder gets the candidate as the pipeline returns it: here with the
// note on a removed secret, which the model never sees.
func TestBuild_BuildsTheFinishedCandidate(t *testing.T) {
	const original = "FROM alpine:3.20\nENV API_TOKEN=s3cr3t-value-123\nCMD [\"sh\"]\n"
	const generated = "FROM alpine:3.22\nENV API_TOKEN=__REDACTED__\nCMD [\"sh\"]\n"
	b := &fakeBuilder{}
	gw := &scriptedGateway{replies: []string{generated}}
	srv := gw.serve(t)
	p, err := New([]string{GenerateStageName, BuildStageName}, Deps{LLM: LLM{APIBaseURL: srv.URL, APIKey: "k", Model: "m", Prompt: "optimize:\n"}, Builds: true, MaxBuildRounds: 1})
	require.NoError(t, err)
	st := &State{Original: original, ScanReport: `{"vulnerabilities": []}`, Builder: b}
	require.NoError(t, p.Run(context.Background(), st))
	require.Len(t, b.built, 1)
	require.Equal(t, st.Candidate, b.built[0])
	require.Contains(t, b.built[0], "API_TOKEN")
	require.NotEqual(t, generated, b.built[0])
}

func TestBuild_NeedsABuilder(t *testing.T) {
	_, err := New([]string{GenerateStageName, BuildStageName}, Deps{})
	require.EqualError(t, err, "the build stage builds candidates, which only the evaluation harness can do")

	p, err := New([]string{BuildStageName}, Deps{Builds: true})
	require.NoError(t, err)
	err = p.Run(context.Background(), &State{Original: "FROM alpine\n", Candidate: "FROM alpine\n"})
	require.EqualError(t, err, "stage build: build stage has no builder: only the evaluation harness can build")
}

// With a secret removed, the built file opens with a note, so the build's
// line numbers are the built file's: the deletion is still found.
func TestBuild_FindsTheFailingWorkInTheBuiltFile(t *testing.T) {
	// On the failing line of the built file, the model's copy has another
	// instruction, which the repair keeps.
	const rest = "WORKDIR /app\nEXPOSE 8080\nUSER nobody\nENV MODE=prod\nCMD [\"curl\"]\n"
	const original = "FROM alpine:3.20\nENV API_TOKEN=s3cr3t-value-123\nRUN apk add --no-cache curl=8.0.1-r0\n" + rest
	const generated = "FROM alpine:3.22\nENV API_TOKEN=__REDACTED__\nRUN apk add --no-cache curl=8.0.1-r0\n" + rest
	const repair = "FROM alpine:3.22\nENV API_TOKEN=__REDACTED__\n" + rest
	st := &State{Original: original}
	st.Original, st.Redactions = secrets.Redact(original)
	built, _ := Finish(st, generated)
	line := 0
	for i, l := range strings.Split(built, "\n") {
		if strings.HasPrefix(l, "RUN apk") {
			line = i + 1
		}
	}
	require.Greater(t, line, 3, "the note shifts the lines")
	b := &fakeBuilder{answers: map[string]error{built: failsAt(line, "RUN apk add --no-cache curl=8.0.1-r0", "ERROR: unable to select packages")}}
	gw := &scriptedGateway{replies: []string{generated, repair}}
	srv := gw.serve(t)
	p, err := New([]string{GenerateStageName, BuildStageName}, Deps{LLM: LLM{APIBaseURL: srv.URL, APIKey: "k", Model: "m", Prompt: "optimize:\n"}, Builds: true, MaxBuildRounds: 1})
	require.NoError(t, err)
	st = &State{Original: original, ScanReport: `{"vulnerabilities": []}`, Builder: b}
	require.NoError(t, p.Run(context.Background(), st))
	require.Len(t, st.BuildRounds, 2)
	require.True(t, st.BuildRounds[1].Deleted)
	require.Equal(t, []string{"apk add", "package curl"}, st.BuildRounds[1].Dropped)
}

// The gateway's proxy failing in a repair round says nothing about the
// pipeline: the state is marked, with the error, for the evaluation.
func TestBuild_AGatewayOutageInARepairMarksTheState(t *testing.T) {
	b := &fakeBuilder{answers: map[string]error{pinned: pinnedFails}}
	st, _, err := runBuild(t, b, 2, pinned, "502")
	require.NoError(t, err)
	require.True(t, st.GatewayUnreachable)
	require.Equal(t, "llm gateway returned 502 Bad Gateway: <html>bad gateway</html>", st.GatewayError)

	// A 500 counts against the pipeline: the candidate is kept, unmarked.
	st, _, err = runBuild(t, b, 2, pinned, "ERROR")
	require.NoError(t, err)
	require.False(t, st.GatewayUnreachable)
	require.Empty(t, st.GatewayError)
}

// The model takes the failure to come from the placeholders and returns the
// candidate unchanged: the stage stops, as building it again fails again.
func TestBuild_AnUnchangedRepairEndsTheStage(t *testing.T) {
	npmFails := failsAt(2, "RUN npm ci", "npm error The `npm ci` command can only install with an existing package-lock.json")
	const npm = "FROM node:22-alpine\nRUN npm ci\nCMD [\"node\", \"index.js\"]\n"
	b := &fakeBuilder{answers: map[string]error{npm: npmFails}}
	gw := &scriptedGateway{replies: []string{npm, "```dockerfile\n" + npm + "```"}}
	srv := gw.serve(t)
	p, err := New([]string{GenerateStageName, BuildStageName}, Deps{LLM: LLM{APIBaseURL: srv.URL, APIKey: "k", Model: "m", Prompt: "optimize:\n"}, Builds: true, MaxBuildRounds: 2})
	require.NoError(t, err)
	st := &State{Original: "FROM node:20-alpine\nRUN npm ci\nCMD [\"node\", \"index.js\"]\n", ScanReport: `{"vulnerabilities": []}`, Builder: b}
	require.NoError(t, p.Run(context.Background(), st))
	require.Len(t, gw.sent, 2, "no second repair")
	require.Equal(t, []string{npm}, b.built, "not built again")
	require.Len(t, st.BuildRounds, 2)
	require.True(t, st.BuildRounds[1].Unchanged)
	require.False(t, st.BuildRounds[1].Tried)
	require.Equal(t, npm, st.Candidate)
}

// After a repair verify rejected, giving back the candidate that last
// failed to build ends the stage too.
func TestBuild_GivingBackTheFailedCandidateEndsTheStage(t *testing.T) {
	b := &fakeBuilder{answers: map[string]error{pinned: pinnedFails}}
	st, gw, err := runBuild(t, b, 2, pinned, inventsSource, pinned)
	require.NoError(t, err)
	require.Len(t, gw.sent, 3)
	require.Equal(t, []string{pinned}, b.built, "not built again")
	require.Len(t, st.BuildRounds, 3)
	require.False(t, st.BuildRounds[1].Tried)
	require.True(t, st.BuildRounds[2].Unchanged)
	require.Equal(t, pinned, st.Candidate)
}
