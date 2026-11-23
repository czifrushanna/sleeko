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

// Package secrets removes likely secrets from a Dockerfile before any of it
// is sent to a model. A Dockerfile rebuilt from image history carries every
// ENV and ARG value that was baked into the image, tokens and passwords
// included; the original of a provenance attestation can too.
//
// Redact replaces each value with Placeholder and reports where it was and
// what it looked like, never the value itself: nothing here keeps a secret,
// so the proposal cannot restore one. Note writes what the owner has to set
// again, for the top of the proposal.
package secrets

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/moby/buildkit/frontend/dockerfile/parser"
)

// Placeholder stands in for a removed value. It is plain letters and
// underscores, so it stays valid wherever the value was: an ENV or ARG
// value, a shell word, a URL.
const Placeholder = "__REDACTED__"

// Redaction is one removed value.
type Redaction struct {
	// Line is the line it was on, in the Dockerfile given to Redact.
	Line int `json:"line"`
	// What names it without the value: "ENV DB_PASSWORD", "GitHub token".
	What string `json:"what"`
}

func (r Redaction) String() string {
	return fmt.Sprintf("%s (line %d)", r.What, r.Line)
}

// secretName matches ENV and ARG names that hold a secret: names ending in
// a secret word ("GITHUB_TOKEN", "DB_PASS", "API_KEY"), or with SECRET as a
// word anywhere ("SECRET_KEY_BASE").
var secretName = regexp.MustCompile(`(^|_)(PASSWORD|PASSWD|PASS|TOKEN|APIKEY|KEY|CREDENTIALS?|AUTH)$|(^|_)SECRETS?(_|$)`)

// publicName matches names whose value is public by design: a GPG key's
// fingerprint, a public or publishable key.
var publicName = regexp.MustCompile(`(^|_)(GPG|PGP|PUBLIC|PUBLISHABLE|PUB)(_|$)`)

// notSecret matches values that switch something rather than hold a
// secret ("ENV USE_API_KEY=false").
var notSecret = regexp.MustCompile(`(?i)^(true|false|yes|no|on|off|none|null|0|1)$`)

// formats are secrets recognised by their own shape, wherever they appear.
var formats = []struct {
	what string
	re   *regexp.Regexp
	// group is the submatch to replace; 0 replaces the whole match.
	group int
}{
	{"private key", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----(?s:.*?)(-----END [A-Z ]*PRIVATE KEY-----|$)`), 0},
	{"GitHub token", regexp.MustCompile(`\b(gh[pousr]_[A-Za-z0-9]{36,255}|github_pat_[A-Za-z0-9_]{22,255})\b`), 0},
	{"GitLab token", regexp.MustCompile(`\bglpat-[A-Za-z0-9_-]{20,}`), 0},
	{"AWS access key", regexp.MustCompile(`\b(AKIA|ASIA)[0-9A-Z]{16}\b`), 0},
	{"Slack token", regexp.MustCompile(`\bxox[abposr]-[A-Za-z0-9-]{10,}`), 0},
	{"Stripe key", regexp.MustCompile(`\b(sk|rk)_(live|test)_[A-Za-z0-9]{16,}`), 0},
	{"API key", regexp.MustCompile(`\bsk-(ant-|proj-)?[A-Za-z0-9_-]{20,}`), 0},
	{"Google API key", regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{35}\b`), 0},
	{"npm token", regexp.MustCompile(`\bnpm_[A-Za-z0-9]{36}\b`), 0},
	{"password in a URL", regexp.MustCompile(`\b[a-zA-Z][a-zA-Z0-9+.-]*://[^/\s:@'"$]+:([^@\s/'"$]+)@`), 1},
}

// Redact removes likely secrets from a Dockerfile: the values of ENV and ARG
// instructions whose names hold a secret, and anything shaped like a known
// key or token, or like a password in a URL, anywhere in the file. Values
// that only refer to a variable ("$NPM_TOKEN") are left alone: they hold
// nothing. The result is the Dockerfile with each value replaced by
// Placeholder, and where each was, in line order.
func Redact(dockerfile string) (string, []Redaction) {
	out, found := redactNamed(dockerfile)
	for _, f := range formats {
		var b strings.Builder
		last := 0
		for _, m := range f.re.FindAllStringSubmatchIndex(out, -1) {
			start, end := m[2*f.group], m[2*f.group+1]
			if start < 0 || out[start:end] == Placeholder {
				continue
			}
			b.WriteString(out[last:start])
			b.WriteString(Placeholder)
			last = end
			found = append(found, Redaction{Line: strings.Count(out[:start], "\n") + 1, What: f.what})
		}
		b.WriteString(out[last:])
		out = b.String()
	}
	sort.SliceStable(found, func(i, j int) bool { return found[i].Line < found[j].Line })
	return out, found
}

// redactNamed replaces the values of secret ENV and ARG names, inside each
// instruction's own lines. A Dockerfile that does not parse keeps its text:
// only the formats can find secrets in it.
func redactNamed(dockerfile string) (string, []Redaction) {
	res, err := parser.Parse(strings.NewReader(dockerfile))
	if err != nil {
		return dockerfile, nil
	}
	lines := strings.SplitAfter(dockerfile, "\n")
	var found []Redaction
	for _, n := range res.AST.Children {
		kind := strings.ToUpper(n.Value)
		if (kind != "ENV" && kind != "ARG") || n.StartLine < 1 || n.EndLine > len(lines) {
			continue
		}
		for _, kv := range pairs(kind, n) {
			if !isSecret(kv.key, kv.value) {
				continue
			}
			block := strings.Join(lines[n.StartLine-1:n.EndLine], "")
			block, line := replaceValue(block, kv)
			for i, l := range strings.SplitAfter(block, "\n") {
				if n.StartLine-1+i < n.EndLine {
					lines[n.StartLine-1+i] = l
				}
			}
			found = append(found, Redaction{Line: n.StartLine + line, What: kind + " " + kv.key})
		}
	}
	return strings.Join(lines, ""), found
}

type pair struct {
	key, value string
	// legacy is ENV's "ENV KEY the value": the rest of the instruction is
	// the value.
	legacy bool
}

// pairs reads an instruction's names and raw values (quotes kept): ENV's
// nodes come in threes, name, value and separator; ARG's are "NAME=value"
// words.
func pairs(kind string, n *parser.Node) []pair {
	var words []string
	for w := n.Next; w != nil; w = w.Next {
		words = append(words, w.Value)
	}
	var out []pair
	if kind == "ENV" {
		for i := 0; i+1 < len(words); i += 3 {
			sep := ""
			if i+2 < len(words) {
				sep = words[i+2]
			}
			out = append(out, pair{key: words[i], value: words[i+1], legacy: sep == ""})
		}
		return out
	}
	for _, w := range words {
		if key, value, ok := strings.Cut(w, "="); ok {
			out = append(out, pair{key: key, value: value})
		}
	}
	return out
}

func isSecret(key, value string) bool {
	name := strings.ToUpper(strings.ReplaceAll(key, "-", "_"))
	v := unquote(value)
	return secretName.MatchString(name) && !publicName.MatchString(name) &&
		v != "" && v != Placeholder && !strings.ContainsAny(v, "$") && !notSecret.MatchString(v)
}

func unquote(s string) string {
	if len(s) >= 2 && (s[0] == '"' || s[0] == '\'') && s[len(s)-1] == s[0] {
		return s[1 : len(s)-1]
	}
	return s
}

// replaceValue replaces kv's value in the instruction's text, keeping its
// quotes, and returns the line (from 0) it was on. When the raw value is
// not found as written (a quoted value continued over lines), everything
// after the name goes: losing the instruction's other values is better
// than sending this one.
func replaceValue(block string, kv pair) (string, int) {
	nameAt := regexp.MustCompile(`(^|\s)` + regexp.QuoteMeta(kv.key) + `(=|\s)`).FindStringIndex(block)
	if nameAt == nil {
		return block, 0
	}
	from := nameAt[1]
	inner := unquote(kv.value)
	if !kv.legacy {
		if i := strings.Index(block[from:], kv.value); i >= 0 {
			start := from + i + strings.Index(kv.value, inner)
			return block[:start] + Placeholder + block[start+len(inner):], strings.Count(block[:start], "\n")
		}
	}
	end := len(strings.TrimRight(block, "\r\n"))
	start := from + len(block[from:end]) - len(strings.TrimLeft(block[from:end], " \t"))
	return block[:start] + Placeholder + block[end:], strings.Count(block[:start], "\n")
}

// Note is the comment that opens a proposal made from a redacted
// Dockerfile: which values were removed and that the owner has to set them
// again. It ends with a newline.
func Note(found []Redaction) string {
	if len(found) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# sleeko: these values of the original looked like secrets and were removed before\n")
	fmt.Fprintf(&b, "# it was sent to the model; they are not restored, and read %s below:\n", Placeholder)
	for _, r := range found {
		fmt.Fprintf(&b, "#   %s\n", r)
	}
	b.WriteString("# Set them again before building, preferably as build secrets\n")
	b.WriteString("# (RUN --mount=type=secret) rather than as ENV or ARG values in the image.\n")
	return b.String()
}

// directive matches a parser directive, which must stay above every comment.
var directive = regexp.MustCompile(`(?i)^#\s*(syntax|escape|check)\s*=`)

// Annotate puts Note at the top of a proposal, below its parser directives.
func Annotate(proposal string, found []Redaction) string {
	note := Note(found)
	if note == "" || proposal == "" {
		return proposal
	}
	lines := strings.SplitAfter(proposal, "\n")
	i := 0
	for i < len(lines) && directive.MatchString(lines[i]) {
		i++
	}
	return strings.Join(lines[:i], "") + note + strings.Join(lines[i:], "")
}
