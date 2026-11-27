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
	"strconv"
	"strings"
)

// BuildFailure is what a failed BuildKit build (`--progress=plain`) says
// went wrong, read from its whole log: the step that failed, that step's
// own output, and the build's final error. The tail of the log, which is all
// an error message keeps, often cuts the cause off: BuildKit's error box
// repeats only the last lines of the step, after the long output of a
// package manager.
type BuildFailure struct {
	// Step is the failing step as BuildKit names it ("[builder 3/5] RUN go
	// build ./..."); empty when the build failed before any step (a parse
	// error, a missing target).
	Step string `json:"step,omitempty"`
	// Line is the line of the failing instruction in the file that was
	// built, and Instruction that instruction as the file has it (the lines
	// BuildKit marks with >>>); 0 and nil when the log names none.
	Line        int      `json:"line,omitempty"`
	Instruction []string `json:"instruction,omitempty"`
	// Output is the failing step's output, the lines that look like errors
	// and its last lines when it is long; Omitted counts the lines left out
	// (a line repeating the one before it is dropped without counting).
	Output  []string `json:"output,omitempty"`
	Omitted int      `json:"omitted,omitempty"`
	// Error is the build's final error, without BuildKit's "failed to
	// build: failed to solve:" prefix.
	Error string `json:"error,omitempty"`
}

const (
	// maxOutput is how many output lines are kept whole: past it, the
	// error-like lines among the first ones and the last tailOutput.
	maxOutput   = 40
	tailOutput  = 25
	maxEarlier  = 10
	maxLineLen  = 300
	maxErrorLen = 500
	// maxInstruction is how many lines of the failing instruction are shown.
	maxInstruction = 20
)

var (
	ansi        = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)
	vertexError = regexp.MustCompile(`^#(\d+) ERROR: `)
	boxHeader   = regexp.MustCompile(`^ > (\[.*\] .*):$`)
	boxFile     = regexp.MustCompile(`^\S+:(\d+)$`)
	boxRule     = regexp.MustCompile(`^-{5,}$`)
	boxMarked   = regexp.MustCompile(`^\s*\d+ \| >>> ?(.*)$`)
	errorLike   = regexp.MustCompile(`(?i)\b(error|fatal|failed|cannot|can't|unable to|not found|no such file|permission denied|denied)\b|^E: `)
	runFailed   = regexp.MustCompile(`^process ".*" did not complete successfully: (.*)$`)
	cacheRef    = regexp.MustCompile(`failed to calculate checksum of ref [^:]+::[^:]+: `)
)

// ParseBuildLog reads a BuildKit plain-progress log.
func ParseBuildLog(log string) BuildFailure {
	lines := strings.Split(ansi.ReplaceAllString(log, ""), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, "\r")
	}
	var f BuildFailure

	for i := len(lines) - 1; i >= 0; i-- {
		if e, ok := strings.CutPrefix(lines[i], "ERROR: "); ok {
			f.Error = cleanError(e)
			break
		}
	}

	// The failing step: the first vertex BuildKit reports an ERROR for.
	id := ""
	for _, l := range lines {
		if m := vertexError.FindStringSubmatch(l); m != nil {
			id = m[1]
			break
		}
	}
	var output []string
	if id != "" {
		prefix := "#" + id + " "
		for _, l := range lines {
			rest, ok := strings.CutPrefix(l, prefix)
			if !ok {
				continue
			}
			switch {
			case strings.HasPrefix(rest, "["):
				if f.Step == "" {
					f.Step = rest
				}
			case strings.HasPrefix(rest, "ERROR: ") || rest == "DONE" || strings.HasPrefix(rest, "DONE ") || rest == "CANCELED":
			default:
				// Output lines carry the seconds since the step started.
				if ts, text, ok := strings.Cut(rest, " "); ok && isSeconds(ts) {
					output = append(output, text)
				} else if isSeconds(rest) {
					output = append(output, "")
				}
			}
		}
	}

	// BuildKit's error box: " > [step]:" with the step's last lines, then
	// "<file>:<line>" and the Dockerfile around the failing instruction.
	for i, l := range lines {
		if m := boxHeader.FindStringSubmatch(l); m != nil && f.Step == "" {
			f.Step = m[1]
		}
		m := boxFile.FindStringSubmatch(l)
		if m == nil || i+1 >= len(lines) || !boxRule.MatchString(lines[i+1]) {
			continue
		}
		f.Line, _ = strconv.Atoi(m[1])
		for _, b := range lines[i+2:] {
			if boxRule.MatchString(b) {
				break
			}
			if mm := boxMarked.FindStringSubmatch(b); mm != nil {
				switch n := len(f.Instruction); {
				case n < maxInstruction:
					f.Instruction = append(f.Instruction, truncate(strings.TrimRight(mm[1], " "), maxLineLen))
				case n == maxInstruction:
					f.Instruction = append(f.Instruction, "…")
				}
			}
		}
		break
	}

	if id == "" && f.Step == "" && f.Error == "" {
		// Not a log the parser knows: its last lines say most.
		for _, l := range lines {
			if strings.TrimSpace(l) != "" {
				output = append(output, l)
			}
		}
		if len(output) > tailOutput {
			output = output[len(output)-tailOutput:]
		}
	}
	f.Output, f.Omitted = selectOutput(output)
	return f
}

func isSeconds(s string) bool {
	_, err := strconv.ParseFloat(s, 64)
	return err == nil && strings.Contains(s, ".")
}

// cleanError drops what BuildKit adds to the cause: its prefixes, the
// command a failed RUN repeats (the instruction shows it), and the
// internal reference of a missing COPY source.
func cleanError(e string) string {
	for {
		rest, ok := strings.CutPrefix(e, "failed to build: ")
		if !ok {
			rest, ok = strings.CutPrefix(e, "failed to solve: ")
		}
		if !ok {
			break
		}
		e = rest
	}
	if m := runFailed.FindStringSubmatch(e); m != nil {
		e = "the command did not complete successfully: " + m[1]
	}
	return truncate(cacheRef.ReplaceAllString(e, ""), maxErrorLen)
}

// selectOutput keeps a short output whole; of a long one, the error-like
// lines among the first ones and the last tailOutput, as the cause is often
// printed early and the package manager's summary last. Runs of blank lines
// and repeated lines collapse to one.
func selectOutput(all []string) ([]string, int) {
	var lines []string
	for _, l := range all {
		l = truncate(l, maxLineLen)
		if n := len(lines); n > 0 && (lines[n-1] == l) {
			continue
		}
		lines = append(lines, l)
	}
	if len(lines) <= maxOutput {
		return lines, 0
	}
	head, tail := lines[:len(lines)-tailOutput], lines[len(lines)-tailOutput:]
	var out []string
	for _, l := range head {
		if len(out) < maxEarlier && errorLike.MatchString(l) {
			out = append(out, l)
		}
	}
	return append(out, tail...), len(head) - len(out)
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + " …"
}

// Excerpt is the failure as the model is shown it: the failing instruction,
// what it printed, and the build's error.
func (f BuildFailure) Excerpt() string {
	var b strings.Builder
	switch {
	case len(f.Instruction) > 0:
		b.WriteString("The build failed at this instruction:\n")
		for _, l := range f.Instruction {
			b.WriteString("    " + l + "\n")
		}
	case f.Step != "":
		fmt.Fprintf(&b, "The build failed at the step %s.\n", f.Step)
	case f.Error != "":
		b.WriteString("The build failed before running any instruction.\n")
	default:
		b.WriteString("The build failed.\n")
	}
	if len(f.Output) > 0 {
		switch f.Omitted {
		case 0:
			b.WriteString("Its output:\n")
		case 1:
			b.WriteString("Its output (1 line left out):\n")
		default:
			fmt.Fprintf(&b, "Its output (%d lines left out):\n", f.Omitted)
		}
		for _, l := range f.Output {
			if l != "" {
				b.WriteString("    " + l)
			}
			b.WriteString("\n")
		}
	}
	if f.Error != "" {
		b.WriteString("Error: " + f.Error + "\n")
	}
	return b.String()
}
