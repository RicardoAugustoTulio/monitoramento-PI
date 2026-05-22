# State

**Last Updated:** 2026-05-11
**Current Work:** M3 — serviço `analysis` + Ollama opcional (profile `ai`); correlação e baseline aprendido pendentes

---

## Recent decisions (last 60 days)

### AD-010: Fila paralela para análise (M3 / RN004) (2026-05-11)

**Decision:** O serviço `analysis` usa fila própria `worker.analysis.v1` ligada à mesma routing key das métricas; persiste insights em `metric_insights`, sem mexer na ingest nem no consumer do `worker`.

### AD-009: Dashboard SPA servida pelo binário Go (2026-05-11)

**Decision:** Artefactos Vite compilados para `apps/dashboard/web/dist`; `apps/dashboard` incorpora-os com `//go:embed` e serve um endpoint JSON `GET /api/metrics/recent` contra a coleção `metrics`.  
**Reason:** Deploy simples um único processo/container; RF011 atendido inicialmente por polling (~3 s).

### AD-001: Spec-driven layout (2026-05-11)

**Decision:** Adotar `.specs/project/` com `PROJECT.md`, `ROADMAP.md`, `STATE.md` e `CHARTER.md`.
**Reason:** Rastreabilidade RF/RNF até migrar cada item para `.specs/features/*/spec.md`.

### AD-002: Backend Go (2026-05-11) — **confirmado**

**Decision:** Desenvolvimento backend em **Go** (performance conforme decisão do aluno). Node.js permanece apenas como alternativa documentada no charter.
**Reason:** Preferência explícita do aluno sobre performance.
**Trade-off:** Instalação de toolchain Go nos ambientes dev (ou uso de Docker + `GOTOOLCHAIN=auto`).
**Impact:** Todas apps em `apps/*` são módulos Go; protobuf gera stubs em `packages/proto/gen/go`.

### AD-005: Buf v2 para contratos protobuf (2026-05-11)

**Decision:** Uso do **Buf CLI v2**, `managed` mode com `go_package_prefix`=`github.com/utp-pi/monitoring/packages/proto/gen/go`, e plugins remotos BSR **`buf.build/protocolbuffers/go`** e **`buf.build/grpc/go`** (`buf.gen.yaml` em `packages/proto/`).
**Reason:** Lint, geração reproduzível e pin de versões de plugins sem instalá-los manualmente na máquina.
**Trade-off:** Requer rede na primeira execução de `buf generate` (exceto modo totalmente offline com cache/vendor).
**Impact:** Makefile `proto`/`make proto` deve refletir `buf`; ambiente CI pode usar imagem `bufbuild/buf` + opcional Docker Go (`golang`) para builds.

### AD-004: TLS com certificados auto-assinados (2026-05-11)

**Decision:** Mantida para M1+: TLS obrigatório (RNF004) com PKI interna nos scripts de provisioning.

### AD-007: Docker build context slim + healthcheck ingestion (2026-05-11)

**Decision:** Raiz `.dockerignore` omite `.git`, `.specs/`, `docs/`, caches locais pesados para acelerar `docker compose build`; `ingestion` publica porta com healthcheck TCP `nc -z`; **`agent`** aguarda **`ingestion` healthy** (`dashboard` lê apenas Mongo quando M2 está ativa).
**Impact:** Stacks arrancam menos “connection refused”; builds CI/dev mais rápidos.

### AD-008: Provisionamento VM — scaffold Vagrant (2026-05-11)

**Decision:** Estrutura CHARTER `infra/vagrant` + `infra/provisioning/install-docker.sh` (Docker upstream) + `bootstrap.sh` (Compose M1 sobre `/vagrant`); VM `central` `192.168.56.10` com forwarded ports aos serviços. Clientes VMs **comentadas** até override Compose para apenas agente contra o central.
**Gap:** Fluxo cliente multi-VM (CA002 completo), TLS, Ansible fora deste incremental.

### AD-006: gRPC plaintext no slice M1 v1 (2026-05-11)

**Decision:** `agent`/`ingestion` comunicam inicialmente sobre **plaintext** (`insecure`).  
**Reason:** liberar primeiro laço ponta‑a‑ponta sem bloqueio de certificações durante bootstrap.  
**Gap:** fecha com certificados + `credentials.NewTLS` assim que scripts `infra/provisioning` gerarem material criptográfico (RF014).  
**Tracking:** [.specs/features/m1-metrics-pipeline-v1/spec.md](../features/m1-metrics-pipeline-v1/spec.md).

---

## Active blockers

_Nenhum._ **B‑001 encerrado** — linguagem Go confirmada pelo aluno.

---

## Lessons learned

### L-001 — Toolchain Go em CI/sandbox inconsistente com `go.work`

**Contexto:** Subagents de scaffolding rodaram hosts sem Go no PATH (`go build ./...` indisponível).
**Solução:** Validar mono-repo multi-módulo com **`make build`** ou loop por módulo; toolchain **GOTOOLCHAIN=auto** permite satisfazer deps que declaram Go mais novo.
**Prevents:** Assumeção de que root `go build ./...` funciona em workspaces multi‑módulo (não vale — Go exige uma das alternativas acima).

### L-002 — Geração de protobuf sem Go local

**Contexto:** Máquina dev sem `go`/`buf` instalados.
**Solução:** Documentado Docker `bufbuild/buf:latest` + `golang:*` conforme README / `packages/proto/README.md`.

---

## Quick tasks completed

| #    | Description                                        | Date       | Commit | Status |
| ---- | -------------------------------------------------- | ---------- | ------ | ------ |
| 001  | Inicialização `.specs/project/` (placeholders)     | 2026-05-11 | —      | Done   |
| 002  | Charter consolidado                                | 2026-05-11 | —      | Done   |
| 003  | ROADMAP M0–M4 mapeado                              | 2026-05-11 | —      | Done   |
| 004  | Feature **m0-repo-scaffold**: estrutura + go.work | 2026-05-11 | —      | Done\* |
| 005  | Feature **m0-proto-contracts**: buf + stubs Go      | 2026-05-11 | —      | Done\* |
| 006  | Feature **m0-infra-base**: Compose RMQ + Mongo     | 2026-05-11 | —      | Done   |

\* **Nota orchestrator:** subagents F1+F2 relataram Partial/Blocked no ambiente do agent (sem toolchain); entrega final consolidada pelo orchestrator nesta sessão Docker + arquivo corrigidos.

---

## Deferred ideas

- [ ] CI que usa `docker run bufbuild/buf lint generate` — capturado: M4
- [ ] Provisionamento Ansible — capturado: M4
- [ ] Single-root module vs multi-módulo (opcional refactor) — capturado: se latência DX incomodar

---

## Todos

- [ ] M1: **Vagrant** — repetir cenário cliente (VM agente → central) com Compose override ou `docker run`; documentar comandos nos scripts.
- [ ] M1+: **TLS no gRPC** (RF014 / AD‑004) antes de demos formais ou exposição LAN
- [ ] M1+: **DLQ + políticas de retry** RabbitMQ conforme RN/RNF resilientes
- [ ] Decidir AD-003 (variante Llama/Ollama) antes de M3
- [ ] Popular `.specs/codebase/*` com **map codebase** depois dos primeiros commits de serviços reais

---

## Preferences

**Model guidance shown:** never
