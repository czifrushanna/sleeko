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
		{Name: "libc6", Version: "2.36-9+deb12u9"}, // its own source is not repeated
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
