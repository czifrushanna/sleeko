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

package eval

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/czifrushanna/sleeko/pkg/secrets"
)

// SecretsAnalysis is what the pipeline's secret removal finds in the
// projects' original Dockerfiles: which projects a run would send a
// redacted Dockerfile for.
type SecretsAnalysis struct {
	// Projects counts the projects with an original Dockerfile in the
	// records.
	Projects int `json:"projects"`
	// Found lists the removed values of each affected project.
	Found map[string][]secrets.Redaction `json:"found"`
}

// Secrets runs secrets.Redact over each project's original Dockerfile, once
// per project, whichever pipeline's records hold it.
func Secrets(records []Record) *SecretsAnalysis {
	originals := map[string]string{}
	for _, r := range records {
		if r.OriginalDockerfile != "" {
			originals[r.Item] = r.OriginalDockerfile
		}
	}
	a := &SecretsAnalysis{Projects: len(originals), Found: map[string][]secrets.Redaction{}}
	for item, df := range originals {
		if _, found := secrets.Redact(df); len(found) > 0 {
			a.Found[item] = found
		}
	}
	return a
}

// WriteSecrets writes the analysis as markdown, without any value.
func WriteSecrets(w io.Writer, a *SecretsAnalysis) error {
	var b strings.Builder
	b.WriteString("# Secrets in the original Dockerfiles\n\n")
	b.WriteString("The pipeline removes likely secrets from the Dockerfile before any model sees it (pkg/secrets): ")
	b.WriteString("the values of ENV and ARG names that hold one (`*_TOKEN`, `*_PASSWORD`, `*_KEY`, ...) and anything shaped like a known key, token or a password in a URL. ")
	b.WriteString("It lists where each was and what it looked like, never the value.\n\n")
	fmt.Fprintf(&b, "%d of %d projects have a value it removes.\n", len(a.Found), a.Projects)
	if len(a.Found) == 0 {
		_, err := io.WriteString(w, b.String())
		return err
	}
	b.WriteString("\n| Project | Removed |\n|---|---|\n")
	items := make([]string, 0, len(a.Found))
	for it := range a.Found {
		items = append(items, it)
	}
	sort.Strings(items)
	for _, it := range items {
		var what []string
		for _, r := range a.Found[it] {
			what = append(what, r.String())
		}
		fmt.Fprintf(&b, "| `%s` | %s |\n", it, strings.Join(what, ", "))
	}
	_, err := io.WriteString(w, b.String())
	return err
}
