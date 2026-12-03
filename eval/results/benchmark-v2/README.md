# Results on benchmark v2: the final study

The final study, run with `eval/runs/final.sh` on the 134 projects of
[`eval/benchmark/v2.yaml`](../../benchmark/v2.yaml) from 28 to 29 November
2026. Everything is in [`2026-11-28/`](2026-11-28/). How to recreate the
reports, analyses and figures from these files, and how to run the study
again, is in [`../../REPRODUCE.md`](../../REPRODUCE.md).

## One snapshot

Every arm ran on the same snapshot, so the arms can be compared with each
other:

- **Code:** commit `00a1654` for every arm, as each `*.runs.jsonl` records.
- **Projects:** the 134 of `v2.yaml` (sha256 `583b66c7…`), each measured in
  every arm. No attempt was left unmeasured (no harness errors, no invalid
  projects).
- **Originals:** one O′ per project, built at the start and shared by every
  arm (`MAX_ORIGINAL_AGE=96h`).
- **Scanner:** Trivy 0.75.0 with the database of 27 November 2026
  (`2026-11-27T19:05:47Z`), downloaded before the study and not updated during
  it.
- **Model:** `qwen3.8-27b-fp16`, temperature 0.7, seed 1000 + repetition.
- **Base image tables:** measured once, before any arm, into `bases.jsonl`,
  and replayed by every arm that uses them.

## The arms

| Arm | Pipeline (stages) | Repetitions | Records | Question it answers |
|---|---|---:|---|---|
| `Rebase` | `baseimage,rebase`, end of life ignored | 1 | `rule.jsonl` | the rule alone: move the final stage to the table's base with the lowest V |
| `Rebase-EOL` | `baseimage,rebase`, end of life avoided | 1 | `rule-eol.jsonl` | does avoiding end-of-life releases help the rule? |
| `W0` | `generate` | 3 | `w0.jsonl` | the model alone, given the Dockerfile and its scan report; the reference for the model arms |
| `W0+W1+W2-EOL` | `baseimage,generate,verify` | 3 | `w2eol.jsonl` | the full model pipeline: the model chooses from the end-of-life-aware table, and its candidate is verified and repaired |
| `Hybrid` | `baseimage,rebase,generate,verify` | 3 | `hybrid.jsonl` | the rule chooses the base, the model adapts the rest and must keep that base |
| `Hybrid+B` | `baseimage,rebase,generate,verify,build` | 3 | `hybrid-b.jsonl` | the Hybrid with build feedback: the candidate is built with placeholders for the project's files, and build errors go back to the model |

The rule is deterministic, so its one repetition stands for three. Success
uses the refined G6 (a new critical or high finding counts only in a package
new to C), and so do the reports.

## Files

In `2026-11-28/`:

| File | Content |
|---|---|
| `<arm>.jsonl` | one record per attempt: both Dockerfiles, every gate with its reason, the measurements, the model's token usage per call, model, seed, prompt hash and latency |
| `<arm>.runs.jsonl` | what produced each run: code commit, model, full prompt, benchmark checksum, Trivy and database versions, flags, and the replayed tables with their checksum |
| `<arm>-scans/` | the scan of every image the records refer to, one `<digest>.json` each, listing every package of the image |
| `<arm>-report.md` | success (pass@k with its 95% Wilson interval, per attempt, majority), ΔV, fix rate, ΔS, gate failures, the end-of-life split, and the sections of the stages the arm runs (verify and repair, build feedback, base image candidates) |
| `<arm>-failures.txt` | every failed attempt, one line each, with the gate it failed and why; `sleeko-eval failures --out <arm>-failures <arm>.jsonl` writes it and, into `<arm>-failures/`, both Dockerfiles and the gates of each failed attempt (not committed: the records hold the same Dockerfiles, and the command recreates the folders exactly) |
| `w0-vs-w2eol.md`, `rule-vs-rule-eol.md`, `rule-eol-vs-w2eol.md`, `w2eol-vs-hybrid.md`, `rule-eol-vs-hybrid.md`, `hybrid-vs-hybrid-b.md` | pairwise comparisons: McNemar on the solved projects, Wilcoxon on ΔV and ΔS |
| `analysis.md`, `lint-gates.jsonl` | G7 (no new lint errors, with the pinned Hadolint), success under other definitions, the G3 tests and the G5 audit; G7 per attempt |
| `build-failures.md` | G4 failures by cause, per arm, with the line each was classified by |
| `ecosystems.md` | quality of service by language and distro family: solved projects, G3's coverage of the pinned versions, and the projects offered a base image table |
| `secrets.md` | the projects whose original Dockerfile has a value the pipeline removes as a likely secret before the model sees it |
| `cost.md` | model calls, prompt and completion tokens, latency and energy of a proposal per arm, from the gateway's token counts; the energy is an upper bound, 400 W (the maximum board power of the NVIDIA H100 NVL that served the model) times the model's share of the latency |
| `figures/` | success, ΔV and ΔS, gate failures (G6 is the refined one, and G7 from `lint-gates.jsonl`), success split by end of life, and projects solved with G6 and with every gate but G6 (PDF and PNG) |
| `run.log` | the log of the whole study, including its two stopped starts |

### The base image tables

`bases.jsonl` holds the table of every project, as every arm replayed it. It
was measured in three steps:

- The first start (`bases-first-start.log`) stopped before any arm: six
  projects use retired `mcr.microsoft.com/dotnet/core/*` images, whose tag
  list the registry no longer serves. The code was fixed to give such a
  project no table (commit `7d05f69`).
- The second (`bases.log`, written to `bases.before-retry.jsonl`) measured
  126 projects; 8 failed, all on Docker Hub's rate limit (HTTP 429).
- Those 8 were measured again on their own (`bases-8.log`, `bases-8.jsonl`),
  and their lines replaced the failed ones. The result is `bases.jsonl`.

Then the arms ran. As `run.log` records, the run was stopped and resumed four
times (resuming at 19:36, 21:35 and 01:21, and at 12:50 after a computer
restart), and it paused twice on its own while the model's gateway could not
be reached. Each resume skips the attempts already measured. The records an
interruption cut off were removed from the records, and those attempts ran
again.
