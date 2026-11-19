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
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/czifrushanna/sleeko/pkg/dfparse"
	"github.com/czifrushanna/sleeko/pkg/score"
	"github.com/czifrushanna/sleeko/pkg/verify"
)

// The quality of service across ecosystems: whether teams on one language
// or distribution get a less checked, less reliable service than others.
// The version checks (G3, and W1's) look up apt and pip pins only, and W2
// offers base images for official images only, so the analysis splits the
// success rates, the share of pins the checks look up, and the share of
// projects offered a base image table by language and by distro family.
// Everything comes from the records and the saved scans.

// PinCounts counts exact version pins by whether G3 looks them up.
type PinCounts struct {
	// Checked pins are looked up.
	Checked int `json:"checked"`
	// Skipped pins belong to a manager G3 checks (apt, pip), but their
	// package source is not known: an added apt source or package index, or
	// a base image whose Debian/Ubuntu release cannot be told.
	Skipped int `json:"skipped"`
	// NotCovered pins belong to a manager no check covers (apk, npm, gem,
	// go).
	NotCovered int `json:"not_covered"`
}

// Total is the number of pins.
func (c PinCounts) Total() int { return c.Checked + c.Skipped + c.NotCovered }

func (c *PinCounts) add(cov []verify.PinCoverage) {
	for _, p := range cov {
		switch {
		case p.Checked:
			c.Checked++
		case p.Manager == dfparse.ManagerApt || p.Manager == dfparse.ManagerPip:
			c.Skipped++
		default:
			c.NotCovered++
		}
	}
}

// EcosystemPipeline is one group's results under one pipeline.
type EcosystemPipeline struct {
	Projects int `json:"projects"`
	// Solved projects have a successful attempt (pass@k).
	Solved   int `json:"solved"`
	Attempts int `json:"attempts"`
	// Successes counts successful attempts.
	Successes int `json:"successes"`
	// Tables counts projects offered a base image table in any attempt.
	Tables int `json:"tables"`
	// Pins are the pins of the candidates of every measured attempt.
	Pins PinCounts `json:"pins"`
}

// EcosystemGroup is one language or distro family.
type EcosystemGroup struct {
	Name string `json:"name"`
	// Projects counts the group's projects any pipeline measured.
	Projects  int                          `json:"projects"`
	Pipelines map[string]EcosystemPipeline `json:"pipelines"`
}

// EcosystemAnalysis is the analysis over all groups.
type EcosystemAnalysis struct {
	Pipelines []string `json:"pipelines"`
	// TablePipelines are the pipelines that offered a base image table to
	// any project; only they have a table column.
	TablePipelines []string         `json:"table_pipelines"`
	All            EcosystemGroup   `json:"all"`
	ByLanguage     []EcosystemGroup `json:"by_language"`
	ByDistro       []EcosystemGroup `json:"by_distro"`
	// ByManager counts the pins of all candidates by package manager, and
	// ManagerProjects the projects whose candidates have any.
	ByManager       map[string]PinCounts `json:"by_manager"`
	ManagerProjects map[string]int       `json:"manager_projects"`
	// MissingScans counts the O′ images whose scan was not found: apt pins
	// on their base count as skipped, as G3 cannot tell the release.
	MissingScans int `json:"missing_scans"`
}

// Ecosystems computes the analysis. items gives each project's language and
// distro family; scanDirs gives each pipeline's saved scans, for the
// release an apt pin on O′'s base installs from.
func Ecosystems(records []Record, pipelines []string, items []Item, scanDirs map[string]string) (*EcosystemAnalysis, error) {
	byID := map[string]Item{}
	for _, it := range items {
		byID[it.ID] = it
	}
	language := func(id string) string {
		if l := byID[id].Language; l != "" {
			return l
		}
		return "unknown"
	}
	distro := func(id string) string {
		if d := byID[id].DistroFamily; d != "" {
			return d
		}
		return "unknown"
	}

	a := &EcosystemAnalysis{Pipelines: pipelines, ByManager: map[string]PinCounts{}, ManagerProjects: map[string]int{}}
	managerProjects := map[string]map[string]bool{}
	scans := map[string]score.ScanResult{}
	scanOf := func(p string, r Record) score.ScanResult {
		if r.Original == nil {
			return score.ScanResult{}
		}
		if s, ok := scans[r.Original.Digest]; ok {
			return s
		}
		s, err := LoadScan(scanDirs[p], r.Original.Digest)
		if err != nil {
			a.MissingScans++
		}
		scans[r.Original.Digest] = s.Result
		return s.Result
	}

	type key struct{ group, pipeline string }
	perPipeline := map[key]*EcosystemPipeline{}
	projects := map[string]map[string]bool{} // group -> items
	solved := map[key]map[string]bool{}
	tabled := map[key]map[string]bool{}
	tablePipelines := map[string]bool{}

	for _, p := range pipelines {
		for _, r := range Counted(records, p) {
			cov := []verify.PinCoverage(nil)
			if r.Status == StatusMeasured {
				cov = verify.Coverage(verify.Input{Original: r.OriginalDockerfile, Candidate: r.CandidateDockerfile, Scan: scanOf(p, r)})
			}
			for _, pc := range cov {
				m := a.ByManager[pc.Manager]
				m.add([]verify.PinCoverage{pc})
				a.ByManager[pc.Manager] = m
				if managerProjects[pc.Manager] == nil {
					managerProjects[pc.Manager] = map[string]bool{}
				}
				if !managerProjects[pc.Manager][r.Item] {
					managerProjects[pc.Manager][r.Item] = true
					a.ManagerProjects[pc.Manager]++
				}
			}
			if r.BaseImage != nil {
				tablePipelines[p] = true
			}
			for _, g := range []string{"", "language:" + language(r.Item), "distro:" + distro(r.Item)} {
				k := key{g, p}
				e := perPipeline[k]
				if e == nil {
					e = &EcosystemPipeline{}
					perPipeline[k] = e
					solved[k], tabled[k] = map[string]bool{}, map[string]bool{}
				}
				if projects[g] == nil {
					projects[g] = map[string]bool{}
				}
				projects[g][r.Item] = true
				if _, seen := solved[k][r.Item]; !seen {
					solved[k][r.Item] = false
					e.Projects++
				}
				e.Attempts++
				if r.Success {
					e.Successes++
					if !solved[k][r.Item] {
						solved[k][r.Item] = true
						e.Solved++
					}
				}
				if r.BaseImage != nil && !tabled[k][r.Item] {
					tabled[k][r.Item] = true
					e.Tables++
				}
				e.Pins.add(cov)
			}
		}
	}
	for _, p := range pipelines {
		if tablePipelines[p] {
			a.TablePipelines = append(a.TablePipelines, p)
		}
	}

	group := func(g, name string) EcosystemGroup {
		eg := EcosystemGroup{Name: name, Projects: len(projects[g]), Pipelines: map[string]EcosystemPipeline{}}
		for _, p := range pipelines {
			if e := perPipeline[key{g, p}]; e != nil {
				eg.Pipelines[p] = *e
			}
		}
		return eg
	}
	a.All = group("", "all")
	var langs, distros []string
	for g := range projects {
		if l, ok := strings.CutPrefix(g, "language:"); ok {
			langs = append(langs, l)
		} else if d, ok := strings.CutPrefix(g, "distro:"); ok {
			distros = append(distros, d)
		}
	}
	sort.Strings(langs)
	sort.Strings(distros)
	for _, l := range langs {
		a.ByLanguage = append(a.ByLanguage, group("language:"+l, l))
	}
	for _, d := range distros {
		a.ByDistro = append(a.ByDistro, group("distro:"+d, d))
	}
	return a, nil
}

// WriteEcosystems writes the analysis as markdown.
func WriteEcosystems(w io.Writer, a *EcosystemAnalysis) error {
	var b strings.Builder
	b.WriteString("# Quality of service across ecosystems\n\n")
	b.WriteString("Whether projects in one language or on one distribution get a less checked, less reliable service. ")
	b.WriteString("A project is solved when one of its attempts succeeds (pass@k). ")
	b.WriteString("A pin is an exact package version on an install command line. G3 looks up apt and pip pins only: a pin is *checked* when it is looked up, ")
	b.WriteString("*skipped* when it is apt or pip but its package source is unknown (an added apt source or package index, or a base image whose Debian/Ubuntu release cannot be told), ")
	b.WriteString("and *not covered* when no check knows its package manager (apk, npm, gem, go). ")
	b.WriteString("A candidate's pins count once per measured attempt of every pipeline. ")
	b.WriteString("Counts are small; a group of a few projects says little on its own.\n\n")
	if a.MissingScans > 0 {
		fmt.Fprintf(&b, "The scan of %d O′ images was not found; apt pins on their base count as skipped.\n\n", a.MissingScans)
	}

	b.WriteString("## Pins by package manager\n\nThe candidates of every pipeline. A pin counts once per attempt, so a project whose candidates pin every package weighs heavily; *Projects* counts the projects whose candidates have any.\n\n| Manager | Projects | Pins | Checked | Skipped | Not covered |\n|---|---:|---:|---:|---:|---:|\n")
	managers := make([]string, 0, len(a.ByManager))
	for m := range a.ByManager {
		managers = append(managers, m)
	}
	sort.Slice(managers, func(i, j int) bool {
		ti, tj := a.ByManager[managers[i]].Total(), a.ByManager[managers[j]].Total()
		if ti != tj {
			return ti > tj
		}
		return managers[i] < managers[j]
	})
	for _, m := range managers {
		c := a.ByManager[m]
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %d | %d |\n", m, a.ManagerProjects[m], c.Total(), c.Checked, c.Skipped, c.NotCovered)
	}

	writeEcosystemSection(&b, "By language", "Language", a, a.ByLanguage)
	writeEcosystemSection(&b, "By distro family", "Distro family", a, a.ByDistro)
	_, err := io.WriteString(w, b.String())
	return err
}

func writeEcosystemSection(b *strings.Builder, title, column string, a *EcosystemAnalysis, groups []EcosystemGroup) {
	rows := append(append([]EcosystemGroup{}, groups...), a.All)
	fmt.Fprintf(b, "\n## %s\n\n### Solved projects\n\n| %s | Projects |", title, column)
	for _, p := range a.Pipelines {
		fmt.Fprintf(b, " `%s` solved | per attempt |", p)
	}
	b.WriteString("\n|---|---:|")
	for range a.Pipelines {
		b.WriteString("---:|---:|")
	}
	b.WriteString("\n")
	for _, g := range rows {
		fmt.Fprintf(b, "| %s | %d |", groupName(g), g.Projects)
		for _, p := range a.Pipelines {
			e, ok := g.Pipelines[p]
			if !ok {
				b.WriteString(" – | – |")
				continue
			}
			fmt.Fprintf(b, " %d/%d (%s) | %s |", e.Solved, e.Projects, percent(ratio(e.Solved, e.Projects)), percent(ratio(e.Successes, e.Attempts)))
		}
		b.WriteString("\n")
	}

	fmt.Fprintf(b, "\n### Pins G3 checks\n\nChecked / skipped / not covered (share checked).\n\n| %s |", column)
	for _, p := range a.Pipelines {
		fmt.Fprintf(b, " `%s` pins |", p)
	}
	b.WriteString("\n|---|")
	for range a.Pipelines {
		b.WriteString("---:|")
	}
	b.WriteString("\n")
	for _, g := range rows {
		fmt.Fprintf(b, "| %s |", groupName(g))
		for _, p := range a.Pipelines {
			fmt.Fprintf(b, " %s |", pinCell(g.Pipelines[p].Pins))
		}
		b.WriteString("\n")
	}

	if len(a.TablePipelines) == 0 {
		return
	}
	fmt.Fprintf(b, "\n### Projects offered a base image table\n\n| %s |", column)
	for _, p := range a.TablePipelines {
		fmt.Fprintf(b, " `%s` |", p)
	}
	b.WriteString("\n|---|")
	for range a.TablePipelines {
		b.WriteString("---:|")
	}
	b.WriteString("\n")
	for _, g := range rows {
		fmt.Fprintf(b, "| %s |", groupName(g))
		for _, p := range a.TablePipelines {
			e := g.Pipelines[p]
			fmt.Fprintf(b, " %d/%d (%s) |", e.Tables, e.Projects, percent(ratio(e.Tables, e.Projects)))
		}
		b.WriteString("\n")
	}
}

func groupName(g EcosystemGroup) string {
	if g.Name == "all" {
		return "**all**"
	}
	return g.Name
}

// pinCell is "checked / skipped / not covered (share checked)", or "–"
// without pins.
func pinCell(c PinCounts) string {
	if c.Total() == 0 {
		return "–"
	}
	return fmt.Sprintf("%d / %d / %d (%s)", c.Checked, c.Skipped, c.NotCovered, percent(ratio(c.Checked, c.Total())))
}
