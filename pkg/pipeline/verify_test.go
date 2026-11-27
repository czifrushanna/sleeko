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
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/czifrushanna/sleeko/pkg/dockerfile"
	"github.com/czifrushanna/sleeko/pkg/verify"
)

const verifyOriginal = "FROM alpine:3.20\nCOPY app /app\nCMD [\"/app\"]\n"

// scriptedGateway answers each request with the next reply, recording the
// conversations it was sent; a reply of "ERROR" answers 500. Each answer
// reports 100 prompt tokens per message sent and one completion token per
// byte of the reply.
type scriptedGateway struct {
	mu      sync.Mutex
	replies []string
	sent    [][]dockerfile.Message
}

func (g *scriptedGateway) serve(t *testing.T) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []dockerfile.Message `json:"messages"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&req))
		g.mu.Lock()
		g.sent = append(g.sent, req.Messages)
		reply := g.replies[0]
		g.replies = g.replies[1:]
		g.mu.Unlock()
		if reply == "ERROR" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if reply == "502" { // the gateway's proxy failing
			w.WriteHeader(http.StatusBadGateway)
			fmt.Fprint(w, "<html>bad gateway</html>")
			return
		}
		payload, _ := json.Marshal(map[string]any{"choices": []map[string]any{{"delta": map[string]string{"content": reply}}}})
		usage, _ := json.Marshal(map[string]any{"choices": []any{},
			"usage": map[string]int{"prompt_tokens": 100 * len(req.Messages), "completion_tokens": len(reply)}})
		fmt.Fprintf(w, "data: %s\ndata: %s\ndata: [DONE]\n", payload, usage)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// run runs generate then verify with the given replies.
func runVerify(t *testing.T, maxRounds int, replies ...string) (*State, *scriptedGateway) {
	t.Helper()
	gw := &scriptedGateway{replies: replies}
	srv := gw.serve(t)
	llm := LLM{APIBaseURL: srv.URL, APIKey: "k", Model: "m", Prompt: "optimize:\n"}
	p, err := New([]string{GenerateStageName, VerifyStageName}, Deps{
		LLM:             llm,
		Verifier:        &verify.Verifier{}, // no lookups: the structural checks only
		MaxRepairRounds: maxRounds,
	})
	require.NoError(t, err)
	st := &State{Original: verifyOriginal, ScanReport: `{"vulnerabilities": []}`}
	require.NoError(t, p.Run(context.Background(), st))
	return st, gw
}

const (
	good     = "FROM alpine:3.21\nCOPY app /app\nCMD [\"/app\"]\n"
	invented = "FROM alpine:3.21\nCOPY app /app\nCOPY config.yaml /etc/\nCMD [\"/app\"]\n"
	unparsed = "FROM alpine:3.21\nCOPYY app /app\n"
	twoBad   = "FROM alpine:3.21\nCOPY app /app\nCOPY x /x\nEXPOSE 9\nCMD [\"/app\"]\n"
)

func failed(st *State) [][]string {
	var out [][]string
	for _, r := range st.Verification {
		out = append(out, r.Result.FailedChecks())
	}
	return out
}

func TestVerify_PassesFirstTime(t *testing.T) {
	st, gw := runVerify(t, 2, good)
	require.Equal(t, good, st.Candidate)
	require.Equal(t, 1, st.LLMRounds, "no repair needed")
	require.Len(t, gw.sent, 1)
	require.Equal(t, [][]string{nil}, failed(st))
}

func TestVerify_RepairedAndConverges(t *testing.T) {
	st, gw := runVerify(t, 2, "```dockerfile\n"+invented+"```", good)
	require.Equal(t, good, st.Candidate)
	require.Equal(t, 2, st.LLMRounds)
	require.Equal(t, [][]string{{verify.CheckContext}, nil}, failed(st))

	// The repair request carries the whole conversation and the finding.
	repair := gw.sent[1]
	require.Len(t, repair, 3)
	require.Equal(t, "user", repair[0].Role)
	require.Equal(t, "assistant", repair[1].Role)
	require.Contains(t, repair[1].Content, "COPY config.yaml")
	require.Equal(t, "user", repair[2].Role)
	require.Contains(t, repair[2].Content, "config.yaml (line 3)")
	require.Contains(t, repair[2].Content, "Return the complete corrected Dockerfile")
	require.Len(t, st.Messages, 4)
}

// Every repair request resends the whole conversation unchanged: the first
// request exactly as generate sent it, then each reply as the gateway
// returned it (code fences included) and each repair message, ending with
// the new one. The gateway keeps no state between calls, so whatever is not
// resent the model never sees.
func TestVerify_RepairResendsTheWholeConversation(t *testing.T) {
	first := "```dockerfile\n" + twoBad + "```"
	st, gw := runVerify(t, 2, first, invented, good)
	require.Len(t, gw.sent, 3)

	prompt := dockerfile.BuildPromptWith("optimize:\n", verifyOriginal, `{"vulnerabilities": []}`, dockerfile.Budget{}, "")
	require.Equal(t, []dockerfile.Message{{Role: "user", Content: prompt}}, gw.sent[0])

	// Chat trims the joined reply; the conversation keeps it otherwise as is.
	replies := []string{strings.TrimSpace(first), strings.TrimSpace(invented)}
	for k := 1; k < len(gw.sent); k++ {
		prev, req := gw.sent[k-1], gw.sent[k]
		require.Len(t, req, len(prev)+2, "request %d", k)
		require.Equal(t, prev, req[:len(prev)], "request %d must start with request %d unchanged", k, k-1)
		require.Equal(t, dockerfile.Message{Role: "assistant", Content: replies[k-1]}, req[len(prev)], "request %d", k)
		require.Equal(t, dockerfile.Message{Role: "user", Content: RepairMessage(st.Verification[k-1].Result)}, req[len(prev)+1], "request %d", k)
	}

	// The state keeps the last request and its reply, for a later stage.
	want := append(append([]dockerfile.Message{}, gw.sent[2]...), dockerfile.Message{Role: "assistant", Content: strings.TrimSpace(good)})
	require.Equal(t, want, st.Messages)
}

func TestVerify_NeverConvergesKeepsTheBest(t *testing.T) {
	// Round 0 fails two checks, round 1 one, round 2 does not parse: the
	// round-1 candidate, with the fewest failures, is returned.
	st, _ := runVerify(t, 2, twoBad, invented, unparsed)
	require.Equal(t, invented, st.Candidate)
	require.Equal(t, 3, st.LLMRounds)
	require.Equal(t, [][]string{
		{verify.CheckContext, verify.CheckContract},
		{verify.CheckContext},
		{verify.CheckParse},
	}, failed(st))
	require.NotEmpty(t, st.Diagnostics, "remaining failures are reported")
	require.Contains(t, st.Diagnostics[len(st.Diagnostics)-1].Message, "fail context_copies")
}

func TestVerify_TieTakesTheLaterCandidate(t *testing.T) {
	other := strings.Replace(invented, "config.yaml", "other.yaml", 1)
	st, _ := runVerify(t, 1, invented, other)
	require.Equal(t, other, st.Candidate)
}

func TestVerify_ZeroRoundsOnlyChecks(t *testing.T) {
	st, gw := runVerify(t, 0, invented)
	require.Equal(t, invented, st.Candidate)
	require.Len(t, gw.sent, 1)
	require.Equal(t, [][]string{{verify.CheckContext}}, failed(st))
}

func TestVerify_FailedRepairCallKeepsTheCandidate(t *testing.T) {
	st, _ := runVerify(t, 2, invented, "ERROR")
	require.Equal(t, invented, st.Candidate)
	require.Equal(t, 2, st.LLMRounds, "the failed call still counts")
	require.Contains(t, st.Diagnostics[0].Message, "repair round 1 failed")
}

// Every call's usage is kept in call order, a failed call's as nil, so the
// list lines up with LLMRounds.
func TestVerify_RecordsUsagePerCall(t *testing.T) {
	st, _ := runVerify(t, 2, invented, "ERROR")
	require.Equal(t, []*dockerfile.Usage{{PromptTokens: 100, CompletionTokens: len(invented)}, nil}, st.Usage)

	st, _ = runVerify(t, 2, invented, good)
	require.Equal(t, []*dockerfile.Usage{
		{PromptTokens: 100, CompletionTokens: len(invented)},
		{PromptTokens: 300, CompletionTokens: len(good)},
	}, st.Usage)
}

func TestVerify_NeedsACandidateAndAVerifier(t *testing.T) {
	v := &Verify{verifier: &verify.Verifier{}}
	require.ErrorContains(t, v.Run(context.Background(), &State{}), "run generate first")
	v = &Verify{}
	require.ErrorContains(t, v.Run(context.Background(), &State{Candidate: "FROM x\n"}), "no verifier")
}

func TestRepairMessage(t *testing.T) {
	msg := RepairMessage(verify.Result{Findings: []verify.Finding{
		{Check: verify.CheckBaseTag, Severity: verify.Fail, Line: 1, Message: "the base image python:3.99 does not exist"},
		{Check: verify.CheckDroppedRun, Severity: verify.Warn, Message: "the original's RUN at line 5 is gone: make"},
	}})
	require.Equal(t, "The Dockerfile you returned has problems that must be fixed before it can be used:\n"+
		"- line 1: the base image python:3.99 does not exist\n"+
		"\nAlso check these; keep them only if they were intended:\n"+
		"- the original's RUN at line 5 is gone: make\n"+
		"\nReturn the complete corrected Dockerfile and nothing else. Keep the improvements that were not part of these problems, "+
		"keep a \"# Change:\" comment above each change, and update the comments of the instructions you fix now.\n", msg)
}

// TestSampling: every LLM call of an optimization, repairs included, sends
// the temperature and the base seed plus the state's offset; unset sampling
// sends neither field, leaving the gateway's defaults.
func TestSampling(t *testing.T) {
	run := func(sampling dockerfile.Sampling, offset int64) []map[string]any {
		var mu sync.Mutex
		var bodies []map[string]any
		replies := []string{invented, good}
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body map[string]any
			require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			mu.Lock()
			bodies = append(bodies, body)
			reply := replies[0]
			replies = replies[1:]
			mu.Unlock()
			payload, _ := json.Marshal(map[string]any{"choices": []map[string]any{{"delta": map[string]string{"content": reply}}}})
			fmt.Fprintf(w, "data: %s\ndata: [DONE]\n", payload)
		}))
		defer srv.Close()
		p, err := New([]string{GenerateStageName, VerifyStageName}, Deps{
			LLM:             LLM{APIBaseURL: srv.URL, APIKey: "k", Model: "m", Prompt: "optimize:\n", Sampling: sampling},
			Verifier:        &verify.Verifier{},
			MaxRepairRounds: 2,
		})
		require.NoError(t, err)
		st := &State{Original: verifyOriginal, ScanReport: `{"vulnerabilities": []}`, SeedOffset: offset}
		require.NoError(t, p.Run(context.Background(), st))
		return bodies
	}

	temp, seed := 0.7, int64(100)
	bodies := run(dockerfile.Sampling{Temperature: &temp, Seed: &seed}, 2)
	require.Len(t, bodies, 2, "generate and one repair")
	for _, b := range bodies {
		require.Equal(t, 0.7, b["temperature"])
		require.Equal(t, 102.0, b["seed"], "base seed + offset, the same for the repair")
	}
	require.Equal(t, int64(100), seed, "the configured base seed is not changed")

	for _, b := range run(dockerfile.Sampling{}, 2) {
		require.NotContains(t, b, "temperature")
		require.NotContains(t, b, "seed")
	}

	zero := 0.0
	bodies = run(dockerfile.Sampling{Temperature: &zero}, 0)
	require.Equal(t, 0.0, bodies[0]["temperature"], "a temperature of 0 is sent, not omitted")
	require.NotContains(t, bodies[0], "seed")
}

// TestGatewayUnreachable: a call that never reaches the gateway is flagged,
// both when generate fails and when a repair call fails and verify keeps
// the earlier candidate.
func TestGatewayUnreachable(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	dead := "http://" + ln.Addr().String()
	require.NoError(t, ln.Close())

	st := &State{Original: verifyOriginal, ScanReport: `{"vulnerabilities": []}`}
	err = NewGenerate(LLM{APIBaseURL: dead, Model: "m", Prompt: "p:\n"}).Run(context.Background(), st)
	require.Error(t, err)
	require.True(t, st.GatewayUnreachable)

	st = &State{Original: verifyOriginal, Candidate: invented,
		Messages: []dockerfile.Message{{Role: "user", Content: "p"}, {Role: "assistant", Content: invented}}}
	v := &Verify{llm: LLM{APIBaseURL: dead, Model: "m"}, verifier: &verify.Verifier{}, maxRounds: 2}
	require.NoError(t, v.Run(context.Background(), st), "a failed repair keeps the candidate")
	require.Equal(t, invented, st.Candidate)
	require.True(t, st.GatewayUnreachable)

	// A gateway that answers with an error is not unreachable.
	stOK, _ := runVerify(t, 2, "```dockerfile\n"+invented+"```", "ERROR")
	require.False(t, stOK.GatewayUnreachable)
}

// With an end-of-life-aware table, a candidate left on the end-of-life base
// fails eol_base and the repair round moves it to a supported one.
func TestVerify_RepairsAnEndOfLifeBase(t *testing.T) {
	const original = "FROM python:3.12-slim-bullseye\nCOPY app /app\nCMD [\"/app\"]\n"
	stayed := "FROM python:3.12-slim-bullseye\nCOPY app /app\nCMD [\"/app\"]\n"
	moved := "FROM python:3.12-slim-bookworm\nCOPY app /app\nCMD [\"/app\"]\n"
	gw := &scriptedGateway{replies: []string{stayed, moved}}
	srv := gw.serve(t)
	p, err := New([]string{BaseImageStageName, GenerateStageName, VerifyStageName}, Deps{
		LLM:             LLM{APIBaseURL: srv.URL, APIKey: "k", Model: "m", Prompt: "optimize:\n"},
		Verifier:        &verify.Verifier{},
		MaxRepairRounds: 1,
		Proposer:        stubProposer("3.12-slim-bullseye", "3.12-slim-bookworm", "3.13-slim-bookworm"),
		AvoidEOL:        true,
	})
	require.NoError(t, err)
	st := &State{Original: original, ScanReport: `{"vulnerabilities": []}`}
	require.NoError(t, p.Run(context.Background(), st))

	require.Equal(t, [][]string{{verify.CheckEOLBase}, nil}, failed(st))
	require.Contains(t, gw.sent[1][2].Content, "python:3.12-slim-bullseye is on an end-of-life release")
	require.Equal(t, moved, st.Candidate)
}

// A candidate that drops the stage the image is built from fails
// kept_stages, and the repair round brings it back.
func TestVerify_RepairsARemovedTargetStage(t *testing.T) {
	const original = "FROM node:22 AS development\nCOPY app /app\nCMD [\"node\", \"/app\"]\nFROM development AS production\n"
	merged := "FROM node:22-slim\nCOPY app /app\nCMD [\"node\", \"/app\"]\n"
	kept := "FROM node:22-slim AS development\nCOPY app /app\nCMD [\"node\", \"/app\"]\n"
	gw := &scriptedGateway{replies: []string{merged, kept}}
	srv := gw.serve(t)
	p, err := New([]string{GenerateStageName, VerifyStageName}, Deps{
		LLM:             LLM{APIBaseURL: srv.URL, APIKey: "k", Model: "m", Prompt: "optimize:\n"},
		Verifier:        &verify.Verifier{},
		MaxRepairRounds: 1,
	})
	require.NoError(t, err)
	st := &State{Original: original, ScanReport: `{"vulnerabilities": []}`, Target: "development"}
	require.NoError(t, p.Run(context.Background(), st))

	require.Equal(t, [][]string{{verify.CheckStages}, nil}, failed(st))
	require.Contains(t, gw.sent[1][2].Content, "the image is built from the stage development")
	require.Equal(t, kept, st.Candidate)
}

// The hybrid: the rule moves the base, the model gets the rebased draft and
// the fixed base, and a candidate that changes the base fails kept_base
// until the repair round restores it.
func TestHybrid_KeepsTheRulesBase(t *testing.T) {
	const original = "FROM python:3.12-slim-bullseye\nCOPY app /app\nCMD [\"/app\"]\n"
	changedBase := "FROM python:3.13-slim-bookworm\nCOPY app /app\nCMD [\"/app\"]\n"
	kept := "FROM python:3.12-slim-bookworm\nCOPY app /app\nCMD [\"/app\"]\n"
	gw := &scriptedGateway{replies: []string{changedBase, kept}}
	srv := gw.serve(t)
	p, err := New([]string{BaseImageStageName, RebaseStageName, GenerateStageName, VerifyStageName}, Deps{
		LLM:             LLM{APIBaseURL: srv.URL, APIKey: "k", Model: "m", Prompt: "optimize:\n"},
		Verifier:        &verify.Verifier{},
		MaxRepairRounds: 1,
		Proposer:        stubProposer("3.12-slim-bullseye", "3.12-slim-bookworm", "3.13-slim-bookworm"),
		AvoidEOL:        true,
	})
	require.NoError(t, err)
	st := &State{Original: original, ScanReport: `{"vulnerabilities": []}`}
	require.NoError(t, p.Run(context.Background(), st))

	first := gw.sent[0][0].Content
	require.Contains(t, first, "FROM python:3.12-slim-bookworm\nCOPY app /app", "the model starts from the rebased draft")
	require.NotContains(t, first, "FROM python:3.12-slim-bullseye\nCOPY app")
	require.NotContains(t, first, "| Base image |")
	require.Contains(t, first, "The final stage's base image is fixed")
	require.Equal(t, [][]string{{verify.CheckKeptBase}, nil}, failed(st))
	require.Contains(t, gw.sent[1][2].Content, "it must stay python:3.12-slim-bookworm")
	require.Equal(t, kept, st.Candidate)
}
