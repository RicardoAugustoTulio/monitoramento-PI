#!/usr/bin/env bash
# Sobe stack em Docker e abre terminais de logs: ingestion | agent | dashboard | analysis.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMUX_SESSION="${TMUX_SESSION:-m1-monitor}"

compose_up() {
	docker compose -f "$ROOT/infra/docker/docker-compose.yml" \
		--env-file "$ROOT/infra/docker/.env.example" up -d --build \
		rabbitmq mongodb ingestion worker analysis agent dashboard
}

launch_gnome() {
	command -v gnome-terminal >/dev/null 2>&1 || return 1
	if ! ([[ -n "${DISPLAY:-}" ]] || [[ -n "${WAYLAND_DISPLAY:-}" ]]); then
		return 1
	fi

	export MON_REPO_ROOT="$ROOT"

	exec gnome-terminal \
		--tab --title="m1-ingestion" -- bash -ilc \
		'cd "$MON_REPO_ROOT" && docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example logs -f ingestion; exec bash' \
		--tab --title="m1-agent" -- bash -ilc \
		'cd "$MON_REPO_ROOT" && docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example logs -f agent; exec bash' \
		--tab --title="m1-dashboard" -- bash -ilc \
		'cd "$MON_REPO_ROOT" && docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example logs -f dashboard; exec bash' \
		--tab --title="m1-analysis" -- bash -ilc \
		'cd "$MON_REPO_ROOT" && docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example logs -f analysis; exec bash'
}

launch_konsole() {
	command -v konsole >/dev/null 2>&1 || return 1
	if ! ([[ -n "${DISPLAY:-}" ]] || [[ -n "${WAYLAND_DISPLAY:-}" ]]); then
		return 1
	fi

	export MON_REPO_ROOT="$ROOT"

	konsole -e bash -ilc \
		'cd "$MON_REPO_ROOT" && docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example logs -f ingestion; exec bash' &
	konsole -e bash -ilc \
		'cd "$MON_REPO_ROOT" && docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example logs -f agent; exec bash' &
	konsole -e bash -ilc \
		'cd "$MON_REPO_ROOT" && docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example logs -f dashboard; exec bash' &
	konsole -e bash -ilc \
		'cd "$MON_REPO_ROOT" && docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example logs -f analysis; exec bash' &
	wait || true
}

launch_tmux() {
	command -v tmux >/dev/null 2>&1 || {
		echo "Não há gnome-terminal/konsole (GUI) nem tmux. Instala um destes ou corre os bins manualmente." >&2
		return 1
	}

	if tmux has-session -t "$TMUX_SESSION" 2>/dev/null; then
		tmux kill-session -t "$TMUX_SESSION"
	fi

	# Janela com 4 painéis (layout em mosaico).
	tmux new-session -d -s "$TMUX_SESSION" -n logs -- \
		env MON_REPO_ROOT="$ROOT" bash -lc 'cd "$MON_REPO_ROOT" && exec docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example logs -f ingestion'
	tmux split-window -t "$TMUX_SESSION:logs" -h -- \
		env MON_REPO_ROOT="$ROOT" bash -lc 'cd "$MON_REPO_ROOT" && exec docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example logs -f agent'
	tmux split-window -t "$TMUX_SESSION:logs" -v -- \
		env MON_REPO_ROOT="$ROOT" bash -lc 'cd "$MON_REPO_ROOT" && exec docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example logs -f dashboard'
	tmux split-window -t "$TMUX_SESSION:logs.0" -v -- \
		env MON_REPO_ROOT="$ROOT" bash -lc 'cd "$MON_REPO_ROOT" && exec docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example logs -f analysis'
	tmux select-layout -t "$TMUX_SESSION:logs" tiled >/dev/null 2>&1 || true

	echo "Sessão tmux \"$TMUX_SESSION\" criada (1 janela / 4 painéis: ingestion, agent, dashboard, analysis)."
	echo "Ver: tmux attach -t \"$TMUX_SESSION\""
	echo "Navegar painéis: Ctrl+B e setas."
	exec tmux attach -t "$TMUX_SESSION"
}

usage() {
	echo "Uso: $(basename "$0") [--tmux|--gnome|--konsole|--help]" >&2
	echo "  Sobe Docker stack e abre logs de ingestion/agent/dashboard/analysis." >&2
}

MODE="${1:-auto}"
case "${MODE}" in
--help | -h) usage; exit 0 ;;
--tmux) ;;
--gnome) ;;
--konsole) ;;
auto | '') ;;
*)
	usage
	exit 1
	;;
esac

echo "Raiz do repositório: $ROOT"

if ! command -v docker >/dev/null 2>&1; then
	echo "Docker não encontrado no PATH." >&2
	exit 1
fi

compose_up
echo "Aguardando serviços (5s) …"
sleep 5

case "${MODE}" in
--gnome) launch_gnome ;;
--konsole) launch_konsole ;;
--tmux) launch_tmux ;;
*)
	if command -v gnome-terminal >/dev/null 2>&1 && ([[ -n "${DISPLAY:-}" ]] || [[ -n "${WAYLAND_DISPLAY:-}" ]]); then
		echo "Abrindo logs em GNOME Terminal (4 abas)…"
		launch_gnome
	elif command -v konsole >/dev/null 2>&1 && ([[ -n "${DISPLAY:-}" ]] || [[ -n "${WAYLAND_DISPLAY:-}" ]]); then
		echo "Abrindo logs em Konsole…"
		launch_konsole
	else
		echo "Sem GUI disponível; fallback para tmux (1 terminal com 4 painéis)."
		launch_tmux
	fi
	;;
esac
