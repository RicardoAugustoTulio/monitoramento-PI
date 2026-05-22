# M1 quickstart — pipeline de métricas

Pré‑requisito: infra **RabbitMQ + MongoDB** a correr (ver [`infra.md`](infra.md)).

## Atalho — iniciar / parar tudo

Na raiz do repo (com **Docker** no `PATH`, e GNOME Terminal, Konsole ou `tmux`):

```bash
./scripts/m1-start.sh           # Build + up dos containers e abre 3 terminais de logs (ingestion | agent | dashboard)
# alternativas: ./scripts/m1-start.sh --tmux | --gnome | --konsole

./scripts/m1-stop.sh            # docker compose down + fecha sessão tmux m1-monitor se existir
./scripts/m1-stop.sh -v          # igual + apaga volumes (requer próximo up limpo do Mongo)
```

Variáveis de ambiente ficam centralizadas em [`scripts/m1-env.sh`](../scripts/m1-env.sh) (`TESTESENHA123`), alinhado com `infra/docker/.env.example`.

---

## Fluxo manual (passo-a-passo)

### 1. Subir infra

```bash
cd "$(git rev-parse --show-toplevel 2>/dev/null || pwd)"
docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example up -d
docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example ps
```

Credenciais de desenvolvimento local estão todas em **`TESTESENHA123`** (`infra/docker/.env.example`): RabbitMQ (`admin`) e MongoDB (`admin`). O token Bearer replica o mesmo valor para não precisar de variáveis extra.

### 2. Exportar credenciais (opcional)

```bash
export AMQP_URI='amqp://admin:TESTESENHA123@127.0.0.1:5672/'
export MONGO_URI='mongodb://admin:TESTESENHA123@127.0.0.1:27017/?authSource=admin'
export AGENT_INGEST_TOKEN='TESTESENHA123'
```

> **Nota segurança:** apenas para laboratório local; nunca reutilizar em produção ou rede exposta.

### 3. Verificar containers

```bash
docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example ps
```

Serviços esperados: `rabbitmq`, `mongodb`, `ingestion`, `worker`, `agent`, `dashboard`.

### 4. Verificar MongoDB

```bash
mongosh "$MONGO_URI" --quiet --eval 'db.getSiblingDB("monitoring").metrics.find().sort({persisted_at:-1}).limit(3).pretty()'
```

### 5. Desligar infra

```bash
./scripts/m1-stop.sh
# ou:
docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example down
```

## Troubleshooting rápido

- **`m1-stop.sh` não fecha abas GNOME/Konsole:** normal — só faz `compose down`; fecha manualmente ou `Ctrl+C` em cada uma.
- **Mongo/Rabbit dizem senha incorrecta mas alterou `.env.example`**: os volumes já tinham inicializado BD/fila antiga → `docker compose ... down -v` (apaga dados locais!) e volta a `up`.
- **`connection refused`** em `50051`: confirme que ingestion está à escuta e firewall aberto na porta.
- **`go: comando não encontrado`**: não impacta mais o fluxo padrão, pois `m1-start.sh` roda tudo em containers.
- **Ingestion não recebe do agent**: confira se o container `ingestion` está `Up` e sem erro de conexão com RabbitMQ nos logs.
- **401 gRPC**: `AGENT_INGEST_TOKEN` desalinhado ou header `authorization` em falta.
- **Workers sem consumo**: confirme `worker.metrics.v1` tem binding ao routing key `monitoring.v1.AgentMetricsCollected`.

Para detalhes de arquitectura e gaps (TLS, DLQ…), consulta [`.specs/features/m1-metrics-pipeline-v1/spec.md`](../.specs/features/m1-metrics-pipeline-v1/spec.md).
