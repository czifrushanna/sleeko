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
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/czifrushanna/sleeko/pkg/secrets"
)

func TestSecrets(t *testing.T) {
	records := []Record{
		{Item: "a", Pipeline: "W0", OriginalDockerfile: "FROM alpine\nENV API_TOKEN=abc123\n"},
		{Item: "a", Pipeline: "W0+W1", OriginalDockerfile: "FROM alpine\nENV API_TOKEN=abc123\n"},
		{Item: "b", Pipeline: "W0", OriginalDockerfile: "FROM alpine\nENV PORT=80\n"},
		{Item: "c", Pipeline: "W0", Status: StatusItemInvalid},
	}
	a := Secrets(records)
	require.Equal(t, 2, a.Projects)
	require.Equal(t, map[string][]secrets.Redaction{"a": {{Line: 2, What: "ENV API_TOKEN"}}}, a.Found)

	var b strings.Builder
	require.NoError(t, WriteSecrets(&b, a))
	require.Contains(t, b.String(), "1 of 2 projects have a value it removes.")
	require.Contains(t, b.String(), "| `a` | ENV API_TOKEN (line 2) |")
	require.NotContains(t, b.String(), "abc123")
}
