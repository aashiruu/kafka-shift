# Verification

## Stage 0: Tool Versions and Setup
* Recorded local host versions: Docker 29.7.2, Docker Compose v5.6.1, kind v0.20.0, kubectl client v1.34.3, Kustomize v5.7.1, Go go1.22.2 (argocd CLI not installed locally; shellcheck and yamllint installed in Stage 1).
* Initialized repository at commit 8e82d60 and pushed to https://github.com/aashiruu/kafka-shift.git.

## Stage 1: Integrity Unit Tests and Plain PostgreSQL Check
* Unit tests (TestCleanStreamHasZeroProblems, TestDetectsLostEvent, TestDetectsDuplicateEvent, TestDetectsOutOfOrderEvent) passed in internal/integrity.
* Fixed pq import in cmd/generator/main.go and cmd/verifier/main.go so go vet and go build succeed.
* Ran generator against a temporary postgres:16-alpine container for 3s at rate 20 across pipelines a, b, and c (58 rows inserted), copied rows to sink tables, and ran verifier: output was source=58 sink=58 lost=0 duplicates=0 out_of_order=0.
* Committed in 976cfd1.

## Stage 2: VM-Style Baseline
* Configured vm-compose stack with kafka-kraft, pg-source, pg-sink, and kafka-connect-vm, plus Debezium PostgreSQL source and JDBC sink 3.2.6.Final plugins in vm-compose_connect_plugins.
* Enabled `schemas.enable=true` on fresh topics with `primary.key.mode=record_key` and `primary.key.fields=id`; resolved `dbz_slot_a` and `dbz_slot_c` active-PID contention by terminating the stale backends and recreating `kafka-connect-vm` (all 6 connectors and tasks `RUNNING`).
* Verified 3 converged baseline runs (`pipelines=a,b,c`, `keys=10`, `rate=15`, `duration=5s`): Run 1 `source=64 sink=64 lost=0 duplicates=0 out_of_order=0`, Run 2 `source=67 sink=67 lost=0 duplicates=0 out_of_order=0`, Run 3 `source=47 sink=47 lost=0 duplicates=0 out_of_order=0`.

## Stage 3: VM-Style Operations
* Executed `/tmp/stage3_vm_ops.sh 10` against `vm-compose` (`O1`–`O4`, 40 total runs): all runs converged with `lost=0`, `duplicates=0`, and `out_of_order=0`.
* Observed medians: O1 1,368 ms, O2 1,182 ms, O3 2,098 ms, O4 1,304 ms (worst-case single run: O2 #7 at 3,850 ms).

## Stage 4: Kubernetes / GitOps Stack (kind + Strimzi + Argo CD)
* Environment: `kind` `v1.27.3` (`kafka-shift-control-plane`), Strimzi `1.3.1`, Argo CD `v3.6.4`, host `3.8Gi` RAM / `1.0Gi` swap (WSL2) after stopping `vm-compose`.
* Fixed Strimzi namespace-scoped RBAC bindings where `RoleBinding` and `ClusterRoleBinding` subjects referenced `myproject/strimzi-cluster-operator` instead of `kafka/strimzi-cluster-operator`, clearing the `403` `leases` leader-election failure.
* Migrated `k8s/base/kafka-shift.yaml` from `kafka.strimzi.io/v1beta2` to `kafka.strimzi.io/v1` to match installed CRDs; Argo CD synced `kafka-shift-kafka` (`Synced`, `Progressing`).
* Pulled `quay.io/strimzi/kafka:1.3.1-kafka-4.3.2` in ~14m11s; KRaft formatting completed and `Kafka/kafka-shift` reached `READY=True`, while `kafka-shift-dual-role-0` remained `0/1` (`kafka_liveness.sh` / `kafka_readiness.sh` timeouts and `localhost:8080` refused).
* `strimzi-cluster-operator` entered `CrashLoopBackOff` (5 restarts) under host contention; deleting the Argo CD `Application` and `Kafka`/`KafkaNodePool` CRs did not cascade-delete `StrimziPodSet/kafka-shift-dual-role` or `kafka-shift-dual-role-0` while the operator was down (`1.7Gi` available RAM, `323Mi` swap used at snapshot).
