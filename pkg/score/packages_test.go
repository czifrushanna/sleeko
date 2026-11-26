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
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseTrivyPackages(t *testing.T) {
	report := []byte(`{"SchemaVersion": 2, "Results": [
	  {"Target": "x (debian 12.8)", "Class": "os-pkgs", "Packages": [
	    {"Name": "zlib1g", "Version": "1.2.13.dfsg", "Release": "1", "Epoch": 1, "SrcName": "zlib"},
	    {"Name": "libssl3", "Version": "3.0.15", "Release": "1~deb12u1", "SrcName": "openssl"},
	    {"Name": "libc6", "Version": "2.36", "Release": "9+deb12u9", "SrcName": "libc6"}]},
	  {"Target": "Python", "Class": "lang-pkgs", "Packages": [
	    {"Name": "urllib3", "Version": "2.2.3"}]}]}`)
	pkgs, err := ParseTrivyPackages(report)
	require.NoError(t, err)
	require.Equal(t, []Package{
		{Name: "zlib1g", Version: "1:1.2.13.dfsg-1", Source: "zlib"},
		{Name: "libssl3", Version: "3.0.15-1~deb12u1", Source: "openssl"},
		{Name: "libc6", Version: "2.36-9+deb12u9", Source: "libc6"}, // a distribution package has a source, if only its own
		{Name: "urllib3", Version: "2.2.3"},
	}, pkgs)

	// A report written without --list-all-pkgs lists none.
	pkgs, err = ParseTrivyPackages([]byte(`{"SchemaVersion": 2, "Results": [{"Target": "x", "Vulnerabilities": []}]}`))
	require.NoError(t, err)
	require.Empty(t, pkgs)
}

func TestCheckNewPackages(t *testing.T) {
	vuln := func(id, pkg, version string, sev Severity) Vulnerability {
		return Vulnerability{ID: id, Package: pkg, InstalledVersion: version, Severity: sev}
	}
	cases := []struct {
		name       string
		o          []Vulnerability
		oPkgs      []Package
		c          []Vulnerability
		cPkgs      []Package
		wantFailed string // "" passes
	}{
		{"an end-of-life base moved to a supported one shows findings O′ already had",
			nil, []Package{{Name: "libc6", Version: "2.24-11+deb9u4", Source: "glibc"}},
			[]Vulnerability{vuln("CVE-SEEN", "libc6", "2.36-9+deb12u9", SeverityHigh)}, []Package{{Name: "libc6", Version: "2.36-9+deb12u9", Source: "glibc"}},
			""},
		{"a library renamed between releases matches by its source package",
			nil, []Package{{Name: "libssl1.1", Version: "1.1.1n-0+deb11u5", Source: "openssl"}},
			[]Vulnerability{vuln("CVE-SSL", "libssl3", "3.0.15-1~deb12u1", SeverityCritical)}, []Package{{Name: "libssl3", Version: "3.0.15-1~deb12u1", Source: "openssl"}},
			""},
		{"and by the rename table when the scanner gives no source",
			nil, []Package{{Name: "libcrypto1.1", Version: "1.1.1w-r1"}},
			[]Vulnerability{vuln("CVE-SSL", "libcrypto3", "3.3.2-r1", SeverityHigh)}, nil,
			""},
		{"a package O′'s scan reports is O′'s, listed or not",
			[]Vulnerability{vuln("CVE-OLD", "zlib1g", "1:1.2.11.dfsg-2", SeverityLow)}, nil,
			[]Vulnerability{vuln("CVE-NEW", "zlib1g", "1:1.2.13.dfsg-1", SeverityHigh)}, nil,
			""},
		{"language packages match however their name is spelt",
			nil, []Package{{Name: "Flask_Login", Version: "0.6.0"}},
			[]Vulnerability{vuln("CVE-PY", "flask-login", "0.6.3", SeverityHigh)}, nil,
			""},
		{"an ID O′'s scan reports is never new, as in strict G6",
			[]Vulnerability{vuln("CVE-BOTH", "curl", "7.64.0-4", SeverityMedium)}, nil,
			[]Vulnerability{vuln("CVE-BOTH", "libcurl4", "7.88.1-10", SeverityHigh)}, nil,
			""},
		{"a medium finding does not count",
			nil, nil, []Vulnerability{vuln("CVE-MED", "curl", "7.88.1-10", SeverityMedium)}, nil, ""},
		{"a package O′ does not have is new",
			nil, []Package{{Name: "libc6", Version: "2.36-9"}},
			[]Vulnerability{vuln("CVE-ADD", "curl", "7.88.1-10", SeverityHigh)}, []Package{{Name: "curl", Version: "7.88.1-10"}},
			"new critical/high in packages new to the image: CVE-ADD in curl"},
		{"a package O′ had at a newer version was downgraded, and is new",
			nil, []Package{{Name: "perl-base", Version: "5.36.0-7"}},
			[]Vulnerability{vuln("CVE-DOWN", "perl-base", "5.24.1-3", SeverityHigh)}, nil,
			"new critical/high in packages new to the image: CVE-DOWN in perl-base"},
		{"Go's own versions compare: a downgraded Go is new",
			nil, []Package{{Name: "stdlib", Version: "v1.27.3"}},
			[]Vulnerability{vuln("CVE-GO", "stdlib", "v1.22.12", SeverityHigh)}, nil,
			"new critical/high in packages new to the image: CVE-GO in stdlib"},
		{"and an upgraded one is O′'s",
			nil, []Package{{Name: "stdlib", Version: "v1.22.12"}},
			[]Vulnerability{vuln("CVE-GO", "stdlib", "v1.27.3", SeverityHigh)}, nil,
			""},
		{"a version the scanner left empty cannot show a downgrade",
			nil, []Package{{Name: "System.Security.Cryptography.Xml", Version: ""}},
			[]Vulnerability{vuln("CVE-NET", "System.Security.Cryptography.Xml", "8.0.3", SeverityHigh)}, nil,
			""},
		{"a newer release replaces a versioned source line: gcc-6 by gcc-8",
			nil, []Package{{Name: "gcc-6", Version: "6.3.0-18+deb9u1", Source: "gcc-6"}, {Name: "libasan3", Version: "6.3.0-18+deb9u1", Source: "gcc-6"}},
			[]Vulnerability{vuln("CVE-GCC", "gcc-8", "8.3.0-6", SeverityHigh), vuln("CVE-GCC", "cpp-8", "8.3.0-6", SeverityHigh), vuln("CVE-GCC", "libasan5", "8.3.0-6", SeverityHigh)},
			[]Package{{Name: "gcc-8", Version: "8.3.0-6", Source: "gcc-8"}, {Name: "cpp-8", Version: "8.3.0-6", Source: "gcc-8"}, {Name: "libasan5", Version: "8.3.0-6", Source: "gcc-8"}},
			""},
		{"a language package's name ending in a number is not a version line",
			nil, []Package{{Name: "string-width-4", Version: "4.2.3"}},
			[]Vulnerability{vuln("CVE-NPM", "string-width-5", "5.1.2", SeverityHigh)}, []Package{{Name: "string-width-5", Version: "5.1.2"}},
			"new critical/high in packages new to the image: CVE-NPM in string-width-5"},
		{"also when the binaries are renamed and the version gains an epoch",
			nil, []Package{{Name: "libmariadbclient18", Version: "10.1.37-0+deb9u1", Source: "mariadb-10.1"}},
			[]Vulnerability{vuln("CVE-DB", "libmariadb3", "1:10.3.29-0+deb10u1", SeverityHigh)},
			[]Package{{Name: "libmariadb3", Version: "1:10.3.29-0+deb10u1", Source: "mariadb-10.3"}},
			""},
		{"a line added beside O′'s, which C keeps, is new: g++-12 next to gcc-8",
			nil, []Package{{Name: "gcc-8-base", Version: "8.3.0-6", Source: "gcc-8"}},
			[]Vulnerability{vuln("CVE-GCC", "g++-12", "12.2.0-14", SeverityHigh)},
			[]Package{{Name: "gcc-8-base", Version: "8.3.0-6", Source: "gcc-8"}, {Name: "g++-12", Version: "12.2.0-14", Source: "gcc-12"}},
			"new critical/high in packages new to the image: CVE-GCC in g++-12"},
		{"a replaced line moved to an older one was downgraded, and is new",
			nil, []Package{{Name: "openjdk-17-jre-headless", Version: "17.0.12+7-2", Source: "openjdk-17"}},
			[]Vulnerability{vuln("CVE-JDK", "openjdk-11-jre-headless", "11.0.24+8-1", SeverityHigh)},
			[]Package{{Name: "openjdk-11-jre-headless", Version: "11.0.24+8-1", Source: "openjdk-11"}},
			"new critical/high in packages new to the image: CVE-JDK in openjdk-11-jre-headless"},
		{"a package of a source O′ never had is new, whatever the line matching",
			nil, []Package{{Name: "cpp-6", Version: "6.3.0-18", Source: "gcc-6"}},
			[]Vulnerability{vuln("CVE-HEIF", "libheif1", "1.3.2-2~deb10u1", SeverityHigh), vuln("CVE-265", "libde265-0", "1.0.3-1+b1", SeverityCritical)},
			[]Package{{Name: "cpp-8", Version: "8.3.0-6", Source: "gcc-8"}, {Name: "libheif1", Version: "1.3.2-2~deb10u1", Source: "libheif"}, {Name: "libde265-0", Version: "1.0.3-1+b1", Source: "libde265"}},
			"new critical/high in packages new to the image: CVE-265 in libde265-0, CVE-HEIF in libheif1"},
		{"an ID in one old and one new package is new",
			nil, []Package{{Name: "libc6", Version: "2.24-11"}},
			[]Vulnerability{vuln("CVE-TWO", "libc6", "2.36-9", SeverityHigh), vuln("CVE-TWO", "busybox", "1.36.1", SeverityHigh)}, nil,
			"new critical/high in packages new to the image: CVE-TWO in busybox"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			o, cs := NewScanResult(c.o), NewScanResult(c.c)
			g := CheckNewPackages(o, c.oPkgs, cs, c.cPkgs)
			require.Equal(t, G6NewPackages, g.ID)
			if c.wantFailed == "" {
				require.Equal(t, Pass, g.Status, g.Reason)
			} else {
				require.Equal(t, Fail, g.Status)
				require.Equal(t, c.wantFailed, g.Reason)
			}
			// The refined G6 never fails where strict G6 passes.
			if CheckNoNewSevere(o, cs).Status == Pass {
				require.Equal(t, Pass, g.Status)
			}
		})
	}
}

func TestSourceLine(t *testing.T) {
	for source, want := range map[string]string{
		"gcc-8": "gcc", "mariadb-10.3": "mariadb", "openjdk-17": "openjdk", "llvm-toolchain-14": "llvm-toolchain",
		"ruby2.5": "ruby", "db5.3": "db", "tcl8.6": "tcl",
		// A version-like end without a dot after letters is the name.
		"libde265": "", "lz4": "", "pcre2": "", "openssl": "", "gcc-defaults": "", "": "",
	} {
		require.Equal(t, want, sourceLine(source), source)
	}
}
