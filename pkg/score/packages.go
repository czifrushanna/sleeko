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

package score

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/czifrushanna/sleeko/pkg/versions"
)

// Package is one installed package of an image, as the scanner lists it with
// every package (not only the vulnerable ones).
type Package struct {
	Name string `json:"name"`
	// Version is written the way the scanner writes a finding's
	// InstalledVersion, epoch and release included.
	Version string `json:"version"`
	// Source is the distribution source package it was built from
	// ("openssl" for libssl3, its own name for many): binary packages renamed
	// between releases keep their source. Language packages have none. Scans
	// saved before the source was kept when it equals the name lack it there
	// too.
	Source string `json:"source,omitempty"`
}

// ParseTrivyPackages reads the package lists of a Trivy JSON report written
// with --list-all-pkgs. A report without them lists no packages. Trivy gives
// every distribution package its source and no language package one.
func ParseTrivyPackages(data []byte) ([]Package, error) {
	var r struct {
		Results []struct {
			Packages []struct {
				Name    string `json:"Name"`
				Version string `json:"Version"`
				Release string `json:"Release"`
				Epoch   int    `json:"Epoch"`
				SrcName string `json:"SrcName"`
			} `json:"Packages"`
		} `json:"Results"`
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("decode trivy packages: %w", err)
	}
	var out []Package
	for _, res := range r.Results {
		for _, p := range res.Packages {
			out = append(out, Package{Name: p.Name, Version: fullVersion(p.Epoch, p.Version, p.Release), Source: p.SrcName})
		}
	}
	return out, nil
}

// fullVersion joins epoch, version and release the way Trivy writes a
// finding's InstalledVersion.
func fullVersion(epoch int, version, release string) string {
	v := version
	if release != "" {
		v += "-" + release
	}
	if epoch > 0 {
		v = strconv.Itoa(epoch) + ":" + v
	}
	return v
}

// renamed maps binary packages that change name between releases, and that
// the scanner may not give a source for, to one family name: a library's
// soname in its name ("libssl1.1" in Debian 11, "libssl3" in Debian 12), or
// the interpreter's version ("python3.9", "libpython3.11").
var renamed = []struct {
	re     *regexp.Regexp
	family string
}{
	{regexp.MustCompile(`^lib(ssl|crypto)[0-9.]*(-dev)?$`), "openssl"},
	{regexp.MustCompile(`^libffi[0-9]+$`), "libffi"},
	{regexp.MustCompile(`^libicu[0-9]+$`), "icu"},
	{regexp.MustCompile(`^libreadline[0-9]+$`), "readline"},
	{regexp.MustCompile(`^libtiff[0-9]+$`), "tiff"},
	{regexp.MustCompile(`^libldap-?[0-9.]+$`), "openldap"},
	{regexp.MustCompile(`^libsasl2-[0-9]+$`), "cyrus-sasl2"},
	{regexp.MustCompile(`^libdb[0-9.]+$`), "db"},
	{regexp.MustCompile(`^libperl[0-9.]+$|^perl-modules-[0-9.]+$`), "perl"},
	{regexp.MustCompile(`^(lib)?python3\.[0-9]+(-minimal|-stdlib)?$`), "python3"},
}

// versionedSource matches a source package that carries its version line in
// its name, as distributions package several lines side by side: "gcc-8",
// "mariadb-10.3", "openjdk-17", "ruby2.5", "db5.3". A digit without a dot
// after letters is part of the name ("libde265", "lz4", "pcre2").
var versionedSource = regexp.MustCompile(`^(.+?)-[0-9]+(\.[0-9]+)*$|^(.*[a-z])[0-9]+(\.[0-9]+)+$`)

// sourceLine is the source package without its version line ("gcc" for
// "gcc-8"), or "" when its name carries none.
func sourceLine(source string) string {
	m := versionedSource.FindStringSubmatch(source)
	switch {
	case m == nil:
		return ""
	case m[1] != "":
		return m[1]
	default:
		return m[3]
	}
}

// packageSource is the source a package was built from: its own name when
// the scanner gives none.
func packageSource(name, source string) string {
	if source == "" {
		return normalizePackage(name)
	}
	return normalizePackage(source)
}

// packageKeys are the names a package is matched under, most specific
// first: its own name, the source package it was built from (its own name
// when the scanner gives none), its family when it is one of the renamed
// libraries, and the version line of its distribution source when that
// carries one. Only a package the scanner gives a source is matched by
// line: a language package's name ending in a number ("string-width-4") is
// not a version.
func packageKeys(name, source string) []string {
	name = normalizePackage(name)
	keys := []string{"name:" + name, "source:" + packageSource(name, source)}
	for _, r := range renamed {
		if r.re.MatchString(name) {
			keys = append(keys, "family:"+r.family)
			break
		}
	}
	if line := sourceLine(normalizePackage(source)); line != "" {
		keys = append(keys, "line:"+line)
	}
	return keys
}

// normalizePackage folds the spellings language ecosystems treat as one
// name ("Flask_Login", "flask-login").
func normalizePackage(name string) string {
	return strings.ReplaceAll(strings.ToLower(name), "_", "-")
}

// newInImage reports whether C's package name at version, built from
// source, is new to O′: O′ has nothing matching it, or has it only at a
// newer version (C downgraded it). A package O′ has at the same or an older
// version is not new, whatever its findings: when O′'s scan does not report
// one of C's, the scanner did not see it in O′ (an end-of-life release, a
// package it now detects), it did not appear. Versions compare by Debian's
// ordering, which also orders Alpine's, dotted and Go's ("v1.22.12")
// versions; when they still do not compare (a version the scanner left
// empty), a downgrade cannot be told and the package counts as O′'s.
func newInImage(name, version, source string, o map[string][]string) bool {
	for _, k := range packageKeys(name, source) {
		vs, ok := o[k]
		if !ok {
			continue
		}
		for _, ov := range vs {
			if cmp, err := compareVersions(ov, version); err != nil || cmp <= 0 {
				return false
			}
		}
		return true
	}
	return true
}

// compareVersions orders two versions of one package, dropping the "v" Go
// writes before its versions.
func compareVersions(a, b string) (int, error) {
	trim := func(v string) string {
		if len(v) > 1 && v[0] == 'v' && v[1] >= '0' && v[1] <= '9' {
			return v[1:]
		}
		return v
	}
	return versions.Deb(trim(a), trim(b))
}
