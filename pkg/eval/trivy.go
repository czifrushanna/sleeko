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
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/czifrushanna/sleeko/pkg/score"
)

// DefaultTrivyImage pins the Trivy version: O′ and C must be scanned by the
// same one.
const DefaultTrivyImage = "aquasec/trivy:0.75.0"

// TrivyScanner scans image archives with Trivy, either the trivy binary or
// Trivy's container image. The vulnerability database lives in CacheDir and
// is never updated during a run (--skip-db-update), so every scan in a run
// uses the same one; download it beforehand with DownloadDB.
type TrivyScanner struct {
	// CacheDir holds Trivy's databases. Must be an absolute path.
	CacheDir string
	// Image runs Trivy in Docker from this image; empty uses the trivy
	// binary on PATH.
	Image string

	exec execFunc
}

const (
	containerCache = "/trivy-cache"
	containerInput = "/input"
)

// command builds the invocation. In container mode the cache and the
// archive's directory are mounted, and paths are rewritten to the mounts.
func (t *TrivyScanner) command(archive string, args ...string) (string, []string) {
	cache := t.CacheDir
	if t.Image == "" {
		if archive != "" {
			args = append(args, "--input", archive)
		}
		return "trivy", append(args, "--cache-dir", cache)
	}

	docker := []string{"run", "--rm", "-v", cache + ":" + containerCache}
	if archive != "" {
		docker = append(docker, "-v", filepath.Dir(archive)+":"+containerInput+":ro")
		args = append(args, "--input", containerInput+"/"+filepath.Base(archive))
	}
	docker = append(docker, t.Image)
	return "docker", append(append(docker, args...), "--cache-dir", containerCache)
}

// cacheLocks serializes this process's Trivy runs that share a cache
// directory, one channel of capacity 1 per directory. Trivy holds its
// cache's lock for a whole run, so two runs on one cache never overlap
// anyway; but the second waits for the lock only briefly, then fails ("cache
// may be in use by another process"), which a long scan outlasts. Queued
// here, it waits instead.
var cacheLocks sync.Map

func cacheLock(dir string) chan struct{} {
	l, _ := cacheLocks.LoadOrStore(dir, make(chan struct{}, 1))
	return l.(chan struct{})
}

// cacheRetryDelays are the waits before running Trivy again when another
// process holds its cache (another sleeko-eval on the same work directory).
var cacheRetryDelays = []time.Duration{15 * time.Second, 30 * time.Second, time.Minute, 2 * time.Minute}

// cacheInUse reports whether Trivy failed because another process holds its
// cache's lock.
func cacheInUse(res execResult, err error) bool {
	return err == nil && res.ExitCode != 0 &&
		strings.Contains(string(res.Stderr)+string(res.Stdout), "cache may be in use by another process")
}

func (t *TrivyScanner) run(ctx context.Context, what, archive string, args ...string) (execResult, error) {
	if !filepath.IsAbs(t.CacheDir) {
		return execResult{}, fmt.Errorf("trivy cache dir %q must be absolute", t.CacheDir)
	}
	run := t.exec
	if run == nil {
		run = runCommand
	}
	lock := cacheLock(t.CacheDir)
	select {
	case lock <- struct{}{}:
	case <-ctx.Done():
		return execResult{}, fmt.Errorf("%s: %w", what, ctx.Err())
	}
	defer func() { <-lock }()

	name, full := t.command(archive, args...)
	for attempt := 0; ; attempt++ {
		res, err := run(ctx, "", name, full...)
		if attempt == len(cacheRetryDelays) || !cacheInUse(res, err) {
			return mustSucceed(res, err, what)
		}
		select {
		case <-time.After(cacheRetryDelays[attempt]):
		case <-ctx.Done():
			return res, fmt.Errorf("%s: %w", what, ctx.Err())
		}
	}
}

// DownloadDB downloads the vulnerability and Java databases into CacheDir.
func (t *TrivyScanner) DownloadDB(ctx context.Context) error {
	if _, err := t.run(ctx, "download vulnerability db", "", "image", "--download-db-only", "--quiet"); err != nil {
		return err
	}
	_, err := t.run(ctx, "download java db", "", "image", "--download-java-db-only", "--quiet")
	return err
}

// DBVersion is the database's UpdatedAt timestamp, which identifies it.
func (t *TrivyScanner) DBVersion(ctx context.Context) (string, error) {
	res, err := t.run(ctx, "trivy version", "", "version", "--format", "json")
	if err != nil {
		return "", err
	}
	var v struct {
		Version         string `json:"Version"`
		VulnerabilityDB *struct {
			UpdatedAt string `json:"UpdatedAt"`
		} `json:"VulnerabilityDB"`
	}
	if err := json.Unmarshal(res.Stdout, &v); err != nil {
		return "", fmt.Errorf("trivy version output: %w", err)
	}
	if v.VulnerabilityDB == nil || v.VulnerabilityDB.UpdatedAt == "" {
		return "", errors.New("no vulnerability database in the cache; run `sleeko-eval db` first")
	}
	return "trivy " + v.Version + " db " + v.VulnerabilityDB.UpdatedAt, nil
}

// Scan scans the image archive for vulnerabilities, and lists every package
// in it.
func (t *TrivyScanner) Scan(ctx context.Context, img Image) (ScanOutput, error) {
	res, err := t.run(ctx, "trivy scan", img.Archive,
		"image", "--quiet", "--format", "json", "--scanners", "vuln", "--list-all-pkgs",
		"--skip-db-update", "--skip-java-db-update")
	if err != nil {
		return ScanOutput{}, err
	}
	out, err := parseScan(res.Stdout)
	if err != nil {
		return ScanOutput{}, err
	}
	if out.Packages, err = score.ParseTrivyPackages(res.Stdout); err != nil {
		return ScanOutput{}, err
	}
	out.PackagesListed = true
	return out, nil
}

// parseScan reads the findings, the distribution and its end-of-life flag
// from a Trivy JSON report.
func parseScan(stdout []byte) (ScanOutput, error) {
	result, err := score.ParseTrivy(stdout)
	if err != nil {
		return ScanOutput{}, err
	}
	var meta struct {
		Metadata struct {
			OS *struct {
				Family string `json:"Family"`
				Name   string `json:"Name"`
				EOSL   bool   `json:"EOSL"`
			} `json:"OS"`
		} `json:"Metadata"`
	}
	if err := json.Unmarshal(stdout, &meta); err != nil {
		return ScanOutput{}, err
	}
	eosl := false
	out := ScanOutput{Result: result, EOSL: &eosl}
	if os := meta.Metadata.OS; os != nil {
		out.OS = os.Family + " " + os.Name
		eosl = os.EOSL
	}
	return out, nil
}
