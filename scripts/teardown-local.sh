#!/usr/bin/env bash
set -euo pipefail

CLUSTER_NAME="${KIND_CLUSTER_NAME:-kafka-shift}"

if command -v kind >/dev/null 2>&1; then
  if kind get clusters 2>/dev/null | grep -qx "${CLUSTER_NAME}"; then
    kind delete cluster --name "${CLUSTER_NAME}"
  fi
fi

if command -v docker >/dev/null 2>&1; then
  containers="$(docker ps -aq || true)"
  if [ -n "${containers}" ]; then
    # shellcheck disable=SC2086
    docker rm -f ${containers}
  fi

  volumes="$(docker volume ls -q || true)"
  if [ -n "${volumes}" ]; then
    # shellcheck disable=SC2086
    docker volume rm -f ${volumes}
  fi

  docker network prune -f >/dev/null 2>&1 || true
fi

echo "Local teardown complete for cluster=${CLUSTER_NAME}"
