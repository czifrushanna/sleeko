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

package dfparse

import (
	"path"
	"regexp"
	"strings"
)

// Package managers Pins recognises besides apt and pip. Nothing checks their
// pins yet; Pins exists to measure how much of what Dockerfiles pin the
// checks cover.
const (
	ManagerApk = "apk"
	ManagerNpm = "npm" // npm, yarn and pnpm
	ManagerGem = "gem"
	ManagerGo  = "go"
)

// Pins returns every package pinned to one exact version on an install
// command line, in source order: apt and pip as PackageInstalls reads them,
// and `apk add`, `npm install`/`yarn add`/`pnpm add`, `gem install` and
// `go install`/`go get`. A version range, a tag such as "latest", or a
// package installed from a file the command reads is not a pin.
func (f *File) Pins() []PackageInstall {
	var out []PackageInstall
	for _, rc := range f.RunCommands() {
		for _, script := range rc.scripts() {
			for _, words := range splitCommands(script) {
				for _, p := range pinsIn(words) {
					p.Stage, p.Line = rc.Stage, rc.StartLine
					out = append(out, p)
				}
			}
		}
	}
	return out
}

func pinsIn(words []string) []PackageInstall {
	var all []PackageInstall
	if words = dropRedirections(stripCommandPrefixes(words)); len(words) == 0 {
		return nil
	}
	args := words[1:]
	switch prog := path.Base(words[0]); prog {
	case "apk":
		all = apkPins(args)
	case "npm", "pnpm":
		all = nodePins(args, "install", "i", "add")
	case "yarn":
		all = nodePins(args, "add", "global")
	case "gem":
		all = gemPins(args)
	case "go":
		all = goPins(args)
	default:
		all = installsIn(words)
	}
	var out []PackageInstall
	for _, p := range all {
		if p.Version != "" {
			out = append(out, p)
		}
	}
	return out
}

// exactVersion matches a version that names one release: digits first, an
// optional "v", no range operator or wildcard.
var exactVersion = regexp.MustCompile(`^v?\d+(\.\d+)*([-+._~][0-9A-Za-z.+_~-]*)?$`)

// splitArgs returns the subcommand and the words after it, options removed,
// with the values of the options in valueOpts collected by option name.
func splitArgs(args []string, valueOpts map[string]bool) (sub string, rest []string, values map[string]string) {
	values = map[string]string{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") && a != "-" {
			name, value, inline := strings.Cut(a, "=")
			if valueOpts[name] {
				if !inline && i+1 < len(args) {
					i++
					value = args[i]
				}
				values[name] = value
			}
			continue
		}
		if sub == "" {
			sub = a
			continue
		}
		rest = append(rest, a)
	}
	return sub, rest, values
}

var apkValueOptions = map[string]bool{
	"-t": true, "--virtual": true, "-X": true, "--repository": true, "-p": true, "--root": true,
	"--repositories-file": true, "--arch": true, "--cache-dir": true, "--keys-dir": true,
}

// apkPins reads `apk add name=version`; "~" and "<", ">" constrain without
// pinning.
func apkPins(args []string) []PackageInstall {
	sub, specs, _ := splitArgs(args, apkValueOptions)
	if sub != "add" {
		return nil
	}
	var out []PackageInstall
	for _, spec := range specs {
		if !looksLikePackage(spec) || strings.HasSuffix(spec, ".apk") {
			continue
		}
		name, version, ok := strings.Cut(spec, "=")
		if !ok || strings.ContainsAny(name, "~<>") || !exactVersion.MatchString(version) {
			continue
		}
		out = append(out, PackageInstall{Manager: ManagerApk, Name: name, Version: version, Spec: spec})
	}
	return out
}

// nodePins reads `name@version` and `@scope/name@version` after one of the
// install subcommands; "yarn global add" counts as "yarn add".
func nodePins(args []string, subs ...string) []PackageInstall {
	sub, specs, _ := splitArgs(args, map[string]bool{"--registry": true, "--prefix": true, "-C": true, "--dir": true})
	if sub == "global" && len(specs) > 0 && specs[0] == "add" {
		sub, specs = "add", specs[1:]
	}
	known := false
	for _, s := range subs {
		known = known || (sub == s && s != "global")
	}
	if !known {
		return nil
	}
	var out []PackageInstall
	for _, spec := range specs {
		if !looksLikePackage(spec) || strings.Contains(spec, ":") {
			continue
		}
		at := strings.LastIndex(spec, "@")
		if at <= 0 {
			continue
		}
		name, version := spec[:at], spec[at+1:]
		if !exactVersion.MatchString(version) {
			continue
		}
		out = append(out, PackageInstall{Manager: ManagerNpm, Name: name, Version: version, Spec: spec})
	}
	return out
}

// gemPins reads `gem install name -v version` (the version applies to the
// one gem named) and `gem install name:version`.
func gemPins(args []string) []PackageInstall {
	sub, specs, values := splitArgs(args, map[string]bool{"-v": true, "--version": true, "-i": true,
		"--install-dir": true, "-n": true, "--bindir": true, "--source": true, "-s": true, "--platform": true})
	if sub != "install" && sub != "i" {
		return nil
	}
	version := values["-v"]
	if version == "" {
		version = values["--version"]
	}
	var out []PackageInstall
	for _, spec := range specs {
		if !looksLikePackage(spec) || strings.HasSuffix(spec, ".gem") {
			continue
		}
		name, v, ok := strings.Cut(spec, ":")
		if !ok && len(specs) == 1 {
			v = strings.TrimSpace(strings.TrimPrefix(version, "="))
		}
		if !exactVersion.MatchString(v) {
			continue
		}
		out = append(out, PackageInstall{Manager: ManagerGem, Name: name, Version: v, Spec: spec})
	}
	return out
}

// goPins reads `go install path@version` and `go get path@version`.
func goPins(args []string) []PackageInstall {
	sub, specs, _ := splitArgs(args, map[string]bool{"-o": true, "-C": true, "-tags": true, "-ldflags": true, "-gcflags": true})
	if sub != "install" && sub != "get" {
		return nil
	}
	var out []PackageInstall
	for _, spec := range specs {
		name, version, ok := strings.Cut(spec, "@")
		if !ok || !looksLikePackage(spec) || !exactVersion.MatchString(version) {
			continue
		}
		out = append(out, PackageInstall{Manager: ManagerGo, Name: name, Version: version, Spec: spec})
	}
	return out
}
