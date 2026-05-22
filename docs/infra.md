# Infrastructure (Docker Compose)

Local stack for this milestone: **RabbitMQ** (management UI + AMQP) and **MongoDB 7**, on bridge network `monitoring-net`, with persisted volumes and healthchecks.

Compose file: [`infra/docker/docker-compose.yml`](../infra/docker/docker-compose.yml). Variables: copy [`infra/docker/.env.example`](../infra/docker/.env.example) to `infra/docker/.env` **or** pass the example file with `--env-file` (recommended for CI-style checks).

**Optional profile `ai`:** Reserved for roadmap M3; no services are attached yet (see YAML comment placeholder in `docker-compose.yml`). When services exist: `docker compose ... --profile ai up -d`.

## Start and stop

From the repository root:

```bash
cd "/home/ricardo/utp/PI monitoramento/projeto"

docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example config

docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example up -d

docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example ps

docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example logs -f

docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example down
```

Stopping without removing volumes (same env file so project name stays consistent):

```bash
docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example down
```

Volumes are retained unless you add `-v`:

```bash
docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example down -v
```

## Healthchecks

Compose defines checks for:

- **RabbitMQ:** `rabbitmq-diagnostics ping`.
- **MongoDB:** `mongosh` authenticated `db.adminCommand({ ping: 1 })` using `MONGO_INITDB_ROOT_USERNAME` / `MONGO_INITDB_ROOT_PASSWORD` inside the container.

Inspect status:

```bash
docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example ps
```

Look for `(healthy)` in the STATUS column once `start_period` has elapsed.

Manual checks from the host:

```bash
docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example exec rabbitmq rabbitmq-diagnostics ping
```

```bash
docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example exec mongodb \
  sh -c 'mongosh --quiet -u "$MONGO_INITDB_ROOT_USERNAME" -p "$MONGO_INITDB_ROOT_PASSWORD" --authenticationDatabase admin --eval "db.adminCommand({ ping: 1 })"'
```

(`MONGO_INITDB_ROOT_USERNAME` / `MONGO_INITDB_ROOT_PASSWORD` are read from the container environment.)


## RabbitMQ queues (RNF005)

```bash
docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example exec rabbitmq rabbitmqctl list_queues name messages
```

## Troubleshooting

- **Healthy never appears:** wait past `start_period` (~45s RabbitMQ); run manual ping commands above. Check `logs` for auth or disk issues.
- **Port already in use:** change host side in `docker-compose.yml` or stop conflicting services (`5672`, `15672`, `27017`).
- **Stale project / wrong containers:** Always use the same `-f` and `--env-file` so `COMPOSE_PROJECT_NAME` matches (`monitoring` in the example).
