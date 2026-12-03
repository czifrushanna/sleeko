#!/usr/bin/env python3
# Copyright Project Harbor Authors
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#    http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
"""Figures of a study, read from its records.

    python3 eval/plots/figures.py RESULTS_DIR [--baseline BASELINE_DIR]

reads the records of a study and writes PDF and PNG figures to
RESULTS_DIR/figures/. Two layouts are known, told apart by the files in
RESULTS_DIR:

- benchmark v1 (w1.jsonl present): W0, W0+W1 and W0+W1+W2 from w0.jsonl,
  w1.jsonl and w2.jsonl, with the rule-based baseline from --baseline;
- the final study on benchmark v2 (eval/runs/final.sh): the model arms W0,
  W0+W1+W2-EOL, Hybrid and Hybrid+B from w0.jsonl, w2eol.jsonl, hybrid.jsonl
  and hybrid-b.jsonl, and the rule alone, Rebase and Rebase-EOL, from
  rule.jsonl and rule-eol.jsonl in the same directory. The rule arms are
  drawn as the baseline is, after the model arms and in ink, and the gate
  figure's G6 is the refined G6 that success uses. This layout has a fifth
  figure: the projects solved with G6 and with every gate but G6.

 The records hold G1–G6; the gate figure also
shows G7 when RESULTS_DIR/lint-gates.jsonl exists, written by
`sleeko-eval analyze -lint-gates RESULTS_DIR/lint-gates.jsonl ...`. The numbers match `sleeko-eval report`: the
last record of each attempt counts, harness errors and invalid items are left
out, and an image is solved when one of its repetitions succeeds (pass@3).

In the v1 layout, with --baseline, every figure also shows the rule-based baseline from
BASELINE_DIR/baseline.jsonl (eval/runs/baseline.sh), and its G7 from
BASELINE_DIR/lint-gates.jsonl when present. It is drawn last, apart from the
pipelines and in a neutral colour: it is a reference point, measured once per
image and in its own session, so its image count can differ.
Requirements: eval/plots/requirements.txt.
"""

import argparse
import json
import math
import os
from collections import defaultdict

import matplotlib

matplotlib.use("Agg")
import matplotlib.pyplot as plt  # noqa: E402

PIPELINES = [("w0", "W0"), ("w1", "W0+W1"), ("w2", "W0+W1+W2")]

# The final study's model arms, and its rule arms, the reference points.
FINAL_PIPELINES = [("w0", "W0"), ("w2eol", "W0+W1+W2-EOL"), ("hybrid", "Hybrid"), ("hybrid-b", "Hybrid+B")]
FINAL_REFERENCES = [("rule", "Rebase"), ("rule-eol", "Rebase-EOL")]

# Colours: the first three categorical slots of the dataviz reference palette,
# validated all-pairs on white (CVD ΔE ≥ 9.2, normal vision ≥ 24.0). Aqua is
# below 3:1 contrast on white, so every series also has a marker shape and a
# legend, and the reports are the table view.
SERIES = ["#2a78d6", "#eb6834", "#1baf7a"]
MARKERS = ["o", "s", "^"]
INK, INK2, MUTED, GRID, BASELINE = "#0b0b0b", "#52514e", "#898781", "#e1e0d9", "#c3c2b7"

# The rule-based baseline is a reference point, not a fourth pipeline: it is
# drawn in ink rather than a series colour, with its own marker.
REFERENCE = ("baseline", "Baseline")
REF_COLOUR, REF_MARKER = INK2, "D"

# Styles of the final study's columns: (colour, marker, hollow). Only three
# categorical slots validate all-pairs, so a fourth arm is not a fourth hue:
# Hybrid+B is the Hybrid plus one stage, drawn in the Hybrid's colour and
# marker, hollow; Rebase-EOL is likewise Rebase's diamond, hollow.
FINAL_STYLES = [(SERIES[0], MARKERS[0], False), (SERIES[1], MARKERS[1], False),
                (SERIES[2], MARKERS[2], False), (SERIES[2], MARKERS[2], True),
                (REF_COLOUR, REF_MARKER, False), (REF_COLOUR, REF_MARKER, True)]

# The layout in use, set by main(): "v1" or "final".
LAYOUT = "v1"


# Each figure is drawn at the width it is printed at in the paper (A4 with a
# 15 cm text block), so its text keeps the size set here, close to the
# 11 pt body text, instead of being scaled down.
TEXT_WIDTH = 150 / 25.4  # inches
WIDTH = {"fig1-success": 0.72, "fig2-components": 0.95, "fig3-gates": 0.92, "fig4-eol": 0.72}
# Six columns need the whole text width.
FINAL_WIDTH = {"fig1-success": 1.0, "fig2-components": 1.0, "fig3-gates": 1.0, "fig4-eol": 1.0,
               "fig5-without-g6": 1.0}


def figsize(name, height):
    return ((FINAL_WIDTH if LAYOUT == "final" else WIDTH)[name] * TEXT_WIDTH, height)


def series():
    return FINAL_PIPELINES if LAYOUT == "final" else PIPELINES


def has_reference(data):
    if LAYOUT == "final":
        return any(key in data for key, _ in FINAL_REFERENCES)
    return REFERENCE[0] in data


def columns(data):
    """The pipelines in data, then the baseline (or the rule arms) when there."""
    if LAYOUT == "final":
        return [c for c in FINAL_PIPELINES + FINAL_REFERENCES if c[0] in data]
    return [c for c in PIPELINES + [REFERENCE] if c[0] in data]


def style(i):
    """Colour and marker of column i: a series slot, or the baseline's."""
    if LAYOUT == "final":
        return FINAL_STYLES[i][:2]
    if i < len(PIPELINES):
        return SERIES[i], MARKERS[i]
    return REF_COLOUR, REF_MARKER


def hollow(i):
    return LAYOUT == "final" and FINAL_STYLES[i][2]


def scatter_colours(i, colour):
    """Face and edge colours of column i's markers: filled with a white ring,
    or hollow, a white face inside a ring of the column's colour."""
    if hollow(i):
        return {"color": "white", "edgecolors": colour}
    return {"color": colour, "edgecolors": "white"}


def separate(ax, data):
    """A dotted line between the pipelines and the baseline."""
    if has_reference(data):
        ax.axvline(len(series()) - 0.5, color=BASELINE, lw=0.8, ls=":", zorder=1)


def tick_label(name):
    """A column's label under a narrow column: long names break once."""
    if LAYOUT == "final":
        return {"W0+W1+W2-EOL": "W0+W1+\nW2-EOL", "Rebase-EOL": "Rebase-\nEOL"}.get(name, name)
    return name.replace("+", "+\n", 1) if len(name) > 6 else name

plt.rcParams.update({
    "font.family": "sans-serif",
    "font.sans-serif": ["Helvetica", "Arial", "DejaVu Sans"],
    "font.size": 10,
    "axes.edgecolor": BASELINE,
    "axes.labelcolor": INK2,
    "axes.titlecolor": INK,
    "axes.titlesize": 10.5,
    "xtick.labelsize": 9.5,
    "ytick.labelsize": 9.5,
    "legend.fontsize": 9.5,
    "axes.titleweight": "bold",
    "axes.titlelocation": "left",
    "xtick.color": MUTED,
    "ytick.color": MUTED,
    "xtick.labelcolor": INK2,
    "ytick.labelcolor": INK2,
    "axes.spines.top": False,
    "axes.spines.right": False,
    "axes.grid": True,
    "grid.color": GRID,
    "grid.linewidth": 0.6,
    "legend.frameon": False,
    "legend.labelcolor": INK2,
    "figure.facecolor": "white",
    "savefig.facecolor": "white",
})


def load(path):
    last = {}
    with open(path) as f:
        for line in f:
            if line.strip():
                r = json.loads(line)
                last[(r["item"], r["repetition"])] = r
    return [r for r in last.values() if r["status"] in ("measured", "optimizer_failed")]


def load_lint(path):
    """G7 per attempt from `sleeko-eval analyze -lint-gates`, or None."""
    if not os.path.exists(path):
        return None
    with open(path) as f:
        return {(g["pipeline"], g["item"], g["repetition"]): g["status"] for g in map(json.loads, f) if g}


def wilson(k, n, z=1.959964):
    if n == 0:
        return 0.0, 1.0
    p = k / n
    d = 1 + z * z / n
    c = p + z * z / (2 * n)
    h = z * math.sqrt(p * (1 - p) / n + z * z / (4 * n * n))
    return (c - h) / d, (c + h) / d


def solved(records):
    per = defaultdict(list)
    for r in records:
        per[r["item"]].append(r["success"])
    k = sum(any(v) for v in per.values())
    return k, len(per)


def save(fig, out, name):
    for ext in ("pdf", "png"):
        # No tight bounding box: the figure keeps the printed width it was
        # drawn at, and constrained layout keeps labels inside it.
        # No creation date in the PDF, so the same records give the same
        # file byte for byte.
        meta = {"CreationDate": None} if ext == "pdf" else None
        fig.savefig(os.path.join(out, f"{name}.{ext}"), dpi=300, metadata=meta)
    plt.close(fig)


SOLVED_LABEL = {"v1": "solved projects (pass@3 for the pipelines), 95% CI",
                "final": "solved projects (pass@3 for the model arms; the rule runs once), 95% CI"}


def fig_success(data, out):
    """Fig. 1: solved (pass@3) with Wilson 95% CI, and the per-attempt rate."""
    cols = columns(data)
    fig, ax = plt.subplots(figsize=figsize("fig1-success", 3.3), layout="constrained")
    xs = range(len(cols))
    for i, (key, name) in enumerate(cols):
        recs = data[key]
        k, n = solved(recs)
        lo, hi = wilson(k, n)
        p = k / n
        ref = has_reference(data)
        ax.errorbar(i - 0.1, p, yerr=[[p - lo], [hi - p]], fmt=MARKERS[0], color=SERIES[0], ms=7,
                    elinewidth=1.5, capsize=4,
                    label=(SOLVED_LABEL[LAYOUT] if ref
                           else "solved projects (pass@3), 95% CI") if i == 0 else None)
        ax.annotate(f"{k}/{n}", (i - 0.1, p), xytext=(-8, 0), textcoords="offset points",
                    ha="right", va="center", color=INK2, fontsize=9)
        att = sum(r["success"] for r in recs) / len(recs)
        ax.plot(i + 0.1, att, MARKERS[1], color=SERIES[1], ms=7, label="solved attempts" if i == 0 else None)
    ax.set_xticks(list(xs), [name for _, name in cols])
    # The first column's count sits left of its point, clear of the axis.
    ax.set_xlim(-0.8 if LAYOUT == "final" else -0.5, len(cols) - 0.5)
    separate(ax, data)
    ax.set_ylim(0, None)
    ax.yaxis.set_major_formatter(matplotlib.ticker.PercentFormatter(1.0, decimals=0))
    ax.set_ylabel("solved")
    ax.grid(axis="x", visible=False)
    # Solved projects first, one entry per line: it is too long to share one.
    handles, labels = ax.get_legend_handles_labels()
    order = sorted(range(len(labels)), key=lambda i: not labels[i].startswith("solved projects"))
    ax.legend([handles[i] for i in order], [labels[i] for i in order],
              loc="lower left", bbox_to_anchor=(0, 1.0), ncol=1, borderaxespad=0.2)
    save(fig, out, "fig1-success")


def fig_components(data, out):
    """Fig. 2: ΔV and ΔS of the successful attempts, every attempt a dot."""
    cols = columns(data)
    if LAYOUT == "final":
        # Six columns per panel: the panels stack, each at the full width.
        fig, axes = plt.subplots(2, 1, figsize=figsize("fig2-components", 6.2), layout="constrained")
    else:
        fig, axes = plt.subplots(1, 2, figsize=figsize("fig2-components", 3.4), layout="constrained")
    for ax, field, title in ((axes[0], "delta_v", "ΔV: vulnerability reduction"),
                             (axes[1], "delta_s", "ΔS: size reduction")):
        for i, (key, name) in enumerate(cols):
            vals = sorted(r["components"][field] for r in data[key]
                          if r["success"] and r.get("components"))
            jitter = [((j % 5) - 2) * 0.045 for j in range(len(vals))]
            colour, marker = style(i)
            ax.scatter([i + d for d in jitter], vals, s=22, marker=marker,
                       linewidths=0.9 if hollow(i) else 0.6, zorder=3, **scatter_colours(i, colour))
            if vals:
                m = vals[len(vals) // 2] if len(vals) % 2 else (vals[len(vals) // 2 - 1] + vals[len(vals) // 2]) / 2
                ax.plot([i - 0.25, i + 0.25], [m, m], color=INK, lw=1.5, zorder=4)
                ax.annotate(f"n = {len(vals)}", (i, 1.0), xycoords=("data", "axes fraction"),
                            ha="center", va="bottom", color=MUTED, fontsize=8.5)
        ax.axhline(0, color=BASELINE, lw=0.8, zorder=1)
        ax.set_xticks(range(len(cols)), [tick_label(name) for _, name in cols], fontsize=9)
        ax.set_xlim(-0.6, len(cols) - 0.4)
        separate(ax, data)
        ax.yaxis.set_major_formatter(matplotlib.ticker.PercentFormatter(1.0, decimals=0))
        ax.grid(axis="x", visible=False)
        ax.set_title(title, pad=14)
    if LAYOUT == "final":
        for ax in axes:
            ax.set_ylabel("reduction relative to O′")
    else:
        axes[0].set_ylabel("reduction relative to O′")
    save(fig, out, "fig2-components")


GATES = [("G1_parse", "G1 parses"), ("G2_no_invention", "G2 no invented sources"),
         ("G3_versions_exist", "G3 tags/versions exist"), ("G4_build", "G4 builds"),
         ("G5_behaviour", "G5 behaves the same"), ("G6_no_new_severe", "G6 no new severe CVE")]
# The final study's records carry G6 under two IDs; the figure shows the
# refined G6 (G6_new_packages), which success uses: a new critical or high
# finding counts only in a package new to C.
FINAL_GATES = GATES[:5] + [("G6_new_packages", "G6 no new severe CVE")]


def fig_gates(data, out, lint=None):
    """Fig. 3: share of attempts failing each gate, per pipeline."""
    height = 4.6 if LAYOUT == "final" else 3.6 if REFERENCE[0] not in data else 4.0
    fig, ax = plt.subplots(figsize=figsize("fig3-gates", height), layout="constrained")
    rows = (FINAL_GATES if LAYOUT == "final" else GATES) + ([("G7_no_new_lint_errors", "G7 no new lint error")] if lint else []) \
        + [("optimizer", "no candidate (LLM error or timeout)")]
    cols = columns(data)
    for i, (key, name) in enumerate(cols):
        recs = data[key]
        shares = []
        for gid, _ in rows:
            if gid == "optimizer":
                n = sum(r["status"] == "optimizer_failed" for r in recs)
            elif gid == "G7_no_new_lint_errors":
                n = sum(lint.get((r["pipeline"], r["item"], r["repetition"])) == "fail" for r in recs)
            else:
                n = sum(any(g["id"] == gid and g["status"] == "fail" for g in r.get("gates") or []) for r in recs)
            shares.append(n / len(recs))
        step = 0.22 if len(cols) == 3 else 0.17 if len(cols) == 4 else 0.13
        ys = [len(rows) - 1 - j + ((len(cols) - 1) / 2 - i) * step for j in range(len(rows))]
        colour, marker = style(i)
        ax.scatter(shares, ys, s=40 if i < len(series()) else 30, marker=marker,
                   linewidths=1.1 if hollow(i) else 0.8, zorder=3, label=name, **scatter_colours(i, colour))
    ax.set_yticks(range(len(rows)), [label for _, label in reversed(rows)])
    ax.xaxis.set_major_formatter(matplotlib.ticker.PercentFormatter(1.0, decimals=0))
    ax.set_xlim(-0.015, None)
    ax.set_ylim(-0.6, len(rows) - 0.4)
    ax.set_xlabel("attempts failing the gate")
    ax.grid(axis="y", visible=False)
    ax.legend(loc="lower right")
    save(fig, out, "fig3-gates")


def fig_eol(data, out):
    """Fig. 4: solved per pipeline, split by whether O′ is on an end-of-life release."""
    cols = columns(data)
    fig, ax = plt.subplots(figsize=figsize("fig4-eol", 3.4), layout="constrained")
    groups = [(True, "O′ end of life"), (False, "O′ supported")]
    for gi, (flag, label) in enumerate(groups):
        for i, (key, _) in enumerate(cols):
            recs = [r for r in data[key] if (r.get("original") or {}).get("eosl") is flag]
            k, n = solved(recs)
            if n == 0:
                continue
            lo, hi = wilson(k, n)
            p = k / n
            x = i + (gi - 0.5) * 0.2
            ax.errorbar(x, p, yerr=[[p - lo], [hi - p]], fmt=MARKERS[gi], color=SERIES[gi], ms=7,
                        elinewidth=1.5, capsize=4, label=label if i == 0 else None)
            if LAYOUT == "final":
                # Six narrow columns: the two counts would meet above the
                # bars, so each sits beside its own point, facing outwards.
                ax.annotate(f"{k}/{n}", (x, p), xytext=(-5 if gi == 0 else 5, 0), textcoords="offset points",
                            ha="right" if gi == 0 else "left", va="center", color=INK2, fontsize=7.5)
            else:
                ax.annotate(f"{k}/{n}", (x, hi), xytext=(0, 3), textcoords="offset points",
                            ha="center", va="bottom", color=INK2, fontsize=8.5)
    ax.set_xticks(range(len(cols)), [name for _, name in cols])
    ax.set_xlim(-0.8 if LAYOUT == "final" else -0.5, len(cols) - 0.5)
    separate(ax, data)
    ax.set_ylim(0, None)
    ax.yaxis.set_major_formatter(matplotlib.ticker.PercentFormatter(1.0, decimals=0))
    ref = has_reference(data)
    ax.set_ylabel("projects solved, 95% CI" if ref else "projects solved (pass@3), 95% CI")
    ax.grid(axis="x", visible=False)
    if ref:
        # Above the plot, as in Fig. 1: with four or more columns no corner is free.
        ax.legend(loc="lower left", bbox_to_anchor=(0, 1.0), ncol=2, borderaxespad=0.2)
    else:
        ax.legend(loc="upper left")
    save(fig, out, "fig4-eol")


# Fig. 5's groups, with G6 (the refined one, as in success) and without: an
# ordinal ramp of one hue, the dataviz reference palette's sequential blue at
# steps 550 and 250, validated as ordinal on white (the lighter at 2.06:1).
G6_LEVELS = [("passes G6", "#1b64be"), ("passes all gates except G6", "#84b9f3")]
# The size tolerance of the success rule, score.DefaultSizeTolerance.
SIZE_TOLERANCE = 0.10


def g6_level(r):
    """0 when an attempt succeeds (with the refined G6), 1 when it succeeds
    only without G6 (G1–G5 and the ΔV/ΔS rule), and None when it fails
    without G6 too. Success as in score.Success: G3 may be not checked, any
    other gate must pass."""
    c = r.get("components")
    if r["status"] != "measured" or not c:
        return None
    dv, ds = c["delta_v"], c["delta_s"]
    if dv < 0 or ds < -SIZE_TOLERANCE or not (dv > 0 or ds > SIZE_TOLERANCE):
        return None
    status = {g["id"]: g["status"] for g in r.get("gates") or []}

    def passed(gid):
        return status.get(gid) == "pass" or (gid == "G3_versions_exist" and status.get(gid) == "not_checked")
    if not all(passed(gid) for gid, _ in GATES[:5]):
        return None
    return 0 if passed("G6_new_packages") else 1


def fig_without_g6(data, out):
    """Fig. 5 (final layout): projects solved with G6 (Fig. 1's count) and
    with every gate but G6, stacked: the total above each bar includes the
    projects solved with G6."""
    cols = columns(data)
    fig, ax = plt.subplots(figsize=figsize("fig5-without-g6", 3.3), layout="constrained")
    top = 0
    for i, (key, _) in enumerate(cols):
        best = {}  # project -> its best level over the repetitions
        for r in data[key]:
            lv = g6_level(r)
            if lv is not None:
                best[r["item"]] = min(lv, best.get(r["item"], lv))
        counts = [sum(1 for lv in best.values() if lv <= level) for level in range(len(G6_LEVELS))]
        lo = 0
        for level, (_, colour) in enumerate(G6_LEVELS):
            h = counts[level] - lo
            ax.bar(i, h, bottom=lo, width=0.56, color=colour, edgecolor="white", linewidth=1.2, zorder=3)
            # The last group's count is the total, written above the bar.
            if level < len(G6_LEVELS) - 1 and h >= 3:
                ax.text(i, lo + h / 2, str(counts[level]), ha="center", va="center", fontsize=9,
                        color="white", zorder=4)
            lo = counts[level]
        ax.text(i, lo + 0.8, str(lo), ha="center", va="bottom", fontsize=9.5, color=INK, fontweight="bold")
        top = max(top, lo)
    separate(ax, data)
    ax.set_xticks(range(len(cols)), [name for _, name in cols], fontsize=9)
    n = max(len({r["item"] for r in data[key]}) for key, _ in cols)
    ax.set_ylabel(f"solved projects (of {n})")
    ax.set_ylim(0, math.ceil((top + 4) / 10) * 10)
    ax.grid(axis="x", visible=False)
    ax.set_axisbelow(True)
    handles = [matplotlib.patches.Patch(color=colour, label=label) for label, colour in G6_LEVELS]
    fig.legend(handles=handles, loc="outside upper center", ncol=len(G6_LEVELS), fontsize=8.5,
               handlelength=1.2, columnspacing=1.5)
    save(fig, out, "fig5-without-g6")


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("results", metavar="RESULTS_DIR")
    ap.add_argument("--baseline", metavar="BASELINE_DIR",
                    help="also draw the rule-based baseline from BASELINE_DIR/baseline.jsonl")
    args = ap.parse_args()
    results = args.results
    global LAYOUT
    LAYOUT = "v1" if os.path.exists(os.path.join(results, "w1.jsonl")) else "final"
    if LAYOUT == "final" and args.baseline:
        ap.error("--baseline is for the v1 layout; the final study's rule arms are read from RESULTS_DIR")
    present = lambda cols: [(k, n) for k, n in cols if os.path.exists(os.path.join(results, f"{k}.jsonl"))]
    data = {key: load(os.path.join(results, f"{key}.jsonl"))
            for key, _ in (PIPELINES if LAYOUT == "v1" else present(FINAL_PIPELINES + FINAL_REFERENCES))}
    lint = load_lint(os.path.join(results, "lint-gates.jsonl"))
    if args.baseline:
        data[REFERENCE[0]] = load(os.path.join(args.baseline, "baseline.jsonl"))
        ref_lint = load_lint(os.path.join(args.baseline, "lint-gates.jsonl"))
        if lint is not None and ref_lint is not None:
            lint.update(ref_lint)
    out = os.path.join(results, "figures")
    os.makedirs(out, exist_ok=True)
    fig_success(data, out)
    fig_components(data, out)
    fig_gates(data, out, lint)
    fig_eol(data, out)
    if LAYOUT == "final":
        fig_without_g6(data, out)
    print(f"figures written to {out}")


if __name__ == "__main__":
    main()
