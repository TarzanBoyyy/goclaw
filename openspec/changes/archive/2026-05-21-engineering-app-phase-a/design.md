## Context

Goclaw exposes most task and team data over WebSocket RPC (`teams.tasks.list`, `teams.tasks.get`, `teams.events.list`, etc., declared in `pkg/protocol/methods.go` and consumed by `ui/web` via `ui/web/src/api/protocol.ts`). HTTP is used only for files (attachments, workspace upload) and a handful of admin paths. There is no `teams.tasks.update` method today; the only writes are via `teams.tasks.create`, `teams.tasks.assign`, `teams.tasks.approve`, `teams.tasks.reject`, `teams.tasks.comment`, and `teams.tasks.delete`.

Engineering substatus already has shared infrastructure in `internal/store/workflow_status.go`:
- 17 substatus constants (`DRAFT`, `WAITING_PM_ANALYSIS`, ..., `MERGED`, `DEPLOYED`, `COMPLETED`, `CANCELLED`)
- `WorkflowStatusParentMap` maps each substatus to a parent `team_tasks.status` value
- `IsValidWorkflowStatus`, `ParentStatusFromWorkflow`
- `AppendWorkflowHistory(metadata, from, to, actor, note)` writes a structured history item

These helpers are not wired into any handler. They exist only as a library.

The previous attempt at an engineering UI lived inside `ui/web/src/pages/teams/engineering/*` with hardcoded data and routes nested under `/teams/:teamId/engineering/*`. That attempt has been reverted from goclaw UI; the screens were copied verbatim into a separate `ui/engineering/` Vite app that builds but is still using inline literals.

API keys are issued by admin via `POST /v1/api-keys` (`internal/http/api_keys.go`, gated by `adminAuth`). The `connect` WebSocket frame (handled in `internal/gateway/router.go`) accepts `{ token, user_id, locale, tenant_hint, tenant_id }`; the response includes `protocol`, `role`, `user_id`, `tenant_id`, `tenant_name`, `tenant_slug`, `is_owner`, `is_master_scope`, `edition`, `server.{name,version}`. There is no `display_name`.

Constraints:
- Same domain reverse proxy (`/engineering/` → SPA, `/v1/*` and WS upgrade → goclaw).
- No new auth backend in Phase A. API keys are admin-issued.
- Dual-DB rule does not apply — no schema changes in Phase A.
- All user-facing strings must have en/vi/zh translations (project rule). Phase A keeps backend strings in English; the new UI app has its own `src/i18n/` resources that will be added when locales are wired (out of scope for the first slice).

Stakeholders:
- Engineers driving tasks through stages.
- AI agents that may later transition substatuses via the same WS method (Phase B).
- Tenant admins issuing API keys.

## Goals / Non-Goals

**Goals:**
- A separate, deployable SPA at `/engineering/` that renders only real data from goclaw, with no fixtures or fakes.
- One backend WS method that is the single write path for engineering substatus, validates inputs, mirrors parent task status, appends history, and emits the existing `team.task.updated` event.
- Lift goclaw's existing WebSocket client and protocol constants into the new app so we don't maintain two transport implementations.
- Engineering Board, Task Detail (Overview + Engineering shell), Project Dashboard (real metrics), and Workflow Settings (read-only Status Mapping) functional and useful in Phase A.
- Empty-state honesty: every panel that cannot be backed by real data in Phase A renders a "Coming in Phase B/C" placeholder, not invented content.

**Non-Goals:**
- Subtasks (separate `engineering_subtask` schema). Phase B.
- Engineering documents (markdown viewer modal). Phase B.
- Engineering-typed comments, segregated from generic task comments. Phase B.
- Human gate buttons (Approve PM / Approve Architecture / Move to Review / Approve Review / Pass QA). Phase B will introduce these once subtasks exist.
- Integration providers (GitHub PR enrichment, Google Drive sync, picker token, iframe viewer). Phase C.
- Milestone and sprint panels on Project Dashboard. Phase B (need new schema).
- Automation rules in Workflow Settings. Phase C.
- Drag-and-drop write-through for fields other than `metadata.workflowStatus`. Other fields (priority, assignment) keep their existing methods.
- Tenant config writes — Stages picker is read-only this phase.
- Self-serve API key issuance.
- Any goclaw schema or migration changes.
- Re-using or merging the prior change `engineering-workflow-ui`.

## Decisions

### D1. Separate Vite app, not a route in `ui/web`

Choice: ship `ui/engineering/` as its own app served at `/engineering/`, sibling of `ui/desktop/frontend/`.

Rationale:
- The previous attempt embedded engineering screens inside the Teams page, which created a tight render-time coupling and made it impossible to ship engineering UI without touching the Teams flow.
- A separate app gives each surface its own lifecycle, dependencies, and bundle. A break in the engineering app cannot crash the Teams dashboard.
- Same-domain reverse-proxy preserves cookies, CORS-free WS upgrade, and identical auth posture.

Alternatives:
- Extend `ui/web` with a top-level `/engineering` route. Rejected — keeps coupling at the runtime layer (shared error boundaries, shared layout, shared auth state mutations). Doesn't satisfy the user's explicit preference for a separate app.
- Standalone iframe embed. Rejected — auth and event handling become awkward.

### D2. Reuse the existing WebSocket protocol verbatim

Choice: lift `wsClient` and `protocol.ts` from `ui/web/src/api/` into `ui/engineering/src/api/`, with no protocol changes.

Rationale:
- `teams.tasks.list`, `teams.tasks.get`, `teams.tasks.events`, `teams.tasks.comment`, and `teams.events.list` cover every read the engineering app needs in Phase A.
- The `connect` frame already supports the auth model we need (token + user_id + tenant_hint).
- Building a second client from scratch doubles maintenance for zero gain.

Trade-off: lifted code is a snapshot, not a shared library. We will keep the two copies in sync manually until the protocol stabilises further. Acceptable cost for Phase A.

### D3. New WS method `teams.tasks.update-workflow-status`

Choice: add a single new method in `internal/gateway/methods/teams_tasks.go` that owns the substatus write path.

Request:
```jsonc
{
  "method": "teams.tasks.update-workflow-status",
  "params": {
    "team_id": "<uuid>",
    "task_id": "<uuid>",
    "to_status": "IN_DEV",        // must be in WorkflowStatusParentMap
    "note":      "moved by alice" // optional
  }
}
```

Response:
```jsonc
{
  "ok": true,
  "result": {
    "task": <TeamTaskData>,    // same shape as teams.tasks.get
    "from_status": "DRAFT",     // previous substatus, may be ""
    "to_status":   "IN_DEV",
    "parent_status": "in_progress" // computed via WorkflowStatusParentMap
  }
}
```

Side effects (single transaction in the existing TaskStore):
1. Load `team_task` by `task_id`.
2. Authorize: caller must have write access to the team (existing predicate used by `teams.tasks.assign` and `teams.tasks.comment`).
3. Validate `IsValidWorkflowStatus(to_status)`. Reject with `protocol.ErrValidation` if invalid.
4. Read current `metadata.workflowStatus` (string, may be empty).
5. Call `AppendWorkflowHistory(metadata, from, to, actor, note)`.
6. Set `metadata.workflowStatus = to_status`.
7. Set `task.status = ParentStatusFromWorkflow(to_status)`.
8. Persist via existing `TaskStore.UpdateTask` (or the existing equivalent for partial updates — pick whichever already commits metadata + status atomically).
9. Emit `team.task.updated` with `{ task_id, from_status, to_status, parent_status, actor }`.

Rationale: keeps the substatus model authoritative on the server, prevents clients from racing on metadata writes, and preserves existing realtime behaviour.

Alternatives:
- Generic `teams.tasks.update` accepting an arbitrary metadata patch. Rejected — too broad a write surface for a Phase A change, and would invite clients to write any metadata key, bypassing the constants in `workflow_status.go`.
- Two methods (`update-workflow-status` and `update-metadata`). Rejected — second one is unnecessary and creates an undefined ordering between them.

### D4. Engineering-strict filter = `metadata.workflowStatus` non-empty

Choice: a task is considered "engineering" if `team_tasks.metadata.workflowStatus` is non-empty. Filter is applied client-side after `teams.tasks.list`.

Rationale:
- No schema change. No new column. No new index.
- Promotion is a single WS call (`update-workflow-status`).
- Demotion is currently impossible without exposing a clear path to clear the field. Phase B will add a "remove from engineering" affordance if needed.

Trade-off: a tenant with thousands of tasks pays the cost of fetching all rows then filtering. Acceptable for Phase A; if it becomes a problem, add a server-side `?engineering_only=true` query parameter to `teams.tasks.list`.

### D5. Auth: admin-issued API keys

Choice: admin uses existing `POST /v1/api-keys` to mint a key, hands it to the user. The engineering app's login screen accepts the key plus an optional tenant slug, persists both in `localStorage`, then opens a WS with `connect { token, user_id, tenant_hint }`.

Rationale:
- `POST /v1/api-keys` exists today; nothing to add.
- The existing API key cache (`InitAPIKeyCache` in `internal/http/auth.go`) already supports WS resolution via `httpapi.ResolveAPIKey` inside `handleConnect`.
- Self-serve issuance is not a Phase A goal; if needed later, it's a small additional endpoint that doesn't change the UI flow.

Trade-off: friction for ad-hoc users. Acceptable for the engineering app's audience (developers who already have admin contact).

### D6. Realtime via existing events; no new event types

Choice: subscribe to existing `team.task.*` events in the WS event stream. No new event types in Phase A.

Rationale:
- The new method emits `team.task.updated`, which already triggers card refresh in `ui/web` via `useBoardTasks`. The same pattern works for the engineering app.
- Adding a new event type for substatus changes would force ui/web (and any other consumers) to handle it for parity. Out of scope.

### D7. Workflow Settings is read-only this phase

Choice: the Workflow Settings page renders the `WorkflowStatusParentMap` as a static reference table. No write.

Rationale:
- `config.set` does not exist. The only WS read for config is `config.get`. Adding a tenant config write path in Phase A inflates scope for a small UI feature.
- The list of stages is part of `internal/store/workflow_status.go` constants today. Tenants do not customise it.

Phase A1 (after Phase A merges, before Phase B): we may add a tenant-level Stages picker if there's demand. Out of scope here.

### D8. Hide integration nav until Phase C

Choice: drop the Integrations Hub menu entry and all its sub-routes from the Phase A nav. Do not ship empty pages.

Rationale: empty integration pages teach users nothing and invite confusion. Better to omit until the provider registry exists.

### D9. Drop the markdown viewer modal in Phase A

Choice: remove `markdown-viewer-modal.tsx` and the `Open Markdown Modal` action on the Engineering tab.

Rationale: there is no document concept in Phase A. The modal would render either a hardcoded string or nothing — both are dishonest. Phase B brings the modal back when `engineering_task_document` exists.

### D10. Display labels: user_id and tenant_name from `connect`

Choice: the layout's user block shows `user_id` (truncated) and `tenant_name`. There is no `display_name` in the connect response.

Rationale: don't invent fields. If a tenant wants display names, that's a separate goclaw enhancement.

## Risks / Trade-offs

- **Race on metadata writes** → Mitigated by D3: server-owned write path with `WHERE id = ? AND metadata->>'workflowStatus' IS NOT DISTINCT FROM <expected>` optional concurrency check; if not implemented, race produces history entries in DB ordering, which is acceptable for substatus moves.
- **Two copies of WS client (ui/web and ui/engineering)** → Mitigated by snapshot copy with documented sync points. Long-term could become a shared package, but premature now.
- **Same-origin proxy assumption** → Mitigated by Vite `base: "/engineering/"` already set; deployers must reverse-proxy `/engineering/` and `/v1/*` to the same goclaw instance. Documented in the README of the new app.
- **Filtering on the client may scale poorly for large tenants** → Mitigated by D4's escape hatch: server-side filter param if it becomes a real bottleneck.
- **Admin-issued API key friction** → Mitigated by accepting the cost for Phase A. A self-serve endpoint is a 30-line addition later.
- **Reverting the prior prototype removes work** → Mitigated by capturing the prior screens verbatim in `ui/engineering/`. Visual fidelity is preserved; the change is in data sources and routing.

## Migration Plan

1. Land backend method first (and tests) on a feature branch.
2. Land the goclaw-UI revert and the new app scaffold in the same branch (already done in working tree; commit as part of this change).
3. Wire the new app to real data (lift wsClient, login screen, board, detail).
4. Verify both `ui/web` and `ui/engineering` build clean (`pnpm build` in each), `go build ./...`, `go build -tags sqliteonly ./...`, `go vet ./...`, `make test` for backend.
5. Manual smoke test: admin issues a key, paste into the engineering app, see real teams + tasks, drag a card, observe substatus change in DB and event echo in another tab.
6. Update existing change `engineering-workflow-ui` proposal to mark superseded; archive in a separate PR after this lands.
7. Rollback: revert the change branch. The new method is additive; reverting it does not affect any existing handler. The new app lives under `ui/engineering/` and can be deleted without touching `ui/web`.

## Open Questions

- Should we expose an optional `engineering_only` filter parameter on `teams.tasks.list` now to prepare for D4 scaling, or wait until needed? Lean: wait.
- Do we need an explicit "remove from engineering" action in Phase A, or is leaving promote-only acceptable until Phase B? Lean: promote-only is fine; agents and admins can clear `metadata.workflowStatus` via existing tools if necessary.
- Is the engineering app's i18n parity (en/vi/zh) Phase A blocking, or can it ship en-only and add locales as a small follow-up? Lean: en-only for the first slice; tracker issue for vi/zh.
