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
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStageUses(t *testing.T) {
	f, err := Parse(`ARG GO=1.22
FROM node:22 AS UI
FROM golang:${GO} AS build
COPY --from=ui /src/dist /dist
COPY --from=0 /x /x
FROM Build AS test
FROM alpine
COPY --from=build /app /app
COPY --from=nginx:1.27 /etc/nginx /etc/nginx
COPY --from=${STAGE} /y /y
COPY app.py .
`)
	require.NoError(t, err)
	require.Equal(t, []StageUse{
		{Stage: 0, Line: 2, Instruction: "from", Name: "node:22"},
		{Stage: 1, Line: 4, Instruction: "copy", Name: "ui"},
		{Stage: 2, Line: 6, Instruction: "from", Name: "build"},
		{Stage: 3, Line: 7, Instruction: "from", Name: "alpine"},
		{Stage: 3, Line: 8, Instruction: "copy", Name: "build"},
		{Stage: 3, Line: 9, Instruction: "copy", Name: "nginx:1.27"},
	}, f.StageUses())
	require.Equal(t, map[string]bool{"ui": true, "build": true, "test": true}, f.StageNames())
}
