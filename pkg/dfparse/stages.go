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

package dfparse

import (
	"strings"

	"github.com/moby/buildkit/frontend/dockerfile/instructions"
)

// StageUse is a place where an instruction names what it builds on or
// copies from: a FROM, or a COPY --from. The name is a stage's or an
// image's; which one depends on the stages the file has.
type StageUse struct {
	// Stage is the index of the stage the instruction is in.
	Stage int
	Line  int
	// Instruction is "from" or "copy".
	Instruction string
	// Name is lower-cased, as BuildKit compares stage names.
	Name string
}

// StageUses lists every FROM and COPY --from, in source order. Names with
// variables, and COPY --from by stage index, are left out: what they name
// cannot be read from the file alone.
func (f *File) StageUses() []StageUse {
	var out []StageUse
	add := func(st *Stage, line int, instr, name string) {
		if name == "" || strings.Contains(name, "$") || isIndex(name) {
			return
		}
		out = append(out, StageUse{Stage: st.Index, Line: line, Instruction: instr, Name: strings.ToLower(name)})
	}
	for i := range f.Stages {
		st := &f.Stages[i]
		add(st, st.From.StartLine, "from", st.BaseName)
		for _, in := range st.Instructions {
			if c, ok := in.cmd.(*instructions.CopyCommand); ok {
				add(st, in.StartLine, "copy", c.From)
			}
		}
	}
	return out
}

// StageNames is the set of the file's stage names, lower-cased.
func (f *File) StageNames() map[string]bool {
	names := map[string]bool{}
	for _, st := range f.Stages {
		if st.Name != "" {
			names[st.Name] = true
		}
	}
	return names
}

func isIndex(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}
