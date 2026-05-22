# Charter — Sistema Distribuído de Monitoramento de Redes com Análise Inteligente

> **Status:** Fonte de verdade dos requisitos brutos fornecidos pelo aluno em 2026-05-11.
> `PROJECT.md` é o resumo canônico (≤1.200 palavras). Este documento preserva a especificação completa.
> À medida que cada módulo for especificado (`.specs/features/<modulo>/spec.md`), os RF/RNF/critérios correspondentes migram para lá e são linkados de volta.

---

## Objetivo

Desenvolver um sistema distribuído capaz de:

- coletar métricas de máquinas clientes;
- transmitir dados em tempo real;
- processar eventos assincronamente;
- detectar comportamentos anômalos;
- armazenar histórico operacional;
- fornecer visualização em dashboard;
- enriquecer incidentes utilizando IA.

## Escopo do Sistema

1. Agentes instalados em máquinas clientes
2. Serviço central de ingestão
3. Fila de mensagens
4. Workers de processamento
5. Banco de dados NoSQL
6. Módulo de detecção de anomalias
7. Dashboard web
8. Camada de IA baseada em LLM

## Arquitetura Geral — Fluxo principal

```
Agente → gRPC → Ingestão → RabbitMQ → Workers → MongoDB → Análise → Dashboard
                                                              ↓
                                                             IA (assíncrona)
```

## Stack tecnológica

- **Backend:** Go (preferencial) / Node.js (alternativo)
- **Comunicação:** gRPC, Protocol Buffers
- **Mensageria:** RabbitMQ
- **Banco:** MongoDB
- **Frontend:** Vue 3, Chart.js
- **Infra:** Docker, Docker Compose, Vagrant
- **IA:** Ollama, modelo Llama

---

## Domínios do Sistema

### 1. Agente de Monitoramento

**Responsabilidades:** coletar CPU, memória, tráfego de rede, processos ativos, acessos/domínios; serializar dados; transmitir via gRPC.

**Não responsável por:** persistência, análise, geração de alertas.

### 2. Serviço de Ingestão

**Responsabilidades:** validar payload, autenticar agente, publicar no RabbitMQ, responder ACK.

**Não responsável por:** persistência final, processamento pesado.

### 3. Sistema de Filas

**Responsabilidades:** buffering, tolerância a picos, retry, distribuição para workers.

### 4. Workers de Processamento

**Responsabilidades:** consumir mensagens, normalizar eventos, persistir no MongoDB, disparar análise.

### 5. Módulo de Análise

**Regras estáticas:** CPU acima do threshold; domínio bloqueado; processo proibido.

**Análise comportamental:** desvio de baseline; comportamento incomum; correlação temporal.

### 6. Módulo IA

**Responsabilidades:** traduzir eventos em linguagem natural; sugerir mitigação; correlacionar eventos; resumir incidentes.

**Regras:** opera assincronamente; não pode impactar ingestão em tempo real; pode utilizar Ollama local.

### 7. Dashboard

**Funcionalidades:** gráficos em tempo real; histórico de eventos; alertas; status de agentes; filtros por período e por host.

---

## Requisitos Funcionais

| ID    | Descrição                                                |
| ----- | -------------------------------------------------------- |
| RF001 | Coletar uso de CPU da máquina cliente.                   |
| RF002 | Coletar uso de memória.                                  |
| RF003 | Coletar processos ativos.                                |
| RF004 | Coletar métricas de rede.                                |
| RF005 | Transmitir métricas via gRPC.                            |
| RF006 | Publicar eventos em fila RabbitMQ.                       |
| RF007 | Persistir eventos no MongoDB.                            |
| RF008 | Detectar domínios proibidos.                             |
| RF009 | Detectar uso anômalo de recursos.                        |
| RF010 | Gerar alertas.                                           |
| RF011 | Dashboard deve exibir métricas em tempo real.            |
| RF012 | Registrar histórico de eventos.                          |
| RF013 | Autenticar agentes.                                      |
| RF014 | Utilizar TLS na comunicação.                             |
| RF015 | Permitir análise por IA.                                 |

## Requisitos Não Funcionais

| ID     | Atributo        | Requisito                                                |
| ------ | --------------- | -------------------------------------------------------- |
| RNF001 | Escalabilidade  | Suportar múltiplos agentes simultaneamente.              |
| RNF002 | Baixa latência  | Ingestão em baixa latência.                              |
| RNF003 | Confiabilidade  | Mensagens não devem ser perdidas em falhas temporárias.  |
| RNF004 | Segurança       | Comunicação deve utilizar TLS.                           |
| RNF005 | Observabilidade | Logs estruturados em todos os serviços.                  |
| RNF006 | Resiliência     | Workers devem suportar retry automático.                 |
| RNF007 | Modularidade    | Componentes devem ser desacoplados.                      |

---

## Critérios de Aceite

**Coleta de CPU** — Dado um agente ativo, quando o ciclo de coleta ocorrer, então o uso atual de CPU deve ser enviado ao servidor.

**Detecção de domínio proibido** — Dado um domínio listado como proibido, quando o agente detectar acesso, então um alerta deve ser gerado.

**Persistência de eventos** — Dado um evento válido, quando o worker consumir a mensagem, então o evento deve ser persistido no MongoDB.

**Dashboard em tempo real** — Dado eventos chegando continuamente, quando o dashboard estiver aberto, então os gráficos devem atualizar automaticamente.

---

## Eventos do Sistema

**AgentMetricsCollected:** `agentId`, `timestamp`, `cpuUsage`, `memoryUsage`, `networkUsage`.

**SuspiciousProcessDetected:** `processName`, `processId`, `hostname`, `timestamp`.

**ForbiddenDomainDetected:** `domain`, `hostname`, `timestamp`.

---

## Contratos Técnicos

- **Comunicação:** gRPC + protobuf
- **Mensageria:** RabbitMQ topic exchange
- **Persistência (MongoDB):** coleções `metrics`, `alerts`, `incidents`, `agents`

## Regras de Negócio

| ID    | Regra                                                                 |
| ----- | --------------------------------------------------------------------- |
| RN001 | CPU acima de 85% por mais de 5 minutos gera alerta.                   |
| RN002 | Domínios presentes na blacklist geram incidente crítico.              |
| RN003 | Processos desconhecidos devem ser marcados para análise.              |
| RN004 | A IA nunca deve bloquear ingestão principal.                          |

## Restrições Técnicas

- Sistema deve operar localmente.
- IA deve poder executar offline.
- Arquitetura deve ser distribuída.
- Serviços devem ser containerizados.
- Componentes devem ser independentes.

## Fora do Escopo

Antivírus · EDR completo · bloqueio automático de processos · resposta automática a incidentes · monitoramento mobile.

---

## Estrutura do Repositório

```
/apps
  /agent /ingestion /worker /analysis /dashboard
/packages
  /proto /shared /contracts
/infra
  /docker /vagrant /rabbitmq /mongodb /provisioning
/docs
```

## Definition of Done

Código implementado · testes executados · logs estruturados criados · docker funcional · documentação atualizada · integração validada · sem erros críticos.

## Roadmap Inicial (mapeado em `ROADMAP.md`)

- **Fase 1:** agente, ingestão, RabbitMQ, persistência
- **Fase 2:** dashboard, alertas, análise estática
- **Fase 3:** análise comportamental, IA, correlação de eventos

## Dependências entre módulos

```
Agent → Ingestion
Ingestion → RabbitMQ
Worker → MongoDB
Analysis → MongoDB
Dashboard → API
IA → Analysis
```

## Estratégia de Testes

- **Unitários:** coleta de métricas; serialização; regras de análise.
- **Integração:** gRPC; RabbitMQ; MongoDB.
- **Carga:** múltiplos agentes; burst de eventos.
- **Resiliência:** perda temporária de conexão; retry da fila; reinício de worker.

---

## Ambiente de Desenvolvimento e Simulação

### Containerização

Cada serviço com Dockerfile próprio · ambiente local via Docker Compose · rede interna · volumes para persistência · variáveis de ambiente externalizadas.

**Containers obrigatórios:** `agent`, `ingestion`, `worker`, `analysis`, `dashboard`, `rabbitmq`, `mongodb`, `ollama` (opcional).

**Docker Compose deve oferecer:** healthchecks · restart policy · network dedicada · volumes persistentes · profiles opcionais.

### Ambiente Distribuído (Vagrant + VirtualBox)

**Topologia inicial:**

- **VM1 — Servidor Central:** ingestão, RabbitMQ, MongoDB, workers, análise, IA.
- **VM2 — Cliente 01:** executar agente, gerar métricas, simular uso normal.
- **VM3 — Cliente 02:** executar agente, simular comportamento anômalo.
- **VM4 — Cliente 03:** executar agente, gerar carga de rede.

**Rede:** comunicação privada entre VMs · IPs fixos internos · resolução entre hosts.

**Provisionamento:** shell scripts (obrigatório); Ansible (opcional).

**Observabilidade do ambiente:** inspeção de logs, filas, containers e tráfego.

### Critérios de Aceite do Ambiente

- **CA001:** Dado o comando de inicialização, quando o ambiente subir, então todos os containers devem ficar saudáveis.
- **CA002:** Dado múltiplas VMs ativas, quando os agentes enviarem métricas, então o servidor central deve receber os eventos corretamente.
- **CA003:** Dado uma falha temporária do RabbitMQ, quando o serviço retornar, então os workers devem continuar processando mensagens.

### Estrutura esperada de infra

```
/infra
  /docker
    docker-compose.yml
    .env.example
  /vagrant
    Vagrantfile
  /provisioning
    bootstrap.sh
    install-docker.sh
```
