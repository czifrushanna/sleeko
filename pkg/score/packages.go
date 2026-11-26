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
	"strconv"
)

// Package is one installed package of an image, as the scanner lists it with
// every package (not only the vulnerable ones).
type Package struct {
	Name string `json:"name"`
	// Version is written the way the scanner writes a finding's
	// InstalledVersion, epoch and release included.
	Version string `json:"version"`
	// Source is the source package it was built from, when the scanner knows
	// one ("openssl" for libssl3): binary packages renamed between releases
	// keep their source.
	Source string `json:"source,omitempty"`
}

// ParseTrivyPackages reads the package lists of a Trivy JSON report written
// with --list-all-pkgs. A report without them lists no packages.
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
			src := p.SrcName
			if src == p.Name {
				src = ""
			}
			out = append(out, Package{Name: p.Name, Version: fullVersion(p.Epoch, p.Version, p.Release), Source: src})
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
