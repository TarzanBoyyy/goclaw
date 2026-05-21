## Why

GoClaw needs an Engineering Workflow app that lets developers and AI agents drive tasks through stages (DRAFT → IN_DEV → IN_REVIEW → MERGED → DEPLOYED) with real-time updates, but the previous attempt embedded a prototype dashboard inside `ui/web/teams/engineering/*` with hardcoded data and tightly coupled it to the Teams page. We are reverting that and shipping a separate frontend app at `ui/engineering/` that talks to the existing goclaw WebSocket RPC, so engineering work is a first-class destination — not a tab on the Teams page — and every visible value comes from a real data source.

## What Changes

- Add a separate Vite + React + TypeScript app at `ui/engineering/` served from `/engineering/`, using its own login screen that accepts an admin-issued API key and opens a goclaw WebSocket session via the existing `connect` handshake (no new auth backend).
- Add one new WebSocket method `teams.tasks.update-workflow-status` (handler in `internal/gateway/methods/teams_tasks.go`) that validates the engineering workflow substatus, calls `store.AppendWorkflowHistory`, mirrors `team_tasks.status` via `store.WorkflowStatusParentMap`, and emits `team.task.updated` so other clients update in realtime.
- Filter engineering tasks via the existing `teams.tasks.list` plus a client-side rule: `metadata.workflowStatus` is non-empty. Promote a task into the engineering app by writing the field; demote by clearing it.
- Build four real screens against existing data: Engineering Layout shell, Engineering Board (kanban columns by `workflowStatus`, drag-drop calls the new method), Task Detail Overview (description, metadata, comments, events timeline, attachments), Task Detail Engineering shell (Move-to-Review action + comments, empty state for subtasks/docs/gates).
- Build read-only auxiliary screens: Project Dashboard (real metrics + velocity + blockers, hide milestone/sprint panels), Workflow Settings (read-only Status Mapping reference table).
- Hide Integrations Hub nav entry and all integration sub-routes (Git Repositories, Pull Requests, Cloud Documents) — they require Phase C provider registry that does not exist yet.
- Drop the `MarkdownViewerModal`, the unused "GoClaw Board" toggle, and the dummy avatar block in the layout. Show real `user_id` + `tenant_name` from the `connect` response.
- Revert all goclaw UI changes that hosted the previous prototype: delete `ui/web/src/pages/teams/engineering/`, `ui/web/src/pages/teams/task-sections/workflow-timeline.tsx`, `ui/web/src/components/shared/markdown-viewer-modal.tsx`, restore `routes.tsx`, `types/team.ts`, `index.css`, `board/board-header.tsx`, `team-detail-page.tsx`. **BREAKING** for any local users of those files (none on `dev`).

## Capabilities

### New Capabilities
- `engineering-app`: Separate Vite SPA at `/engineering/` with login (admin-issued API key + tenant slug), WebSocket session, Engineering Layout shell, real-data Engineering Board over `team_tasks.metadata.workflowStatus`, Task Detail Overview/Engineering screens, read-only Project Dashboard and Workflow Settings, Integrations nav hidden until Phase C.
- `engineering-workflow-status`: One new WS method `teams.tasks.update-workflow-status` that is the single write path for substatus transitions; validates against `WorkflowStatusParentMap`, appends history, mirrors parent status, emits realtime event.

### Modified Capabilities
<!-- No existing capability specs require requirement changes. -->

## Impact

- New: `ui/engineering/` (separate app — `package.json`, Vite config, TS config, `src/api/{wsClient,protocol,auth}.ts`, `src/lib/workflow-status.ts`, `src/pages/*`).
- New backend: one WS method handler + registration in `internal/gateway/router.go`. Reuses existing `store.AppendWorkflowHistory`, `store.WorkflowStatusParentMap`, `TaskStore.UpdateTask`, and the existing event publisher. Approximately 80 lines plus a unit test.
- Reverted: all `ui/web/src/pages/teams/engineering/*` and the prototype-era helpers in `ui/web/src/types/team.ts`, `ui/web/src/index.css`, `ui/web/src/pages/teams/board/board-header.tsx`, `ui/web/src/pages/teams/team-detail-page.tsx`, `ui/web/src/routes.tsx`. The Teams dashboard is restored to its pre-prototype shape.
- Auth: API keys are admin-issued via existing `POST /v1/api-keys` (no self-serve endpoint added). No new auth flow.
- Reverse-proxy: deployers route `/engineering/*` to the SPA build output and `/v1/*` + WebSocket upgrade to goclaw.
- Out of scope (Phase B): subtasks, engineering documents (markdown modal), engineering-typed comments, human gate buttons (Approve PM / Architecture / Review / QA), milestone/sprint panels, automation rules.
- Out of scope (Phase C): integration provider registry (GitHub PR enrichment, Google Drive sync, picker token, iframe viewer), Git/PR/Docs sub-screens, integration analytics.
- Existing change `engineering-workflow-ui` is superseded; archive after this change ships.
