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

package verify

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/czifrushanna/sleeko/pkg/baseimage"
	"github.com/czifrushanna/sleeko/pkg/lookup"
	"github.com/czifrushanna/sleeko/pkg/score"
)

// fakeLookups knows a few tags and versions; anything mentioning "broken"
// fails as a lookup error.
type fakeLookups struct {
	tags map[string]bool
	apt  map[string]bool // "distro/suite pkg=version"
	pip  map[string]bool // "name==version"
}

func (f *fakeLookups) TagExists(_ context.Context, ref string) (bool, error) {
	if strings.Contains(ref, "broken") {
		return false, errors.New("registry unreachable")
	}
	if _, err := lookup.ParseImageRef(ref); err != nil {
		return false, err
	}
	return f.tags[ref], nil
}

func (f *fakeLookups) AptHas(_ context.Context, rel lookup.Release, pkg, version string) (bool, error) {
	return f.apt[rel.Distro+"/"+rel.Suite+" "+pkg+"="+version], nil
}

func (f *fakeLookups) PipHas(_ context.Context, name, version string) (bool, error) {
	return f.pip[name+"=="+version], nil
}

func lookups() *fakeLookups {
	return &fakeLookups{
		tags: map[string]bool{"python:3.12-slim-bookworm": true, "python:3.11-slim": true, "debian:bookworm-slim": true, "alpine:3.20": true},
		apt: map[string]bool{
			"debian/bookworm curl=7.88.1-10+deb12u12":  true,
			"debian/bookworm libssl3=3.0.15-1~deb12u1": true,
			"debian/bookworm libssl3=3.0.11-1~deb12u2": true,
		},
		pip: map[string]bool{"requests==2.32.3": true, "setuptools==65.5.1": true, "setuptools==70.0.0": true},
	}
}

const original = `FROM python:3.11-slim
WORKDIR /app
RUN apt-get update && apt-get install -y curl
COPY requirements.txt .
RUN pip install -r requirements.txt
COPY src/ ./src/
EXPOSE 8000
CMD ["python", "-m", "app"]
`

// scan is O′'s scan: a fixable libssl3 and setuptools, versions built for
// Debian 12.
var scan = score.NewScanResult([]score.Vulnerability{
	{ID: "CVE-2024-5535", Package: "libssl3", InstalledVersion: "3.0.11-1~deb12u2", FixedVersion: "3.0.13-1~deb12u1", Severity: score.SeverityCritical},
	{ID: "CVE-2024-6345", Package: "setuptools", InstalledVersion: "65.5.1", FixedVersion: "70.0.0", Severity: score.SeverityHigh},
	{ID: "CVE-2024-2398", Package: "curl", InstalledVersion: "7.88.1-10+deb12u5", FixedVersion: "7.88.1-10+deb12u6, 8.0.0-1", Severity: score.SeverityMedium},
})

// candidate is the original with lines replaced and added.
func candidate(replace map[string]string, add ...string) string {
	c := original
	for from, to := range replace {
		c = strings.Replace(c, from, to, 1)
	}
	return c + strings.Join(add, "\n")
}

func verify(t *testing.T, cand string, lk Lookups, lint Linter) Result {
	t.Helper()
	return (&Verifier{Lookups: lk, Lint: lint}).Verify(context.Background(), Input{Original: original, Candidate: cand, Scan: scan})
}

func messages(r Result, check string) []string {
	var out []string
	for _, f := range r.Findings {
		if f.Check == check {
			out = append(out, string(f.Severity)+": "+f.Message)
		}
	}
	return out
}

func TestVerify_CleanCandidate(t *testing.T) {
	r := verify(t, candidate(map[string]string{
		"FROM python:3.11-slim":   "FROM python:3.12-slim-bookworm",
		"apt-get install -y curl": "apt-get install -y curl=7.88.1-10+deb12u12 libssl3=3.0.15-1~deb12u1",
	}, "RUN pip install --no-cache-dir setuptools==70.0.0\n"), lookups(), nil)
	require.Empty(t, r.Findings)
	require.True(t, r.Passed())
	require.Equal(t, map[string]string{CheckLint: "hadolint not available"}, r.Skipped)
}

func TestVerify_Parse(t *testing.T) {
	r := verify(t, "FROM python:3.12\nCOPYY . .\n", lookups(), nil)
	require.Len(t, r.Findings, 1, "nothing else is checked")
	require.Equal(t, CheckParse, r.Findings[0].Check)
	require.Equal(t, 2, r.Findings[0].Line)
	require.Equal(t, []string{CheckParse}, r.FailedChecks())
}

func TestVerify_Context(t *testing.T) {
	r := verify(t, candidate(nil, "COPY pyproject.toml .\n"), lookups(), nil)
	require.Equal(t, []string{"fail: context sources not in the original: pyproject.toml (line 9); COPY/ADD may only use files the original Dockerfile copies (COPY --from another stage is fine)"}, messages(r, CheckContext))
}

func TestVerify_DroppedRun(t *testing.T) {
	r := verify(t, candidate(map[string]string{"RUN pip install -r requirements.txt\n": ""}), lookups(), nil)
	require.Equal(t, []string{"warn: the original's RUN at line 5 is gone: pip install -r requirements.txt"}, messages(r, CheckDroppedRun))
	require.True(t, r.Passed(), "a warning does not fail the candidate")

	// Merged into another RUN is not dropped.
	merged := candidate(map[string]string{
		"RUN pip install -r requirements.txt": "RUN pip install -r requirements.txt && rm -rf /root/.cache",
	})
	require.Empty(t, messages(verify(t, merged, lookups(), nil), CheckDroppedRun))
}

func TestVerify_BaseTags(t *testing.T) {
	r := verify(t, candidate(map[string]string{"FROM python:3.11-slim": "FROM python:3.99-slim"}), lookups(), nil)
	require.Equal(t, []string{"fail: the base image python:3.99-slim does not exist in its registry; use a tag that exists"}, messages(r, CheckBaseTag))
	require.Equal(t, 1, r.Findings[0].Line)

	r = verify(t, candidate(map[string]string{"FROM python:3.11-slim": "FROM broken.example/python:3"}), lookups(), nil)
	require.Empty(t, messages(r, CheckBaseTag), "a lookup error is not the candidate's fault")
	require.Contains(t, r.Skipped[CheckBaseTag], "registry unreachable")

	r = verify(t, candidate(map[string]string{"FROM python:3.11-slim": "ARG TAG\nFROM python:${TAG}"}), lookups(), nil)
	require.Contains(t, r.Skipped[CheckBaseTag], "unresolved")

	r = verify(t, candidate(map[string]string{"FROM python:3.11-slim": "FROM python:3.11-slim@sha256:your-verified-digest-here"}), lookups(), nil)
	require.Equal(t, []string{"fail: the base image python:3.11-slim@sha256:your-verified-digest-here has a malformed digest and cannot be pulled; use a tag, or a digest that exists"}, messages(r, CheckBaseTag))
}

func TestVerify_AptVersions(t *testing.T) {
	// The release comes from the tag's codename.
	r := verify(t, candidate(map[string]string{
		"FROM python:3.11-slim":   "FROM python:3.12-slim-bookworm",
		"apt-get install -y curl": "apt-get install -y curl=7.88.1-10+deb12u99",
	}), lookups(), nil)
	require.Equal(t, []string{"fail: apt cannot install curl=7.88.1-10+deb12u99: that version is not in debian bookworm (or its -updates/-security); pin a version the archive has, or leave the version out"}, messages(r, CheckAptVersion))

	// Same base as the original: the release comes from O′'s package versions.
	r = verify(t, candidate(map[string]string{"apt-get install -y curl": "apt-get install -y curl=7.88.1-10+deb12u12"}), lookups(), nil)
	require.Empty(t, messages(r, CheckAptVersion))
	require.NotContains(t, r.Skipped, CheckAptVersion)

	// A new base without a codename in its tag: the release is unknown.
	r = verify(t, candidate(map[string]string{
		"FROM python:3.11-slim":   "FROM python:3.12-slim",
		"apt-get install -y curl": "apt-get install -y curl=7.88.1-10+deb12u12",
	}), lookups(), nil)
	require.Contains(t, r.Skipped[CheckAptVersion], "release of stage 0's base image is not known")
}

func TestVerify_PipVersions(t *testing.T) {
	r := verify(t, candidate(nil, "RUN pip install requests==2.99.0 setuptools==70.0.0\n"), lookups(), nil)
	require.Equal(t, []string{"fail: pip cannot install requests==2.99.0: PyPI has no such release; pin a version that exists"}, messages(r, CheckPipVersion))
}

func TestVerify_FixVersions(t *testing.T) {
	cases := []struct {
		name, line string
		want       []string
	}{
		{"pinned below the fix", "RUN pip install setuptools==65.5.1",
			[]string{"fail: setuptools is pinned to 65.5.1, below 70.0.0, the version that fixes CVE-2024-6345; pin 70.0.0 or later"}},
		{"pinned at the fix", "RUN pip install setuptools==70.0.0", nil},
		{"name normalisation", "RUN pip install Setuptools==65.5.1",
			[]string{"fail: Setuptools is pinned to 65.5.1, below 70.0.0, the version that fixes CVE-2024-6345; pin 70.0.0 or later"}},
		{"Debian ordering (~ and epochs)", "RUN apt-get install -y libssl3=3.0.11-1~deb12u2",
			[]string{"fail: libssl3 is pinned to 3.0.11-1~deb12u2, below 3.0.13-1~deb12u1, the version that fixes CVE-2024-5535; pin 3.0.13-1~deb12u1 or later"}},
		{"one of several backported fixes is enough", "RUN apt-get install -y curl=7.88.1-10+deb12u6", nil},
		{"unpinned is not checked", "RUN pip install setuptools", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := verify(t, candidate(nil, c.line+"\n"), lookups(), nil)
			require.Equal(t, c.want, messages(r, CheckFixVersion))
		})
	}
}

func TestVerify_Contract(t *testing.T) {
	r := verify(t, candidate(map[string]string{"EXPOSE 8000": "EXPOSE 9000"}), lookups(), nil)
	require.Len(t, messages(r, CheckContract), 1)
	require.Contains(t, messages(r, CheckContract)[0], "EXPOSE [8000/tcp] -> [9000/tcp]")

	r = verify(t, candidate(nil, "USER app\n"), lookups(), nil)
	require.Empty(t, messages(r, CheckContract), "root to non-root is allowed")
}

type fakeLinter map[string][]LintFinding

func (f fakeLinter) Lint(_ context.Context, df string) ([]LintFinding, error) {
	if strings.Contains(df, "LINTFAIL") {
		return nil, errors.New("hadolint crashed")
	}
	if strings.Contains(df, "candidate") {
		return f["candidate"], nil
	}
	return f["original"], nil
}

func TestVerify_Lint(t *testing.T) {
	lint := fakeLinter{
		"original":  {{Code: "DL3008", Level: "warning", Line: 3}},
		"candidate": {{Code: "DL3008", Level: "warning", Line: 3}, {Code: "DL3020", Level: "error", Line: 9, Message: "Use COPY instead of ADD"}, {Code: "DL3020", Level: "error", Line: 10}, {Code: "DL3042", Level: "warning", Line: 5, Message: "Avoid cache"}, {Code: "DL3059", Level: "info", Line: 2}},
	}
	r := verify(t, candidate(nil, "# candidate\n"), lookups(), lint)
	require.Equal(t, []string{
		"warn: new lint warning DL3042 at line 5: Avoid cache",
		"fail: new lint error DL3020 at line 9: Use COPY instead of ADD",
	}, messages(r, CheckLint))

	r = verify(t, candidate(nil, "# LINTFAIL\n"), lookups(), lint)
	require.Contains(t, r.Skipped[CheckLint], "hadolint crashed")
}

func TestVerify_NoLookups(t *testing.T) {
	r := verify(t, candidate(map[string]string{"FROM python:3.11-slim": "FROM python:3.99"}), nil, nil)
	require.True(t, r.Passed(), "nothing could be looked up, nothing fails")
	for _, c := range []string{CheckBaseTag, CheckAptVersion, CheckPipVersion} {
		require.Contains(t, r.Skipped, c)
	}
}

func TestMeetsAnyFix(t *testing.T) {
	cmp := func(a, b string) (int, error) { return strings.Compare(a, b), nil }
	fixed, ok := meetsAnyFix(cmp, "2", "3, 4")
	require.False(t, ok)
	require.Equal(t, "3", fixed, "the lowest fix is suggested")
	_, ok = meetsAnyFix(cmp, "3", "4, 3")
	require.True(t, ok)
	_, ok = meetsAnyFix(cmp, "1", "")
	require.True(t, ok, "no fixed version, nothing to meet")
}

func TestBadness(t *testing.T) {
	r := Result{Findings: []Finding{
		{Check: CheckContext, Severity: Fail}, {Check: CheckContext, Severity: Fail},
		{Check: CheckBaseTag, Severity: Fail}, {Check: CheckDroppedRun, Severity: Warn},
	}}
	require.Equal(t, 2, r.Badness(), "distinct failing checks; warnings do not count")
	require.Equal(t, len(AllChecks), Result{Findings: []Finding{{Check: CheckParse, Severity: Fail}}}.Badness())
	require.Zero(t, Result{}.Badness())
}

// TestVerify_ExtraSources: a version missing from the official index can
// install from a source the Dockerfile adds, so the pin is skipped, not failed.
func TestVerify_ExtraSources(t *testing.T) {
	aptPin := map[string]string{
		"FROM python:3.11-slim":   "FROM python:3.12-slim-bookworm",
		"apt-get install -y curl": "apt-get install -y curl=9.9",
	}
	for name, add := range map[string]string{
		"sources.list.d": `RUN echo "deb [signed-by=/usr/share/keyrings/x.gpg] https://deb.nodesource.com/node_20.x nodistro main" > /etc/apt/sources.list.d/node.list`,
		"plain deb line": `RUN echo 'deb http://repo.example/debian stable main' >> /etc/apt/sources.list`,
		"ppa":            "RUN add-apt-repository ppa:deadsnakes/ppa",
		"backports":      "RUN apt-get install -y -t bookworm-backports curl",
	} {
		c := candidate(aptPin)
		c = strings.Replace(c, "RUN apt-get update", add+"\nRUN apt-get update", 1)
		r := verify(t, c, lookups(), nil)
		require.Empty(t, messages(r, CheckAptVersion), name)
		require.Contains(t, r.Skipped[CheckAptVersion], "adds apt sources", name)
	}
	r := verify(t, candidate(aptPin), lookups(), nil)
	require.Len(t, messages(r, CheckAptVersion), 1, "without extra sources it fails")

	for name, add := range map[string]string{
		"extra index": "RUN pip install --extra-index-url https://download.pytorch.org/whl/cpu torch==2.99.0+cpu",
		"env":         "ENV PIP_INDEX_URL=https://pypi.internal/simple\nRUN pip install torch==2.99.0",
		"short -i":    "RUN pip install -i https://pypi.internal/simple torch==2.99.0",
		"find-links":  "RUN pip install --find-links /wheels torch==2.99.0",
	} {
		r := verify(t, candidate(nil, add+"\n"), lookups(), nil)
		require.Empty(t, messages(r, CheckPipVersion), name)
		require.Contains(t, r.Skipped[CheckPipVersion], "besides PyPI", name)
	}
}

func TestExistence(t *testing.T) {
	v := &Verifier{Lookups: lookups(), Lint: &fakeLinter{}}
	c := candidate(map[string]string{
		"FROM python:3.11-slim": "FROM python:3.99-slim",
		"EXPOSE 8000":           "EXPOSE 9000", // a contract change: not an existence check
	}, "RUN pip install requests==2.99.0\n")
	r := v.Existence(context.Background(), Input{Original: original, Candidate: c, Scan: scan})
	require.Equal(t, []string{CheckBaseTag, CheckPipVersion}, r.FailedChecks())

	r = v.Existence(context.Background(), Input{Original: original, Candidate: "FROM", Scan: scan})
	require.True(t, r.Passed())
	require.Equal(t, "the Dockerfile does not parse", r.Skipped[CheckBaseTag])

	r = (&Verifier{}).Existence(context.Background(), Input{Original: original, Candidate: original})
	require.Equal(t, "no lookups configured", r.Skipped[CheckBaseTag])
}

func TestCoverage(t *testing.T) {
	c := candidate(map[string]string{
		"FROM python:3.11-slim":   "FROM python:3.12-slim",
		"apt-get install -y curl": "apt-get install -y curl=7.88.1-10+deb12u12",
	}, "RUN pip install requests==2.32.3 flask", "RUN apk add musl=1.2.5-r0", "RUN npm install -g serve@14.2.3\n")
	got := Coverage(Input{Original: original, Candidate: c, Scan: scan})
	var summary []string
	for _, p := range got {
		summary = append(summary, fmt.Sprintf("%s %s checked=%v %s", p.Manager, p.Name, p.Checked, p.Why))
	}
	require.Equal(t, []string{
		"apt curl checked=false the Debian/Ubuntu release of stage 0's base image is not known",
		"pip requests checked=true ",
		"apk musl checked=false apk pins are not checked",
		"npm serve checked=false npm pins are not checked",
	}, summary)

	// The same base as the original: the release is known, so the apt pin is
	// checked, as Verify checks it.
	c = candidate(map[string]string{"apt-get install -y curl": "apt-get install -y curl=7.88.1-10+deb12u12"})
	got = Coverage(Input{Original: original, Candidate: c, Scan: scan})
	require.Len(t, got, 1)
	require.True(t, got[0].Checked)

	// Extra apt sources: skipped, with Verify's reason.
	c = strings.Replace(c, "RUN apt-get update", "RUN add-apt-repository ppa:x/y\nRUN apt-get update", 1)
	got = Coverage(Input{Original: original, Candidate: c, Scan: scan})
	require.Equal(t, "the Dockerfile adds apt sources besides the distribution's archive", got[0].Why)

	require.Empty(t, Coverage(Input{Original: original, Candidate: "FROM"}))
}

func TestVerify_EOLBase(t *testing.T) {
	table := &baseimage.Table{AvoidEOL: true,
		Current: baseimage.Measurement{Ref: "python:3.11-slim-bullseye", EOSL: true},
		Candidates: []baseimage.Measurement{
			{Ref: "python:3.11-slim-buster", EOSL: true},
			{Ref: "python:3.11-slim-bookworm"},
			{Ref: "python:3.12-slim-bookworm"},
		}}
	check := func(t *testing.T, tb *baseimage.Table, cand string) []string {
		t.Helper()
		r := (&Verifier{}).Verify(context.Background(), Input{Original: original, Candidate: cand, Scan: scan, BaseTable: tb})
		return messages(r, CheckEOLBase)
	}
	stay := candidate(map[string]string{"FROM python:3.11-slim": "FROM python:3.11-slim-bullseye"})
	require.Equal(t, []string{"fail: the final stage's base python:3.11-slim-bullseye is on an end-of-life release, which no longer receives security advisories, " +
		"so its vulnerabilities go unreported rather than fixed; choose one of the supported images the table offers: python:3.11-slim-bookworm, python:3.12-slim-bookworm"},
		check(t, table, stay))
	require.NotEmpty(t, check(t, table, candidate(map[string]string{"FROM python:3.11-slim": "FROM python:3.11-slim-buster"})), "another end-of-life row fails too")

	require.Empty(t, check(t, table, candidate(map[string]string{"FROM python:3.11-slim": "FROM python:3.12-slim-bookworm"})), "a supported row passes")
	require.Empty(t, check(t, table, candidate(map[string]string{"FROM python:3.11-slim": "FROM python:3.13-slim"})), "a base the table does not have is for other checks")
	multi := "FROM python:3.11-slim-bullseye AS base\nFROM base\nCMD [\"app\"]\n"
	require.NotEmpty(t, check(t, table, multi), "the final stage is followed to its image")

	ignoring := *table
	ignoring.AvoidEOL = false
	require.Empty(t, check(t, &ignoring, stay), "only an end-of-life-aware table asks for it")
	allEOL := baseimage.Table{AvoidEOL: true, Current: table.Current, Candidates: table.Candidates[:1]}
	require.Empty(t, check(t, &allEOL, stay), "nothing supported to choose instead")
	require.Empty(t, check(t, nil, stay), "no table")
	require.True(t, Conditional(CheckEOLBase))
	require.False(t, Conditional(CheckBaseTag))
}

func TestVerify_KeptStages(t *testing.T) {
	const multi = `FROM node:22 AS ui
RUN npm ci && npm run build
FROM golang:1.22 AS build
COPY --from=ui /dist /dist
RUN go build -o /app .
FROM alpine:3.20 AS development
COPY --from=build /app /app
FROM development AS production
CMD ["/app"]
`
	check := func(target, cand string) []string {
		r := (&Verifier{}).Verify(context.Background(), Input{Original: multi, Candidate: cand, Target: target})
		return messages(r, CheckStages)
	}
	require.Empty(t, check("", multi))
	require.Empty(t, check("development", multi))

	// The model kept only the last stages, still copying from a removed one.
	dropped := "FROM alpine:3.22 AS development\nCOPY --from=build /app /app\nFROM development AS production\nCMD [\"/app\"]\n"
	require.Equal(t, []string{"fail: COPY --from=build names the original's stage build, which the candidate no longer has, so the build would look for an image called build; keep that stage, or take the files from a stage the candidate has"},
		check("", dropped))

	// The stage the image is built from is gone, and a FROM still names it.
	merged := "FROM golang:1.22 AS build\nRUN go build -o /app .\nFROM alpine:3.22\nCOPY --from=build /app /app\nFROM development\nCMD [\"/app\"]\n"
	require.Equal(t, []string{
		"fail: FROM development names the original's stage development, which the candidate no longer has, so the build would look for an image called development; keep that stage, or take the files from a stage the candidate has",
		"fail: the image is built from the stage development (--target development), which the candidate no longer has; keep that stage",
	}, check("development", merged))

	// Removing or merging a stage nothing uses is a legitimate change, an
	// image named like no stage of the original is an image, and stage
	// names compare as BuildKit's do.
	require.Empty(t, check("", "FROM golang:1.22 AS BUILD\nRUN go build -o /app .\nFROM alpine:3.22\nCOPY --from=Build /app /app\nCOPY --from=nginx:1.27 /etc/nginx /etc/nginx\nCMD [\"/app\"]\n"))
	require.Empty(t, check("production", "FROM golang:1.22 AS build\nRUN go build -o /app .\nFROM alpine:3.22 AS production\nCOPY --from=build /app /app\nCMD [\"/app\"]\n"))
	require.True(t, Conditional(CheckStages))
}

func TestVerify_KeptBase(t *testing.T) {
	check := func(fixed, cand string) []string {
		r := (&Verifier{}).Verify(context.Background(), Input{Original: original, Candidate: cand, Scan: scan, FixedBase: fixed})
		return messages(r, CheckKeptBase)
	}
	on := func(base string) string { return candidate(map[string]string{"FROM python:3.11-slim": "FROM " + base}) }
	require.Empty(t, check("python:3.12-slim-bookworm", on("python:3.12-slim-bookworm")))
	require.Equal(t, []string{"fail: the final stage's base is python:3.13-slim, but it must stay python:3.12-slim-bookworm, the base the rule fixed; change the rest of the Dockerfile instead"},
		check("python:3.12-slim-bookworm", on("python:3.13-slim")))
	require.Empty(t, check("", on("python:3.13-slim")), "nothing fixed outside the hybrid")
	require.NotEmpty(t, check("python:3.12-slim-bookworm", "FROM python:3.12-slim-bookworm AS b\nFROM scratch\nCOPY --from=b /a /a\n"), "a final stage FROM scratch left it")
	require.True(t, Conditional(CheckKeptBase))
}
