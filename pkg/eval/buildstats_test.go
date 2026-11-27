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
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/czifrushanna/sleeko/pkg/pipeline"
	"github.com/czifrushanna/sleeko/pkg/score"
)

func TestBuildStats(t *testing.T) {
	builtTaken := pipeline.BuildRound{Tried: true, Built: true, Accepted: true}
	failed := pipeline.BuildRound{Tried: true, Failure: &pipeline.BuildFailure{Error: "the command did not complete successfully: exit code: 1"}}
	round := func(r pipeline.BuildRound, n int) pipeline.BuildRound { r.Round = n; return r }
	masked := pipeline.BuildRound{Round: 1, Tried: true, Built: true, Masked: true}
	deleted := pipeline.BuildRound{Round: 1, Tried: true, Built: true, Deleted: true, Dropped: []string{"apk add", "package curl"}}
	progress := pipeline.BuildRound{Round: 1, Tried: true, Accepted: true, Dropped: []string{"package openjdk8"}, Failure: failed.Failure}
	timeout := pipeline.BuildRound{Tried: true, Reason: "the candidate does not build: build took longer than 10m0s"}
	unchanged := pipeline.BuildRound{Round: 1, Unchanged: true}
	g4 := func(s score.Status) []score.Gate { return []score.Gate{{ID: score.G4Build, Status: s}} }
	rec := func(item string, success bool, gates []score.Gate, rounds ...pipeline.BuildRound) Record {
		return Record{Item: item, Pipeline: "Hybrid+B", Repetition: 1, Status: StatusMeasured, Success: success, Gates: gates, BuildRounds: rounds}
	}
	recs := []Record{
		rec("a", true, g4(score.Pass), builtTaken),                              // at once; agrees
		rec("b", true, g4(score.Pass), failed, round(builtTaken, 1)),            // repaired, changed, succeeded
		rec("c", false, g4(score.Pass), failed, masked),                         // masked: not taken
		rec("d", false, g4(score.Fail), timeout),                                // never; not repaired
		rec("e", false, g4(score.Fail), failed, progress, round(builtTaken, 2)), // progress, then built; real build fails
		rec("f", false, g4(score.Pass), failed, unchanged),                      // placeholders only: the real build passes
		rec("g", false, g4(score.Fail), failed, deleted),                        // deleted: not taken
	}
	reports := BuildReport(recs)
	require.Len(t, reports, 1)
	bs := reports[0].Build
	require.NotNil(t, bs)
	require.Equal(t, 7, bs.Attempts)
	require.Equal(t, 1, bs.AtOnce)
	require.Equal(t, 2, bs.Repaired)
	require.Equal(t, 4, bs.Never, "masked and deleted builds do not count")
	require.Equal(t, 1, bs.TimedOut)
	require.Equal(t, map[int]int{1: 1, 2: 1}, bs.RepairRounds)
	require.Equal(t, 1, bs.Unchanged)
	require.Equal(t, 2, bs.Changed, "b, e")
	require.Equal(t, 1, bs.ChangedSucceeded)
	require.Equal(t, 1, bs.Masked)
	require.Equal(t, 1, bs.Deleted)
	require.Equal(t, 1, bs.Dropped)
	require.Equal(t, map[string]int{"built/passes": 2, "built/fails": 1, "failed/passes": 2, "failed/fails": 2}, bs.Agreement)

	var b bytes.Buffer
	require.NoError(t, WriteMarkdown(&b, reports))
	md := b.String()
	require.Contains(t, md, "### Build feedback\n\nThe build stage builds with placeholders for the project's files, as production would; G4 is C's real build. "+
		"7 attempts went through it. The candidate verify kept built with placeholders at once in 1, "+
		"after a repair taken in 2, and never in 4 (over the time limit, not repaired: 1).\n")
	require.Contains(t, md, "The repair that built: round 1: 1, round 2: 1.\n")
	require.Contains(t, md, "returning the candidate unchanged, in 1 attempts. A repair taken changed the candidate in 2 attempts, of which 1 succeeded.\n")
	require.Contains(t, md, "Repairs not taken: masking the failure (|| true) in 1 attempts, deleting the failing work in 1. A repair gave up part of the failing work in 1.\n")
	require.Contains(t, md, "| built | 2 | 1 |\n| did not build | 2 | 2 |\n")

	// Pipelines without the stage have no such section.
	require.Nil(t, BuildReport([]Record{{Item: "a", Pipeline: "Hybrid", Repetition: 1, Status: StatusMeasured}})[0].Build)
}

func TestBuildRoundLine(t *testing.T) {
	require.Equal(t, "build round 0: did not build: the command did not complete successfully: exit code: 1",
		buildRoundLine(pipeline.BuildRound{Tried: true, Failure: &pipeline.BuildFailure{Error: "the command did not complete successfully: exit code: 1"}}))
	require.Equal(t, "build round 1: built with placeholders; masked the failure, not taken",
		buildRoundLine(pipeline.BuildRound{Round: 1, Tried: true, Built: true, Masked: true}))
	require.Equal(t, "build round 1: built with placeholders; gave up the failing work (apk add, package curl)",
		buildRoundLine(pipeline.BuildRound{Round: 1, Tried: true, Built: true, Dropped: []string{"apk add", "package curl"}, Deleted: true}))
	require.Equal(t, "build round 2: not built, failing more checks than the candidate it repairs; gave up part of the failing work (package x)",
		buildRoundLine(pipeline.BuildRound{Round: 2, Dropped: []string{"package x"}}))
	require.Equal(t, "build round 1: returned unchanged, the failure taken to come from the placeholders",
		buildRoundLine(pipeline.BuildRound{Round: 1, Unchanged: true}))
	require.Equal(t, "build round 0: did not build: the candidate does not build: build took longer than 10m0s",
		buildRoundLine(pipeline.BuildRound{Tried: true, Reason: "the candidate does not build: build took longer than 10m0s"}))
}
