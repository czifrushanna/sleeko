## Pipeline `Rebase`

Solved: images with at least one successful repetition (pass@k), with its 95% Wilson interval. Per attempt: successful attempts over attempts, what one call gives. Majority: images where most repetitions succeed (sensitivity). ΔV, fix rate and ΔS summarise the successful attempts.

| Group | Images | Attempts | Solved | 95% CI (Wilson) | Per attempt | Majority | ΔV median (IQR) | Fix rate median (IQR) | Nothing to fix | ΔS median (IQR) |
|---|---:|---:|---:|---|---:|---:|---|---|---:|---|
| all | 134 | 134 | 16 (11.9%) | [7.5%, 18.5%] | 11.9% | 11.9% | 22.3% (5.5%–91.9%) | 61.1% (13.8%–100.0%) | 0 | 0.3% (-4.2%–1.7%) |
| alpine | 56 | 56 | 9 (16.1%) | [8.7%, 27.8%] | 16.1% | 16.1% | 29.7% (6.9%–31.0%) | 41.1% (10.6%–100.0%) | 0 | -0.9% (-3.2%–0.6%) |
| debian | 58 | 58 | 6 (10.3%) | [4.8%, 20.8%] | 10.3% | 10.3% | 8.0% (2.2%–70.7%) | 57.3% (27.1%–95.3%) | 0 | 0.9% (-5.0%–1.5%) |
| photon | 1 | 1 | 0 (0.0%) | [0.0%, 79.3%] | 0.0% | 0.0% | – | – | 0 | – |
| redhat | 2 | 2 | 0 (0.0%) | [0.0%, 65.8%] | 0.0% | 0.0% | – | – | 0 | – |
| scratch | 4 | 4 | 0 (0.0%) | [0.0%, 49.0%] | 0.0% | 0.0% | – | – | 0 | – |
| ubuntu | 13 | 13 | 1 (7.7%) | [1.4%, 33.3%] | 7.7% | 7.7% | 100.0% (100.0%–100.0%) | 100.0% (100.0%–100.0%) | 0 | 7.8% (7.8%–7.8%) |
| O′ end of life | 101 | 101 | 11 (10.9%) | [6.2%, 18.5%] | 10.9% | 10.9% | 30.9% (11.8%–92.5%) | 100.0% (13.0%–100.0%) | 0 | -0.9% (-7.2%–0.3%) |
| O′ supported | 33 | 33 | 5 (15.2%) | [6.7%, 30.9%] | 15.2% | 15.2% | 0.5% (0.3%–7.4%) | 33.3% (25.0%–81.2%) | 0 | 2.0% (1.6%–7.8%) |

| Failure | Attempts | Share of attempts |
|---|---:|---:|
| G1_parse | 0 | 0.0% |
| G2_no_invention | 0 | 0.0% |
| G3_versions_exist | 0 | 0.0% |
| G4_build | 18 | 13.4% |
| G5_behaviour | 6 | 4.5% |
| G6_new_packages | 16 | 11.9% |
| optimizer produced no candidate | 0 | 0.0% |

Not measured (harness errors or invalid items, excluded above): 0 attempts.

End of life (as the scanner reports it; V misses findings disclosed since): O′ is past its end of life in 85 of 116 attempts with C scanned; C moved off it in 9 (10.6% of those), and onto it from a supported O′ in 4.
On an end-of-life O′ (101 attempts), C does not build (G4) in 16 (15.8%) and builds but fails G5 in 4 (4.0%).

### Base image candidates (W2)

77 attempts were offered a base image table.

| Final base | Attempts | Share |
|---|---:|---:|
| kept the current base | 19 | 24.7% |
| changed to a table candidate | 58 | 75.3% |
| changed to a base not in the table | 0 | 0.0% |
| unreadable | 0 | 0.0% |

The chosen base has the table's lowest V in 77 attempts (100.0%).

