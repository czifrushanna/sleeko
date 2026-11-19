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
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/czifrushanna/sleeko/pkg/baseimage"
	"github.com/czifrushanna/sleeko/pkg/score"
)

func TestEcosystems(t *testing.T) {
	const (
		pyOriginal = "FROM python:3.11-slim\nRUN apt-get install -y curl\nCMD [\"python\"]\n"
		// Same base: the apt pin's release comes from O′'s scan, so it is
		// checked; the pip pin is checked.
		pyCandidate = "FROM python:3.11-slim\nRUN apt-get install -y curl=7.88.1-10+deb12u12 && pip install flask==3.0.3\nCMD [\"python\"]\n"
		// A new base without a codename: the apt pin is skipped.
		pyRebased    = "FROM python:3.12-slim\nRUN apt-get install -y curl=7.88.1-10+deb12u12\nCMD [\"python\"]\n"
		nodeOriginal = "FROM node:20-alpine\nRUN apk add curl=8.5.0-r0\nCMD [\"node\"]\n"
		// apk and npm pins: no check covers them.
		nodeCandidate = "FROM node:22-alpine\nRUN apk add curl=8.9.1-r0 && npm install -g serve@14.2.3\nCMD [\"node\"]\n"
	)
	dir := t.TempDir()
	o := ScanOutput{Result: score.ScanResult{Vulnerabilities: []score.Vulnerability{
		{ID: "CVE-1", Package: "curl", InstalledVersion: "7.88.1-10+deb12u5", Severity: score.SeverityHigh},
	}}}
	data, err := json.Marshal(o)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "sha256-py.json"), data, 0o644))

	py := func(p string, rep int, cand string, success bool) Record {
		return Record{Item: "py", Pipeline: p, Repetition: rep, Status: StatusMeasured, Success: success,
			Original: &ImageInfo{Digest: "sha256:py"}, OriginalDockerfile: pyOriginal, CandidateDockerfile: cand}
	}
	node := func(p string, rep int, status string, table bool) Record {
		r := Record{Item: "node", Pipeline: p, Repetition: rep, Status: status,
			Original: &ImageInfo{Digest: "sha256:node"}, OriginalDockerfile: nodeOriginal}
		if status == StatusMeasured {
			r.CandidateDockerfile = nodeCandidate
		}
		if table {
			r.BaseImage = &BaseChoice{Table: baseimage.Table{}}
		}
		return r
	}
	records := []Record{
		py("A", 1, pyCandidate, false), py("A", 2, pyRebased, true),
		node("A", 1, StatusMeasured, false), node("A", 2, StatusOptimizerFailed, false),
		py("B", 1, pyCandidate, false),
		node("B", 1, StatusMeasured, true),
		// Harness errors and invalid items are not counted.
		{Item: "go", Pipeline: "A", Repetition: 1, Status: StatusInfraError},
	}
	items := []Item{
		{ID: "py", Language: "python", DistroFamily: "debian"},
		{ID: "node", Language: "javascript", DistroFamily: "alpine"},
	}
	a, err := Ecosystems(records, []string{"A", "B"}, items, map[string]string{"A": dir, "B": dir})
	require.NoError(t, err)

	require.Equal(t, []string{"B"}, a.TablePipelines)
	require.Equal(t, 1, a.MissingScans, "node's O′ scan is not saved")
	require.Equal(t, map[string]PinCounts{
		"apt": {Checked: 2, Skipped: 1}, "pip": {Checked: 2},
		"apk": {NotCovered: 2}, "npm": {NotCovered: 2},
	}, a.ByManager)
	require.Equal(t, map[string]int{"apt": 1, "pip": 1, "apk": 1, "npm": 1}, a.ManagerProjects)

	require.Equal(t, 2, a.All.Projects)
	require.Equal(t, EcosystemPipeline{Projects: 2, Solved: 1, Attempts: 4, Successes: 1,
		Pins: PinCounts{Checked: 2, Skipped: 1, NotCovered: 2}}, a.All.Pipelines["A"])
	require.Equal(t, EcosystemPipeline{Projects: 2, Attempts: 2, Tables: 1,
		Pins: PinCounts{Checked: 2, NotCovered: 2}}, a.All.Pipelines["B"])

	require.Len(t, a.ByLanguage, 2)
	require.Equal(t, "javascript", a.ByLanguage[0].Name)
	require.Equal(t, 1, a.ByLanguage[0].Pipelines["B"].Tables)
	require.Equal(t, "python", a.ByLanguage[1].Name)
	require.Equal(t, 1, a.ByLanguage[1].Pipelines["A"].Solved)
	require.Equal(t, []string{"alpine", "debian"}, []string{a.ByDistro[0].Name, a.ByDistro[1].Name})

	var b strings.Builder
	require.NoError(t, WriteEcosystems(&b, a))
	out := b.String()
	require.Contains(t, out, "| apt | 1 | 3 | 2 | 1 | 0 |")
	require.Contains(t, out, "| python | 1 | 1/1 (100.0%) | 50.0% | 0/1 (0.0%) | 0.0% |")
	require.Contains(t, out, "| **all** | 2 / 1 / 2 (40.0%) | 2 / 0 / 2 (50.0%) |")
	require.Contains(t, out, "| javascript | 1/1 (100.0%) |")
}
