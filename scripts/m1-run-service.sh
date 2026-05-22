#!/usr/bin/env bash
# Executa um serviço Go do M1.
# - Usa Go local quando disponível.
# - Faz fallback para container golang quando `go` não existe no host.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SERVICE="${1:-}"

if [[ -z "$SERVICE" ]]; then
  echo "Uso: $(basename "$0") <ingestion|worker|agent>" >&2
  exit 1
fi

case "$SERVICE" in
  ingestion|worker|agent) ;;
  *)
    echo "Serviço inválido: $SERVICE (use ingestion|worker|agent)" >&2
    exit 1
    ;;
esac

# shellcheck source=/dev/null
source "$ROOT/scripts/m1-env.sh"

WORKDIR="$ROOT/apps/$SERVICE"

if command -v go >/dev/null 2>&1; then
  echo "[m1] running $SERVICE with local go"
  cd "$WORKDIR"
  exec go run .
fi

if ! command -v docker >/dev/null 2>&1; then
  echo "Nem 'go' nem 'docker' disponíveis no PATH." >&2
  exit 1
fi

echo "[m1] running $SERVICE in docker (golang:1.22-bookworm)"
exec docker run --rm --network host \
  -e GOTOOLCHAIN=auto \
  -e GOPROXY=https://proxy.golang.org,direct \
  -e AMQP_URI="$AMQP_URI" \
  -e MONGO_URI="$MONGO_URI" \
  -e AGENT_INGEST_TOKEN="$AGENT_INGEST_TOKEN" \
  -e AGENT_ID="${AGENT_ID:-}" \
  -e METRICS_INTERVAL="${METRICS_INTERVAL:-}" \
  -e INGEST_GRPC_ADDR="${INGEST_GRPC_ADDR:-}" \
  -e MONGO_DB="${MONGO_DB:-}" \
  -e WORKER_QUEUE="${WORKER_QUEUE:-}" \
  -v "$ROOT:/workspace" \
  -w "/workspace/apps/$SERVICE" \
  golang:1.22-bookworm \
  bash -lc 'go run .'
