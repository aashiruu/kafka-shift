.PHONY: help versions lint test orphan-check teardown-cloud teardown-local

SHELL := /usr/bin/env bash

help:
	@echo "Targets: versions, lint, test, orphan-check, teardown-cloud, teardown-local"

versions:
	@docker --version || true
	@docker compose version || true
	@kind version || true
	@kubectl version --client || true
	@argocd version --client || true
	@go version || true

lint:
	@if command -v shellcheck >/dev/null 2>&1; then \
		shellcheck scripts/*.sh; \
	else \
		echo "shellcheck not installed locally (enforced in CI)"; \
	fi
	@if command -v yamllint >/dev/null 2>&1; then \
		yamllint -d relaxed .github/workflows; \
	else \
		echo "yamllint not installed locally (enforced in CI)"; \
	fi
	@if command -v kubeconform >/dev/null 2>&1 && [ -d k8s-gitops ] && find k8s-gitops -name '*.yaml' -o -name '*.yml' | grep -q .; then \
		kubeconform -strict -ignore-missing-schemas k8s-gitops; \
	fi
	@if [ -f go.mod ]; then \
		go vet ./...; \
	fi

test:
	@if [ -f go.mod ]; then \
		go test -race -v ./...; \
	else \
		echo "No go.mod yet (Stage 0)"; \
	fi

orphan-check:
	@bash scripts/orphan-check-cloud.sh

teardown-cloud:
	@bash scripts/teardown-cloud.sh

teardown-local:
	@bash scripts/teardown-local.sh
