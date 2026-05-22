#!/usr/bin/env bash
# Para RabbitMQ/Mongo Compose e (se existir) a sessão tmux m1-monitor.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMUX_SESSION="${TMUX_SESSION:-m1-monitor}"

docker compose -f "$ROOT/infra/docker/docker-compose.yml" \
	--env-file "$ROOT/infra/docker/.env.example" down "$@"

if command -v tmux >/dev/null 2>&1; then
	tmux kill-session -t "$TMUX_SESSION" 2>/dev/null || true
fi

echo "Compose parado. Se usaste GNOME Terminal ou Konsole, fecha manualmente os separadores."
