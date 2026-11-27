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
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/czifrushanna/sleeko/pkg/dfparse"
)

// Placeholder is a file or directory of a placeholder build context.
type Placeholder struct {
	// Path is relative to the context, cleaned, never outside it.
	Path string
	Dir  bool
}

// knownFiles are names without an extension that are files, not
// directories.
var knownFiles = map[string]bool{
	"makefile": true, "gnumakefile": true, "gemfile": true, "rakefile": true, "pipfile": true, "procfile": true,
	"dockerfile": true, "containerfile": true, "jenkinsfile": true, "vagrantfile": true, "brewfile": true,
	"guardfile": true, "capfile": true, "podfile": true, "license": true, "licence": true, "readme": true,
	"version": true, "changelog": true, "authors": true, "notice": true, "codeowners": true,
	"gradlew": true, "mvnw": true, "configure": true,
}

var wildcard = regexp.MustCompile(`\[[^\]]*\]|[*?]`)

// Placeholders is the build context a candidate is built with where the
// project's files are not there, as in production: an empty file or
// directory at each path the Dockerfile copies from the context (COPY and
// ADD sources; not COPY --from, not URLs). A source is a directory when it
// ends with "/", is ".", is the parent of another source, or has no
// extension and is not a known file ("Makefile", "Gemfile"); a name with a
// wildcard becomes one name matching it ("*.py": "placeholder.py"). A
// source with a variable cannot be known and gets none. Paths stay inside
// the context, as BuildKit keeps them.
func Placeholders(dockerfile string) ([]Placeholder, error) {
	f, err := dfparse.Parse(dockerfile)
	if err != nil {
		return nil, err
	}
	dirs := map[string]bool{}
	files := map[string]bool{}
	for _, c := range f.ContextCopies() {
		for _, src := range c.Sources {
			if strings.Contains(src, "$") {
				continue
			}
			p := path.Clean("/" + wildcard.ReplaceAllStringFunc(src, func(w string) string {
				if w == "*" {
					return "placeholder"
				}
				return "x"
			}))
			p = strings.TrimPrefix(p, "/")
			switch {
			case p == "":
				// "." or "/": the context itself.
			case strings.HasSuffix(src, "/") || isDirName(path.Base(p)):
				dirs[p] = true
			default:
				files[p] = true
			}
		}
	}
	// Every parent of a placeholder is a directory, which wins over a file
	// of that name.
	for _, set := range []map[string]bool{dirs, files} {
		for p := range set {
			for d := path.Dir(p); d != "."; d = path.Dir(d) {
				dirs[d] = true
			}
		}
	}
	var out []Placeholder
	for p := range dirs {
		out = append(out, Placeholder{Path: p, Dir: true})
	}
	for p := range files {
		if !dirs[p] {
			out = append(out, Placeholder{Path: p})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

// isDirName reports a name a placeholder makes a directory: no extension,
// not a dotfile, not a known file.
func isDirName(name string) bool {
	if strings.HasPrefix(name, ".") || knownFiles[strings.ToLower(name)] {
		return false
	}
	return !strings.Contains(name, ".")
}

// WritePlaceholderContext writes the placeholder context of dockerfile into
// dir, which must not exist yet or be empty. A Dockerfile that does not
// parse gets an empty context: the build then fails with the parse error.
func WritePlaceholderContext(dir, dockerfile string) error {
	ps, _ := Placeholders(dockerfile)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, p := range ps {
		full := filepath.Join(dir, filepath.FromSlash(p.Path))
		if p.Dir {
			if err := os.MkdirAll(full, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(full, nil, 0o644); err != nil {
			return err
		}
	}
	return nil
}
