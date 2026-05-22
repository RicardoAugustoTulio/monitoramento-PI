# shellcheck shell=bash
# Fonte única das variáveis do pipeline M1 (local). Mantém alinhamento com infra/docker/.env.example.
export AMQP_URI="${AMQP_URI:-amqp://admin:TESTESENHA123@127.0.0.1:5672/}"
export MONGO_URI="${MONGO_URI:-mongodb://admin:TESTESENHA123@127.0.0.1:27017/?authSource=admin}"
export AGENT_INGEST_TOKEN="${AGENT_INGEST_TOKEN:-TESTESENHA123}"
