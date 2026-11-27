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
"""Tokens and energy of a proposal per pipeline, from the gateway's usage.

    python3 eval/plots/energy.py [--wh-per-1k-output X [--wh-per-1k-input Y]]
                                 [--gpu-watts W] RESULTS.jsonl... [--out OUT.md]

reads the records of any runs and, per pipeline, the model calls, prompt and
completion tokens and latency of a proposal, from each record's `usage` (the
gateway's own count of every call; records written before it was recorded
are left out and counted). A pipeline without a model (the rule alone) costs
no tokens.

The energy of the model's inference is estimated in either or both of two
ways, from figures the script does not assume:

- from the tokens: --wh-per-1k-output (and --wh-per-1k-input, 0 by default,
  as generation dominates) in Wh per 1000 tokens of the serving model, for
  example from EcoLogits' methodology for a dense model of its parameter
  count, cross-checked with measurements such as the ML.ENERGY Leaderboard;
- from the hardware: --gpu-watts, the average power of the GPUs serving the
  model while it answers, times the proposal's latency less the build stage's
  builds (`build_ms`). That is the rest of the pipeline run, queueing at a
  shared server included, and measuring the base image tables when they are
  not replayed (eval/runs/final.sh replays them), so it is an upper bound.

Only the model's inference is counted, not the harness's builds and scans,
which every pipeline, the rule included, pays alike.
"""

import argparse
import json
import statistics
import sys
from collections import defaultdict


def proposals(files):
    """Yields (pipeline, usage list, latency_ms without the build stage's
    builds) per counted attempt, the
    last record of an attempt winning as in the reports, and counts the
    attempts without usage per pipeline."""
    last = {}
    for f in files:
        with open(f) as fh:
            for line in fh:
                line = line.strip()
                if not line:
                    continue
                r = json.loads(line)
                if "item" not in r:
                    # a run info line: RESULTS.runs.jsonl, as a glob of a
                    # results directory picks it up with the records
                    continue
                if r.get("status") in ("infra_error", "item_invalid"):
                    continue
                last[(r["pipeline"], r["item"], r["repetition"])] = r
    out, missing = [], defaultdict(int)
    for (p, _, _), r in sorted(last.items()):
        rounds = r.get("llm_rounds", 0)
        usage = r.get("usage")
        if rounds and (usage is None or any(u is None for u in usage)):
            missing[p] += 1
            continue
        # The build stage's builds are the harness's, not the model's.
        out.append((p, usage or [], r.get("latency_ms", 0) - r.get("build_ms", 0)))
    return out, missing


def summarize(rows, wh_out, wh_in, watts):
    per = defaultdict(list)
    for p, usage, latency in rows:
        prompt = sum(u["prompt_tokens"] for u in usage)
        completion = sum(u["completion_tokens"] for u in usage)
        e = {}
        if wh_out is not None:
            e["tokens"] = (completion * wh_out + prompt * wh_in) / 1000
        if watts is not None:
            e["power"] = watts * (latency / 1000) / 3600 if usage else 0.0
        per[p].append({"calls": len(usage), "prompt": prompt, "completion": completion, "latency": latency / 1000, "energy": e})
    return per


def fmt_wh(xs):
    return f"{statistics.mean(xs):.3g} Wh (median {statistics.median(xs):.3g})"


def write(per, missing, wh_out, wh_in, watts, out):
    lines = ["# Tokens and energy per proposal", ""]
    lines.append("From the gateway's token usage in each record; the model's inference only. ")
    if wh_out is not None:
        lines.append(f"Energy from tokens: {wh_out:g} Wh per 1000 completion tokens, {wh_in:g} per 1000 prompt tokens. ")
    if watts is not None:
        lines.append(f"Energy from the hardware: {watts:g} W of serving GPUs times the proposal's latency (an upper bound: the whole pipeline run, queueing and any table measuring included). ")
    lines += ["", "| Pipeline | Proposals | Calls (mean) | Prompt tokens (mean) | Completion tokens (mean) | Latency (mean) |"
              + (" Energy from tokens |" if wh_out is not None else "") + (" Energy from power |" if watts is not None else ""),
              "|---|---:|---:|---:|---:|---:|" + ("---:|" if wh_out is not None else "") + ("---:|" if watts is not None else "")]
    for p in sorted(per):
        rows = per[p]
        cell = f"| `{p}` | {len(rows)} | {statistics.mean(r['calls'] for r in rows):.2f} | {statistics.mean(r['prompt'] for r in rows):,.0f} | " \
               f"{statistics.mean(r['completion'] for r in rows):,.0f} | {statistics.mean(r['latency'] for r in rows):.1f} s |"
        if wh_out is not None:
            cell += f" {fmt_wh([r['energy']['tokens'] for r in rows])} |"
        if watts is not None:
            cell += f" {fmt_wh([r['energy']['power'] for r in rows])} |"
        lines.append(cell)
    if missing:
        lines += ["", "Left out, written before the records carried usage: "
                  + ", ".join(f"`{p}` {n}" for p, n in sorted(missing.items())) + " attempts."]
    text = "\n".join(lines) + "\n"
    if out:
        with open(out, "w") as fh:
            fh.write(text)
    else:
        sys.stdout.write(text)


def main():
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("records", nargs="+")
    ap.add_argument("--out")
    ap.add_argument("--wh-per-1k-output", type=float, help="Wh per 1000 completion tokens of the serving model")
    ap.add_argument("--wh-per-1k-input", type=float, default=0.0, help="Wh per 1000 prompt tokens (default 0)")
    ap.add_argument("--gpu-watts", type=float, help="average power of the serving GPUs, in W")
    a = ap.parse_args()
    rows, missing = proposals(a.records)
    if not rows:
        sys.exit("no record carries the gateway's usage")
    per = summarize(rows, a.wh_per_1k_output, a.wh_per_1k_input, a.gpu_watts)
    write(per, missing, a.wh_per_1k_output, a.wh_per_1k_input, a.gpu_watts, a.out)


if __name__ == "__main__":
    main()
