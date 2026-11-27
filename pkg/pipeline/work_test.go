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
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDroppedWork(t *testing.T) {
	// The built file opens with a note the model's copy does not have, so
	// the failure's line is the built file's.
	const built = "# Note: secrets removed\nFROM python:3.12-slim AS build\n" +
		"RUN apt-get update && apt-get install -y --no-install-recommends gcc=12.2.0-14 libpq-dev=15.1 && rm -rf /var/lib/apt/lists/*\n" +
		"RUN python -m pip install --no-cache-dir -r requirements.txt psycopg2==2.9.9\n" +
		"COPY config.yaml app.py /app/\n" +
		"FROM python:3.12-slim\nCOPY --from=build /app /app\n"
	at := func(line int) *BuildFailure { return &BuildFailure{Line: line} }

	cases := []struct {
		name    string
		failure *BuildFailure
		repair  string
		dropped []string
		deleted bool
	}{
		{"pins dropped: a fix", at(3),
			"FROM python:3.12-slim AS build\nRUN apt-get update && apt-get install -y gcc libpq-dev && rm -rf /var/lib/apt/lists/*\n", nil, false},
		{"split into two RUNs, one in another stage: kept", at(3),
			"FROM python:3.12-slim AS build\nRUN apt-get update && apt-get install -y gcc\nFROM python:3.12-slim\nRUN apt-get update && apt-get install -y libpq-dev\n", nil, false},
		{"one package given up", at(3),
			"FROM python:3.12-slim AS build\nRUN apt-get update && apt-get install -y gcc\n", []string{"package libpq-dev"}, false},
		{"the RUN deleted", at(3),
			"FROM python:3.12-slim AS build\nCOPY config.yaml app.py /app/\n",
			[]string{"apt-get update", "apt-get install", "package gcc", "package libpq-dev"}, true},
		{"pip through python -m, pin relaxed", at(4),
			"FROM python:3.12-slim\nRUN pip3 install -r requirements.txt 'psycopg2>=2.9'\n", nil, false},
		{"pip's package given up", at(4),
			"FROM python:3.12-slim\nRUN pip install -r requirements.txt\n", []string{"package psycopg2"}, false},
		{"a COPY source given up", at(5),
			"FROM python:3.12-slim\nCOPY app.py /app/\n", []string{"COPY config.yaml"}, false},
		{"ADD for COPY keeps it", at(5),
			"FROM python:3.12-slim\nADD config.yaml app.py /app/\n", nil, false},
		{"COPY in JSON form keeps it", at(5),
			"FROM python:3.12-slim\nCOPY [\"config.yaml\", \"app.py\", \"/app/\"]\n", nil, false},
		{"a new tag of the base: a fix", at(2),
			"FROM python:3.13-slim AS build\n", nil, false},
		{"another image: the base given up", at(2),
			"FROM debian:12 AS build\n", []string{"FROM python"}, true},
		{"found by its text when the log names no line",
			&BuildFailure{Instruction: []string{"RUN python -m pip install --no-cache-dir \\", "    -r requirements.txt psycopg2==2.9.9"}},
			"FROM python:3.12-slim\n", []string{"pip install", "package psycopg2"}, true},
		{"found by its step", &BuildFailure{Step: "[build 4/4] COPY config.yaml app.py /app/"},
			"FROM python:3.12-slim\n", []string{"COPY config.yaml", "COPY app.py"}, true},
		{"no instruction there", at(99), "FROM python:3.12-slim\n", nil, false},
		{"a failure before any instruction", &BuildFailure{Error: `target stage "x" could not be found`}, "FROM python:3.12-slim\n", nil, false},
		{"a repair that does not parse", at(3), "", nil, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dropped, deleted := DroppedWork(built, c.failure, c.repair)
			require.Equal(t, c.dropped, dropped)
			require.Equal(t, c.deleted, deleted)
		})
	}
}

func TestCommandWork(t *testing.T) {
	cases := []struct {
		cmd  []string
		want []string
	}{
		{[]string{"apk", "add", "--no-cache", "curl=8.0.1-r0", "ca-certificates"}, []string{"apk add", "package curl", "package ca-certificates"}},
		{[]string{"npm", "install", "-g", "@angular/cli@17.0.0", "typescript@5"}, []string{"npm install", "package @angular/cli", "package typescript"}},
		{[]string{"go", "install", "golang.org/x/tools/cmd/goimports@latest"}, []string{"go install", "package golang.org/x/tools/cmd/goimports"}},
		{[]string{"pip", "install", "-r", "requirements.txt", "./local", "dist/app.whl"}, []string{"pip install"}},
		{[]string{"/usr/local/bin/build.sh", "--fast"}, []string{"build.sh"}},
		{[]string{"cp", "/usr/share/zoneinfo/Asia/Shanghai", "/etc/localtime"}, []string{"cp"}},
		{[]string{"go", "build", "-o", "/out/app", "."}, []string{"go build"}},
		{[]string{"rm", "-rf", "/var/lib/apt/lists/*"}, nil},
		{[]string{"1"}, nil},
	}
	for _, c := range cases {
		require.Equal(t, c.want, commandWork(c.cmd), c.cmd)
	}
}

func TestMaskedWork(t *testing.T) {
	const built = "FROM golang:1.26\nWORKDIR /app\nCOPY go.mod go.sum ./\nRUN go mod download\nCOPY . .\nRUN go build -o /out/app .\n"
	at := func(line int) *BuildFailure { return &BuildFailure{Line: line} }
	cases := []struct {
		name    string
		failure *BuildFailure
		repair  string
		masked  bool
	}{
		{"|| true", at(4), "FROM golang:1.26\nWORKDIR /app\nCOPY go.mod go.sum ./\nRUN go mod download || true\n", true},
		{"|| exit 0, the RUN moved", at(4), "FROM golang:1.26\nWORKDIR /app\nCOPY . .\nRUN go mod download || exit 0\n", true},
		{"set +e", at(6), "FROM golang:1.26\nRUN set +e; go build -o /out/app .\n", true},
		{"another RUN masked", at(4), "FROM golang:1.26\nRUN go mod download\nRUN rm -f /x || true\n", false},
		{"fixed, not masked", at(4), "FROM golang:1.26\nRUN go mod tidy && go mod download\n", false},
		{"a COPY failed", at(3), "FROM golang:1.26\nRUN go mod download || true\n", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.masked, MaskedWork(built, c.failure, c.repair))
		})
	}
	// Masked already in the file that failed: not the repair's doing.
	require.False(t, MaskedWork("FROM alpine\nRUN make || true\n", at(2), "FROM alpine\nRUN make || true\n"))
}

func TestSameStep(t *testing.T) {
	const a = "FROM golang:1.26\nCOPY go.mod ./\nRUN go mod download\nRUN go build .\n"
	const b = "# Note\nFROM golang:1.26\nCOPY . .\nRUN go mod download\nRUN go build .\n"
	require.True(t, SameStep(a, &BuildFailure{Line: 3}, b, &BuildFailure{Line: 4}), "the same work, moved")
	require.False(t, SameStep(a, &BuildFailure{Line: 3}, b, &BuildFailure{Line: 5}), "past it")
	require.False(t, SameStep(a, &BuildFailure{Line: 3}, b, &BuildFailure{Error: "x"}), "unknown")
	// Merged into a longer RUN that still fails: the same step.
	const merged = "FROM golang:1.26\nCOPY . .\nRUN go mod download && go mod tidy && go build .\n"
	require.True(t, SameStep(a, &BuildFailure{Line: 3}, merged, &BuildFailure{Line: 3}))
	// Another RUN of the same program, with other packages: past it.
	const apk = "FROM alpine\nRUN apk add curl=1.0\nRUN apk add git=2.0\n"
	const apkFixed = "FROM alpine\nRUN apk add curl\nRUN apk add git=2.0\n"
	require.False(t, SameStep(apk, &BuildFailure{Line: 2}, apkFixed, &BuildFailure{Line: 3}))
	require.True(t, SameStep(apk, &BuildFailure{Line: 2}, apkFixed, &BuildFailure{Line: 2}), "the pin dropped, still failing there")
}
