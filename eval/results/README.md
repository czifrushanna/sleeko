# Evaluation results

The results are in two parts, one for each version of the benchmark. Each part
is a study of its own: the projects, the snapshot of the base images, the
vulnerability database and the code differ between them. Compare numbers only
within a part.

| Directory | Benchmark | Content |
|---|---|---|
| [`benchmark-v1/`](benchmark-v1/README.md) | [`v1.yaml`](../benchmark/v1.yaml), 57 projects (56 measured) | The study of 21 October 2026: W0, W0+W1 and W0+W1+W2, the rule-based baseline, and the O′ inventories |
| [`benchmark-v2/`](benchmark-v2/README.md) | [`v2.yaml`](../benchmark/v2.yaml), 134 projects | The final study of 28–29 November 2026: six arms, the base image rule and the model, alone and combined, and with build feedback |

How to recreate each part is in [`../REPRODUCE.md`](../REPRODUCE.md).
