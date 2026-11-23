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
	"fmt"
	"regexp"
	"strings"

	"github.com/moby/buildkit/frontend/dockerfile/parser"
)

// DirectivesName names the diagnostics of KeepDirectives, which Run applies
// to the candidate after the stages. It is not a stage: it always runs.
const DirectivesName = "directives"

// directive matches a parser directive ("# syntax=docker/dockerfile:1.4") and
// captures its name. It is one only on the lines that open a Dockerfile:
// once any other line comes, BuildKit reads it as a comment.
var directive = regexp.MustCompile(`(?i)^#\s*(syntax|escape|check)\s*=`)

type directiveLine struct {
	name, text string
}

// leadingDirectives returns the parser directives a Dockerfile opens with.
func leadingDirectives(lines []string) []directiveLine {
	var out []directiveLine
	for _, l := range lines {
		m := directive.FindStringSubmatch(l)
		if m == nil {
			break
		}
		out = append(out, directiveLine{name: strings.ToLower(m[1]), text: l})
	}
	return out
}

// KeepDirectives makes the candidate open with every parser directive the
// original opens with. A model asked to comment its changes tends to put a
// comment above the first instruction and drop "# syntax=", or move it below
// that comment, where it is only a comment. The candidate keeps a directive
// it already opens with, even with another value. One it has elsewhere, outside
// an instruction, is moved to the top; one it lacks is copied from the
// original. So no directive ends up twice. A candidate that does not parse is
// returned as it is. The second result says what was done, one line each.
func KeepDirectives(original, candidate string) (string, []string) {
	want := leadingDirectives(strings.Split(original, "\n"))
	if len(want) == 0 || candidate == "" {
		return candidate, nil
	}
	lines := strings.Split(candidate, "\n")
	have := map[string]bool{}
	for _, d := range leadingDirectives(lines) {
		have[d.name] = true
	}
	var missing []directiveLine
	for _, d := range want {
		if !have[d.name] {
			missing = append(missing, d)
		}
	}
	if len(missing) == 0 {
		return candidate, nil
	}
	res, err := parser.Parse(strings.NewReader(candidate))
	if err != nil {
		return candidate, nil
	}
	inInstruction := func(line int) bool {
		for _, n := range res.AST.Children {
			if line >= n.StartLine && line <= n.EndLine {
				return true
			}
		}
		return false
	}

	// Take every misplaced copy out, keeping the first of each name to move.
	need := map[string]bool{}
	for _, d := range missing {
		need[d.name] = true
	}
	misplaced := map[string]string{}
	var body []string
	for i, l := range lines {
		if m := directive.FindStringSubmatch(l); m != nil && need[strings.ToLower(m[1])] && !inInstruction(i+1) {
			name := strings.ToLower(m[1])
			if _, seen := misplaced[name]; !seen {
				misplaced[name] = l
			}
			continue
		}
		body = append(body, l)
	}

	var head, done []string
	for _, d := range missing {
		if text, ok := misplaced[d.name]; ok {
			head = append(head, text)
			done = append(done, fmt.Sprintf("moved the parser directive %q to the top, where it takes effect", strings.TrimSpace(text)))
			continue
		}
		head = append(head, d.text)
		done = append(done, fmt.Sprintf("put back the original's parser directive %q, which the candidate lacked", strings.TrimSpace(d.text)))
	}
	return strings.Join(append(head, body...), "\n"), done
}
