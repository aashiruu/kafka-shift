# Operations and Testing

Scope: Personal learning project using synthetic data at small scale. Every reported figure must carry a run ID, sample size N, spread (min, median, max), and environment label (CLOUD (AWS us-east-1) or LOCAL).
## Stage 3: VM Style Operations (O1 to O4)
Environment: `vm-compose` (`run_id` 1..10 per operation, source: `/tmp/stage3_vm_results.csv`).

| Op | N | Min (ms) | Median (ms) | Max (ms) | Lost | Duplicates | Out of Order |
|---|---:|---:|---:|---:|---:|---:|---:|
| O1 | 10 | 455 | 1368 | 3269 | 0 | 0 | 0 |
| O2 | 10 | 1064 | 1182 | 3850 | 0 | 0 | 0 |
| O3 | 10 | 1451 | 2098 | 3255 | 0 | 0 | 0 |
| O4 | 10 | 982 | 1304 | 2016 | 0 | 0 | 0 |

## Stage 4: Kubernetes / GitOps Operational Notes
* No Stage 5 `O1`–`O4` `kind` benchmark table was recorded because broker readiness (`0/1`) and operator `CrashLoopBackOff` prevented sustained cluster operations on the `3.8Gi` WSL2 host.
* Re-running Stage 4/5 `O1`–`O4` with `N >= 10` is deferred to a higher-memory host or pre-cached image environment.
