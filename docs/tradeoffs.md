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
* Generating /tmp/connect-distributed.properties at container start and mounting a dedicated connect_plugins volume keeps broker and Connect configurations separate and avoids rebuilding the base image for connector jars, at the cost of an extra plugin download step before connector registration.
