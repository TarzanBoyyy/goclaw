# GoClaw Engineering Workflow App

Separate Vite + React + TypeScript app served at `/engineering/`. Talks to goclaw over the existing WebSocket RPC. No new auth backend, no new database — just a focused UI for engineering workflow execution.

## Quick start

```bash
# Install
pnpm install

# Dev (http://localhost:5174/engineering/)
pnpm dev

# Production build → dist/
pnpm build

# Type check only
pnpm lint
```

## Three ways to run it

### 1. Make targets (recommended)

```bash
make setup-engineering     # install deps once
make check-engineering     # production build → ui/engineering/dist
make dev-engineering       # Vite dev server on :5174 (proxies /v1 + /ws to :18790)
make engineering-up        # launches goclaw + Vite together, Ctrl-C kills both

# Build a single goclaw binary with both web UI and engineering app embedded:
make build-full            # produces ./goclaw with -tags embedui,embedengineeringui

# Build the docker image with both UIs embedded:
make up-build              # docker compose build + up; engineering app served at /engineering/
```

### 2. Manual dev

```bash
# terminal 1
go build -o goclaw . && ./goclaw           # listens on :18790

# terminal 2
cd ui/engineering && pnpm dev               # http://localhost:5174/engineering/
```

### 3. Embedded production binary

```bash
make build-full
./goclaw                                    # serves /engineering/* directly, no Vite
```

`/engineering/*` is mounted alongside `/` (the main web UI) by the same goclaw HTTP server. The two SPAs do not share state and have no runtime dependency on each other.

## Auth and connection

The app uses an admin-issued goclaw API key. Flow:

1. A goclaw admin runs `POST /v1/api-keys` (gated by `adminAuth`) to issue a key.
2. User opens `/engineering/`, lands on the login screen.
3. User pastes API key, user ID, and (optional) tenant slug. Credentials persist to `localStorage` under `engineering.auth.*`.
4. App opens a WebSocket to goclaw at `/ws` with the standard `connect` frame.
5. On success, the app stores the connect response (`role`, `user_id`, `tenant_id`, `tenant_name`, etc.) on the client and routes to `/board`.

Sign-out clears `localStorage` and disconnects the socket.

## Reverse-proxy expectations

When running the embedded binary (`make build-full` or the `up-build` docker image), goclaw itself serves `/engineering/*`. No reverse proxy is required.

When running the Vite dev server (`make dev-engineering`), Vite proxies these paths to the goclaw backend:

- `/ws` → goclaw WebSocket (with HTTP upgrade)
- `/v1/*` → goclaw HTTP

Override the backend target with `VITE_GOCLAW_URL=http://your-host:18790 make dev-engineering`.

When deploying behind your own reverse proxy (Nginx/Caddy), the layout looks like:

```
location /engineering/ { proxy_pass http://goclaw; }
location /v1/          { proxy_pass http://goclaw; }
location /ws           { proxy_pass http://goclaw; proxy_http_version 1.1; ... }
```

## Phase A scope

Real, working surfaces:

- Login + auth guard with persisted credentials
- Engineering Board (kanban over `metadata.workflowStatus`, drag-drop calls `teams.tasks.update-workflow-status`)
- Task Detail Overview (description, metadata, comments, attachments, owner, blockers)
- Task Detail Engineering shell (Move-to-Review action, comments, labelled empty states)
- Project Dashboard (real metrics, 7-day velocity, top blockers, recent activity)
- Workflow Settings (read-only Status Mapping reference table)

Honestly hidden until Phase B/C:

- Subtasks, engineering documents, human gate buttons, milestones, sprints — schema not in goclaw yet.
- Integrations Hub (Git, PRs, Cloud Docs) — provider registry not in goclaw yet.
- Tenant config writes (Stages picker) — `config.set` not in goclaw yet.

The full mapping of every screen field to its data source lives in `GOCLAW_ENGINEERING_DATA_MAPPING.md` at the repo root.

## Repo layout

```
ui/engineering/
├── package.json              Vite + React + react-router (separate from ui/web)
├── vite.config.ts            base "/engineering/", dev proxy to goclaw :18790
├── index.html
├── src/
│   ├── main.tsx              bootstrap, BrowserRouter basename="/engineering"
│   ├── App.tsx               routes + AuthGuard
│   ├── index.css             engineering-theme tokens
│   ├── api/
│   │   ├── protocol.ts       method + event constants (mirrors pkg/protocol)
│   │   ├── errors.ts         ApiError, ErrorCodes
│   │   ├── ws-client.ts      WebSocket transport
│   │   └── auth.ts           credential persistence + singleton wsClient
│   ├── lib/
│   │   ├── utils.ts          cn() helper
│   │   ├── workflow-status.ts  TS port of internal/store/workflow_status.go
│   │   └── format.ts         timeAgo, initialsOf, shortId
│   ├── data/
│   │   ├── active-team.ts    localStorage active-team selection
│   │   ├── use-teams.ts      teams.list
│   │   ├── use-engineering-tasks.ts  teams.tasks.list filtered by workflowStatus
│   │   ├── use-task.ts       teams.tasks.get with event-driven refresh
│   │   ├── use-team-events.ts  teams.events.list
│   │   └── task-mutations.ts  changeWorkflowStatus, addComment, getTaskLight
│   ├── types/
│   │   └── team.ts           TeamData, TeamTaskData, etc.
│   └── pages/                screens + layout
└── dist/                     build output (consumed by internal/engineeringui/dist embed)

internal/engineeringui/
├── embed.go                  go:embed for -tags embedengineeringui
├── embed_stub.go             empty Assets() when tag is off
└── handler.go                /engineering/* SPA router
```

## Adding a new method

1. Add the constant value to `pkg/protocol/methods.go` in goclaw.
2. Mirror it in `src/api/protocol.ts` `Methods`.
3. Use `wsClient.call<TResult>(Methods.YOUR_METHOD, params)` from a hook in `src/data/`.

## Adding a new workflow substatus

1. Add the constant to `internal/store/workflow_status.go` (Go side).
2. Mirror it in `src/lib/workflow-status.ts`:
   - Add to `WorkflowStatus`
   - Add to `WORKFLOW_STATUS_PARENT_MAP`
   - Add to `WORKFLOW_STATUS_DISPLAY_ORDER` (or to `BLOCKED_VARIANTS` if it's a blocker)
   - Add to `WORKFLOW_STATUS_LABELS`

Both sides must stay in lock-step or the board will misclassify cards.

## Phase B/C signals

When subtasks land:

- `engineering_subtask` schema exists in goclaw migrations
- New WS methods like `engineering.subtask.list` are in `pkg/protocol/methods.go`

Then the empty-state cards on the Task Detail Engineering screen (Subtasks, Documents, Repo Links, Human Gates) become live panels. The `useTask` hook stays the same; new sibling hooks (`useSubtasks`, etc.) get added under `src/data/`.

## What's intentionally not here

- No i18next setup yet. Strings are inline en. Add `src/i18n/` with en/vi/zh resources before merging anything user-facing.
- No design-system shared with `ui/web`. The `engineering-theme` block is self-contained CSS variables.
- No tests yet for the React tree. Vitest fits naturally here when the screens grow.
- No httpOnly cookie auth. API keys live in `localStorage`. Acceptable for an admin-issued key behind same-origin reverse proxy; rework before exposing to broader audiences.

## Build verification matrix

- `pnpm build` — passes
- `tsc -b --noEmit` — passes
- `make check-engineering` — passes
- `make build-full` — produces a single goclaw binary serving both UIs
- `make up-build` — docker image with both UIs embedded; `/engineering/*` served alongside `/`
- `cd ../web && pnpm build` — passes (revert from prior prototype is clean)
- `cd ../.. && go build ./...` — passes (backend method compiles)
- `go build -tags sqliteonly ./...` — passes
- `go vet ./...` — passes
- `go test ./internal/gateway/methods/... -run TestApplyWorkflowStatusUpdate` — passes
