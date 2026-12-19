# Trade-Offs

## Stage 0: Setup and Guardrails
* Pinned versions (Kafka 4.3.2 / 4.4.0, Strimzi 1.3.1, Debezium PostgreSQL source 3.2.6-4, Argo CD v3.6.4, kind v0.33.0) keep test runs consistent and prevent mid-experiment version drift, at the cost of manual bump commits when new releases arrive.
* Single repository layout keeps the Go generator, Go verifier, VM Compose files, Kubernetes manifests, and four required docs in one place, at the cost of strict directory boundaries.
* Cloud guardrails enforce project=kafka-shift tagging, budget alerts, single-instance caps, and explicit teardown plus orphan checks before compute starts.

## Stage 1: Generator and Verifier
* Debezium PostgreSQL source connector (3.2.6-4) reads logical replication slots instead of polling SQL queries, giving per-row change capture at the cost of requiring wal_level=logical and replication slot management on source PostgreSQL.
* Debezium JDBC sink connector keeps the Debezium ecosystem consistent with Apache 2.0 licensing and direct transform support, at the cost of different config keys and upsert/table-schema requirements compared to Confluent's JDBC sink.
* Per-key monotonic sequence tracking (pipeline, key, seq) in Go detects missing sequence numbers (lost), repeated sequence numbers (duplicates), and sequence drops (out of order), without requiring wall-clock sync across machines.
* Pure Go github.com/lib/pq driver avoids CGO build dependencies on Ubuntu and in CI.

## Stage 2: VM-Style Baseline
* Single-node KRaft Kafka (apache/kafka:4.3.2) and one Connect worker with explicit JVM heap limits fit within host memory constraints and keep single-host behavior clear, at the cost of no broker or worker redundancy.
* Separate source and sink PostgreSQL containers isolate logical replication slot load on the source database from sink writes.
* Generating /tmp/connect-distributed.properties at container start and mounting a connect_plugins volume separates broker and Connect setup while requiring an initial plugin download step.
* Enabling key and value schemas (`schemas.enable=true`) on Connect with `primary.key.mode=record_key` and `primary.key.fields=id` provides schema-backed `Struct` records for Debezium JDBC sink `3.2.6.Final`, at the cost of larger JSON payloads and deleting legacy schemaless topics on converter changes.
* Terminating active replication-slot backends (`pg_terminate_backend`) and recreating `kafka-connect-vm` recovers stalled Debezium slots without dropping logical offsets, at the cost of manual recovery when connector churn leaves an active WAL sender.

## Stage 3: VM-Style Operations
* Pause/resume (`O2`) keeps connector registration intact and avoids slot/task teardown, though rebalance jitter can produce occasional tail spikes (3,850 ms max).
* Delete/recreate (`O3`) adds startup overhead (2,098 ms median) compared to restart (`O1`, 1,368 ms median), making in-place restart preferable for routine recovery.

## Stage 4: Kubernetes / GitOps Stack (kind + Strimzi + Argo CD)
* Co-hosting Argo CD, Strimzi, and a KRaft broker on a `3.8Gi` WSL2 node causes event-loop stalls, probe timeouts, and operator `CrashLoopBackOff`—making `vm-compose` the practical local load-testing baseline on constrained hardware.
* Applying a namespace-scoped Strimzi release manifest into a non-default namespace requires verifying `RoleBinding`/`ClusterRoleBinding` subject namespaces so leader election does not fail with `403`.
* Deleting an Argo CD `Application` or Strimzi CRs does not guarantee immediate garbage collection of `StrimziPodSet` or broker pods when the operator is unhealthy, requiring explicit cleanup or finalizer handling.
