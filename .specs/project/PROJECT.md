# Sistema Distribuído de Monitoramento de Redes (PI UTP)

**Vision:** Sistema distribuído, totalmente on-premises, que coleta métricas de máquinas clientes via agentes locais, transmite em tempo real por gRPC para um serviço central de ingestão, distribui eventos via RabbitMQ para workers que normalizam e persistem em MongoDB, detecta anomalias (regras estáticas + baseline comportamental) e enriquece incidentes com um LLM local (Ollama + Llama) operando de forma assíncrona.

**For:** Projeto Integrador (UTP). Usuários: avaliadores do curso e operadores que precisam visualizar métricas, alertas e incidentes correlacionados em um dashboard único, sem depender de SaaS comercial.

**Solves:** Falta de visibilidade unificada e em tempo real sobre comportamento de hosts e rede em ambientes distribuídos, somada à dificuldade de transformar sinais brutos em incidentes acionáveis sem ferramentas pagas.

> Spec completa preservada em [`CHARTER.md`](./CHARTER.md). Esse documento é o resumo canônico (≤1.200 palavras). RF/RNF/RN/critérios de aceite detalhados vivem na CHARTER e migrarão para `.specs/features/<modulo>/spec.md` à medida que cada feature for especificada.

## Goals

- **G1 — Pipeline ponta-a-ponta confiável:** Agent → gRPC → Ingestion → RabbitMQ → Worker → MongoDB → Analysis → Dashboard funcionando com 3 VMs cliente simuladas, sem perda de mensagens em falhas transitórias (RNF003, RNF006).
- **G2 — Detecção de anomalias acionável:** Implementar RN001 (CPU >85% por >5 min), RN002 (blacklist de domínios = incidente crítico) e RN003 (processos desconhecidos marcados para análise), exibidos no dashboard em tempo real (RF010, RF011).
- **G3 — Enriquecimento por IA local:** LLM via Ollama produz resumo em linguagem natural e sugestão de mitigação para cada incidente, **sem nunca bloquear a ingestão** (RN004, RF015).

## Tech Stack

**Core:**

- **Backend:** Go (preferencial — ver AD-002 em `STATE.md`); Node.js documentado como fallback.
- **Comunicação:** gRPC + Protocol Buffers (contratos em `/packages/proto`).
- **Mensageria:** RabbitMQ (topic exchange).
- **Persistência:** MongoDB. Coleções: `metrics`, `alerts`, `incidents`, `agents`.
- **Frontend:** Vue 3 + Chart.js.
- **IA:** Ollama executando modelo Llama (variante a definir — AD-003 pendente).
- **Infraestrutura:** Docker + Docker Compose (dev local); Vagrant + VirtualBox (simulação distribuída de 4 VMs).

**Key dependencies (candidatos, a confirmar durante design):** `grpc-go` (ou `@grpc/grpc-js`), `amqp091-go` (ou `amqplib`), driver oficial MongoDB, Vue 3, Chart.js, cliente Ollama.

## Scope

**v1 inclui (mapeamento direto para RF001–RF015 / RNF001–RNF007):**

- Agente coletando CPU, memória, processos, rede e acessos/domínios (RF001–RF004).
- Transporte gRPC com TLS e autenticação de agente (RF005, RF013, RF014, RNF004).
- Serviço de ingestão publicando em RabbitMQ topic exchange (RF006).
- Workers normalizando e persistindo em MongoDB com retry (RF007, RNF003, RNF006).
- Análise estática (regras) + análise comportamental por baseline gerando alertas e incidentes (RF008, RF009, RF010).
- Dashboard Vue 3 com gráficos em tempo real, histórico, status de agentes e filtros por período/host (RF011, RF012).
- Enriquecimento por IA assíncrono via Ollama (RF015, RN004).
- Ambiente reproduzível: `docker-compose up` sobe a stack; `vagrant up` provisiona topologia de 1 servidor + 3 clientes (CA001–CA003).
- Logs estruturados em todos os serviços (RNF005).

**Explicitamente fora do escopo:** antivírus, EDR completo, bloqueio automático de processos, resposta automática a incidentes, monitoramento mobile.

## Constraints

- **Operacional:** Sistema deve operar 100% localmente/offline. IA inclusa (Ollama on-prem).
- **Arquitetural:** Distribuído, containerizado, modular e desacoplado (RNF001, RNF006, RNF007).
- **Segurança:** TLS em toda comunicação entre serviços; certificados auto-assinados aceitáveis no ambiente local (RNF004).
- **Observabilidade:** Logs estruturados obrigatórios em todos os serviços (RNF005).
- **Confiabilidade:** Nenhuma mensagem perdida em falhas transitórias do RabbitMQ; workers com retry automático (RNF003, RNF006, CA003).
- **Timeline e recursos:** Definidos pelo cronograma do PI UTP — a confirmar.

## Estrutura esperada do repositório

```
/apps/{agent,ingestion,worker,analysis,dashboard}
/packages/{proto,shared,contracts}
/infra/{docker,vagrant,rabbitmq,mongodb,provisioning}
/docs
```

## Definition of Done (por feature)

Código implementado · testes executados (unit + integração quando aplicável) · logs estruturados · roda em Docker · documentação atualizada · integração validada · sem erros críticos.
