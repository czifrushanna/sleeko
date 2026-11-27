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
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

var updateExcerpts = flag.Bool("update-excerpts", false, "rewrite testdata/buildlogs/*.excerpt from the logs")

// The build logs of real runs, each with the excerpt it gives, checked by
// hand once and then kept: a change to the parser shows in their diffs.
func TestParseBuildLog_RunLogs(t *testing.T) {
	logs, err := filepath.Glob("testdata/buildlogs/*.log")
	require.NoError(t, err)
	if len(logs) == 0 {
		t.Skip("no build logs of real runs in testdata/buildlogs yet")
	}
	for _, file := range logs {
		name := strings.TrimSuffix(filepath.Base(file), ".log")
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(file)
			require.NoError(t, err)
			got := ParseBuildLog(string(data)).Excerpt()
			golden := strings.TrimSuffix(file, ".log") + ".excerpt"
			if *updateExcerpts {
				require.NoError(t, os.WriteFile(golden, []byte(got), 0o644))
			}
			want, err := os.ReadFile(golden)
			require.NoError(t, err)
			require.Equal(t, string(want), got)
		})
	}
}

// The snippets below are cut from BuildKit (buildx 0.31) plain-progress logs.

// A pinned apt version that does not exist: a multi-line instruction, and a
// failed RUN's error without the command it repeats.
const aptLog = `#0 building with "default" instance using docker-container driver

#6 [1/3] FROM docker.io/library/debian:12-slim@sha256:b1dd
#6 DONE 3.7s

#7 [2/3] RUN apt-get update && apt-get install -y --no-install-recommends     curl=7.88.1-10+deb12u99     && rm -rf /var/lib/apt/lists/*
#7 3.040 Reading package lists...
#7 4.001 Reading package lists...
#7 4.728 Package curl is not available, but is referred to by another package.
#7 4.728
#7 4.734 E: Version '7.88.1-10+deb12u99' for 'curl' was not found
#7 ERROR: process "/bin/sh -c apt-get update && apt-get install -y --no-install-recommends     curl=7.88.1-10+deb12u99     && rm -rf /var/lib/apt/lists/*" did not complete successfully: exit code: 100
------
 > [2/3] RUN apt-get update && apt-get install -y --no-install-recommends     curl=7.88.1-10+deb12u99     && rm -rf /var/lib/apt/lists/*:
4.728 Package curl is not available, but is referred to by another package.
4.734 E: Version '7.88.1-10+deb12u99' for 'curl' was not found
------
Dockerfile:2
--------------------
   1 |     FROM debian:12-slim
   2 | >>> RUN apt-get update && apt-get install -y --no-install-recommends \
   3 | >>>     curl=7.88.1-10+deb12u99 \
   4 | >>>     && rm -rf /var/lib/apt/lists/*
   5 |     COPY app.py /app.py
--------------------
ERROR: failed to build: failed to solve: process "/bin/sh -c apt-get update && apt-get install -y --no-install-recommends     curl=7.88.1-10+deb12u99     && rm -rf /var/lib/apt/lists/*" did not complete successfully: exit code: 100
`

// One of two parallel stages fails and BuildKit cancels the other.
const parallelLog = "#5 [b 2/2] RUN echo noisy; echo \"fatal: something broke in b\" >&2; exit 3\n" +
	"#6 [a 2/2] RUN sleep 3 && echo done-a > /a\n" +
	"#5 0.064 noisy\n" +
	"#5 0.064 fatal: something broke in b\n" +
	"#5 ERROR: process \"/bin/sh -c echo noisy; echo \\\"fatal: something broke in b\\\" >&2; exit 3\" did not complete successfully: exit code: 3\n" +
	"#6 CANCELED\n" +
	"------\n > [b 2/2] RUN echo noisy; echo \"fatal: something broke in b\" >&2; exit 3:\n0.064 noisy\n0.064 fatal: something broke in b\n------\n" +
	"Dockerfile:4\n--------------------\n   3 |     FROM alpine:3.22 AS b\n   4 | >>> RUN echo noisy; echo \"fatal: something broke in b\" >&2; exit 3\n   5 |     FROM alpine:3.22\n--------------------\n" +
	"ERROR: failed to build: failed to solve: process \"/bin/sh -c echo noisy; echo \\\"fatal: something broke in b\\\" >&2; exit 3\" did not complete successfully: exit code: 3\n"

// A COPY source missing from the context.
const copyLog = `#5 [2/2] COPY config.yaml /etc/app/config.yaml
#5 ERROR: failed to calculate checksum of ref 4vokk8e9qg4g8mwb4kna3qp1q::9kvlj3ycm1p3mzsozbx0dhvku: "/config.yaml": not found

#6 [1/2] FROM docker.io/library/alpine:3.22@sha256:4934
#6 DONE 0.0s
------
 > [2/2] COPY config.yaml /etc/app/config.yaml:
------
Dockerfile:2
--------------------
   1 |     FROM alpine:3.22
   2 | >>> COPY config.yaml /etc/app/config.yaml
   3 |
--------------------
ERROR: failed to build: failed to solve: failed to compute cache key: failed to calculate checksum of ref 4vokk8e9qg4g8mwb4kna3qp1q::9kvlj3ycm1p3mzsozbx0dhvku: "/config.yaml": not found
`

func TestParseBuildLog(t *testing.T) {
	f := ParseBuildLog(aptLog)
	require.True(t, strings.HasPrefix(f.Step, "[2/3] RUN apt-get update"), f.Step)
	require.Equal(t, 2, f.Line)
	require.Equal(t, []string{
		"RUN apt-get update && apt-get install -y --no-install-recommends \\",
		"    curl=7.88.1-10+deb12u99 \\",
		"    && rm -rf /var/lib/apt/lists/*",
	}, f.Instruction)
	// The repeated line collapses, and is not counted as left out.
	require.Equal(t, []string{
		"Reading package lists...",
		"Package curl is not available, but is referred to by another package.",
		"",
		"E: Version '7.88.1-10+deb12u99' for 'curl' was not found",
	}, f.Output)
	require.Zero(t, f.Omitted)
	require.Equal(t, "the command did not complete successfully: exit code: 100", f.Error)
	require.Equal(t, `The build failed at this instruction:
    RUN apt-get update && apt-get install -y --no-install-recommends \
        curl=7.88.1-10+deb12u99 \
        && rm -rf /var/lib/apt/lists/*
Its output:
    Reading package lists...
    Package curl is not available, but is referred to by another package.

    E: Version '7.88.1-10+deb12u99' for 'curl' was not found
Error: the command did not complete successfully: exit code: 100
`, f.Excerpt())

	// The failing one of two parallel stages, not the one it cancelled.
	f = ParseBuildLog(parallelLog)
	require.True(t, strings.HasPrefix(f.Step, "[b 2/2] RUN echo noisy"), f.Step)
	require.Equal(t, 4, f.Line)
	require.Equal(t, []string{"noisy", "fatal: something broke in b"}, f.Output)

	// A missing COPY source: the cause is in the final error, its internal
	// reference dropped.
	f = ParseBuildLog(copyLog)
	require.Equal(t, "[2/2] COPY config.yaml /etc/app/config.yaml", f.Step)
	require.Equal(t, []string{"COPY config.yaml /etc/app/config.yaml"}, f.Instruction)
	require.Equal(t, `failed to compute cache key: "/config.yaml": not found`, f.Error)
}

func TestParseBuildLog_BeforeAnyInstruction(t *testing.T) {
	f := ParseBuildLog("#1 [internal] load build definition from Dockerfile\n#1 DONE 0.0s\n" +
		"ERROR: failed to build: failed to solve: target stage \"builder\" could not be found\n")
	require.Empty(t, f.Step)
	require.Zero(t, f.Line)
	require.Nil(t, f.Instruction)
	require.Equal(t, "The build failed before running any instruction.\nError: target stage \"builder\" could not be found\n", f.Excerpt())

	// A parse error: no step, but the box marks the line.
	f = ParseBuildLog("#1 [internal] load build definition from Dockerfile\n#1 DONE 0.0s\n" +
		"Dockerfile:3\n--------------------\n   2 |     RUN echo hi\n   3 | >>> COPPY app.py /app.py\n   4 |     \n--------------------\n" +
		"ERROR: failed to build: failed to solve: dockerfile parse error on line 3: unknown instruction: COPPY (did you mean COPY?)\n")
	require.Equal(t, "The build failed at this instruction:\n    COPPY app.py /app.py\n"+
		"Error: dockerfile parse error on line 3: unknown instruction: COPPY (did you mean COPY?)\n", f.Excerpt())

	// A base image that does not exist.
	f = ParseBuildLog("#2 [internal] load metadata for docker.io/library/python:3.99-slim\n#2 ERROR: docker.io/library/python:3.99-slim: not found\n" +
		"------\n > [internal] load metadata for docker.io/library/python:3.99-slim:\n------\n" +
		"Dockerfile:1\n--------------------\n   1 | >>> FROM python:3.99-slim\n   2 |     COPY app.py /app.py\n--------------------\n" +
		"ERROR: failed to build: failed to solve: python:3.99-slim: failed to resolve source metadata for docker.io/library/python:3.99-slim: docker.io/library/python:3.99-slim: not found\n")
	require.Equal(t, "[internal] load metadata for docker.io/library/python:3.99-slim", f.Step)
	require.Equal(t, []string{"FROM python:3.99-slim"}, f.Instruction)
}

func TestParseBuildLog_LongOutput(t *testing.T) {
	// The cause printed early, then 60 lines: the cause and the last lines.
	var b strings.Builder
	b.WriteString("#7 [2/2] RUN ./build.sh\n#7 0.100 ERROR: early real cause: cannot find libfoo.so\n")
	for i := 1; i <= 60; i++ {
		fmt.Fprintf(&b, "#7 0.%03d progress %d\n", 100+i, i)
	}
	b.WriteString("#7 0.300 " + strings.Repeat("x", 1000) + "\n")
	b.WriteString("#7 ERROR: process \"/bin/sh -c ./build.sh\" did not complete successfully: exit code: 1\n")
	f := ParseBuildLog(b.String())
	require.Equal(t, "ERROR: early real cause: cannot find libfoo.so", f.Output[0])
	require.Len(t, f.Output, 1+tailOutput)
	require.Equal(t, 36, f.Omitted)
	require.Equal(t, "progress 37", f.Output[1])
	// A very long line is cut.
	last := f.Output[len(f.Output)-1]
	require.True(t, strings.HasSuffix(last, " …"))
	require.Len(t, []rune(last), maxLineLen+2)
	require.Contains(t, f.Excerpt(), "Its output (36 lines left out):\n")
}

func TestParseBuildLog_StepFromTheBoxOrTheFirstError(t *testing.T) {
	// Without the step's own lines, its name comes from the error box.
	var kept []string
	for _, l := range strings.Split(copyLog, "\n") {
		if !strings.HasPrefix(l, "#5 ") {
			kept = append(kept, l)
		}
	}
	require.Equal(t, "[2/2] COPY config.yaml /etc/app/config.yaml", ParseBuildLog(strings.Join(kept, "\n")).Step)

	// Two failing steps: the first one, which the other usually follows from.
	f := ParseBuildLog("#4 [a 2/2] RUN make\n#4 0.101 make: *** no rule\n#4 ERROR: process \"make\" did not complete successfully: exit code: 2\n" +
		"#5 [b 2/2] RUN npm ci\n#5 0.202 npm error aborted\n#5 ERROR: process \"npm ci\" did not complete successfully: exit code: 1\n" +
		"ERROR: failed to build: failed to solve: process \"make\" did not complete successfully: exit code: 2\n")
	require.Equal(t, "[a 2/2] RUN make", f.Step)
	require.Equal(t, []string{"make: *** no rule"}, f.Output)
	require.Equal(t, "the command did not complete successfully: exit code: 2", f.Error)
}

func TestParseBuildLog_Unknown(t *testing.T) {
	// Colour codes go; a log the parser does not know shows its last lines.
	f := ParseBuildLog("\x1b[31msomething odd\x1b[0m\n\nbuilder exited\n")
	require.Equal(t, []string{"something odd", "builder exited"}, f.Output)
	require.Equal(t, "The build failed.\nIts output:\n    something odd\n    builder exited\n", f.Excerpt())
}

func TestParseBuildLog_LongInstruction(t *testing.T) {
	var b strings.Builder
	b.WriteString("Dockerfile:2\n--------------------\n")
	for i := 2; i < 40; i++ {
		fmt.Fprintf(&b, "  %2d | >>>     pkg%d %s \\\n", i, i, strings.Repeat("y", 400*(i%2)))
	}
	b.WriteString("--------------------\nERROR: failed to build: failed to solve: process \"x\" did not complete successfully: exit code: 100\n")
	f := ParseBuildLog(b.String())
	require.Len(t, f.Instruction, maxInstruction+1)
	require.Equal(t, "…", f.Instruction[maxInstruction])
	for _, l := range f.Instruction {
		require.LessOrEqual(t, len([]rune(l)), maxLineLen+2)
	}
	require.Equal(t, 2, f.Line)
}
