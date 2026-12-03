# Benchmark definitions

Manifests for `sleeko-eval` (see `cmd/sleeko-eval` and `pkg/eval`). Only
manifests and scripts live here: no source trees, no images. Each item names a
repository at a full commit SHA, and the harness clones it.

```yaml
items:
  - id: awesome-compose-flask        # [a-z0-9._-]
    source: demo                     # d3 | flake4dock | demo
    repo: https://github.com/docker/awesome-compose
    commit: <40-character SHA>
    context: flask/app               # relative to the repository root
    dockerfile: flask/app/Dockerfile # relative to the repository root
    build_args: {}                   # optional
    platform: linux/amd64            # optional, the default
    target: builder                  # optional; empty builds the final stage
    distro_family: alpine            # the report's split
    language: python                 # optional, for the diversity table
    smoke:
      entrypoint: ""                 # optional ENTRYPOINT override
      command: ["-c", "import app"]  # optional; replaces CMD
      exit_code: 0
      timeout: 2m                    # optional, the default
      run_for: 10s                   # optional: "container starts" instead
```

A smoke test runs the image and compares the exit code. With `run_for` it is
the generic "container starts" test for services: it passes when the container
is still running after that long, or has already exited with `exit_code`.

Unknown fields are rejected. `pkg/eval`'s tests load every `*.yaml` here, so a
manifest that stops parsing fails the build.

## Files

- `sanity.yaml`: two items for the harness's no-op sanity check.
- `candidates/`: imported items, not yet known to build. `demo.yaml` is a
  hand-written list from `docker/awesome-compose`; `d3.yaml` comes from D³
  (`import/d3`), one item per (repository, Dockerfile, target), at the parent
  of the commit whose CI build failed. `flake4dock.yaml` is a sample of
  FLAKE4DOCK's non-flaky Dockerfiles (`import/flake4dock`), weighted towards
  the ecosystems the benchmark is thin on; the dataset has no commits or
  paths, so each is recovered from git by matching the Dockerfile's content.
  The same seed with larger counts draws a superset, so the 2026-11-27 draw
  (499 items) keeps the 2026-10-15 one (206) unchanged.
- `v1.yaml`: the benchmark of the TDK report (57 items): candidates that
  built, passed their smoke test and measured cleanly with a no-op pipeline,
  chosen by `import/select`.
- `v2.yaml`: v1 and 77 more FLAKE4DOCK items (134), for the final study. Its
  header says what was tried and why the rest were left out.

## Selecting items

```sh
# 1. import (D³'s dataset file is in Git LFS in github.com/dw763j/Cadre)
go run ./eval/benchmark/import/d3 -in dataset_valid_fixed_params_with_dockerfile_relative.json \
  -repos 500+_repos.json -out eval/benchmark/candidates/d3.yaml

# 2. build, scan and smoke-test candidates unchanged
bin/sleeko-eval run --pipeline noop --reps 1 --build-timeout 10m --out filter.jsonl \
  --manifest eval/benchmark/candidates/demo.yaml
bin/sleeko-eval run --pipeline noop --reps 1 --build-timeout 10m --out filter.jsonl \
  --manifest eval/benchmark/candidates/d3.yaml --items d3-...,d3-...

# 3. keep what passed; prints why the rest failed and the diversity table
go run ./eval/benchmark/import/select -results filter.jsonl -out eval/benchmark/v1.yaml \
  -keep eval/benchmark/v1.yaml -target 60 -max-per-language 9 \
  eval/benchmark/candidates/*.yaml
```

v2 grew v1 the same way. It drew more FLAKE4DOCK items, filtered the
untried ones and those cut short by harness errors into new files, and
selected over all the results at once. `select` reads each item's last
record, so the newer file goes last:

```sh
go run ./eval/benchmark/import/flake4dock -in repo_non_flaky_dataset.json.gz \
  -out eval/benchmark/candidates/flake4dock.yaml -seed 1 \
  -sample ruby=60,php=60,rust=40,java=60,dotnet=40,node=60,elixir=25,ubuntu=30,debian=30,alpine=30,other=45,python=25,golang=25
bin/sleeko-eval run --pipeline noop --reps 1 --concurrency 3 --build-timeout 10m \
  --manifest eval/benchmark/candidates/flake4dock.yaml --items f4d-...,f4d-... --out filter-v2.jsonl
cat filter-v1.jsonl filter-v2.jsonl > filter.jsonl
go run ./eval/benchmark/import/select -results filter.jsonl -out eval/benchmark/v2.yaml \
  -keep eval/benchmark/v1.yaml -target 180 -max-per-language 25 -exclude ... \
  eval/benchmark/candidates/*.yaml
```

On these old projects about one candidate in four passed (97 of 367 on
2026-11-27): most of the rest failed to build (dead package mirrors, removed
base image tags, builds over the 10-minute limit), and about a fifth failed
the generic smoke test. The final study's six arms take about 14 minutes per
item at concurrency 3, so v2's 134 items fit in about 31 hours.

`select` favours variety over volume: the `-keep` manifest's passing items
stay; the rest are added one at a time from the language with the fewest
items so far, then the distro family with the fewest, then the smallest image.
`-max-per-language` and `-target` leave out good candidates on purpose.
It also drops images the scanner cannot see: a non-scratch image whose O′ scan
finds nothing is almost always one Trivy has no advisories for (Ubuntu 14.04,
16.04) or one that deleted its package database, and on such an image a
candidate moving to a supported base would wrongly look worse
(`-allow-zero-v` keeps them). `-exclude` leaves out named items regardless,
for cases the tool cannot detect itself; say why in the manifest header.

Docker Hub allows 100 anonymous pulls an hour, and every build pulls its base
images; `docker login` raises that. A build that hits the limit is recorded as
a harness error and retried by the next run with the same `--out`.

## Running

```sh
go build -o bin/sleeko-eval ./cmd/sleeko-eval

bin/sleeko-eval db                     # once: download the Trivy database
bin/sleeko-eval run --manifest eval/benchmark/sanity.yaml --pipeline noop --reps 1 --out noop.jsonl
bin/sleeko-eval report noop.jsonl
```

For a real pipeline, set the adapter's `LLMGW_*` variables and pass its stages,
e.g. `--pipeline generate --name W0`; `eval/runs/w0.sh` is the W0 measurement
as one command, and `eval/runs/w1.sh` (`generate,verify`) is W0+W1, to run
right after it so both use the same O′ builds. W1 records each verify round
per attempt; the report adds per-check failure rates before and after repair
and the repair rounds used. Since the TDK report, its `kept_stages` check
fails a candidate that removed a stage of the original which a `FROM` or
`COPY --from` still names (BuildKit would then pull an image of that name),
or the stage the item builds (`target`), so the repair round restores it;
over the study's candidates it flags 3, all of which failed G4. Reports
leave the check out where it never failed, so the study's read as before.
`eval/runs/w2.sh` (`baseimage,generate,verify`)
is W0+W1+W2: first `sleeko-eval bases` measures each item's base image table
(official images only, and none for a retired repository whose tags the
registry no longer lists, such as `mcr.microsoft.com/dotnet/core/*`; same
image, distribution family and major version, no older than the current
base; up to 4 candidates, the current release line first) with the same
Trivy and database, pulling by digest through the Docker login, and caching
scans by digest; then the run offers each table in the
prompt. Records carry `base_image` (the table, the chosen final base of the
built target, `changed`, `off_table`), and the report counts kept, from-table,
off-table and lowest-V choices. Every scanned image (O′, C, table rows) records
`eosl`: Trivy reports its distribution release past its end of life, where
advisories stop and V reads low (31 of the 57 items' O′). The report splits
results by O′ end of life / supported and counts candidates that moved off an
end-of-life release, or onto one. `--base-eol avoid`, the default since the
TDK report, makes the tables end-of-life-aware: they mark the rows on an
end-of-life release and tell the model to choose a supported one when the
table has one, even at a higher V, since an end-of-life image's V reads low;
rebase's rule (`Table.Best`) does the same, and the verify stage's `eol_base`
check fails a final base still on an end-of-life release when the table
offered a supported one, so the repair round moves it. `--base-eol ignore`
keeps the report's tables and rule, choosing by V alone, for the ablation;
the run info records which. For records since the refined G6, the report
also gives the cost of such moves: the attempts on an end-of-life O′ whose
candidate does not build (G4) or fails G5.
The hybrid (`baseimage,rebase,generate,verify`) lets the rule choose the base
and the model adapt the rest: `rebase` moves the final stage to the table's
best candidate (or keeps the current base when none is better), the model
gets that Dockerfile and a section saying the base is fixed instead of the
table, and the verify stage's `kept_base` check fails a candidate that
changes it. Without a table it is W0+W1. `sleeko-eval prompts` does not
reconstruct its calls; its records carry the gateway's token usage.
The build stage (`build`, after `verify`; Hybrid+B is the hybrid with it)
builds the candidate as production would, where only the image is there,
not its sources: with the item's platform, target and build arguments, but
in a context holding an empty placeholder at each path the Dockerfile
copies from it (`pipeline.Placeholders`), without the project's
.dockerignore. When it does not build, the model is shown what failed (the
failing instruction, the lines of its output that look like errors and its
last ones, and the build's error, read from BuildKit's whole log by
`pipeline.ParseBuildLog`; the record's G4 reason keeps only the log's tail,
which often cuts the cause off), told that the files were placeholders so
an error may come from them alone, and asked to fix the rest, or to return
the Dockerfile unchanged when nothing else is wrong, which ends the stage,
and never to make a command ignore its failure. Up to 2 rounds; a repair is
first checked as verify checks, and built only when it fails no more checks
than the candidate it repairs. It is taken when it builds, or when its
build gets past the step that failed while keeping that step's work; one
that masks the failure (`|| true`, `|| exit 0`, `set +e`: `masked`) or
deletes the failing work is never taken, as its build says nothing about
the real one. The first repair taken that builds ends the stage; otherwise
the candidate is the last one taken, the original when none was. A build over the time limit is not repaired, and one
the machine broke makes the attempt a harness error. The placeholder build
is not measured: G4 builds C for real as for every pipeline. Records carry
`build_rounds` (each build, the excerpt the model was shown, `accepted`,
`masked`, `unchanged`, its time) and `build_ms`, the part of `latency_ms` spent building; the
failed builds' whole logs and their placeholder contexts stay next to
their candidates in the work directory. Each repair records what the
failing instruction did that it no longer does (`dropped`: a RUN's programs
and the packages it installs, by name, a COPY's or ADD's sources, a FROM's
image) and `deleted` when that is all of it, judged against the candidate
taken; the report counts the repairs masked, deleting and giving up part
of the work, and sets the kept candidate's placeholder build against its
real one (G4), which shows how often a production build would have judged
it right. Only the harness
can build: the adapter refuses the stage. The build log is shown as it is,
so a build argument it echoes reaches the model; the benchmark's build
arguments hold no secrets.
`eval/runs/final.sh` is the final study: W0, the rule alone ignoring end of
life (`Rebase`) and avoiding it (`Rebase-EOL`), W0+W1+W2-EOL, the hybrid
and the hybrid with the build stage (Hybrid+B), on one snapshot of the base
images. `sleeko-eval bases` measures the tables
once, before any arm, and every arm replays them (`run --tables` reads its
output as well as records); `bases` measures a project again when measuring
failed or dropped candidates, and fails when one still has no table for
such a reason, which `run --tables` refuses, so no arm runs a project
without the table the others had.
G3 checks that the candidate's base image tags and apt/pip pins exist
(`pkg/verify`'s existence checks; pins are skipped when the Dockerfile adds
package sources). A G3 failure fails the attempt, but C is still built and
measured, so G3's own mistakes would show as "G3 fails, C builds".
G6 is recorded under two IDs: `G6_new_packages` (no critical or high ID in
a package new to C, so a finding the scanner only now reports in a package
O′ already had, typically after moving off an end-of-life release, does not
count) and `G6_no_new_severe` (the TDK report's: no critical or high ID O′'s
scan does not report). Success, the reports, the analyses and the failure
listings use `G6_new_packages` only; `G6_no_new_severe` stays in the records
but is not used, since it counts those end-of-life findings as new. Records
from before `G6_new_packages` have only `G6_no_new_severe`, which their
success used. The refined G6 does not know which packages pip and npm
vendor inside themselves (pip's `urllib3` and `msgpack`, npm's `undici`) or
an interpreter image bundles (`setuptools`; Ruby's default gems, as from
Ruby 2.5 `date`, `stringio`, `webrick` and `zlib` carry a gemspec the
scanner reads, where Ruby 2.3 ships the same libraries without one): when
C's newer base brings a pip, npm or interpreter whose bundled packages the
scanner lists and O′'s did not, their findings count as new to C, though
neither the model nor the rule added them. In a seven-project smoke run of
the end-of-life-aware rule alone, this failed three of its moves.
G5 reads a working directory the image config leaves unset as `/`, where
Docker starts the container, so a newer base that sets `/` explicitly does
not change the contract. The TDK report's records compared them as
written: three of their G5 failures are `WORKDIR "" -> "/"` alone
(`d3-projectdiscovery-httpx` repetition 1 in W0, W0+W1 and the baseline);
the W0 and W0+W1 ones would otherwise succeed, though the project counts as
solved in both through its other repetitions. Their records, and reports
from them, keep the gate as it was measured.
The run scripts fix the LLM's sampling (`LLMGW_TEMPERATURE` 0.7,
`LLMGW_SEED` 1000); repetition n of an attempt uses seed 1000 + n for all its
LLM calls, so repetitions differ but every attempt can be replayed. Records
and run info carry both.
`eval/runs/study.sh` is the whole study: it refuses to start when the LLM
gateway does not answer, runs w0.sh, w1.sh and w2.sh with
`MAX_ORIGINAL_AGE=96h` so all three share W0's O′ images, then runs them once
more to retry harness errors. An attempt whose LLM call never reached the
gateway (off the network, an outage) is a harness error, retried on resume,
not a pipeline failure; that includes a repair call the pipeline would
otherwise absorb. The run then starts no new attempt until the gateway
answers again, checked once a minute, so an outage (an expired VPN
session) pauses it instead of turning every remaining attempt into a
harness error; renewing the session lets it carry on.
After a study, `sleeko-eval analyze --out analysis.md w0.jsonl w1.jsonl
w2.jsonl` runs the S9 analyses from the records: success under other
definitions (with G7, a lint gate computed afterwards with the pinned Hadolint; without
G6; a softer G6; G5 accepting shell/exec forms of the same command), each with pass@3 and McNemar per pipeline pair; G3 failures with
paired tests; and an audit of G5's runtime-contract failures. It first checks
that recomputing the recorded success reproduces it exactly. Figures for the
paper: `python3 eval/plots/figures.py RESULTS_DIR` (requirements in
`eval/plots/requirements.txt`) writes PDF and PNG to `RESULTS_DIR/figures/`.
`sleeko-eval compare --a W0 --b W0+W1` gives
McNemar on per-image success (an image is solved when at least one repetition
succeeds, pass@k; majority is reported as a sensitivity analysis) and
Wilcoxon signed-rank on per-image ΔV and ΔS, both exact. Record statuses: `measured`, `optimizer_failed` (counts as a
failed attempt), `item_invalid` (the item's own O′ does not build or start;
skipped on resume) and `infra_error` (the machine's fault, e.g. BuildKit
OOM-killed; retried on resume). `--max-original-age 12h` rebuilds a cached O′
older than that, so a session's attempts all compare against one snapshot of
the base images. `sleeko-eval db` refuses to replace the pinned Trivy database
without `--replace`. `sleeko-eval failures --gate G2_no_invention --out DIR`
lists failed attempts with a diff and saves them as test fixtures.

What a run leaves next to `--out results/w0.jsonl`:

- `w0.jsonl`: one record per attempt: gates with reasons, components, O′/C
  digests, sizes and severity counts, both Dockerfiles, LLM rounds, latency,
  model, prompt hash, Trivy DB.
- `w0.runs.jsonl`: one line per invocation: the sleeko commit (`-dirty` if
  the tree had uncommitted changes), pipeline stages, model, API base URL (not
  the key), token budget, the prompt text, the manifest's SHA-256 and items,
  every flag, the weights, Trivy image and DB, Docker and buildx versions. A
  resume whose code, pipeline, model, prompt, budget, manifest or DB differs
  from the first is refused (`--allow-mixed-runs` overrides).
- `w0-scans/<digest>.json`: the full scan of every O′ and C the records refer
  to, with every package of the image, so results can be analysed per CVE
  and per package without the work directory.
- `report` and `failures` derive the rest from these files. Runs need git and Docker with buildx;
Trivy runs from its pinned container image unless `--trivy-image ""` selects a
local `trivy` binary. The working directory (`--work`) defaults to the user
cache directory, outside the repository.
