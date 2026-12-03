## Pipeline `W0`

Solved: images with at least one successful repetition (pass@k), with its 95% Wilson interval. Per attempt: successful attempts over attempts, what one call gives. Majority: images where most repetitions succeed (sensitivity). ΔV, fix rate and ΔS summarise the successful attempts.

| Group | Images | Attempts | Solved | 95% CI (Wilson) | Per attempt | Majority | ΔV median (IQR) | Fix rate median (IQR) | Nothing to fix | ΔS median (IQR) |
|---|---:|---:|---:|---|---:|---:|---|---|---:|---|
| all | 134 | 402 | 19 (14.2%) | [9.3%, 21.1%] | 5.5% | 1.5% | 60.8% (25.5%–97.1%) | 96.9% (33.2%–100.0%) | 0 | 1.1% (-1.7%–7.0%) |
| alpine | 56 | 168 | 11 (19.6%) | [11.3%, 31.8%] | 8.3% | 3.6% | 30.1% (25.5%–95.7%) | 89.0% (28.9%–100.0%) | 0 | 0.4% (-0.7%–2.4%) |
| debian | 58 | 174 | 6 (10.3%) | [4.8%, 20.8%] | 3.4% | 0.0% | 60.8% (32.2%–84.6%) | 86.1% (50.5%–99.3%) | 0 | -1.6% (-6.4%–11.4%) |
| photon | 1 | 3 | 0 (0.0%) | [0.0%, 79.3%] | 0.0% | 0.0% | – | – | 0 | – |
| redhat | 2 | 6 | 0 (0.0%) | [0.0%, 65.8%] | 0.0% | 0.0% | – | – | 0 | – |
| scratch | 4 | 12 | 0 (0.0%) | [0.0%, 49.0%] | 0.0% | 0.0% | – | – | 0 | – |
| ubuntu | 13 | 39 | 2 (15.4%) | [4.3%, 42.2%] | 5.1% | 0.0% | 100.0% (100.0%–100.0%) | 100.0% (100.0%–100.0%) | 0 | 54.6% (32.7%–76.4%) |
| O′ end of life | 101 | 303 | 16 (15.8%) | [10.0%, 24.2%] | 5.9% | 1.0% | 60.8% (25.5%–92.2%) | 98.5% (43.3%–100.0%) | 0 | 0.3% (-4.1%–6.9%) |
| O′ supported | 33 | 99 | 3 (9.1%) | [3.1%, 23.6%] | 4.0% | 3.0% | 64.4% (25.8%–99.0%) | 60.8% (19.4%–97.6%) | 0 | 2.5% (1.5%–5.9%) |

| Failure | Attempts | Share of attempts |
|---|---:|---:|
| G1_parse | 0 | 0.0% |
| G2_no_invention | 0 | 0.0% |
| G3_versions_exist | 120 | 29.9% |
| G4_build | 276 | 68.7% |
| G5_behaviour | 39 | 9.7% |
| G6_new_packages | 68 | 16.9% |
| optimizer produced no candidate | 0 | 0.0% |

Not measured (harness errors or invalid items, excluded above): 0 attempts.

End of life (as the scanner reports it; V misses findings disclosed since): O′ is past its end of life in 90 of 126 attempts with C scanned; C moved off it in 38 (42.2% of those), and onto it from a supported O′ in 13.
On an end-of-life O′ (303 attempts), C does not build (G4) in 213 (70.3%) and builds but fails G5 in 34 (11.2%).

