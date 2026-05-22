# M0 — Repository scaffold

**Status:** READY  
**Related:** [.specs/project/CHARTER.md](../../project/CHARTER.md)

## Goal

Establish the mono-repo layout aligned with charter “Estrutura do Repositório”, Go workspace wiring, placeholder binaries, developer hygiene files, and onboarding README.

## Traceability

| Requirement | Coverage |
|-------------|-----------|
| RNF007 (modularidade) | Clear module boundaries `/apps`, `/packages`, `/infra` |
| DoD charter | Scaffold supports future code/tests/docs/commits |

_Not yet:_ RF/RNF fulfillment for runtime (M1+).

## Go module naming

Canonical module prefix: **`github.com/utp-pi/monitoring`**

Each app: `github.com/utp-pi/monitoring/apps/<name>`  
Shared packages later: `github.com/utp-pi/monitoring/packages/<name>`

Proto gen path matches: `github.com/utp-pi/monitoring/packages/proto/gen/go` (wired in M0 proto task).

## Deliverables

| Path | Content |
|------|---------|
| `apps/agent/` | `main.go` (stub), `go.mod` |
| `apps/ingestion/` | `main.go` (stub), `go.mod` |
| `apps/worker/` | `main.go` (stub), `go.mod` |
| `apps/analysis/` | `main.go` (stub), `go.mod` |
| `apps/dashboard/` | `main.go` (stub; Vue UI comes M2 — stub keeps Go build green) |
| `packages/proto/` | May be empty dirs until proto task fills; mkdir -p acceptable |
| `packages/shared/` | Empty or placeholder `README` |
| `packages/contracts/` | Empty or README for JSON/OpenAPI contracts |
| `infra/docker/`, `infra/vagrant/`, `infra/rabbitmq/`, `infra/mongodb/`, `infra/provisioning/` | Dirs ready (infra task adds compose files) |
| `docs/` | Exists (infra task adds `infra.md`; OK to add `.gitkeep`) |
| `go.work` (root) | `use` entries for five apps + `packages/proto`, `packages/shared` |
| `README.md` | Vision, repo map, links to `.specs/project/`, prerequisites |
| `.gitignore` | Go, Node/Vue/Docker leftovers, IDE |
| `.editorconfig` | Basic UTF-8, trim whitespace, LF |

## Acceptance / verification

```bash
cd "/home/ricardo/utp/PI monitoramento/projeto"
go work sync
go build ./...
test -f README.md && test -f go.work
```

Must exit 0.

## Definition of Done (feature)

- Commands above succeed on a machine with Go 1.21+ toolchain.
- No git commit required.
