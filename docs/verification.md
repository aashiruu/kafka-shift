# Verification

## Stage 0: Tool Versions and Setup
* Recorded local host versions: Docker 29.7.2, Docker Compose v5.6.1, kind v0.20.0, kubectl client v1.34.3, Kustomize v5.7.1, Go go1.22.2 (argocd CLI not installed locally; shellcheck and yamllint installed in Stage 1).
* Initialized repository at commit 8e82d60 and pushed to https://github.com/aashiruu/kafka-shift.git.

## Stage 1: Integrity Unit Tests and Plain PostgreSQL Check
* Unit tests (TestCleanStreamHasZeroProblems, TestDetectsLostEvent, TestDetectsDuplicateEvent, TestDetectsOutOfOrderEvent) passed in internal/integrity.
* Fixed pq import in cmd/generator/main.go and cmd/verifier/main.go so go vet and go build succeed.
* Ran generator against a temporary postgres:16-alpine container for 3s at rate 20 across pipelines a, b, and c (58 rows inserted), copied rows to sink tables, and ran verifier: output was source=58 sink=58 lost=0 duplicates=0 out_of_order=0.
* Committed in 976cfd1.
## Stage 2: VM-Style Baseline Attempt
* Configured vm-compose stack with kafka-kraft, pg-source, pg-sink, and kafka-connect-vm, plus Debezium PostgreSQL source and JDBC sink 3.2.6.Final plugins in vm-compose_connect_plugins.
* Registered source and sink connectors for pipelines a, b, and c via Connect REST API.
* Initial generator and verifier runs reported sink=0 (43, 43, and 49 lost rows across runs 1 to 3); connector status and Connect worker logs need inspection to find why sink rows did not land before marking Stage 2 clean.
