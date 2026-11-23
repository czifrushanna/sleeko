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
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestKeepDirectives(t *testing.T) {
	const syntax = "# syntax=docker/dockerfile:1.4"
	const withSyntax = syntax + "\nFROM alpine:3.20\nRUN echo hi\n"
	cases := []struct {
		name, original, candidate, want string
		done                            int
	}{
		{"an original without directives changes nothing",
			"FROM alpine:3.20\n", "# Change: newer base\nFROM alpine:3.21\n", "# Change: newer base\nFROM alpine:3.21\n", 0},
		{"a candidate that keeps it first is left as it is",
			withSyntax, syntax + "\n# Change: newer base\nFROM alpine:3.21\n", syntax + "\n# Change: newer base\nFROM alpine:3.21\n", 0},
		{"another value of the same directive is the candidate's choice",
			withSyntax, "# syntax=docker/dockerfile:1\nFROM alpine:3.21\n", "# syntax=docker/dockerfile:1\nFROM alpine:3.21\n", 0},
		{"a dropped directive is put back from the original",
			withSyntax, "# Change: newer base\nFROM alpine:3.21\n", syntax + "\n# Change: newer base\nFROM alpine:3.21\n", 1},
		{"a directive below a comment is moved to the top, not copied",
			withSyntax, "# Change: newer base\n# syntax=docker/dockerfile:1.7\nFROM alpine:3.21\n",
			"# syntax=docker/dockerfile:1.7\n# Change: newer base\nFROM alpine:3.21\n", 1},
		{"two misplaced copies leave one",
			withSyntax, "# Change: x\n" + syntax + "\nFROM alpine:3.21\n" + syntax + "\nRUN echo hi\n",
			syntax + "\n# Change: x\nFROM alpine:3.21\nRUN echo hi\n", 1},
		{"a heredoc line that looks like one is the script's, and stays",
			withSyntax, "FROM alpine:3.21\nRUN <<EOF\n# syntax=not-a-directive\necho hi\nEOF\n",
			syntax + "\nFROM alpine:3.21\nRUN <<EOF\n# syntax=not-a-directive\necho hi\nEOF\n", 1},
		{"only the missing one of several is added",
			"# escape=`\n" + syntax + "\nFROM alpine:3.20\n", "# escape=`\n# Change: x\nFROM alpine:3.21\n",
			syntax + "\n# escape=`\n# Change: x\nFROM alpine:3.21\n", 1},
		{"a candidate that does not parse is returned as it is",
			withSyntax, "FROM alpine:3.21\nRUN \"unterminated\nCOPY <<EOF\n", "FROM alpine:3.21\nRUN \"unterminated\nCOPY <<EOF\n", 0},
		{"an empty candidate stays empty", withSyntax, "", "", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, done := KeepDirectives(c.original, c.candidate)
			require.Equal(t, c.want, got)
			require.Len(t, done, c.done)
			if c.done > 0 {
				// The result opens with each directive once and has no other copy
				// outside an instruction.
				require.Equal(t, got, mustKeep(t, c.original, got), "applying it again changes nothing")
			}
		})
	}
}

func mustKeep(t *testing.T, original, candidate string) string {
	t.Helper()
	again, done := KeepDirectives(original, candidate)
	require.Empty(t, done)
	return again
}

type fixedStage struct{ candidate string }

func (fixedStage) Name() string { return "fixed" }
func (f fixedStage) Run(_ context.Context, st *State) error {
	st.Candidate = f.candidate
	return nil
}

// Run puts the directive back before the secrets note, so the note stays
// below it and the directive stays first.
func TestPipeline_KeepsDirectivesAboveTheSecretsNote(t *testing.T) {
	original := "# syntax=docker/dockerfile:1.4\nFROM alpine:3.20\nENV API_TOKEN=abcdef123456\n"
	candidate := "# Change: newer base\nFROM alpine:3.21\nENV API_TOKEN=__REDACTED__\n"
	st := &State{Original: original}
	require.NoError(t, NewPipeline(fixedStage{candidate}).Run(context.Background(), st))

	lines := strings.Split(st.Candidate, "\n")
	require.Equal(t, "# syntax=docker/dockerfile:1.4", lines[0])
	require.True(t, strings.HasPrefix(lines[1], "# sleeko: these values"), lines[1])
	require.Equal(t, 1, strings.Count(st.Candidate, "# syntax="))
	require.Contains(t, st.Diagnostics, Diagnostic{Stage: DirectivesName,
		Message: `put back the original's parser directive "# syntax=docker/dockerfile:1.4", which the candidate lacked`})
}
