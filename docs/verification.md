# Verification

## Stage 0: Tool Versions and Setup
* Recorded local host versions: Docker 29.7.2, Docker Compose v5.6.1, kind v0.20.0, kubectl client v1.34.3, Kustomize v5.7.1, Go go1.22.2 (argocd CLI not installed locally; shellcheck and yamllint installed in Stage 1).
* Initialized repository at commit 8e82d60 and pushed to https://github.com/aashiruu/kafka-shift.git.

## Stage 1: Integrity Unit Tests and Plain PostgreSQL Check
* Unit tests (TestCleanStreamHasZeroProblems, TestDetectsLostEvent, TestDetectsDuplicateEvent, TestDetectsOutOfOrderEvent) passed in internal/integrity.
* Fixed pq import in cmd/generator/main.go and cmd/verifier/main.go so go vet and go build succeed.
* Ran generator against a temporary postgres:16-alpine container for 3s at rate 20 across pipelines a, b, and c (58 rows inserted), copied rows to sink tables, and ran verifier: output was source=58 sink=58 lost=0 duplicates=0 out_of_order=0.
* Committed in 976cfd1.
