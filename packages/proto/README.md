# Protocol buffers (Buf)

Protobuf sources live under `monitoring/v1/` and generate committed Go stubs into `gen/go/` using [Buf](https://buf.build) **v2** config (`buf.yaml`, `buf.gen.yaml`).

## Prerequisites

- **Buf CLI** v1.69.x or compatible (see [Installing Buf](https://buf.build/docs/installation/)).
- **Go** 1.23+ (matches root `go.work`; required to compile generated stubs against `google.golang.org/grpc` / `google.golang.org/protobuf` in `go.mod`).
- Network access for `buf generate` — remote plugins are pinned on the Buf Schema Registry:
  - `buf.build/protocolbuffers/go:v1.36.11`
  - `buf.build/grpc/go:v1.6.1`

Imports of `google/protobuf/timestamp.proto` use well-known types supplied by the Buf toolchain (no separate `buf.yaml` dep needed for this module).

## Commands

From this directory (`packages/proto`):

```bash
buf lint
buf generate
```

From the repository root (via `go.work`):

```bash
make -C packages/proto proto
go build ./packages/proto/...
```

## Timestamps

Event and metric times use **`google.protobuf.Timestamp`** everywhere (not `int64` unix milliseconds), for explicit instant semantics and consistent types across services.
