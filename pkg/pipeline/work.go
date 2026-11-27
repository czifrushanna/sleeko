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
	"encoding/json"
	"path"
	"regexp"
	"strings"

	"github.com/czifrushanna/sleeko/pkg/dfparse"
)

// DroppedWork tells whether a repair gave up the work of the instruction
// that failed to build instead of fixing it. built is the Dockerfile that
// failed (as built: finished), failure what the build said, and repair the
// model's answer. It returns what the failing instruction did that the
// repair no longer does anywhere, and deleted when that is all of it. What
// an instruction does is, for a RUN, each command's program (with its
// subcommand: "apt-get install", "go build") and each package it installs,
// by name, so dropping a version pin is a fix, not a loss; for COPY and
// ADD alike, each source; for FROM, the image, whatever its tag. A repair that
// splits a RUN or moves its work to another stage keeps it. Nothing is
// returned when the failing instruction cannot be found (a parse error, a
// missing target).
func DroppedWork(built string, failure *BuildFailure, repair string) ([]string, bool) {
	b, err := dfparse.Parse(built)
	if err != nil {
		return nil, false
	}
	failing := findInstruction(b, failure)
	if failing == nil {
		return nil, false
	}
	need := work(b, *failing)
	if len(need) == 0 {
		return nil, false
	}
	r, err := dfparse.Parse(repair)
	if err != nil {
		return nil, false // a repair that does not parse fails G1 anyway
	}
	have := map[string]bool{}
	for _, in := range instructionsOf(r) {
		for _, w := range work(r, in) {
			have[w] = true
		}
	}
	var dropped []string
	for _, w := range need {
		if !have[w] {
			dropped = append(dropped, w)
		}
	}
	return dropped, len(dropped) == len(need)
}

// instructionsOf lists every FROM and instruction of a file, in order.
func instructionsOf(f *dfparse.File) []dfparse.Instruction {
	var out []dfparse.Instruction
	for _, st := range f.Stages {
		out = append(out, st.From)
		out = append(out, st.Instructions...)
	}
	return out
}

// findInstruction is the instruction the build failed at: the one on the
// failure's line, or else the one whose text the failure names.
func findInstruction(f *dfparse.File, failure *BuildFailure) *dfparse.Instruction {
	all := instructionsOf(f)
	if failure.Line > 0 {
		for i, in := range all {
			if in.StartLine == failure.Line {
				return &all[i]
			}
		}
	}
	text := ""
	switch {
	case len(failure.Instruction) > 0:
		var parts []string
		for _, l := range failure.Instruction {
			parts = append(parts, strings.TrimSuffix(strings.TrimSpace(l), "\\"))
		}
		text = strings.Join(parts, " ")
	case strings.HasPrefix(failure.Step, "["):
		if _, rest, ok := strings.Cut(failure.Step, "] "); ok {
			text = rest
		}
	}
	text = strings.Join(strings.Fields(text), " ")
	if text == "" {
		return nil
	}
	for i, in := range all {
		if strings.EqualFold(strings.Join(strings.Fields(in.Original), " "), text) {
			return &all[i]
		}
	}
	return nil
}

var (
	// housekeeping commands do no work of their own worth keeping.
	housekeeping = map[string]bool{
		"set": true, "echo": true, "printf": true, "true": true, "false": true, ":": true, "exit": true,
		"cd": true, "rm": true, "mkdir": true, "test": true, "[": true, "sleep": true, "tee": true,
	}
	program    = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.+-]*$`)
	subcommand = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	// installers name the subcommands whose arguments are packages.
	installers = map[string]map[string]bool{
		"apt-get": {"install": true}, "apt": {"install": true}, "apk": {"add": true},
		"dnf": {"install": true}, "yum": {"install": true}, "microdnf": {"install": true},
		"pip": {"install": true}, "pip3": {"install": true}, "npm": {"install": true, "i": true, "add": true},
		"yarn": {"add": true}, "pnpm": {"add": true, "install": true}, "gem": {"install": true},
		"go": {"install": true, "get": true}, "cargo": {"install": true}, "composer": {"require": true},
	}
	// optionValues take the next word, which is no package.
	optionValues = map[string]bool{"-r": true, "--requirement": true, "-c": true, "--constraint": true, "-e": true, "--editable": true,
		"-o": true, "-t": true, "--target-release": true, "--repository": true, "-X": true, "--index-url": true, "-i": true}
	versionSuffix = regexp.MustCompile(`^(@?[^@=<>~^:!\s]+)`)
	// pathPackages are the installers whose package names contain a slash
	// (a Go module, a Composer vendor); elsewhere a slash is a local file.
	pathPackages = map[string]bool{"go": true, "composer": true}
)

// work is what an instruction does, as comparable items.
func work(f *dfparse.File, in dfparse.Instruction) []string {
	words := strings.Fields(in.Original)
	if len(words) == 0 {
		return nil
	}
	var args []string
	for _, w := range words[1:] {
		if !strings.HasPrefix(w, "--") || len(args) > 0 {
			args = append(args, w)
		}
	}
	var out []string
	add := func(w string) {
		for _, o := range out {
			if o == w {
				return
			}
		}
		out = append(out, w)
	}
	switch in.Name {
	case "from":
		if len(args) > 0 {
			add("FROM " + imageName(args[0]))
		}
	case "copy", "add":
		// One item for both: a repair that turns ADD into COPY keeps the work.
		for _, src := range copySources(args) {
			add("COPY " + src)
		}
	case "run":
		for _, rc := range f.RunCommands() {
			if rc.StartLine != in.StartLine {
				continue
			}
			for _, cmd := range rc.SimpleCommands() {
				for _, w := range commandWork(cmd) {
					add(w)
				}
			}
		}
	default:
		add(strings.Join(words, " "))
	}
	return out
}

// commandWork is a simple command's program (with its subcommand) and the
// packages it installs.
func commandWork(cmd []string) []string {
	prog := path.Base(cmd[0])
	if !program.MatchString(prog) || housekeeping[prog] {
		return nil
	}
	rest := cmd[1:]
	if (strings.HasPrefix(prog, "python")) && len(rest) >= 2 && rest[0] == "-m" {
		prog, rest = rest[1], rest[2:] // python -m pip install ...
	}
	if strings.HasPrefix(prog, "pip") {
		prog = "pip"
	}
	sub := ""
	i := 0
	for ; i < len(rest); i++ {
		if !strings.HasPrefix(rest[i], "-") {
			if subcommand.MatchString(rest[i]) {
				sub = rest[i]
			}
			break
		}
	}
	name := prog
	if sub != "" {
		name += " " + sub
	}
	out := []string{name}
	if subs, ok := installers[prog]; ok && subs[sub] {
		for j := i + 1; j < len(rest); j++ {
			w := rest[j]
			switch {
			case optionValues[w]:
				j++
			case strings.HasPrefix(w, "-"), strings.Contains(w, "$"), w == ".", strings.HasPrefix(w, "."),
				strings.Contains(w, "/") && !strings.HasPrefix(w, "@") && !pathPackages[prog]:
			default:
				if m := versionSuffix.FindStringSubmatch(w); m != nil {
					out = append(out, "package "+m[1])
				}
			}
		}
	}
	return out
}

// imageName is an image reference without its tag or digest.
func imageName(ref string) string {
	if i := strings.Index(ref, "@"); i >= 0 {
		ref = ref[:i]
	}
	if i := strings.LastIndex(ref, ":"); i > strings.LastIndex(ref, "/") {
		ref = ref[:i]
	}
	return ref
}

// copySources are a COPY's or ADD's sources, in shell or JSON form.
func copySources(args []string) []string {
	var words []string
	if joined := strings.Join(args, " "); strings.HasPrefix(joined, "[") {
		if err := json.Unmarshal([]byte(joined), &words); err != nil {
			return nil
		}
	} else {
		words = args
	}
	if len(words) < 2 {
		return nil
	}
	return words[:len(words)-1]
}

// masking matches what makes a shell command ignore its failure.
var masking = regexp.MustCompile(`\|\|\s*(true|:|exit\s+0|echo\b)|\bset\s+\+e\b|;\s*(true|exit\s+0)\s*$`)

// MaskedWork tells whether a repair made the work that failed to build
// ignore its failure (|| true, || exit 0, set +e) instead of fixing it: a
// RUN of the repair doing what the failing RUN did is masked where the
// failing one was not. A build that passes so says nothing about the real
// one, and hides a real failure there.
func MaskedWork(built string, failure *BuildFailure, repair string) bool {
	b, err := dfparse.Parse(built)
	if err != nil {
		return false
	}
	failing := findInstruction(b, failure)
	if failing == nil || failing.Name != "run" || masking.MatchString(runText(b, *failing)) {
		return false
	}
	need := map[string]bool{}
	for _, w := range work(b, *failing) {
		need[w] = true
	}
	r, err := dfparse.Parse(repair)
	if err != nil {
		return false
	}
	for _, in := range instructionsOf(r) {
		if in.Name != "run" || !masking.MatchString(runText(r, in)) {
			continue
		}
		for _, w := range work(r, in) {
			if need[w] {
				return true
			}
		}
	}
	return false
}

// runText is a RUN's command line and heredocs.
func runText(f *dfparse.File, in dfparse.Instruction) string {
	for _, rc := range f.RunCommands() {
		if rc.StartLine == in.StartLine {
			return rc.Normalized()
		}
	}
	return in.Original
}

// SameStep tells whether a repair's build (b) failed at the step the
// build before it (a) failed at, each in the file it built: the instruction
// failing now still does all the work that failed before (moved, merged
// into a longer RUN, or with a version changed), so the repair did not get
// past it.
func SameStep(builtA string, a *BuildFailure, builtB string, b *BuildFailure) bool {
	wa, wb := failingWork(builtA, a), failingWork(builtB, b)
	if len(wa) == 0 || len(wb) == 0 {
		return false
	}
	now := map[string]bool{}
	for _, w := range wb {
		now[w] = true
	}
	for _, w := range wa {
		if !now[w] {
			return false
		}
	}
	return true
}

func failingWork(built string, failure *BuildFailure) []string {
	f, err := dfparse.Parse(built)
	if err != nil || failure == nil {
		return nil
	}
	in := findInstruction(f, failure)
	if in == nil {
		return nil
	}
	return work(f, *in)
}
