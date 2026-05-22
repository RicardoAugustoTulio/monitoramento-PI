# M1 — Pipeline de métricas (v1)

**Status:** implementado (TLS gRPC e Vagrant ainda pendentes do escopo completo do M1).  
**Spec detalhada:** este ficheiro.

## Objetivo

Demonstrar o fluxo **Agente → gRPC → Ingestão → RabbitMQ (topic) → Worker → MongoDB** para o evento `AgentMetricsCollected`, com autenticação via **Bearer token** no metadata gRPC e mensagens AMQP **persistentes**.

## Rastreabilidade (CHARTER)

| ID | Cobertura na v1 |
|----|------------------|
| RF001–RF004 | Coleta CPU, memória, estimativa rede (MB/s) |
| RF005 | gRPC cliente/servidor |
| RF006 | Publicação RabbitMQ (`monitoring.topic` + routing por tipo) |
| RF007 | `InsertOne` em `monitoring.metrics` |
| RF013 | Header `authorization: Bearer <token>` |
| RF014 | TLS **omitido deliberadamente** nesta fatia (`grpc.WithTransportCredentials(insecure…)`) → ver gap abaixo |
| RNF003 parcial | `Persistent` publisher + fila durável |

## Gaps conhecidos (próximos incrementos dentro do M1)

- TLS/mTLS conforme **RF014** e **AD-004** (certificados locais + rotação documentada).
- Exchange unificada com **DLQ** e bindings adicionais para todos os tipos de evento.
- **Processos / domínios** (eventos 2 e 3) ainda não emitidos pelo agente.
- **Vagrant** (CA002) e testes de resiliência (reinício worker, fila indisponível).

## Variáveis de ambiente

| Serviço | Variáveis |
|---------|-----------|
| `ingestion` | `AMQP_URI`, `INGEST_BIND` (default `0.0.0.0:50051`), `AGENT_INGEST_TOKEN` (vazio = auth desativada). Em dev local, `infra/docker/.env.example` e os binários assumem **`TESTESENHA123`** alinhado a RabbitMQ/Mongo. |
| `worker` | `AMQP_URI`, `MONGO_URI`, `MONGO_DB` (default `monitoring`), `WORKER_QUEUE` (default `worker.metrics.v1`) |
| `agent` | `INGEST_GRPC_ADDR`, `AGENT_INGEST_TOKEN`, `AGENT_ID`, `METRICS_INTERVAL`, `HOSTNAME` |

Ver também [`docs/m1-quickstart.md`](../../docs/m1-quickstart.md).
