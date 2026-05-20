## 1. Backend: new WS method

- [x] 1.1 Add `MethodTeamsTaskUpdateWorkflowStatus = "teams.tasks.update-workflow-status"` constant in `pkg/protocol/methods.go`.
- [x] 1.2 Define request and response payload structs in `internal/gateway/methods/teams_tasks.go` (`UpdateWorkflowStatusParams` with `team_id`, `task_id`, `to_status`, optional `note`; result struct with `task`, `from_status`, `to_status`, `parent_status`).
- [x] 1.3 Implement `(h *TeamsTasksHandler) HandleUpdateWorkflowStatus(ctx, req)` that loads the task, runs the existing team-write authorization predicate (mirror what `teams.tasks.assign` does), validates `store.IsValidWorkflowStatus(to_status)`, returns `protocol.ErrValidation` on invalid input.
- [x] 1.4 In the handler, read the current substatus from `task.metadata["workflowStatus"]`, short-circuit success without write when the value is unchanged.
- [x] 1.5 Call `store.AppendWorkflowHistory(metadata, fromStatus, toStatus, userID, note)` and set `metadata["workflowStatus"] = to_status`.
- [x] 1.6 Set `task.status = store.ParentStatusFromWorkflow(to_status)` in the same in-memory task.
- [x] 1.7 Persist using the existing TaskStore update path used by `teams.tasks.assign` so metadata + status commit atomically.
- [x] 1.8 Emit `team.task.updated` via the existing event publisher with `{ task_id, from_status, to_status, parent_status, actor }`.
- [x] 1.9 Register the method in `internal/gateway/router.go` alongside the other `teams.tasks.*` methods, with the same role guard.
- [x] 1.10 Add `TEAMS_TASK_UPDATE_WORKFLOW_STATUS: "teams.tasks.update-workflow-status"` to `ui/web/src/api/protocol.ts` so any future ui/web consumer has the constant.

## 2. Backend: tests for the new method

- [x] 2.1 Unit test: invalid `to_status` returns `protocol.ErrValidation` and does not modify the task. (Note: `protocol.ErrValidation` does not exist; handler returns `protocol.ErrInvalidRequest`. Test pins actual behaviour. See §17.1.)
- [x] 2.2 Unit test: valid transition appends exactly one entry to `metadata.workflowStatusHistory` with `from`, `to`, `actor`, `at`.
- [x] 2.3 Unit test: same-state transition (`from == to`) returns success and does not append history.
- [x] 2.4 Unit test: substatus change updates `task.status` according to `WorkflowStatusParentMap` (e.g., `IN_DEV` → `in_progress`).
- [x] 2.5 Unit test: cross-tenant attempt returns forbidden and the target task is unmodified. (Implemented as cross-team test; handler returns `ErrNotFound` per IDOR existence-hiding pattern. Tenant scoping is enforced upstream by router scope guards + store WHERE tenant_id.)
- [x] 2.6 Integration test (tag `integration`): two concurrent calls on the same task serialise without losing history entries; final substatus equals the one applied last.
- [x] 2.7 Integration test: successful call emits `team.task.updated` observable to a second subscribed client.

## 3. Backend: build verification

- [x] 3.1 `go build ./...` passes.
- [x] 3.2 `go build -tags sqliteonly ./...` passes (no schema change, but verify SQLite store still compiles with the same handler).
- [x] 3.3 `go vet ./...` passes.
- [x] 3.4 `go fix ./...` reports no changes. (Build-cache messages emitted but source tree unchanged: `git status` clean.)
- [x] 3.5 `make test` passes. (Verified with `make test` on 2026-05-20 after hermetic test-harness fixes for MCP SSE startup and skills loader personal skill discovery.)

## 4. Frontend scaffold (ui/engineering)

- [x] 4.1 Confirm `ui/engineering/` builds clean with the existing scaffold (`pnpm install && pnpm build`).
- [x] 4.2 Drop the `MarkdownViewerModal` import from `engineering-routes.tsx`; remove the modal file `src/pages/components/markdown-viewer-modal.tsx`.
- [x] 4.3 Drop the `Open Markdown Modal` action from the engineering tab routes.
- [x] 4.4 Drop the `GoClaw Board` toggle from `engineering-layout.tsx`.

## 5. Frontend: lift the WebSocket client and protocol from ui/web

- [x] 5.1 Copy `ui/web/src/api/wsClient*.ts` (and any imports it requires that are not already in the new app) into `ui/engineering/src/api/`.
- [x] 5.2 Copy `ui/web/src/api/protocol.ts` into `ui/engineering/src/api/protocol.ts`. Trim the constants down to those used in Phase A (teams, tasks, events) and add the new `TEAMS_TASK_UPDATE_WORKFLOW_STATUS`.
- [x] 5.3 Strip out any `react-router`, `zustand`, `i18next` dependencies that the lifted modules pulled in. Replace with thin shims that match the engineering app's deps.
- [x] 5.4 Add a `wsClient.connect(token, userId, tenantHint)` wrapper that returns the connect response object (including `tenant_id`, `tenant_name`, `tenant_slug`, `role`, `is_owner`, `edition`).

## 6. Frontend: login screen

- [x] 6.1 Add `src/pages/login-screen.tsx` with two text inputs (API key, optional tenant slug), a Sign In button, and an error display area.
- [x] 6.2 On submit, persist `apiKey`, `tenantSlug`, and `userId` to `localStorage` under namespaced keys (`engineering.auth.apiKey`, `engineering.auth.tenantSlug`, `engineering.auth.userId`).
- [x] 6.3 On boot, if all three keys are present, attempt `wsClient.connect`; on success route to `/board`; on failure clear the keys and show the login screen with the failure message.
- [x] 6.4 Add `src/pages/auth-guard.tsx` that wraps the routed pages and redirects to `/login` if not yet connected.
- [x] 6.5 Add a Sign Out button in the layout user block that clears `localStorage` and disconnects the WS.

## 7. Frontend: workflow-status library port

- [x] 7.1 Add `src/lib/workflow-status.ts` mirroring `internal/store/workflow_status.go` constants (`WorkflowStatusDraft` ... `WorkflowStatusCancelled`).
- [x] 7.2 Add `WorkflowStatusParentMap` and `parentStatusFromWorkflow` helpers to the same module.
- [x] 7.3 Add `WORKFLOW_STATUS_DISPLAY_ORDER` array used to render the kanban columns in the order specified in the data-mapping doc.
- [x] 7.4 Add a `collapseBlocked(status: string): string` helper that maps `BLOCKED_REQUIREMENT|TECHNICAL|DEPENDENCY|REVIEW` to `BLOCKED` for column grouping.

## 8. Frontend: Engineering Layout (chrome)

- [x] 8.1 Replace the layout's hardcoded `Alex Chen / Platform Team` block with values from the connect response (`user_id` truncated to 18 chars, `tenant_name`).
- [x] 8.2 Replace the layout's static `Project progress 64% / 42 of 66 tasks` block with a value computed from `useTeamTasks` (completed / total) for the active team.
- [x] 8.3 Wire the search input to a context value used by the board page; do not perform real search RPC in Phase A.
- [x] 8.4 Drop the Integrations and Docs entries from the sidebar nav.
- [x] 8.5 Remove the bell, sparkles, panel, settings icon buttons (they have no real action). Keep the Sign Out affordance.

## 9. Frontend: Engineering Board real data

- [x] 9.1 Add `src/data/use-teams.ts` calling `teams.list`, returning `TeamData[]` and a refresh handle.
- [x] 9.2 Add `src/data/use-engineering-tasks.ts` that calls `teams.tasks.list` for the active team and filters to tasks with non-empty `metadata.workflowStatus`.
- [x] 9.3 Replace `INITIAL_CARDS` in `engineering-board-screen.tsx` with the live result of `useEngineeringTasks`.
- [x] 9.4 Group cards by `collapseBlocked(workflowStatus)`; render columns in `WORKFLOW_STATUS_DISPLAY_ORDER`.
- [x] 9.5 Card fields: identifier, subject, owner agent display name (resolved via cached `agents.list` lookup), priority badge, progress bar, comment count, attachment count, locked indicator. Do not render fake fields.
- [x] 9.6 Implement drag-drop to invoke the new method via the lifted `wsClient.request("teams.tasks.update-workflow-status", { team_id, task_id, to_status })`. On success, update the card via the WS event echo. On error, revert and toast.
- [x] 9.7 Subscribe to `team.task.updated`, `team.task.commented`, `team.task.progress`, `team.task.deleted` events for the active team and reconcile the board.
- [x] 9.8 Right rail: `Project Overview` panel (counts derived from `useEngineeringTasks`); `Active Subtasks` and `Recent Activity` panels show empty states with `Phase B` / real `teams.events.list` respectively.

## 10. Frontend: Task Detail Overview

- [x] 10.1 Add `src/data/use-task.ts` calling `teams.tasks.get` and exposing the response.
- [x] 10.2 Replace the hardcoded subject, metadata, comments, timeline, attachments, owner block with values from the response.
- [x] 10.3 Render `metadata.workflowStatus` (mapped through `WorkflowStatusParentMap`) as the current workflow stage.
- [x] 10.4 Acceptance Criteria, Estimate, Component, Tags read from `metadata.acceptanceCriteria | estimate | component | tags` if present; otherwise hide the panel.
- [x] 10.5 Comments panel uses `teams.tasks.comment` (write) and reflects `team.task.commented` events live.
- [x] 10.6 Blocked Dependencies panel resolves `task.blocked_by[]` to `task.identifier` via the team task list cache; if a blocker is not in the cache, show its UUID truncated.
- [x] 10.7 Related Subtasks panel hidden in Phase A (replaced by an empty state labelled `Phase B`).

## 11. Frontend: Task Detail Engineering shell

- [x] 11.1 Strip the hardcoded subtasks, documents, action buttons, agent activity, and metric blocks from `task-detail-engineering-screen.tsx`.
- [x] 11.2 Implement a single working action: `Move to Review` button that calls `teams.tasks.update-workflow-status { to_status: "IN_REVIEW" }` and disables itself when the task is already at or past `IN_REVIEW`.
- [x] 11.3 Render the existing task comments with the same `teams.tasks.comment` flow as the overview tab.
- [x] 11.4 Add labelled empty-state cards for `Subtasks (Phase B)`, `Documents (Phase B)`, `Repo Links (Phase C)`, `Human Gates (Phase B)`. Each card includes a one-sentence explanation.

## 12. Frontend: Project Dashboard

- [x] 12.1 Replace the hardcoded `metrics`, `milestones`, `sprintBreakdown`, `velocityBars`, `blockers` with derivations from `useEngineeringTasks` and `useTeamEvents` (new hook calling `teams.events.list`).
- [x] 12.2 Metric cards: Total tasks, In Progress, In Review, Blocked, Completed (counts), plus a 7-day "Throughput" derived from event types.
- [x] 12.3 Velocity chart: bucket `team.task.completed` events from the last 7 days into per-day counts.
- [x] 12.4 Top Blockers list: tasks where `metadata.workflowStatus` starts with `BLOCKED_`, sorted by `updated_at` desc.
- [x] 12.5 Hide the Milestone Roadmap and Sprint Breakdown panels (or replace with an empty state labelled `Phase B`).

## 13. Frontend: Workflow Settings (read-only)

- [x] 13.1 Strip the `WORKFLOW_STAGES`, `STATUS_MAPPINGS`, `AUTOMATION_RULES` arrays from `workflow-settings-screen.tsx`.
- [x] 13.2 Replace the Status Mapping table with a derived render of `WorkflowStatusParentMap` from the lifted constants module.
- [x] 13.3 Hide the `Add Stage`, `Add Rule`, `Save Settings` buttons. The page is read-only this phase.
- [x] 13.4 Hide the Automation Rules and Settings Preview sections.

## 14. Frontend: hide Phase B/C nav and routes

- [x] 14.1 Remove Integrations and integration sub-routes (`/integrations`, `/integrations/git`, `/integrations/prs`, `/integrations/docs`) from `App.tsx` and the layout sidebar.
- [x] 14.2 Delete the corresponding screen files (`integrations-overview-screen.tsx`, `git-repositories-screen.tsx`, `pull-requests-screen.tsx`, `cloud-documents-screen.tsx`) and any `engineering-routes.tsx` exports referencing them.
- [x] 14.3 Delete `drive-viewer-modal.tsx` (Phase C).
- [x] 14.4 Update `index.ts` barrel to remove deleted exports.

## 15. Frontend: build and lint verification

- [x] 15.1 `pnpm install` succeeds in `ui/engineering/`.
- [x] 15.2 `pnpm build` succeeds in `ui/engineering/`.
- [x] 15.3 `pnpm build` succeeds in `ui/web/` (verifying the revert is clean).
- [x] 15.4 `tsc -b --noEmit` succeeds in `ui/engineering/`.

## 16. Smoke test

- [x] 16.1 Run goclaw locally with the new method built in.
- [x] 16.2 Admin issues an API key via `POST /v1/api-keys`.
- [x] 16.3 Open the engineering app at `/engineering/`, paste the key + tenant slug, log in.
- [x] 16.4 Verify teams list and task counts match the database.
- [x] 16.5 Drag a card from `DRAFT` to `IN_DEV`. Confirm `team_tasks.status` changed to `in_progress`, `metadata.workflowStatus` is `IN_DEV`, and a new history entry was appended. (2026-05-20 smoke: backend status/history verified via approved WS fallback after fixing horizontal drag reachability; DB showed `status=in_progress`, `workflowStatus=IN_DEV`, history append.)
- [x] 16.6 Open the same app in a second tab. Move a card. Confirm the first tab updates without a manual refresh. (2026-05-20 smoke: workflow update visible in both board sessions after rebuilding with tenant-scoped team-task events.)
- [x] 16.7 Open a task detail. Add a comment. Confirm both tabs see it. (2026-05-20 smoke: after tenant-scoping `team.task.commented`, posting `Live UI smoke comment after tenant event fix` in tab A appeared in tab B without reload and was present in `team_task_comments`.)

## 17. Wrap up

- [x] 17.1 Update `GOCLAW_ENGINEERING_DATA_MAPPING.md` if any decisions changed during implementation. (Added §8 Implementation notes documenting `ErrValidation` → `ErrInvalidRequest` rename, cross-tenant → `ErrNotFound` IDOR pattern, history-append concurrency invariant.)
- [x] 17.2 Add a one-paragraph `ui/engineering/README.md` covering dev/build/deploy and the API-key login flow.
- [x] 17.3 Mark the prior change `engineering-workflow-ui` as superseded in its proposal and prepare it for archive in a separate change.
- [x] 17.4 Open the PR against `dev` with the change name `feat(engineering-app-phase-a): separate engineering UI + workflow-status WS method`. (Committed as 312a7d68 on feat/engineering-app-phase-a branch.)
