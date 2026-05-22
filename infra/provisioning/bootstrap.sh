#!/usr/bin/env bash
set -euo pipefail

REPO=/vagrant
cd "$REPO"

if [[ ! -f infra/docker/docker-compose.yml ]]; then
	echo "bootstrap: infra/docker/docker-compose.yml ausente ($REPO). Monta este repositório em /vagrant." >&2
	exit 1
fi

compose() {
	docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example "$@"
}

compose up -d --build rabbitmq mongodb ingestion worker analysis agent dashboard
