# PI UTP — Sistema distribuído de monitoramento de redes

Repositório mono-repo (**Go**) para um sistema distribuído, on-premises, que coleta métricas de máquinas clientes, transmite em tempo real (**gRPC**), distribui eventos (**RabbitMQ**), persiste em **MongoDB**, analisa comportamento e serve um dashboard (API Go + UI **Vue** em [`apps/dashboard-ui/`](apps/dashboard-ui/)).

## Mapa do repositório

| Caminho | Papel |
| -------- | ------ |
| `apps/agent/` | Agente cliente (stub) |
| `apps/ingestion/` | Serviço de ingestão (stub) |
| `apps/worker/` | Worker de processamento (stub) |
| `apps/analysis/` | Módulo de análise (stub) |
| `apps/dashboard/` | Servidor Go: API métricas (Mongo) + UI Vue compilada incorporada (`embed`) |
| `apps/dashboard-ui/` | Frontend Vue 3 + Vite (M2) |
| `packages/proto/` | Contratos protobuf (**Buf**) + stubs Go gerados em `packages/proto/gen/go` |
| `packages/shared/` | Bibliotecas Go compartilhadas |
| `packages/contracts/` | JSON/OpenAPI e contratos textuais |
| `infra/*/` | Docker, Vagrant, RabbitMQ, MongoDB, provisioning |
| `docs/` | Documentação gerada/fora-infra |

Especificação do produto e do projeto: [.specs/project/](.specs/project/) — ver em particular [`PROJECT.md`](.specs/project/PROJECT.md) e [`CHARTER.md`](.specs/project/CHARTER.md).

## Workspace Go

Este repositório usa [`go.work`](go.work) na raiz agrupando os cinco aplicativos e os pacotes `packages/proto` e `packages/shared`.

## Pré-requisitos

- **Go** 1.23+ (algumas dependências de `protobuf` / `grpc` podem declarar toolchain mais novo; usar `export GOTOOLCHAIN=auto` se necessário — o Go faz download transparente das toolchains autorizadas)
- Opcional reproducível: **[Buf](https://buf.build)** para `make proto`; ou gere via container `docker run bufbuild/buf:latest` (ver [`packages/proto/README.md`](packages/proto/README.md)).
- **Node 20+ / npm** para desenvolver ou empacotar o dashboard Vue (`apps/dashboard-ui/`).
- Docker Compose para infra local (**ver [`docs/infra.md`](docs/infra.md)**).

## Verificação local

Na raiz deste clone (compila cada módulo Go listado em `go.work`; o dashboard depende dos artefactos `web/dist/` — placeholder ou `make dashboard-assets`):

```bash
go work sync
make build   # comando preferido neste mono-repo multi-módulos
```

Cada aplicativo sob `apps/<nome>/` (exceto dashboards estáticos) imprime comportamento esperado quando executado com `go run .` dentro desse diretório após configurar ambiente onde aplicável (`MONGO_URI` para o dashboard).

## Contratos protobuf

Gerar stubs após mudar `.proto`:

```bash
make proto    # Buf precisa estar no PATH OU use o fluxo Docker em packages/proto/README.md
```

## Milestone M1 — pipeline métricas (local)

Fluxo ingestão inicial documentado em [`docs/m1-quickstart.md`](docs/m1-quickstart.md) (`agent` ↔ `ingestion` ↔ RabbitMQ ↔ `worker` ↔ MongoDB). **TLS**: ainda não ativado no gRPC (apenas plaintext); ver `.specs/features/m1-metrics-pipeline-v1/spec.md`.

## Milestone M2 — dashboard observabilidade

- UI: [`apps/dashboard-ui/`](apps/dashboard-ui/) — `npm ci && npm run dev` (proxy `/api` → `:8080` se o servidor Go estiver escutando com `MONGO_URI` definido).
- Empacotar embed + binário: `make dashboard-assets`, depois `cd apps/dashboard && go build`, ou apenas a imagem Docker (Dockerfile faz `vite build` + `go embed`).
- Especificação: [`.specs/features/m2-dashboard-observability/spec.md`](.specs/features/m2-dashboard-observability/spec.md).
