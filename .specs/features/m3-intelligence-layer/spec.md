# M3 — Camada de inteligência (assinatura M3 do PI)

**Escopo entregue nesta iteração:** serviço **`analysis`** assimétrico (não bloqueia ingestão RN004), fila dedicada no mesmo exchange tópico, heurística de anomalia sobre `AgentMetricsCollected`, persistência em Mongo `metric_insights`, integração **opcional Ollama** (`/api/generate`), API + UI no dashboard para listar insights.

**Fora / backlog:** correlação multi-evento, tuning de baseline aprendido, testes de carga, motor de análise estático (parte do texto M2/M3 no roadmap), auto-scale Ollama.

---

## RF / RNF tocados

| Ref     | Como |
| ------- | ---- |
| RF009   | Heurísticas CPU/mem/rede com limiares configuráveis (`ANALYSIS_*_WARN`). |
| RF015   | Chamada assíncrona a Ollama quando `LLM_ENABLED=true`. |
| RN004   | Ingestão não depende de `analysis` nem de Ollama; fila RabbitMQ separada. |

---

## Componentes

| Peça | Função |
| ---- | ------ |
| `apps/analysis` | Consome `monitoring.v1.AgentMetricsCollected`; grava `monitoring.metric_insights`. |
| `worker` | Inalterado nas responsabilidades — continua a persistir métricas brutas. |
| `infra/docker` profile `ai` | Serviço `ollama`, volume `ollama_data`. |

---

## Variáveis (Compose / env)

- `ANALYSIS_QUEUE` (default `worker.analysis.v1`)
- `MONGO_ANALYSIS_COLL` (default `metric_insights`)
- `ANALYSIS_CPU_WARN`, `ANALYSIS_MEMORY_WARN`, `ANALYSIS_NETWORK_WARN_MBPS`
- `LLM_ENABLED` (default `false`)
- `OLLAMA_BASE_URL`, `OLLAMA_MODEL`, `OLLAMA_HTTP_TIMEOUT_SEC`

---

## Verificação rápida

```bash
docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example up -d --build
# UI: http://localhost:8080 — secção Insights

# Opcional LLM
docker compose -f infra/docker/docker-compose.yml --env-file infra/docker/.env.example --profile ai up -d ollama
# definir no .env LLM_ENABLED=true e OLLAMA_BASE_URL=http://ollama:11434
docker compose --profile ai exec ollama ollama pull llama3.2
docker compose --env-file infra/docker/.env.example up -d analysis
```
