## Pipeline `Rebase-EOL`

Solved: images with at least one successful repetition (pass@k), with its 95% Wilson interval. Per attempt: successful attempts over attempts, what one call gives. Majority: images where most repetitions succeed (sensitivity). ΔV, fix rate and ΔS summarise the successful attempts.

| Group | Images | Attempts | Solved | 95% CI (Wilson) | Per attempt | Majority | ΔV median (IQR) | Fix rate median (IQR) | Nothing to fix | ΔS median (IQR) |
|---|---:|---:|---:|---|---:|---:|---|---|---:|---|
| all | 134 | 134 | 12 (9.0%) | [5.2%, 15.0%] | 9.0% | 9.0% | 30.3% (8.3%–37.0%) | 37.2% (14.5%–100.0%) | 0 | -0.1% (-1.8%–1.3%) |
| alpine | 56 | 56 | 5 (8.9%) | [3.9%, 19.3%] | 8.9% | 8.9% | 29.7% (14.9%–30.9%) | 41.1% (11.3%–100.0%) | 0 | -0.9% (-0.9%–0.6%) |
| debian | 58 | 58 | 5 (8.6%) | [3.7%, 18.6%] | 8.6% | 8.6% | 8.7% (7.4%–91.4%) | 81.2% (33.3%–100.0%) | 0 | 0.8% (-6.9%–1.0%) |
| photon | 1 | 1 | 0 (0.0%) | [0.0%, 79.3%] | 0.0% | 0.0% | – | – | 0 | – |
| redhat | 2 | 2 | 0 (0.0%) | [0.0%, 65.8%] | 0.0% | 0.0% | – | – | 0 | – |
| scratch | 4 | 4 | 0 (0.0%) | [0.0%, 49.0%] | 0.0% | 0.0% | – | – | 0 | – |
| ubuntu | 13 | 13 | 2 (15.4%) | [4.3%, 42.2%] | 15.4% | 15.4% | 39.8% (37.0%–42.6%) | 19.6% (17.0%–22.3%) | 0 | 13.7% (6.2%–21.3%) |
| O′ end of life | 101 | 101 | 8 (7.9%) | [4.1%, 14.9%] | 7.9% | 7.9% | 30.3% (13.4%–46.1%) | 70.6% (13.8%–100.0%) | 0 | -0.9% (-4.2%–0.7%) |
| O′ supported | 33 | 33 | 4 (12.1%) | [4.8%, 27.3%] | 12.1% | 12.1% | 20.8% (5.6%–37.0%) | 29.2% (22.3%–45.3%) | 0 | 1.4% (0.3%–8.7%) |

| Failure | Attempts | Share of attempts |
|---|---:|---:|
| G1_parse | 0 | 0.0% |
| G2_no_invention | 0 | 0.0% |
| G3_versions_exist | 0 | 0.0% |
| G4_build | 20 | 14.9% |
| G5_behaviour | 5 | 3.7% |
| G6_new_packages | 18 | 13.4% |
| optimizer produced no candidate | 0 | 0.0% |

Not measured (harness errors or invalid items, excluded above): 0 attempts.

End of life (as the scanner reports it; V misses findings disclosed since): O′ is past its end of life in 83 of 114 attempts with C scanned; C moved off it in 20 (24.1% of those), and onto it from a supported O′ in 0.
On an end-of-life O′ (101 attempts), C does not build (G4) in 18 (17.8%) and builds but fails G5 in 4 (4.0%).

### Base image candidates (W2)

77 attempts were offered a base image table.

| Final base | Attempts | Share |
|---|---:|---:|
| kept the current base | 11 | 14.3% |
| changed to a table candidate | 66 | 85.7% |
| changed to a base not in the table | 0 | 0.0% |
| unreadable | 0 | 0.0% |

The chosen base has the table's lowest V in 58 attempts (75.3%).

