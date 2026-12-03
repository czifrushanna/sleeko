## Pipeline `Hybrid+B`

Solved: images with at least one successful repetition (pass@k), with its 95% Wilson interval. Per attempt: successful attempts over attempts, what one call gives. Majority: images where most repetitions succeed (sensitivity). ΔV, fix rate and ΔS summarise the successful attempts.

| Group | Images | Attempts | Solved | 95% CI (Wilson) | Per attempt | Majority | ΔV median (IQR) | Fix rate median (IQR) | Nothing to fix | ΔS median (IQR) |
|---|---:|---:|---:|---|---:|---:|---|---|---:|---|
| all | 134 | 402 | 28 (20.9%) | [14.9%, 28.5%] | 12.2% | 10.4% | 39.5% (28.2%–91.4%) | 96.8% (41.1%–100.0%) | 0 | -0.9% (-4.6%–3.9%) |
| alpine | 56 | 168 | 12 (21.4%) | [12.7%, 33.8%] | 13.7% | 14.3% | 31.0% (29.1%–98.6%) | 100.0% (41.2%–100.0%) | 0 | -1.2% (-5.4%–0.5%) |
| debian | 58 | 174 | 11 (19.0%) | [10.9%, 30.9%] | 9.2% | 5.2% | 60.3% (0.5%–91.4%) | 75.0% (70.4%–100.0%) | 0 | -0.4% (-6.7%–1.0%) |
| photon | 1 | 3 | 0 (0.0%) | [0.0%, 79.3%] | 0.0% | 0.0% | – | – | 0 | – |
| redhat | 2 | 6 | 1 (50.0%) | [9.5%, 90.5%] | 33.3% | 50.0% | 0.1% (0.1%–0.1%) | 0.0% (0.0%–0.0%) | 0 | -0.8% (-0.9%–-0.7%) |
| scratch | 4 | 12 | 0 (0.0%) | [0.0%, 49.0%] | 0.0% | 0.0% | – | – | 0 | – |
| ubuntu | 13 | 39 | 4 (30.8%) | [12.7%, 57.6%] | 20.5% | 15.4% | 54.5% (34.9%–86.2%) | 74.7% (14.3%–100.0%) | 0 | 31.9% (19.5%–36.5%) |
| O′ end of life | 101 | 303 | 17 (16.8%) | [10.8%, 25.3%] | 10.2% | 8.9% | 59.6% (30.9%–91.4%) | 100.0% (43.8%–100.0%) | 0 | -0.9% (-6.2%–3.9%) |
| O′ supported | 33 | 99 | 11 (33.3%) | [19.8%, 50.4%] | 18.2% | 15.2% | 34.2% (0.5%–90.4%) | 62.2% (14.3%–96.8%) | 0 | -0.7% (-1.2%–0.9%) |

| Failure | Attempts | Share of attempts |
|---|---:|---:|
| G1_parse | 0 | 0.0% |
| G2_no_invention | 0 | 0.0% |
| G3_versions_exist | 11 | 2.7% |
| G4_build | 165 | 41.0% |
| G5_behaviour | 63 | 15.7% |
| G6_new_packages | 84 | 20.9% |
| optimizer produced no candidate | 0 | 0.0% |

Not measured (harness errors or invalid items, excluded above): 0 attempts.

End of life (as the scanner reports it; V misses findings disclosed since): O′ is past its end of life in 169 of 237 attempts with C scanned; C moved off it in 86 (50.9% of those), and onto it from a supported O′ in 2.
On an end-of-life O′ (303 attempts), C does not build (G4) in 134 (44.2%) and builds but fails G5 in 51 (16.8%).

### Verify and repair (W1)

402 attempts verified; the generated candidate failed a check in 232, and repair fixed 201 of those.

| Check | Generated candidate fails | Kept candidate fails |
|---|---:|---:|
| parse | 31 (7.7%) | 0 (0.0%) |
| context_copies | 0 (0.0%) | 0 (0.0%) |
| kept_stages | 16 (4.0%) | 0 (0.0%) |
| dropped_run | 0 (0.0%) | 0 (0.0%) |
| base_tag_exists | 132 (32.8%) | 21 (5.2%) |
| apt_version_exists | 6 (1.5%) | 3 (0.7%) |
| pip_version_exists | 0 (0.0%) | 0 (0.0%) |
| fix_version | 4 (1.0%) | 0 (0.0%) |
| runtime_contract | 51 (12.7%) | 4 (1.0%) |
| hadolint | 8 (2.0%) | 3 (0.7%) |
| kept_base | 88 (21.9%) | 1 (0.2%) |

Repair rounds used: 0 round(s): 170, 1 round(s): 165, 2 round(s): 67.

### Build feedback

The build stage builds with placeholders for the project's files, as production would; G4 is C's real build. 402 attempts went through it. The candidate verify kept built with placeholders at once in 88, after a repair taken in 42, and never in 272 (over the time limit, not repaired: 4).
The repair that built: round 1: 31, round 2: 11.
The model took the failure to come from the placeholders, returning the candidate unchanged, in 132 attempts. A repair taken changed the candidate in 114 attempts, of which 22 succeeded.
Repairs not taken: masking the failure (|| true) in 1 attempts, deleting the failing work in 27. A repair gave up part of the failing work in 47.

The kept candidate's placeholder build against its real build (G4):

| With placeholders | G4 passes | G4 fails |
|---|---:|---:|
| built | 117 | 13 |
| did not build | 120 | 152 |

### Base image candidates (W2)

231 attempts were offered a base image table.

| Final base | Attempts | Share |
|---|---:|---:|
| kept the current base | 32 | 13.9% |
| changed to a table candidate | 198 | 85.7% |
| changed to a base not in the table | 1 | 0.4% |
| unreadable | 0 | 0.0% |

The chosen base has the table's lowest V in 173 attempts (74.9%).

