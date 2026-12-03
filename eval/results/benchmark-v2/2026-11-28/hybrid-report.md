## Pipeline `Hybrid`

Solved: images with at least one successful repetition (pass@k), with its 95% Wilson interval. Per attempt: successful attempts over attempts, what one call gives. Majority: images where most repetitions succeed (sensitivity). ΔV, fix rate and ΔS summarise the successful attempts.

| Group | Images | Attempts | Solved | 95% CI (Wilson) | Per attempt | Majority | ΔV median (IQR) | Fix rate median (IQR) | Nothing to fix | ΔS median (IQR) |
|---|---:|---:|---:|---|---:|---:|---|---|---:|---|
| all | 134 | 402 | 27 (20.1%) | [14.2%, 27.7%] | 8.7% | 5.2% | 60.9% (22.1%–91.9%) | 74.7% (19.4%–100.0%) | 0 | -1.2% (-6.5%–1.2%) |
| alpine | 56 | 168 | 11 (19.6%) | [11.3%, 31.8%] | 8.3% | 5.4% | 31.0% (22.2%–99.7%) | 71.5% (15.9%–100.0%) | 0 | -2.6% (-6.2%–-0.9%) |
| debian | 58 | 174 | 12 (20.7%) | [12.3%, 32.8%] | 9.8% | 6.9% | 64.4% (58.5%–91.4%) | 74.7% (33.3%–100.0%) | 0 | -0.8% (-6.9%–3.2%) |
| photon | 1 | 3 | 0 (0.0%) | [0.0%, 79.3%] | 0.0% | 0.0% | – | – | 0 | – |
| redhat | 2 | 6 | 1 (50.0%) | [9.5%, 90.5%] | 16.7% | 0.0% | 0.1% (0.1%–0.1%) | 0.0% (0.0%–0.0%) | 0 | -2.1% (-2.1%–-2.1%) |
| scratch | 4 | 12 | 0 (0.0%) | [0.0%, 49.0%] | 0.0% | 0.0% | – | – | 0 | – |
| ubuntu | 13 | 39 | 3 (23.1%) | [8.2%, 50.3%] | 7.7% | 0.0% | 34.2% (29.4%–60.2%) | 97.5% (55.9%–98.8%) | 0 | 28.7% (14.2%–32.6%) |
| O′ end of life | 101 | 303 | 17 (16.8%) | [10.8%, 25.3%] | 7.9% | 5.9% | 62.6% (30.3%–91.7%) | 97.1% (37.0%–100.0%) | 0 | -4.8% (-6.9%–1.0%) |
| O′ supported | 33 | 99 | 10 (30.3%) | [17.4%, 47.3%] | 11.1% | 3.0% | 34.2% (5.7%–90.0%) | 33.3% (13.1%–97.1%) | 0 | -0.4% (-1.1%–2.3%) |

| Failure | Attempts | Share of attempts |
|---|---:|---:|
| G1_parse | 0 | 0.0% |
| G2_no_invention | 0 | 0.0% |
| G3_versions_exist | 20 | 5.0% |
| G4_build | 221 | 55.0% |
| G5_behaviour | 49 | 12.2% |
| G6_new_packages | 67 | 16.7% |
| optimizer produced no candidate | 0 | 0.0% |

Not measured (harness errors or invalid items, excluded above): 0 attempts.

End of life (as the scanner reports it; V misses findings disclosed since): O′ is past its end of life in 132 of 181 attempts with C scanned; C moved off it in 68 (51.5% of those), and onto it from a supported O′ in 1.
On an end-of-life O′ (303 attempts), C does not build (G4) in 171 (56.4%) and builds but fails G5 in 41 (13.5%).

### Verify and repair (W1)

402 attempts verified; the generated candidate failed a check in 218, and repair fixed 192 of those.

| Check | Generated candidate fails | Kept candidate fails |
|---|---:|---:|
| parse | 27 (6.7%) | 0 (0.0%) |
| context_copies | 1 (0.2%) | 0 (0.0%) |
| kept_stages | 22 (5.5%) | 0 (0.0%) |
| dropped_run | 0 (0.0%) | 0 (0.0%) |
| base_tag_exists | 122 (30.3%) | 18 (4.5%) |
| apt_version_exists | 7 (1.7%) | 2 (0.5%) |
| pip_version_exists | 0 (0.0%) | 0 (0.0%) |
| fix_version | 5 (1.2%) | 2 (0.5%) |
| runtime_contract | 38 (9.5%) | 5 (1.2%) |
| hadolint | 10 (2.5%) | 2 (0.5%) |
| kept_base | 83 (20.6%) | 1 (0.2%) |

Repair rounds used: 0 round(s): 184, 1 round(s): 154, 2 round(s): 64.

### Base image candidates (W2)

231 attempts were offered a base image table.

| Final base | Attempts | Share |
|---|---:|---:|
| kept the current base | 33 | 14.3% |
| changed to a table candidate | 197 | 85.3% |
| changed to a base not in the table | 1 | 0.4% |
| unreadable | 0 | 0.0% |

The chosen base has the table's lowest V in 173 attempts (74.9%).

