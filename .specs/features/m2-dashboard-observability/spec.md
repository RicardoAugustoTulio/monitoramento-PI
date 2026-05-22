# M2 — Superfície de observabilidade (dashboard)

**Status:** MVP entregue (Vue + API + Mongo); **motor de análise estático** ≠ incluído (continua roadmap M2).

---

## Goal

Dar visibilidade operacional aos eventos já persistidos (métricas) com UI que atualiza sozinha (RN001/`RF011`). Histórico amostral via consulta paginada em `metrics` (`RF012` parcial até existir coleção/canonical de todos os tipos de evento).

---

## Acceptance

| ID    | Critério |
| ----- | -------- |
| M2-A1 | Dashboard em Node/Vue 3 existe em `apps/dashboard-ui`; build Vite incluído na imagem `apps/dashboard`. |
| M2-A2 | GET `/api/metrics/recent?limit=N` serve JSON ordenado por `persisted_at` desc. |
| M2-A3 | UI faz polling configurável (~3 s) e exibe tabela de métricas. |
| M2-A4 | Compose injeta `MONGO_URI`, `MONGO_DB`, `MONGO_METRICS_COLL` no serviço `dashboard`. |

---

## Fora deste MVP

- Análise estática / pipeline `analysis` (RF008–RF010) — próximas iterações.
- SSE/WebSockets (melhor tempo real baixa latência) — backlog.
- Histórico unificado multi-tipo-evento até contrato de persistência alargar.

---

## Verificação

```bash
# Frontend (opcional DX)
(cd apps/dashboard-ui && npm ci && npm run dev)   # dev + proxy para API :8080

# Build Go com embed após artefactos Vue
make dashboard-assets && (cd apps/dashboard && go build -o /dev/null .)

# Integração Docker
docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example up -d --build dashboard
curl -sf http://localhost:8080/api/metrics/recent | head -c 200
```
