# Tokens and energy per proposal

From the gateway's token usage in each record; the model's inference only. 
Energy from the hardware: 400 W of serving GPUs times the proposal's latency (an upper bound: the whole pipeline run, queueing and any table measuring included). 

| Pipeline | Proposals | Calls (mean) | Prompt tokens (mean) | Completion tokens (mean) | Latency (mean) | Energy from power |
|---|---:|---:|---:|---:|---:|---:|
| `Hybrid` | 402 | 1.70 | 6,440 | 980 | 36.1 s | 4.02 Wh (median 2.46) |
| `Hybrid+B` | 402 | 2.98 | 13,428 | 1,628 | 55.8 s | 6.2 Wh (median 4.32) |
| `Rebase` | 134 | 0.00 | 0 | 0 | 0.0 s | 0 Wh (median 0) |
| `Rebase-EOL` | 134 | 0.00 | 0 | 0 | 0.0 s | 0 Wh (median 0) |
| `W0` | 402 | 1.00 | 3,038 | 474 | 15.1 s | 1.68 Wh (median 1.27) |
| `W0+W1+W2-EOL` | 402 | 1.41 | 4,968 | 728 | 29.3 s | 3.25 Wh (median 1.89) |
