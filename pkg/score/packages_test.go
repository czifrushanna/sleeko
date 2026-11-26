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
