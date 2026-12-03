# S9 analyses

Recomputed from the records (size tolerance 10.0%). Recomputing the success rule as measured reproduces the recorded outcome of every attempt: 0 mismatches.

## Success under other definitions

Solved: images with at least one successful repetition (pass@3); per attempt: successful attempts over attempts. McNemar compares images solved by one pipeline only.

| Definition | `Rebase` solved | per attempt | `Rebase-EOL` solved | per attempt | `W0` solved | per attempt | `W0+W1+W2-EOL` solved | per attempt | `Hybrid` solved | per attempt | `Hybrid+B` solved | per attempt | Rebase → Rebase-EOL | Rebase-EOL → W0 | W0 → W0+W1+W2-EOL | W0+W1+W2-EOL → Hybrid | Hybrid → Hybrid+B | Rebase → Hybrid+B |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|---|---|---|---|
| as measured (G1–G6) | 16/134 (11.9%) | 11.9% | 12/134 (9.0%) | 9.0% | 19/134 (14.2%) | 5.5% | 22/134 (16.4%) | 9.0% | 27/134 (20.1%) | 8.7% | 28/134 (20.9%) | 12.2% | 1 vs 5, p = 0.219 | 15 vs 8, p = 0.21 | 12 vs 9, p = 0.664 | 11 vs 6, p = 0.332 | 5 vs 4, p = 1 | 20 vs 8, p = 0.0357 |
| with G7 (lint) | 16/134 (11.9%) | 11.9% | 12/134 (9.0%) | 9.0% | 19/134 (14.2%) | 5.5% | 22/134 (16.4%) | 9.0% | 27/134 (20.1%) | 8.7% | 28/134 (20.9%) | 12.2% | 1 vs 5, p = 0.219 | 15 vs 8, p = 0.21 | 12 vs 9, p = 0.664 | 11 vs 6, p = 0.332 | 5 vs 4, p = 1 | 20 vs 8, p = 0.0357 |
| without G6 | 27/134 (20.1%) | 20.1% | 24/134 (17.9%) | 17.9% | 24/134 (17.9%) | 7.2% | 37/134 (27.6%) | 15.7% | 40/134 (29.9%) | 14.2% | 43/134 (32.1%) | 19.2% | 2 vs 5, p = 0.453 | 14 vs 14, p = 1 | 22 vs 9, p = 0.0294 | 10 vs 7, p = 0.629 | 7 vs 4, p = 0.549 | 23 vs 7, p = 0.00522 |
| softer G6 (no more critical + high than O′) | 27/134 (20.1%) | 20.1% | 24/134 (17.9%) | 17.9% | 24/134 (17.9%) | 7.2% | 35/134 (26.1%) | 15.2% | 39/134 (29.1%) | 13.9% | 42/134 (31.3%) | 18.4% | 2 vs 5, p = 0.453 | 14 vs 14, p = 1 | 20 vs 9, p = 0.0614 | 11 vs 7, p = 0.481 | 7 vs 4, p = 0.549 | 22 vs 7, p = 0.00813 |
| G5 accepting shell/exec forms of the same command | 16/134 (11.9%) | 11.9% | 12/134 (9.0%) | 9.0% | 19/134 (14.2%) | 5.5% | 22/134 (16.4%) | 9.0% | 27/134 (20.1%) | 8.7% | 28/134 (20.9%) | 12.2% | 1 vs 5, p = 0.219 | 15 vs 8, p = 0.21 | 12 vs 9, p = 0.664 | 11 vs 6, p = 0.332 | 5 vs 4, p = 1 | 20 vs 8, p = 0.0357 |

Pairs read "images solved only by the later pipeline vs only by the earlier".

## G7: no new lint errors

Hadolint error-level findings in C whose rule O′ does not have (the rule W1's lint check uses), computed after the runs for every measured attempt.

| Pipeline | G7 fails | Not checked |
|---|---:|---:|
| `Rebase` | 0 | 0 |
| `Rebase-EOL` | 0 | 0 |
| `W0` | 9 | 0 |
| `W0+W1+W2-EOL` | 2 | 0 |
| `Hybrid` | 2 | 0 |
| `Hybrid+B` | 3 | 0 |

## G3: invented tags and versions

| Pipeline | Attempts checked | G3 fails | Images with a G3 failure |
|---|---:|---:|---:|
| `Rebase` | 134 | 0 (0.0%) | 0 |
| `Rebase-EOL` | 134 | 0 (0.0%) | 0 |
| `W0` | 402 | 120 (29.9%) | 70 |
| `W0+W1+W2-EOL` | 402 | 18 (4.5%) | 17 |
| `Hybrid` | 402 | 20 (5.0%) | 18 |
| `Hybrid+B` | 402 | 11 (2.7%) | 10 |

| Pair | Images failing only in A / only in B | McNemar p | Wilcoxon on failing repetitions per image (B − A): n, W+, p |
|---|---:|---:|---|
| Rebase → Rebase-EOL | 0 / 0 | 1 | n = 0, W+ = 0, p = 1 |
| Rebase-EOL → W0 | 0 / 70 | 1.69e-21 | n = 70, W+ = 2485, p = 1.69e-21 |
| W0 → W0+W1+W2-EOL | 54 / 1 | 3.11e-15 | n = 66, W+ = 18.5, p = 1e-18 |
| W0+W1+W2-EOL → Hybrid | 7 / 8 | 1 | n = 16, W+ = 76.5, p = 0.804 |
| Hybrid → Hybrid+B | 12 / 4 | 0.0768 | n = 17, W+ = 36, p = 0.049 |
| Rebase → Hybrid+B | 0 / 10 | 0.00195 | n = 10, W+ = 55, p = 0.00195 |

## G5 audit: runtime contract changes

Each setting a G5 contract failure reported, by kind. "Same command, shell vs exec form" runs the same program and is a candidate false positive (it differs in signal handling as PID 1); the definition "G5 accepting shell/exec forms" above counts it as a pass.

| Change | `Rebase` | `Rebase-EOL` | `W0` | `W0+W1+W2-EOL` | `Hybrid` | `Hybrid+B` |
|---|---:|---:|---:|---:|---:|---:|
| CMD: changed | 0 | 0 | 5 | 3 | 1 | 2 |
| CMD: same command, shell vs exec form | 0 | 0 | 1 | 0 | 0 | 0 |
| ENTRYPOINT: set ↔ unset | 0 | 0 | 3 | 3 | 2 | 3 |
| EXPOSE: changed | 0 | 0 | 1 | 1 | 2 | 1 |
| USER: changed | 0 | 0 | 1 | 0 | 1 | 0 |
| WORKDIR: changed | 0 | 0 | 5 | 0 | 4 | 0 |
| **attempts failing G5 on the contract** | 0 | 0 | 12 | 6 | 7 | 4 |
| **attempts failing G5 on the smoke test** | 6 | 5 | 27 | 39 | 42 | 59 |
