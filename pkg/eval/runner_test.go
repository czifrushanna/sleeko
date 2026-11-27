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
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/czifrushanna/sleeko/pkg/dfparse"
	"github.com/czifrushanna/sleeko/pkg/dockerfile"
	"github.com/czifrushanna/sleeko/pkg/pipeline"
	"github.com/czifrushanna/sleeko/pkg/score"
	"github.com/czifrushanna/sleeko/pkg/verify"
)

// world is the fake environment. A Dockerfile drives what its image looks
// like through comment markers:
//
//	# size=1200                       compressed size (default 1000)
//	# vulns=CVE-1:critical:1.2,CVE-2:high:   findings (id:severity:fixed)
//	# FAILBUILD / # FAILSMOKE         the build / the smoke test fails
//	# EOSL                            the scanner reports the OS end of life
type world struct {
	t   *testing.T
	src string // the checkout

	mu         sync.Mutex
	content    map[string]string // digest -> Dockerfile
	builds     []string          // Dockerfiles built, in order
	contexts   []string          // their build contexts
	scans      map[string]int    // digest -> scan calls
	smokes     int
	removed    []string
	checkouts  int
	checkoutFn func(repo string) error
	dbVersion  string
}

func newWorld(t *testing.T, original string) *world {
	src := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(src, "app"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(src, "app", "Dockerfile"), []byte(original), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(src, "app", "requirements.txt"), []byte("flask\n"), 0o644))
	return &world{t: t, src: src, content: map[string]string{}, scans: map[string]int{}, dbVersion: "db-1"}
}

func marker(dockerfile, name string) (string, bool) {
	for _, line := range strings.Split(dockerfile, "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(line), "# "+name); ok {
			return strings.TrimPrefix(v, "="), true
		}
	}
	return "", false
}

func (w *world) Checkout(_ context.Context, repo, _ string) (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.checkouts++
	if w.checkoutFn != nil {
		if err := w.checkoutFn(repo); err != nil {
			return "", err
		}
	}
	return w.src, nil
}

func (w *world) Build(ctx context.Context, spec BuildSpec) (Image, error) {
	data, err := os.ReadFile(spec.Dockerfile)
	if err != nil {
		return Image{}, err
	}
	df := string(data)

	w.mu.Lock()
	w.builds = append(w.builds, df)
	w.contexts = append(w.contexts, spec.ContextDir)
	w.mu.Unlock()

	if _, slow := marker(df, "SLOWBUILD"); slow {
		<-ctx.Done()
		return Image{}, ctx.Err()
	}
	if _, oom := marker(df, "OOMBUILD"); oom {
		return Image{}, errors.New("failed to receive status: rpc error: code = Unavailable desc = error reading from server: EOF")
	}
	if _, fail := marker(df, "FAILBUILD"); fail {
		// As DockerBuilder fails: the message, and the whole log.
		return Image{}, &BuildError{Err: errors.New("RUN failed: exit code 1"),
			Log: "#7 [2/2] RUN pip install -r requirements.txt\n#7 0.100 ERROR: no matching distribution\n#7 ERROR: process \"/bin/sh -c pip install -r requirements.txt\" did not complete successfully: exit code: 1\n"}
	}
	size := int64(1000)
	if v, ok := marker(df, "size"); ok {
		size, _ = strconv.ParseInt(v, 10, 64)
	}
	f, err := dfparse.Parse(df)
	require.NoError(w.t, err)
	rc, err := f.RuntimeContract()
	require.NoError(w.t, err)

	digest := "sha256:" + hashKey(df)
	w.mu.Lock()
	w.content[digest] = df
	w.mu.Unlock()
	return Image{Tag: spec.Tag, Digest: digest, Size: size, Contract: score.ContractFromDockerfile(rc)}, nil
}

func (w *world) Remove(_ context.Context, img Image) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.removed = append(w.removed, img.Tag)
	return nil
}

func (w *world) Scan(_ context.Context, img Image) (ScanOutput, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.scans[img.Digest]++

	var vulns []score.Vulnerability
	if v, ok := marker(w.content[img.Digest], "vulns"); ok && v != "" {
		for _, f := range strings.Split(v, ",") {
			parts := strings.Split(f, ":")
			vulns = append(vulns, score.Vulnerability{
				ID: parts[0], Package: "pkg-" + parts[0], Severity: score.ParseSeverity(parts[1]), FixedVersion: parts[2],
			})
		}
	}
	// The image holds each vulnerable package, and those a "# pkgs=name@version,..."
	// marker lists.
	var pkgs []score.Package
	for _, v := range vulns {
		pkgs = append(pkgs, score.Package{Name: v.Package, Version: v.InstalledVersion})
	}
	if v, ok := marker(w.content[img.Digest], "pkgs"); ok && v != "" {
		for _, f := range strings.Split(v, ",") {
			name, version, _ := strings.Cut(f, "@")
			pkgs = append(pkgs, score.Package{Name: name, Version: version})
		}
	}
	_, eosl := marker(w.content[img.Digest], "EOSL")
	return ScanOutput{Result: score.NewScanResult(vulns), OS: "debian 12.8", EOSL: &eosl, Packages: pkgs, PackagesListed: true}, nil
}

func (w *world) DBVersion(context.Context) (string, error) { return w.dbVersion, nil }

func (w *world) Smoke(_ context.Context, img Image, _ string, _ Smoke) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.smokes++
	if strings.Contains(w.content[img.Digest], "# FAILSMOKE") {
		return errors.New("exit code 1, want 0")
	}
	return nil
}

func (w *world) buildCount() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.builds)
}

func (w *world) scanCount() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	n := 0
	for _, c := range w.scans {
		n += c
	}
	return n
}

// fakeOptimizer returns a fixed candidate, or an error.
type fakeOptimizer struct {
	candidate string
	err       error
	calls     int
	targets   []string
	mu        sync.Mutex
}

func (f *fakeOptimizer) Optimize(_ context.Context, in OptimizeInput) (OptimizeOutput, error) {
	f.mu.Lock()
	f.calls++
	f.targets = append(f.targets, in.Target)
	f.mu.Unlock()
	if !strings.Contains(in.ScanReport, `"vulnerabilities"`) {
		return OptimizeOutput{}, errors.New("optimizer did not get a Harbor-shape report")
	}
	return OptimizeOutput{Candidate: f.candidate, LLMRounds: 1, Usage: []*dockerfile.Usage{{PromptTokens: 1500, CompletionTokens: 200}},
		Diagnostics: []string{"generate: note"}}, f.err
}

const originalDockerfile = `FROM python:3.11-slim
# EOSL
# vulns=CVE-1:critical:1.2,CVE-2:high:,CVE-3:low:
# size=1000
WORKDIR /app
COPY requirements.txt .
RUN pip install -r requirements.txt
EXPOSE 8000
CMD ["python", "-m", "app"]
`

// candidate is the original with its markers replaced.
func candidate(markers string) string {
	lines := []string{"FROM python:3.12-slim", markers}
	for _, l := range strings.Split(originalDockerfile, "\n")[1:] {
		if !strings.HasPrefix(l, "# ") {
			lines = append(lines, l)
		}
	}
	return strings.Join(lines, "\n")
}

var testItem = Item{
	ID: "flask-app", Source: "demo", Repo: "https://example.com/app.git", Commit: strings.Repeat("a", 40),
	Context: "app", Dockerfile: "app/Dockerfile", Platform: DefaultPlatform, DistroFamily: "debian",
	Smoke: Smoke{Command: []string{"python", "-c", "import app"}, Timeout: time.Minute},
}

type harness struct {
	w           *world
	opt         Optimizer
	cache       string
	work        string
	out         bytes.Buffer
	done        []Record
	reps        int
	versions    VersionChecker
	temperature *float64
	seed        *int64
	runner      *Runner
	// gatewayCheck and logs, for the tests of waiting for the gateway.
	gatewayCheck func(context.Context) error
	logs         []string
	logMu        sync.Mutex
}

func newHarness(t *testing.T, opt Optimizer) *harness {
	return &harness{w: newWorld(t, originalDockerfile), opt: opt, cache: t.TempDir(), work: t.TempDir(), reps: 1}
}

func (h *harness) run(t *testing.T, items ...Item) []Record {
	t.Helper()
	if len(items) == 0 {
		items = []Item{testItem}
	}
	h.out.Reset()
	h.runner = &Runner{
		Source: h.w, Builder: h.w, Scanner: h.w, Smoker: h.w, Optimizer: h.opt, Versions: h.versions,
		Cache:   &Cache{Dir: h.cache},
		WorkDir: h.work, Pipeline: "W0", Repetitions: h.reps, Concurrency: 2, BuildTimeout: 50 * time.Millisecond,
		Weights: score.DefaultWeights, SizeTolerance: score.DefaultSizeTolerance,
		Model: "test-model", PromptHash: "abc123", Temperature: h.temperature, Seed: h.seed,
		Out: NewRecordWriter(&h.out), Done: h.done,
		GatewayCheck: h.gatewayCheck, GatewayCheckInterval: time.Millisecond,
		Logf: func(f string, a ...any) {
			h.logMu.Lock()
			h.logs = append(h.logs, fmt.Sprintf(f, a...))
			h.logMu.Unlock()
		},
	}
	require.NoError(t, h.runner.Run(context.Background(), items))
	recs, err := DecodeRecords(&h.out)
	require.NoError(t, err)
	return recs
}

func gateStatuses(rec Record) map[score.GateID]score.Status {
	out := map[score.GateID]score.Status{}
	for _, g := range rec.Gates {
		out[g.ID] = g.Status
	}
	return out
}

// allGates is every gate's status, with g6 for both the strict and the
// refined G6.
func allGates(g1, g2, g3, g4, g5, g6 score.Status) map[score.GateID]score.Status {
	return map[score.GateID]score.Status{
		score.G1Parse: g1, score.G2NoInvention: g2, score.G3Versions: g3,
		score.G4Build: g4, score.G5Behaviour: g5, score.G6NoNewSevere: g6, score.G6NewPackages: g6,
	}
}

const pass, fail, notChecked = score.Pass, score.Fail, score.NotChecked

func TestRun_SuccessfulAttempt(t *testing.T) {
	h := newHarness(t, &fakeOptimizer{candidate: candidate("# vulns=CVE-2:high:,CVE-3:low:\n# size=900")})
	recs := h.run(t)
	require.Len(t, recs, 1)
	rec := recs[0]

	require.Equal(t, StatusMeasured, rec.Status, rec.Error)
	require.Equal(t, allGates(pass, pass, notChecked, pass, pass, pass), gateStatuses(rec))
	require.True(t, rec.Success)

	// V_O′ = 10 + 5 + 1 = 16, V_C = 5 + 1 = 6.
	require.Equal(t, &Components{
		VOriginal: 16, VCandidate: 6, DeltaV: 10.0 / 16, DeltaS: 0.1,
		FixRate: score.FixRate{Fixable: 1, Fixed: 1},
	}, rec.Components)

	require.Equal(t, "flask-app", rec.Item)
	require.Equal(t, "W0", rec.Pipeline)
	require.Equal(t, 1, rec.Repetition)
	require.Equal(t, "debian", rec.DistroFamily)
	require.Equal(t, int64(1000), rec.Original.Size)
	require.Equal(t, map[string]int{"Critical": 1, "High": 1, "Low": 1}, rec.Original.Severities)
	require.Equal(t, int64(900), rec.Candidate.Size)
	require.Equal(t, "debian 12.8", rec.Candidate.OS)
	require.Equal(t, ptr(true), rec.Original.EOSL)
	require.Equal(t, ptr(false), rec.Candidate.EOSL)
	require.Contains(t, rec.CandidateDockerfile, "FROM python:3.12-slim")
	require.Equal(t, 1, rec.LLMRounds)
	require.Equal(t, []*dockerfile.Usage{{PromptTokens: 1500, CompletionTokens: 200}}, rec.Usage)
	require.Equal(t, []string{"generate: note"}, rec.Diagnostics)
	require.Equal(t, "test-model", rec.Model)
	require.Equal(t, "abc123", rec.PromptHash)
	require.Equal(t, "db-1", rec.TrivyDB)

	// O′ and C are built, scanned and smoke-tested, and both cleaned up.
	require.Equal(t, 2, h.w.buildCount())
	require.Equal(t, 2, h.w.smokes)
	require.Len(t, h.w.removed, 2)
}

func TestRun_CandidateIsBuiltOutsideTheContext(t *testing.T) {
	h := newHarness(t, &fakeOptimizer{candidate: candidate("# vulns=")})
	require.NoError(t, os.WriteFile(filepath.Join(h.w.src, "app", "Dockerfile.dockerignore"), []byte("*.md\n"), 0o644))
	h.run(t)

	dir := filepath.Join(h.work, "candidates", "flask-app", "w0", "1")
	written, err := os.ReadFile(filepath.Join(dir, "Dockerfile"))
	require.NoError(t, err)
	require.Contains(t, string(written), "FROM python:3.12-slim")
	ignore, err := os.ReadFile(filepath.Join(dir, "Dockerfile.dockerignore"))
	require.NoError(t, err)
	require.Equal(t, "*.md\n", string(ignore))

	entries, err := os.ReadDir(filepath.Join(h.w.src, "app"))
	require.NoError(t, err)
	require.Len(t, entries, 3, "nothing added to the build context")
}

func TestRun_GateFailures(t *testing.T) {
	cases := []struct {
		name       string
		candidate  string
		gates      map[score.GateID]score.Status
		components bool
		builds     int // O′ included
	}{
		{
			name:      "C does not parse: nothing else is checked",
			candidate: "FROM python:3.12\nCOPYY . .\n",
			gates:     allGates(fail, notChecked, notChecked, notChecked, notChecked, notChecked),
			builds:    1,
		},
		{
			name:      "C invents a source: not built",
			candidate: candidate("# vulns=") + "\nCOPY pyproject.toml .\n",
			gates:     allGates(pass, fail, notChecked, notChecked, notChecked, notChecked),
			builds:    1,
		},
		{
			name:      "C does not build",
			candidate: candidate("# FAILBUILD"),
			gates:     allGates(pass, pass, notChecked, fail, notChecked, notChecked),
			builds:    2,
		},
		{
			name:       "C fails its smoke test: still scored",
			candidate:  candidate("# vulns=\n# FAILSMOKE"),
			gates:      allGates(pass, pass, notChecked, pass, fail, pass),
			components: true,
			builds:     2,
		},
		{
			name:       "C changes the runtime contract",
			candidate:  strings.Replace(candidate("# vulns="), "EXPOSE 8000", "EXPOSE 9000", 1),
			gates:      allGates(pass, pass, notChecked, pass, fail, pass),
			components: true,
			builds:     2,
		},
		{
			name:       "C brings a new high CVE",
			candidate:  candidate("# vulns=CVE-9:high:"),
			gates:      allGates(pass, pass, notChecked, pass, pass, fail),
			components: true,
			builds:     2,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t, &fakeOptimizer{candidate: c.candidate})
			recs := h.run(t)
			require.Len(t, recs, 1)
			rec := recs[0]

			require.Equal(t, StatusMeasured, rec.Status, rec.Error)
			require.Equal(t, c.gates, gateStatuses(rec))
			require.False(t, rec.Success)
			require.Equal(t, c.components, rec.Components != nil)
			require.Equal(t, c.builds, h.w.buildCount())
			require.NotEmpty(t, rec.CandidateDockerfile)
		})
	}
}

// TestRun_RefinedG6: a new high finding in a package O′ already had fails
// the strict G6 only; success follows the refined one, and the strict
// outcome stays in the record.
func TestRun_RefinedG6(t *testing.T) {
	h := newHarness(t, &fakeOptimizer{candidate: candidate("# vulns=CVE-9:high:\n# size=900")})
	writeOriginal(h, originalDockerfile+"# pkgs=pkg-CVE-9@\n")
	recs := h.run(t)
	require.Len(t, recs, 1)
	rec := recs[0]
	require.Equal(t, StatusMeasured, rec.Status, rec.Error)
	statuses := gateStatuses(rec)
	require.Equal(t, fail, statuses[score.G6NoNewSevere])
	require.Equal(t, pass, statuses[score.G6NewPackages])
	require.True(t, rec.Success)
	require.False(t, score.StrictSuccess(rec.Gates, rec.Components.DeltaV, rec.Components.DeltaS, score.DefaultSizeTolerance))
}

// TestRun_PassesTheBuildTarget: the optimizer learns which stage the item
// builds, for verify to hold the candidate to it.
func TestRun_PassesTheBuildTarget(t *testing.T) {
	opt := &fakeOptimizer{candidate: candidate("# vulns=")}
	it := testItem
	it.Target = "builder"
	newHarness(t, opt).run(t, it)
	require.Equal(t, []string{"builder"}, opt.targets)
}

// TestRun_UnsetWorkdirIsRoot: an O′ whose config sets no working directory
// runs in "/", so a C whose new base sets "/" keeps its contract.
func TestRun_UnsetWorkdirIsRoot(t *testing.T) {
	h := newHarness(t, &fakeOptimizer{candidate: strings.Replace(candidate("# vulns="), "WORKDIR /app", "WORKDIR /", 1)})
	writeOriginal(h, strings.Replace(originalDockerfile, "WORKDIR /app\n", "", 1))
	recs := h.run(t)
	require.Len(t, recs, 1)
	require.Equal(t, StatusMeasured, recs[0].Status, recs[0].Error)
	require.Equal(t, pass, gateStatuses(recs[0])[score.G5Behaviour])
}

func TestRun_OptimizerFailure(t *testing.T) {
	h := newHarness(t, &fakeOptimizer{err: errors.New("llm gateway returned 500")})
	recs := h.run(t)
	require.Len(t, recs, 1)
	require.Equal(t, StatusOptimizerFailed, recs[0].Status)
	require.Equal(t, "llm gateway returned 500", recs[0].Error)
	require.False(t, recs[0].Success)
	require.Empty(t, recs[0].Gates)
	require.Equal(t, 1, h.w.buildCount(), "only O′")
}

func TestRun_BaselineProblems(t *testing.T) {
	cases := []struct {
		name       string
		setup      func(h *harness)
		wantStatus string
		wantErr    string
	}{
		{"checkout fails: the harness's problem", func(h *harness) {
			h.w.checkoutFn = func(string) error { return errors.New("repository not found") }
		}, StatusInfraError, "checkout: repository not found"},
		{"O′ does not build: the item is broken", func(h *harness) {
			writeOriginal(h, originalDockerfile+"# FAILBUILD\n")
		}, StatusItemInvalid, "O′: build: RUN failed"},
		{"O′ build killed by the machine: retried later", func(h *harness) {
			writeOriginal(h, originalDockerfile+"# OOMBUILD\n")
		}, StatusInfraError, "O′: build: failed to receive status: rpc error: code = Unavailable"},
		{"O′ fails its own smoke test: the item is broken", func(h *harness) {
			writeOriginal(h, originalDockerfile+"# FAILSMOKE\n")
		}, StatusItemInvalid, "O′ fails its own smoke test"},
		{"the original does not parse: the item is broken", func(h *harness) {
			writeOriginal(h, "FROM\n")
		}, StatusItemInvalid, "original Dockerfile does not parse"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			opt := &fakeOptimizer{candidate: candidate("# vulns=")}
			h := newHarness(t, opt)
			h.reps = 2
			c.setup(h)

			recs := h.run(t)
			require.Len(t, recs, 2, "one record per pending repetition")
			for _, rec := range recs {
				require.Equal(t, c.wantStatus, rec.Status)
				require.Contains(t, rec.Error, c.wantErr)
			}
			require.Zero(t, opt.calls, "the pipeline is not run without a valid O′")
		})
	}
}

// A candidate build the machine broke (BuildKit OOM-killed) is not the
// pipeline's G4 failure: it is retried.
func TestRun_CandidateBuildKilledByTheMachine(t *testing.T) {
	h := newHarness(t, &fakeOptimizer{candidate: candidate("# OOMBUILD")})
	recs := h.run(t)
	require.Len(t, recs, 1)
	require.Equal(t, StatusInfraError, recs[0].Status)
	require.Contains(t, recs[0].Error, "build candidate:")
	require.Empty(t, recs[0].Gates)
	require.False(t, recs[0].final(), "retried by a resumed run")
}

func TestRun_ResumeSkipsInvalidItems(t *testing.T) {
	opt := &fakeOptimizer{candidate: candidate("# vulns=")}
	h := newHarness(t, opt)
	h.done = []Record{{Item: "flask-app", Pipeline: "W0", Repetition: 1, Status: StatusItemInvalid}}
	checkouts := h.w.checkouts
	require.Empty(t, h.run(t))
	require.Equal(t, checkouts, h.w.checkouts, "an invalid item is not even checked out again")
}

func TestMachineFailure(t *testing.T) {
	require.True(t, machineFailure(errors.New("ERROR: failed to build: failed to receive status: rpc error: code = Unavailable desc = error reading from server: EOF")))
	require.True(t, machineFailure(errors.New("toomanyrequests: You have reached your pull rate limit")))
	require.True(t, machineFailure(errors.New("failed to resolve source metadata for docker.io/library/php:8.0.9-apache: unexpected status from HEAD request to https://registry-1.docker.io/v2/library/php/manifests/8.0.9-apache: 429 Too Many Requests")))
	require.False(t, machineFailure(errors.New(`process "/bin/sh -c curl -fsSL https://gone.example/x" did not complete successfully: exit code: 6`)))
	require.False(t, machineFailure(errors.New("build took longer than 10m0s")))
	require.False(t, machineFailure(nil))
}

func writeOriginal(h *harness, content string) {
	require.NoError(h.w.t, os.WriteFile(filepath.Join(h.w.src, "app", "Dockerfile"), []byte(content), 0o644))
}

func TestRun_CachesBaselineAndScans(t *testing.T) {
	h := newHarness(t, NoopOptimizer{})
	h.reps = 3
	recs := h.run(t)
	require.Len(t, recs, 3)

	// O′ is built once; each no-op candidate is built, but has O′'s digest,
	// so it is never scanned again.
	require.Equal(t, 4, h.w.buildCount())
	require.Equal(t, 1, h.w.scanCount())

	// A second run of another configuration reuses O′ from the cache.
	h.runner.Pipeline = "W0+W1"
	h.out.Reset()
	require.NoError(t, h.runner.Run(context.Background(), []Item{testItem}))
	require.Equal(t, 4+3, h.w.buildCount(), "no O′ rebuild")
	require.Equal(t, 1, h.w.scanCount())

	// A new Trivy database invalidates both caches.
	h.w.dbVersion = "db-2"
	h.runner.Pipeline = "W0+W1+W2"
	require.NoError(t, h.runner.Run(context.Background(), []Item{testItem}))
	require.Equal(t, 4+3+4, h.w.buildCount())
	require.Equal(t, 2, h.w.scanCount())
}

// TestRun_NoopMeasuresNoDifference is the unit-level version of the
// no-op sanity check: with C = O every gate passes, ΔV = 0 and ΔS = 0, and
// with no improvement the attempt is not a success.
func TestRun_NoopMeasuresNoDifference(t *testing.T) {
	h := newHarness(t, NoopOptimizer{})
	recs := h.run(t)
	require.Len(t, recs, 1)
	rec := recs[0]

	require.Equal(t, allGates(pass, pass, notChecked, pass, pass, pass), gateStatuses(rec))
	require.Zero(t, rec.Components.DeltaV)
	require.Zero(t, rec.Components.DeltaS)
	require.Equal(t, score.FixRate{Fixable: 1, Fixed: 0}, rec.Components.FixRate)
	require.False(t, rec.Success)
	require.Equal(t, rec.Original.Digest, rec.Candidate.Digest)
}

func TestRun_Resume(t *testing.T) {
	opt := &fakeOptimizer{candidate: candidate("# vulns=")}
	h := newHarness(t, opt)
	h.reps = 3
	h.done = []Record{
		{Item: "flask-app", Pipeline: "W0", Repetition: 1, Status: StatusMeasured},
		{Item: "flask-app", Pipeline: "W0", Repetition: 2, Status: StatusInfraError},
		{Item: "flask-app", Pipeline: "other", Repetition: 3, Status: StatusMeasured},
	}

	recs := h.run(t)
	var reps []int
	for _, r := range recs {
		reps = append(reps, r.Repetition)
	}
	require.Equal(t, []int{2, 3}, reps, "measured attempts are skipped, infra errors retried, other pipelines ignored")
	require.Equal(t, 2, opt.calls)

	// Everything settled: nothing runs, not even the checkout.
	h.done = append(h.done, recs...)
	checkouts := h.w.checkouts
	require.Empty(t, h.run(t))
	require.Equal(t, checkouts, h.w.checkouts)
}

func TestRun_ManyItemsConcurrently(t *testing.T) {
	h := newHarness(t, NoopOptimizer{})
	h.reps = 2
	var items []Item
	for _, id := range []string{"a", "b", "c", "d", "e"} {
		it := testItem
		it.ID = id
		items = append(items, it)
	}
	recs := h.run(t, items...)
	require.Len(t, recs, 10)
	seen := map[attemptKey]bool{}
	for _, r := range recs {
		seen[r.key()] = true
	}
	require.Len(t, seen, 10)
}

func TestRun_RequiresRepetitions(t *testing.T) {
	r := &Runner{Repetitions: 0}
	require.Error(t, r.Run(context.Background(), nil))
}

func TestSanitizeTag(t *testing.T) {
	require.Equal(t, "w0-w1", sanitizeTag("W0+W1"))
	require.Equal(t, "generate-verify", sanitizeTag("generate,verify"))
}

func TestRun_BuildTimeout(t *testing.T) {
	h := newHarness(t, &fakeOptimizer{candidate: candidate("# SLOWBUILD")})
	h.reps = 1
	recs := h.run(t)
	require.Equal(t, StatusMeasured, recs[0].Status)
	require.Equal(t, fail, gateStatuses(recs[0])[score.G4Build])
	require.Contains(t, recs[0].Gates[3].Reason, "took longer than")

	// A slow O′ makes the item unusable rather than failing the pipeline.
	slow := newHarness(t, NoopOptimizer{})
	writeOriginal(slow, originalDockerfile+"# SLOWBUILD\n")
	recs = slow.run(t)
	require.Equal(t, StatusItemInvalid, recs[0].Status)
	require.Contains(t, recs[0].Error, "took longer than 50ms")
}

func TestRun_MaxOriginalAge(t *testing.T) {
	h := newHarness(t, NoopOptimizer{})
	clock := time.Date(2026, 10, 16, 9, 0, 0, 0, time.UTC)
	run := func() {
		t.Helper()
		h.done = nil
		h.out.Reset()
		h.runner = &Runner{
			Source: h.w, Builder: h.w, Scanner: h.w, Smoker: h.w, Optimizer: h.opt,
			Cache: &Cache{Dir: h.cache}, WorkDir: h.work, Pipeline: "W0", Repetitions: 1,
			Weights: score.DefaultWeights, SizeTolerance: score.DefaultSizeTolerance,
			MaxOriginalAge: 12 * time.Hour, Out: NewRecordWriter(&h.out),
			now: func() time.Time { return clock },
		}
		require.NoError(t, h.runner.Run(context.Background(), []Item{testItem}))
	}

	run()
	require.Equal(t, 2, h.w.buildCount(), "O′ and C")

	clock = clock.Add(3 * time.Hour) // a resume, or the next pipeline of the session
	run()
	require.Equal(t, 3, h.w.buildCount(), "O′ reused")

	clock = clock.Add(2 * 24 * time.Hour) // a session days later
	run()
	require.Equal(t, 5, h.w.buildCount(), "O′ rebuilt")
}

func TestRun_SavesTheScansItRefersTo(t *testing.T) {
	h := newHarness(t, &fakeOptimizer{candidate: candidate("# vulns=CVE-2:high:")})
	h.reps = 2
	scans := filepath.Join(t.TempDir(), "w0-scans")

	run := func() []Record {
		h.out.Reset()
		h.runner = &Runner{
			Source: h.w, Builder: h.w, Scanner: h.w, Smoker: h.w, Optimizer: h.opt,
			Cache: &Cache{Dir: h.cache}, WorkDir: h.work, ScanDir: scans, Pipeline: "W0", Repetitions: h.reps,
			Weights: score.DefaultWeights, SizeTolerance: score.DefaultSizeTolerance, Out: NewRecordWriter(&h.out),
		}
		require.NoError(t, h.runner.Run(context.Background(), []Item{testItem}))
		recs, err := DecodeRecords(&h.out)
		require.NoError(t, err)
		return recs
	}
	recs := run()
	require.Len(t, recs, 2)

	for _, digest := range []string{recs[0].Original.Digest, recs[0].Candidate.Digest} {
		data, err := os.ReadFile(filepath.Join(scans, strings.ReplaceAll(digest, ":", "-")+".json"))
		require.NoError(t, err, digest)
		require.Contains(t, string(data), "CVE-")
		var saved ScanOutput
		require.NoError(t, json.Unmarshal(data, &saved))
		require.True(t, saved.PackagesListed, "saved with every package")
		require.NotEmpty(t, saved.Packages)
	}
	entries, err := os.ReadDir(scans)
	require.NoError(t, err)
	require.Len(t, entries, 2, "one file per image, no temporary files left")

	// O′ from the cache in a later run is saved too.
	scans = filepath.Join(t.TempDir(), "w0+w1-scans")
	h.done = nil
	run()
	_, err = os.Stat(filepath.Join(scans, strings.ReplaceAll(recs[0].Original.Digest, ":", "-")+".json"))
	require.NoError(t, err)
}

func ptr[T any](v T) *T { return &v }

// TestRun_RebuildsBaselineCachedWithoutEOSL: an O′ cached before the
// end-of-life flag was recorded would read as supported; it is rebuilt.
func TestRun_RebuildsBaselineCachedWithoutEOSL(t *testing.T) {
	h := newHarness(t, NoopOptimizer{})
	h.run(t)
	require.Equal(t, 2, h.w.buildCount())

	key := baselineKey(testItem, "db-1")
	var b baseline
	ok, err := h.runner.Cache.get("baseline", key, &b)
	require.NoError(t, err)
	require.True(t, ok)
	b.Image.EOSL = nil
	require.NoError(t, h.runner.Cache.put("baseline", key, b))

	h.runner.Pipeline = "other"
	require.NoError(t, h.runner.Run(context.Background(), []Item{testItem}))
	require.Equal(t, 4, h.w.buildCount(), "O′ rebuilt")
}

// TestRun_RedoesWhatWasCachedWithoutPackages: an O′ or a scan cached before
// the package lists were recorded cannot decide the refined G6; O′ is
// rebuilt and the scan redone.
func TestRun_RedoesWhatWasCachedWithoutPackages(t *testing.T) {
	h := newHarness(t, NoopOptimizer{})
	h.run(t)
	require.Equal(t, 2, h.w.buildCount())

	key := baselineKey(testItem, "db-1")
	var b baseline
	ok, err := h.runner.Cache.get("baseline", key, &b)
	require.NoError(t, err)
	require.True(t, ok)
	require.True(t, b.PackagesListed)
	b.Packages, b.PackagesListed = nil, false
	require.NoError(t, h.runner.Cache.put("baseline", key, b))

	h.runner.Pipeline = "other"
	require.NoError(t, h.runner.Run(context.Background(), []Item{testItem}))
	require.Equal(t, 4, h.w.buildCount(), "O′ rebuilt")

	// A cached scan without packages is scanned again.
	img := Image{Digest: "sha256:cached"}
	require.NoError(t, h.runner.Cache.put("scan", scanKey(img.Digest, "db-1"), ScanOutput{OS: "debian 12.8", EOSL: ptr(false)}))
	before := h.w.scans[img.Digest]
	out, err := h.runner.scan(context.Background(), img, "db-1")
	require.NoError(t, err)
	require.True(t, out.PackagesListed)
	require.Equal(t, before+1, h.w.scans[img.Digest])
}

// stubVersions fails every candidate pinning python:3.12-slim.
type stubVersions struct{ calls int }

func (s *stubVersions) Existence(_ context.Context, in verify.Input) verify.Result {
	s.calls++
	if strings.Contains(in.Candidate, "FROM python:3.12-slim\n") {
		return verify.Result{Findings: []verify.Finding{{Check: verify.CheckBaseTag, Severity: verify.Fail, Message: "the base image python:3.12-slim does not exist"}}}
	}
	return verify.Result{Skipped: map[string]string{verify.CheckAptVersion: "release unknown"}}
}

// TestRun_G3FailsButCIsStillMeasured: a G3 failure fails the attempt, but C
// is still built, smoke-tested and scanned, so G3's false failures stay
// visible and every component is recorded.
func TestRun_G3FailsButCIsStillMeasured(t *testing.T) {
	h := newHarness(t, &fakeOptimizer{candidate: candidate("# vulns=CVE-2:high:,CVE-3:low:\n# size=900")})
	versions := &stubVersions{}
	h.versions = versions
	recs := h.run(t)
	rec := recs[0]

	require.Equal(t, 1, versions.calls)
	require.Equal(t, allGates(pass, pass, fail, pass, pass, pass), gateStatuses(rec))
	require.Contains(t, rec.Gates[2].Reason, "python:3.12-slim does not exist")
	require.False(t, rec.Success, "a G3 failure fails the attempt")
	require.NotNil(t, rec.Components, "C was measured anyway")
	require.Equal(t, 2, h.w.buildCount())

	// A clean candidate passes and records what was skipped.
	h2 := newHarness(t, NoopOptimizer{})
	h2.versions = &stubVersions{}
	rec = h2.run(t)[0]
	require.Equal(t, score.Gate{ID: score.G3Versions, Status: pass, Reason: "skipped: apt_version_exists: release unknown"}, rec.Gates[2])
}

// repetitionOptimizer records the repetition each call was made for.
type repetitionOptimizer struct {
	mu   sync.Mutex
	reps []int
}

func (o *repetitionOptimizer) Optimize(_ context.Context, in OptimizeInput) (OptimizeOutput, error) {
	o.mu.Lock()
	o.reps = append(o.reps, in.Repetition)
	o.mu.Unlock()
	return OptimizeOutput{Candidate: in.Dockerfile}, nil
}

// TestRun_SamplingPerRepetition: the optimizer learns each attempt's
// repetition (the pipeline adds it to the base seed), and every record
// carries the temperature and that attempt's seed.
func TestRun_SamplingPerRepetition(t *testing.T) {
	opt := &repetitionOptimizer{}
	h := newHarness(t, opt)
	h.reps = 3
	temp, seed := 0.7, int64(100)
	h.temperature, h.seed = &temp, &seed
	recs := h.run(t)

	sort.Ints(opt.reps)
	require.Equal(t, []int{1, 2, 3}, opt.reps)
	seeds := map[int]int64{}
	for _, r := range recs {
		require.Equal(t, 0.7, *r.Temperature)
		seeds[r.Repetition] = *r.Seed
	}
	require.Equal(t, map[int]int64{1: 101, 2: 102, 3: 103}, seeds)

	h2 := newHarness(t, NoopOptimizer{})
	rec := h2.run(t)[0]
	require.Nil(t, rec.Temperature, "unset: not recorded")
	require.Nil(t, rec.Seed)
}

// outageOptimizer reports that the gateway could not be reached, either as
// the error or as a repair call the pipeline absorbed.
type outageOptimizer struct{ absorbed bool }

func (o outageOptimizer) Optimize(context.Context, OptimizeInput) (OptimizeOutput, error) {
	if o.absorbed {
		return OptimizeOutput{Candidate: "FROM python:3.12-slim\n", GatewayUnreachable: true}, nil
	}
	return OptimizeOutput{GatewayUnreachable: true}, &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("i/o timeout")}
}

// TestRun_GatewayUnreachableIsInfraError: an attempt whose LLM call never
// reached the gateway is a harness error, retried on resume, not a pipeline
// failure.
func TestRun_GatewayUnreachableIsInfraError(t *testing.T) {
	for _, absorbed := range []bool{false, true} {
		h := newHarness(t, outageOptimizer{absorbed: absorbed})
		rec := h.run(t)[0]
		require.Equal(t, StatusInfraError, rec.Status, "absorbed=%v", absorbed)
		require.Contains(t, rec.Error, "LLM gateway unreachable")
		require.False(t, rec.final(), "retried on resume")
		require.Empty(t, rec.Gates, "nothing was measured")
	}
}

// stagingOptimizer builds each of its candidates through the attempt's
// builder, as a build stage does, and returns the last.
type stagingOptimizer struct {
	candidates  []string
	unavailable bool
	got         []error
}

func (s *stagingOptimizer) Optimize(ctx context.Context, in OptimizeInput) (OptimizeOutput, error) {
	var rounds []pipeline.BuildRound
	for i, c := range s.candidates {
		err := in.Builder.Build(ctx, c)
		s.got = append(s.got, err)
		rounds = append(rounds, pipeline.BuildRound{Round: i, Tried: true, Built: err == nil, DurationMS: 5})
	}
	return OptimizeOutput{Candidate: s.candidates[len(s.candidates)-1], LLMRounds: len(s.candidates),
		BuildRounds: rounds, BuilderUnavailable: s.unavailable}, nil
}

// The build stage builds with placeholders for the project's files, and
// the attempt then builds C for real.
func TestRun_TheBuildStageBuildsWithPlaceholders(t *testing.T) {
	fails, builds := candidate("# FAILBUILD"), candidate("# vulns=CVE-3:low:\n# size=900")
	opt := &stagingOptimizer{candidates: []string{fails, builds}}
	h := newHarness(t, opt)
	recs := h.run(t)
	require.Len(t, recs, 1)
	rec := recs[0]

	require.Equal(t, 4, h.w.buildCount(), "O′, the stage's two builds, and C")
	var failed *pipeline.BuildFailed
	require.ErrorAs(t, opt.got[0], &failed)
	require.Contains(t, failed.Log, "ERROR: no matching distribution")
	require.NoError(t, opt.got[1])

	// The stage's contexts: placeholders, an empty file for each copied
	// source, and no .dockerignore beside the Dockerfile.
	round := filepath.Join(h.work, "candidates", testItem.ID, "w0", "1", "build-1")
	require.Equal(t, filepath.Join(round, "context"), h.w.contexts[2])
	info, err := os.Stat(filepath.Join(round, "context", "requirements.txt"))
	require.NoError(t, err)
	require.Zero(t, info.Size(), "a placeholder")
	require.NoFileExists(t, filepath.Join(round, "Dockerfile.dockerignore"))
	// C is built from the real context.
	require.Equal(t, filepath.Join(h.w.src, testItem.Context), h.w.contexts[3])

	// The failed build's whole log is kept; the stage's image is removed.
	log, err := os.ReadFile(filepath.Join(h.work, "candidates", testItem.ID, "w0", "1", "build-0", "build.log"))
	require.NoError(t, err)
	require.Equal(t, failed.Log, string(log))
	require.Contains(t, h.w.removed, "sleeko-eval/flask-app:c-w0-1-b1")

	require.Equal(t, pass, gateStatuses(rec)[score.G4Build])
	require.True(t, rec.Success)
	require.Len(t, rec.BuildRounds, 2)
	require.Equal(t, int64(10), rec.BuildMS)
}

// G4 is C's real build, whatever the placeholder build said.
func TestRun_G4IsTheRealBuild(t *testing.T) {
	opt := &stagingOptimizer{candidates: []string{candidate("# FAILBUILD")}}
	h := newHarness(t, opt)
	rec := h.run(t)[0]
	require.Equal(t, 3, h.w.buildCount(), "O′, the stage's build and C")
	g4 := rec.Gates[3]
	require.Equal(t, score.G4Build, g4.ID)
	require.Equal(t, fail, g4.Status)
	require.Equal(t, "RUN failed: exit code 1", g4.Reason)
}

func TestRun_TheBuildStageCannotTell(t *testing.T) {
	// The machine broke the stage's build: neither the candidate's failure
	// nor a log, and the attempt is retried on resume.
	opt := &stagingOptimizer{candidates: []string{candidate("# OOMBUILD")}, unavailable: true}
	h := newHarness(t, opt)
	rec := h.run(t)[0]
	var failed *pipeline.BuildFailed
	require.False(t, errors.As(opt.got[0], &failed))
	require.Equal(t, StatusInfraError, rec.Status)
	require.Equal(t, "build stage: the build could not tell", rec.Error)
	require.Empty(t, rec.Gates)

	// A build over the limit is the candidate's failure, without a log.
	opt = &stagingOptimizer{candidates: []string{candidate("# SLOWBUILD")}}
	h = newHarness(t, opt)
	rec = h.run(t)[0]
	require.ErrorAs(t, opt.got[0], &failed)
	require.Empty(t, failed.Log)
	require.Equal(t, "the candidate does not build: build took longer than 50ms", failed.Error())
	require.Equal(t, fail, gateStatuses(rec)[score.G4Build])
}

// The real pipeline's build stage builds the candidate finished, as the
// pipeline returns it (here with the note on a removed secret), and the
// attempt builds that very candidate for real.
func TestRun_ThePipelinesBuildStage(t *testing.T) {
	original := strings.Replace(originalDockerfile, "WORKDIR /app", "ENV API_TOKEN=s3cr3t-value-123\nWORKDIR /app", 1)
	fails := strings.Replace(candidate("# FAILBUILD"), "WORKDIR /app", "ENV API_TOKEN=__REDACTED__\nWORKDIR /app", 1)
	builds := strings.Replace(candidate("# vulns=CVE-3:low:\n# size=900"), "WORKDIR /app", "ENV API_TOKEN=__REDACTED__\nWORKDIR /app", 1)
	replies := []string{fails, builds}
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		reply := replies[0]
		replies = replies[1:]
		mu.Unlock()
		payload, _ := json.Marshal(map[string]any{"choices": []map[string]any{{"delta": map[string]string{"content": reply}}}})
		fmt.Fprintf(w, "data: %s\ndata: [DONE]\n", payload)
	}))
	t.Cleanup(srv.Close)
	p, err := pipeline.New([]string{pipeline.GenerateStageName, pipeline.BuildStageName}, pipeline.Deps{
		LLM:    pipeline.LLM{APIBaseURL: srv.URL, APIKey: "k", Model: "m", Prompt: "optimize:\n"},
		Builds: true, MaxBuildRounds: pipeline.DefaultMaxBuildRounds,
	})
	require.NoError(t, err)

	h := &harness{w: newWorld(t, original), opt: &PipelineOptimizer{Pipeline: p}, cache: t.TempDir(), work: t.TempDir(), reps: 1}
	rec := h.run(t)[0]
	require.Equal(t, StatusMeasured, rec.Status, rec.Error)
	require.Equal(t, 4, h.w.buildCount(), "O′, the stage's two builds, and C")
	require.NotEqual(t, builds, rec.CandidateDockerfile, "finished: it carries the note")
	require.Equal(t, rec.CandidateDockerfile, h.w.builds[2], "the stage built it finished")
	require.Equal(t, rec.CandidateDockerfile, h.w.builds[3], "and C is that candidate")
	require.Len(t, rec.BuildRounds, 2)
	require.Contains(t, rec.BuildRounds[0].Excerpt, "ERROR: no matching distribution")
	require.True(t, rec.BuildRounds[1].Built)
	require.Equal(t, pass, gateStatuses(rec)[score.G4Build])
}

// proxyOutageOptimizer is a pipeline whose repair call hit the gateway's proxy
// failing, which it absorbed.
type proxyOutageOptimizer struct{}

func (proxyOutageOptimizer) Optimize(context.Context, OptimizeInput) (OptimizeOutput, error) {
	return OptimizeOutput{Candidate: candidate("# vulns="), LLMRounds: 2, GatewayUnreachable: true,
		GatewayError: "llm gateway returned 502 Bad Gateway: <html>"}, nil
}

func TestRun_AGatewayOutageIsRetriedAndNamed(t *testing.T) {
	h := newHarness(t, proxyOutageOptimizer{})
	rec := h.run(t)[0]
	require.Equal(t, StatusInfraError, rec.Status)
	require.Equal(t, "LLM gateway unreachable: llm gateway returned 502 Bad Gateway: <html>", rec.Error)
	require.Equal(t, 1, h.w.buildCount(), "C is not built")
}

// flakyGatewayOptimizer finds the gateway unreachable on its first call,
// as when the VPN session expires, and works afterwards.
type flakyGatewayOptimizer struct {
	mu    sync.Mutex
	calls int
}

func (f *flakyGatewayOptimizer) Optimize(context.Context, OptimizeInput) (OptimizeOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.calls == 1 {
		return OptimizeOutput{GatewayUnreachable: true}, &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("no route to host")}
	}
	return OptimizeOutput{Candidate: candidate("# vulns=CVE-3:low:\n# size=900"), LLMRounds: 1}, nil
}

// An attempt the gateway could not be reached for makes the next ones wait
// until it answers again, checked by one goroutine; then the run goes on.
func TestRun_WaitsForTheGateway(t *testing.T) {
	var mu sync.Mutex
	checks := 0
	h := newHarness(t, &flakyGatewayOptimizer{})
	h.reps = 3
	h.gatewayCheck = func(context.Context) error {
		mu.Lock()
		defer mu.Unlock()
		checks++
		if checks < 3 {
			return errors.New("dial tcp: no route to host")
		}
		return nil
	}
	recs := h.run(t)
	require.Len(t, recs, 3)
	require.Equal(t, StatusInfraError, recs[0].Status)
	require.Equal(t, "LLM gateway unreachable: dial tcp: no route to host", recs[0].Error)
	require.Equal(t, StatusMeasured, recs[1].Status)
	require.Equal(t, StatusMeasured, recs[2].Status)
	require.Equal(t, 3, checks, "checked until it answered, then not again")
	logs := strings.Join(h.logs, "\n")
	require.Contains(t, logs, "LLM gateway unreachable: no new attempt until it answers (checking every 1ms)")
	require.Contains(t, logs, "LLM gateway answers again after")
}

// Without a check (a pipeline without a model), nothing waits.
func TestRun_NoGatewayCheckNoWait(t *testing.T) {
	h := newHarness(t, &flakyGatewayOptimizer{})
	h.reps = 2
	recs := h.run(t)
	require.Equal(t, StatusInfraError, recs[0].Status)
	require.Equal(t, StatusMeasured, recs[1].Status)
}

// A run cancelled while it waits stops: the attempts not started are left
// for the resume.
func TestRun_CancelledWhileWaitingForTheGateway(t *testing.T) {
	h := newHarness(t, &flakyGatewayOptimizer{})
	ctx, cancel := context.WithCancel(context.Background())
	var out bytes.Buffer
	r := &Runner{
		Source: h.w, Builder: h.w, Scanner: h.w, Smoker: h.w, Optimizer: h.opt,
		Cache: &Cache{Dir: h.cache}, WorkDir: h.work, Pipeline: "W0", Repetitions: 3, Concurrency: 1,
		Weights: score.DefaultWeights, SizeTolerance: score.DefaultSizeTolerance,
		Out: NewRecordWriter(&out),
		GatewayCheck: func(context.Context) error {
			cancel() // the user stops the run while the gateway is down
			return errors.New("dial tcp: no route to host")
		},
		GatewayCheckInterval: time.Hour,
	}
	err := r.Run(ctx, []Item{testItem})
	require.ErrorIs(t, err, context.Canceled)
	recs, err := DecodeRecords(&out)
	require.NoError(t, err)
	require.Len(t, recs, 1, "only the attempt that found the gateway down")
}

// With items in parallel, one goroutine checks; every item waits for it.
func TestRun_OneGatewayCheckForAllItems(t *testing.T) {
	var mu sync.Mutex
	checks := 0
	opt := &flakyGatewayOptimizer{}
	h := newHarness(t, opt)
	h.reps = 2
	h.gatewayCheck = func(context.Context) error {
		mu.Lock()
		defer mu.Unlock()
		checks++
		if checks < 5 {
			return errors.New("dial tcp: no route to host")
		}
		return nil
	}
	other := testItem
	other.ID = "flask-app-2"
	recs := h.run(t, testItem, other)
	require.Len(t, recs, 4)
	require.Equal(t, 5, checks, "a single checker, not one per item")
	infra := 0
	for _, rec := range recs {
		if rec.Status == StatusInfraError {
			infra++
		}
	}
	require.Equal(t, 1, infra)
}
