## Pipeline `W0+W1+W2-EOL`

Solved: images with at least one successful repetition (pass@k), with its 95% Wilson interval. Per attempt: successful attempts over attempts, what one call gives. Majority: images where most repetitions succeed (sensitivity). ΔV, fix rate and ΔS summarise the successful attempts.

| Group | Images | Attempts | Solved | 95% CI (Wilson) | Per attempt | Majority | ΔV median (IQR) | Fix rate median (IQR) | Nothing to fix | ΔS median (IQR) |
|---|---:|---:|---:|---|---:|---:|---|---|---:|---|
| all | 134 | 402 | 22 (16.4%) | [11.1%, 23.6%] | 9.0% | 7.5% | 33.2% (29.7%–86.7%) | 98.5% (37.1%–100.0%) | 0 | 0.9% (-3.2%–13.9%) |
| alpine | 56 | 168 | 9 (16.1%) | [8.7%, 27.8%] | 9.5% | 7.1% | 31.0% (29.9%–66.3%) | 100.0% (84.1%–100.0%) | 0 | 0.6% (-3.2%–9.4%) |
| debian | 58 | 174 | 10 (17.2%) | [9.6%, 28.9%] | 9.2% | 8.6% | 59.6% (8.3%–91.7%) | 70.4% (14.6%–100.0%) | 0 | 1.0% (-6.4%–8.5%) |
| photon | 1 | 3 | 0 (0.0%) | [0.0%, 79.3%] | 0.0% | 0.0% | – | – | 0 | – |
| redhat | 2 | 6 | 1 (50.0%) | [9.5%, 90.5%] | 16.7% | 0.0% | 0.1% (0.1%–0.1%) | 0.0% (0.0%–0.0%) | 0 | -0.7% (-0.7%–-0.7%) |
| scratch | 4 | 12 | 0 (0.0%) | [0.0%, 49.0%] | 0.0% | 0.0% | – | – | 0 | – |
| ubuntu | 13 | 39 | 2 (15.4%) | [4.3%, 42.2%] | 7.7% | 7.7% | 86.2% (65.8%–87.2%) | 100.0% (62.5%–100.0%) | 0 | 36.5% (32.7%–52.1%) |
| O′ end of life | 101 | 303 | 17 (16.8%) | [10.8%, 25.3%] | 9.9% | 8.9% | 33.2% (29.8%–87.7%) | 100.0% (42.4%–100.0%) | 0 | 0.7% (-3.5%–13.9%) |
| O′ supported | 33 | 99 | 5 (15.2%) | [6.7%, 30.9%] | 6.1% | 3.0% | 22.8% (0.3%–69.7%) | 25.0% (25.0%–78.8%) | 0 | 1.6% (0.4%–12.0%) |

| Failure | Attempts | Share of attempts |
|---|---:|---:|
| G1_parse | 0 | 0.0% |
| G2_no_invention | 0 | 0.0% |
| G3_versions_exist | 18 | 4.5% |
| G4_build | 205 | 51.0% |
| G5_behaviour | 45 | 11.2% |
| G6_new_packages | 79 | 19.7% |
| optimizer produced no candidate | 0 | 0.0% |

Not measured (harness errors or invalid items, excluded above): 0 attempts.

End of life (as the scanner reports it; V misses findings disclosed since): O′ is past its end of life in 146 of 197 attempts with C scanned; C moved off it in 76 (52.1% of those), and onto it from a supported O′ in 0.
On an end-of-life O′ (303 attempts), C does not build (G4) in 157 (51.8%) and builds but fails G5 in 40 (13.2%).

### Verify and repair (W1)

402 attempts verified; the generated candidate failed a check in 120, and repair fixed 98 of those.

| Check | Generated candidate fails | Kept candidate fails |
|---|---:|---:|
| parse | 2 (0.5%) | 0 (0.0%) |
| context_copies | 1 (0.2%) | 0 (0.0%) |
| kept_stages | 19 (4.7%) | 0 (0.0%) |
| dropped_run | 0 (0.0%) | 0 (0.0%) |
| base_tag_exists | 52 (12.9%) | 17 (4.2%) |
| apt_version_exists | 5 (1.2%) | 1 (0.2%) |
| pip_version_exists | 0 (0.0%) | 0 (0.0%) |
| fix_version | 1 (0.2%) | 0 (0.0%) |
| runtime_contract | 40 (10.0%) | 4 (1.0%) |
| hadolint | 6 (1.5%) | 2 (0.5%) |
| eol_base | 8 (2.0%) | 0 (0.0%) |

Repair rounds used: 0 round(s): 282, 1 round(s): 74, 2 round(s): 46.

### Base image candidates (W2)

231 attempts were offered a base image table.

| Final base | Attempts | Share |
|---|---:|---:|
| kept the current base | 18 | 7.8% |
| changed to a table candidate | 212 | 91.8% |
| changed to a base not in the table | 1 | 0.4% |
| unreadable | 0 | 0.0% |

The chosen base has the table's lowest V in 155 attempts (67.1%).

