# GoClaw — Agent Quick Reference

> Detailed conventions live in `CLAUDE.md`, `CONTRIBUTING.md`, and `docs/`. This file covers only what an agent would likely miss or guess wrong.

## Codebase Knowledge Graph (codebase-memory-mcp)

This project is indexed in `codebase-memory-mcp`. **Always prefer MCP graph tools over grep/glob/file-search for code discovery.**

### Priority Order

1. `search_graph` — find functions, classes, routes, variables by name or natural language
2. `trace_path` — trace callers/callees, data flow, cross-service paths
3. `get_code_snippet` — read source for a specific function/class (use `search_graph` first to get the exact `qualified_name`)
4. `query_graph` — Cypher queries for complex multi-hop patterns
5. `get_architecture` — high-level project summary

### Project ID

```
home-madkidz-project-goclaw
```

Always pass this as the `project` parameter to every MCP tool call.

### Common Patterns

```
# Find a handler or function
search_graph(query="session cleanup", project="home-madkidz-project-goclaw")

# Find by name pattern (regex)
search_graph(name_pattern=".*AgentRouter.*", project="home-madkidz-project-goclaw")

# Who calls a function
trace_path(function_name="runLoop", direction="inbound", project="home-madkidz-project-goclaw")

# What does a function call
trace_path(function_name="runLoop", direction="outbound", depth=3, project="home-madkidz-project-goclaw")

# Read source
get_code_snippet(qualified_name="internal/agent.runLoop", project="home-madkidz-project-goclaw")

# Impact analysis before refactoring
trace_path(function_name="BuildMapUpdate", direction="inbound", project="home-madkidz-project-goclaw")
```

### When to Fall Back to grep/glob

- Searching string literals, error messages, config values
- Searching non-code files (Dockerfiles, shell scripts, SQL migrations)
- When MCP tools return insufficient results

### Re-indexing

If you add significant new code, re-index so the graph stays accurate:

```
index_repository(repo_path="/home/madkidz/project/goclaw", mode="fast")
```

Use `mode="full"` after large refactors or new packages.

## Module & Toolchain

- Go module: `github.com/nextlevelbuilder/goclaw`, Go 1.26
- Web UI package manager: **pnpm** (v10.30.1 pinned) — never use npm
- Desktop app: Wails v2, build tag `sqliteonly`

## Key Commands

```bash
# Go
go build ./...                      # PG build
go build -tags sqliteonly ./...     # Desktop/SQLite build — MUST also pass
go vet ./...
go fix ./...                        # Run before committing

# Web UI (ui/web/)
pnpm install --frozen-lockfile
pnpm dev / pnpm build / pnpm lint / pnpm lint:fix
pnpm test          # vitest run (unit)
pnpm test:watch

# Desktop (ui/desktop/)
make desktop-dev                    # wails dev -tags sqliteonly
make desktop-build VERSION=x.y.z

# Make shortcuts
make test                           # go test -race -timeout=5m ./...
make test-invariants                # P0 — tenant isolation (needs pgvector pg18)
make test-contracts                 # P1 — API schemas (needs running server)
make test-critical                  # P0 + P1 combined (run before merge)
make test-hooks                     # all hook unit + e2e + chaos + rbac + tracing tests
make ci                             # build + test + vet + check-web
```

## Integration Test Prerequisites

Tests tagged `integration` require a PostgreSQL 18 + pgvector container:

```bash
docker run -d --name pgtest -p 5433:5432 \
  -e POSTGRES_PASSWORD=test -e POSTGRES_DB=goclaw_test \
  pgvector/pgvector:pg18

TEST_DATABASE_URL="postgres://postgres:test@localhost:5433/goclaw_test?sslmode=disable" \
  go test -race -tags integration ./tests/integration/
```

CI uses a service container on port **5432** (not 5433). Local dev uses 5433 by convention.

## Dual-DB Rule (PostgreSQL + SQLite)

Every schema or store change must update **both**:
- PG: `migrations/NNNN_*.up.sql` + bump `RequiredSchemaVersion` in `internal/upgrade/version.go`
- SQLite: `internal/store/sqlitestore/schema.sql` (full schema) + incremental patch in `schema.go` `migrations` map + bump `SchemaVersion`

Missing the SQLite side crashes the desktop edition on startup.

## i18n Rule

Add key to `internal/i18n/keys.go` **before** writing handler code, then add translations to all three catalogs (`catalog_en.go`, `catalog_vi.go`, `catalog_zh.go`). Missing key = runtime crash. For UI strings, add to all three locale dirs under `ui/web/src/i18n/locales/{en,vi,zh}/`.

## Tenant-Scope Guards

`RoleAdmin` is a role check, not a tenant check. Pick the guard by target table:
- **Global table** (no `tenant_id` column): `requireMasterScope` (HTTP) or `requireMasterScope(requireOwner(...))` (WS)
- **Tenant-scoped table**: `requireTenantAdmin` + SQL `WHERE tenant_id = $N`

Shared predicate: `store.IsMasterScope(ctx)`.

## Web UI Gotchas

- Use `h-dvh` not `h-screen` (mobile browser chrome)
- All `<input>`/`<textarea>`/`<select>` must use `text-base md:text-sm` (16px on mobile prevents iOS auto-zoom)
- Radix Dialog sets `pointer-events: none` on `document.body`. Custom portal `<div>`s need `pointer-events-auto`. Radix-native `DialogContent` handles this automatically — prefer it over raw `<div>` in portals.
- Use `useParams()` as source of truth for URL params — do not duplicate into `useState`
- `ErrorBoundary` key: use `stableErrorBoundaryKey(pathname)` not `location.pathname` (avoids full remount on param changes)

## Test Layers

| Layer | Tag | Blocking? | Location |
|-------|-----|-----------|----------|
| Invariants | `integration` | P0 yes | `tests/invariants/` |
| Contracts | `integration` | P1 yes | `tests/contracts/` |
| Scenarios | `integration` | P2 no | `tests/scenarios/` |
| Integration | `integration` | P1 yes | `tests/integration/` |

Do **not** write load/stress/benchmark tests for regular feature work — they flake on CI.

## Branch & PR Targets

- All PRs target **`dev`**, not `main`
- `main` is protected — owner-only merge
- Branch naming: `feat/`, `fix/`, `hotfix/`, `refactor/`, `docs/`
- Hotfixes: PR to `main`, then cherry-pick to `dev`

## Release Tags

| Tag pattern | Workflow triggered |
|-------------|-------------------|
| `v1.2.3` | `release.yaml` — stable binaries + Docker |
| `v1.2.3-beta.1` | `release-beta.yaml` — prerelease |
| `lite-v1.2.3` | `release-desktop.yaml` — macOS + Windows desktop |

## Docs Reference

Architecture docs in `docs/` (loaded via `opencode.json`). Key files:
- `docs/00-architecture-overview.md` — component map, startup sequence, scheduler lanes
- `docs/01-agent-loop.md` — pipeline stages, system prompt sections, sanitization, compaction
- `docs/06-store-data-model.md` — store interfaces, schema
- `docs/09-security.md` — tenant guards, encryption, SSRF

