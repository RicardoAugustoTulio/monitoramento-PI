# Roadmap

**Current Milestone:** M3 — Intelligence layer  
**Status:** In Progress  

> Os marcos seguem diretamente o `CHARTER.md`; features detalham-se em `.specs/features/*/spec.md`.

---

## M0 — Charter & contracts foundation

**Goal:** Contratos protobuf, scaffold do monorepo e Compose (RabbitMQ + MongoDB) funcionalmente verificável — **COMPLETE**.

### Features

**Project charter** — **COMPLETE**

- `PROJECT.md` + `CHARTER.md`

**Repository scaffold** — **COMPLETE**

- Árvore `/apps`, `/packages`, `/infra`, `/docs`; `go.work`; README; stubs Go

**Proto contracts (`/packages/proto`)** — **COMPLETE**

- Buf v2 (`buf.yaml`, `buf.gen.yaml`); ingestão streaming + 3 mensagens RFC; stubs em `packages/proto/gen/go`

**Infra base (Compose)** — **COMPLETE**

- `infra/docker/docker-compose.yml` · `.env.example` · `docs/infra.md`; healthchecks **healthy** (validado)

---

## M1 — Fase 1: Ingestion pipeline ponta-a-ponta

**Goal:** Agent → gRPC → Ingestion → RabbitMQ → Worker → MongoDB com TLS/autenticação e resiliência básica.

### Features

**Agent — métricas + envio v1** — **IN PROGRESS** (RF001–RF005 métricas básicas; processos/redes avançadas pendentes)

**Ingestion service — gRPC + AMQP publish** — **IN PROGRESS** (RF006 ✅ parcialmente; RF013 ✅ metadata Bearer)

**TLS gRPC (RF014)** — **PLANNED** (plaintext hoje apenas para dev conforme `.specs/features/m1-metrics-pipeline-v1/spec.md`)

**RabbitMQ topology (topic)** — **IN PROGRESS** (exchange + bindings métricas; DLQ/policy pendentes RNF003)

**Worker — persistência métricas** — **IN PROGRESS** (coleção `metrics`; normalização forte pendentes)

**Logs estruturados (cross-cutting)** — **IN PROGRESS** (`slog` inicial em Go)

**Vagrant topology (mínima)** — **IN PROGRESS** (`infra/vagrant/Vagrantfile`; VM `central`; topologia Multi-VM cliente comentada)

---

## M2 — Fase 2: Observability surface

**Goal:** Observabilidade e ação — dashboard tempo real + alertas (RN001, RN002).

**Target:** RF008, RF010, RF011, RF012.

### Features

**Static analysis engine** — PLANNED (RF008, RF009 parcial, RF010, RN001, RN002, RN003)

**Dashboard Vue 3 + API métricas (Mongo)** — **IN PROGRESS** (RF011 parcial polling; RF012 histórico de métricas). Ver [.specs/features/m2-dashboard-observability/spec.md](../features/m2-dashboard-observability/spec.md).

**Motor de IA / relatórios de análise no dashboard** — PLANNED (depende pipeline `analysis`/M3)

**Vagrant topology (completa)** — PLANNED (CA002)

---

## M3 — Fase 3: Intelligence layer

**Goal:** IA local assíncrona + baseline comportamental (RN004).

**Target:** RF009 · RF015.

### Features

**Behavioral analysis (heurísticas v1)** — **IN PROGRESS** (RF009 parcial). Ver [.specs/features/m3-intelligence-layer/spec.md](../features/m3-intelligence-layer/spec.md).

**LLM enrichment (Ollama)** — **IN PROGRESS** (RF015, RN004; `LLM_ENABLED` + profile `ai`)

**Event correlation** — PLANNED

**Resilience & load tests** — PLANNED (estratégia de testes do CHARTER)

---

## M4 — Hardening pós-PI (opcional)

### Features tentativas

- Provisionamento Ansible · self-monitoring · CI · `docs/runbook.md`

---

## Future considerations

- Novas ideias → `STATE.md` → **Deferred ideas**
