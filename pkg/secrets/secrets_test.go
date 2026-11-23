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

package secrets

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Test values are assembled at run time, so no secret scanner mistakes this
// file for a leak.
var (
	githubToken = "ghp_" + strings.Repeat("a1B2", 9)
	awsKey      = "AKIA" + "IOSFODNN7EXAMPLE"
)

func TestRedact_NamedValues(t *testing.T) {
	in := `FROM python:3.12-slim
ENV GPG_KEY=A035C8C19219BA821ECEA86B64E628F8D684696D \
    DB_PASSWORD="s3cret pass" PORT=8000
ENV LEGACY_SECRET some value here
ARG NPM_TOKEN=npm-abc-123
ARG GITHUB_TOKEN
ENV API_KEY=$API_KEY USE_API_KEY=false SECRET_KEY_BASE='rails-base'
ENV NEXT_PUBLIC_API_KEY=pk-visible
RUN echo "$DB_PASSWORD"
`
	out, found := Redact(in)
	require.Equal(t, `FROM python:3.12-slim
ENV GPG_KEY=A035C8C19219BA821ECEA86B64E628F8D684696D \
    DB_PASSWORD="__REDACTED__" PORT=8000
ENV LEGACY_SECRET __REDACTED__
ARG NPM_TOKEN=__REDACTED__
ARG GITHUB_TOKEN
ENV API_KEY=$API_KEY USE_API_KEY=false SECRET_KEY_BASE='__REDACTED__'
ENV NEXT_PUBLIC_API_KEY=pk-visible
RUN echo "$DB_PASSWORD"
`, out)
	require.Equal(t, []Redaction{
		{Line: 3, What: "ENV DB_PASSWORD"},
		{Line: 4, What: "ENV LEGACY_SECRET"},
		{Line: 5, What: "ARG NPM_TOKEN"},
		{Line: 7, What: "ENV SECRET_KEY_BASE"},
	}, found)
}

func TestRedact_Formats(t *testing.T) {
	in := "FROM alpine:3.20\n" +
		"RUN git clone https://" + githubToken + "@github.com/o/r.git\n" +
		"RUN pip install --index-url https://deploy:hunter2@pypi.example/simple app\n" +
		"LABEL aws=" + awsKey + "\n" +
		"RUN echo '-----BEGIN RSA PRIVATE KEY-----\nMIIEow\n-----END RSA PRIVATE KEY-----' > /k\n" +
		"RUN curl https://$USER:$PASS@example.com/x\n"
	out, found := Redact(in)
	require.Equal(t, "FROM alpine:3.20\n"+
		"RUN git clone https://__REDACTED__@github.com/o/r.git\n"+
		"RUN pip install --index-url https://deploy:__REDACTED__@pypi.example/simple app\n"+
		"LABEL aws=__REDACTED__\n"+
		"RUN echo '__REDACTED__' > /k\n"+
		"RUN curl https://$USER:$PASS@example.com/x\n", out)
	require.Equal(t, []Redaction{
		{Line: 2, What: "GitHub token"},
		{Line: 3, What: "password in a URL"},
		{Line: 4, What: "AWS access key"},
		{Line: 5, What: "private key"},
	}, found)
}

// A token in a secret-named ENV is reported once, by its name.
func TestRedact_NamedTokenOnce(t *testing.T) {
	out, found := Redact("FROM alpine\nENV GITHUB_TOKEN=" + githubToken + "\n")
	require.Equal(t, "FROM alpine\nENV GITHUB_TOKEN=__REDACTED__\n", out)
	require.Equal(t, []Redaction{{Line: 2, What: "ENV GITHUB_TOKEN"}}, found)
}

func TestRedact_NothingToRemove(t *testing.T) {
	in := "FROM node:20\nENV NODE_ENV=production\nRUN npm ci\n"
	out, found := Redact(in)
	require.Equal(t, in, out)
	require.Empty(t, found)

	// A Dockerfile that does not parse is still searched for known formats.
	out, found = Redact("FROMM x\nRUN echo " + awsKey + "\n")
	require.Equal(t, "FROMM x\nRUN echo __REDACTED__\n", out)
	require.Len(t, found, 1)
}

func TestAnnotate(t *testing.T) {
	found := []Redaction{{Line: 3, What: "ENV DB_PASSWORD"}}
	got := Annotate("# syntax=docker/dockerfile:1\nFROM alpine\nENV DB_PASSWORD=__REDACTED__\n", found)
	require.Equal(t, "# syntax=docker/dockerfile:1\n"+
		"# sleeko: these values of the original looked like secrets and were removed before\n"+
		"# it was sent to the model; they are not restored, and read __REDACTED__ below:\n"+
		"#   ENV DB_PASSWORD (line 3)\n"+
		"# Set them again before building, preferably as build secrets\n"+
		"# (RUN --mount=type=secret) rather than as ENV or ARG values in the image.\n"+
		"FROM alpine\nENV DB_PASSWORD=__REDACTED__\n", got)

	require.Equal(t, "FROM alpine\n", Annotate("FROM alpine\n", nil))
	require.Equal(t, "", Annotate("", found))
}
