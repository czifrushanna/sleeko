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
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPlaceholders(t *testing.T) {
	ps, err := Placeholders(`FROM node:22 AS build
WORKDIR /src
COPY package.json package-lock.json ./
COPY Makefile .npmrc ./
COPY src ./src
COPY src/config/app.yaml /etc/app.yaml
COPY scripts/ /scripts/
COPY *.ts ./
COPY ["web/static", "/static"]
COPY ../../etc/passwd /tmp/
COPY ${APP_DIR} /app
ADD https://example.com/x.tar.gz /tmp/
ADD vendor.tar.gz /vendor/
COPY . .
FROM nginx:alpine
COPY --from=build /src/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/nginx.conf
`)
	require.NoError(t, err)
	require.Equal(t, []Placeholder{
		{Path: ".npmrc"},
		{Path: "Makefile"},
		{Path: "etc", Dir: true},
		{Path: "etc/passwd", Dir: true}, // no extension; kept inside the context
		{Path: "nginx.conf"},
		{Path: "package-lock.json"},
		{Path: "package.json"},
		{Path: "placeholder.ts"},
		{Path: "scripts", Dir: true},
		{Path: "src", Dir: true},
		{Path: "src/config", Dir: true},
		{Path: "src/config/app.yaml"},
		{Path: "vendor.tar.gz"},
		{Path: "web", Dir: true},
		{Path: "web/static", Dir: true},
	}, ps)

	_, err = Placeholders("FROM alpine\nCOPPY x y\n")
	require.Error(t, err)
}

func TestWritePlaceholderContext(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "context")
	require.NoError(t, WritePlaceholderContext(dir, "FROM alpine\nCOPY requirements.txt app/ /srv/\nCOPY app/main.py /srv/app/\n"))
	info, err := os.Stat(filepath.Join(dir, "requirements.txt"))
	require.NoError(t, err)
	require.False(t, info.IsDir())
	require.Zero(t, info.Size())
	info, err = os.Stat(filepath.Join(dir, "app"))
	require.NoError(t, err)
	require.True(t, info.IsDir())
	_, err = os.Stat(filepath.Join(dir, "app", "main.py"))
	require.NoError(t, err)

	// One that does not parse: an empty context, for the build to say why.
	empty := filepath.Join(t.TempDir(), "context")
	require.NoError(t, WritePlaceholderContext(empty, "FROM alpine\nCOPPY x y\n"))
	entries, err := os.ReadDir(empty)
	require.NoError(t, err)
	require.Empty(t, entries)
}
