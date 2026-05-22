# M0 — Proto contracts (buf)

**Status:** READY  
**Related:** [.specs/project/CHARTER.md](../../project/CHARTER.md)

## Goal

Define Protocol Buffer contracts for gRPC ingestion and canonical event payloads per charter; generate committed Go stubs using **Buf v2** with **remote plugins** + **managed mode** (AD-005).

## Traceability

| Requirement | Coverage |
|-------------|-----------|
| RF005 | Transmit metrics/events via gRPC (service + messages) |
| Charter “Contratos Técnicos — Comunicação” | gRPC + protobuf |
| Charter “Eventos do Sistema” | Three message shapes |

## Message fields (canonical)

### `AgentMetricsCollected`

`agent_id`, `timestamp`, `cpu_usage`, `memory_usage`, `network_usage`

(Use protobuf field names idiomatic snake_case in `.proto`; map to charter names.)

### `SuspiciousProcessDetected`

`process_name`, `process_id`, `hostname`, `timestamp`

### `ForbiddenDomainDetected`

`domain`, `hostname`, `timestamp`

Use `google.protobuf.Timestamp` or `int64 unix_ms` consistently — document choice in `packages/proto/README.md` **one sentence**.

### Ingestion service

`service IngestionService { rpc Ingest(stream Event) returns (Ack); }`

`Event` wraps payloads via `oneof` embedding the three event types.

Ack should carry minimally: `accepted` bool, optional `correlation_id` / `error_message`.

## Deliverables

| Path | Content |
|------|---------|
| `packages/proto/buf.yaml` | v2, lint + breaking (`FILE`/`PACKAGE` appropriate) |
| `packages/proto/buf.gen.yaml` | v2, `managed.go_package_prefix: github.com/utp-pi/monitoring/packages/proto/gen/go`, remote pins for `protocolbuffers/go` + `grpc/go` |
| `packages/proto/monitoring/v1/events.proto` | Messages above |
| `packages/proto/monitoring/v1/ingestion.proto` | Service + Ack + Event |
| `packages/proto/gen/go/...` | **Committed** generated code |
| `packages/proto/Makefile` or root `Makefile` | Target `proto` → `cd packages/proto && buf generate` |
| `packages/proto/README.md` | How to run `buf lint`, `buf generate`, buf version expectation |

Pin plugin versions compatible with Buf CLI locally available; use Context7 MCP for Buf docs when unsure.

## Acceptance / verification

```bash
cd "/home/ricardo/utp/PI monitoramento/projeto/packages/proto"
buf lint
buf generate
cd "../.."
go build ./packages/proto/...
```

If `packages/proto` is not in root `go.mod`, use replacement in root `go.work` sibling modules as needed — **must** end with successful `go build` of `./packages/proto/...` from repo root (subagent adjusts `go.mod` in proto package if required).

Notes:

- Prefer `paths=source_relative` for generators.
- `require_unimplemented_servers=false` acceptable for ingestion server stub ergonomics.

## Definition of Done (feature)

- `buf lint` + `buf generate` clean.
- Generated Go builds.
- Any intentional deviation → prefix `SPEC_DEVIATION:` in returning report.
