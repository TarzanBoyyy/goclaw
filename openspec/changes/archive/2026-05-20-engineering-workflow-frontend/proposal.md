## Why

Phase A delivered the engineering kanban + task detail in a separate `ui/engineering/` SPA, but every cell on those pages reads the legacy `metadata.workflowStatus` overlay. Once the engineering backend (`engineering-workflow-backend`) ships, the real data lives in `engineering_subtask`, `engineering_task_document`, `engineering_repo_link`, and friends — and the kanban must shift from "one card per parent task" to "one card per subtask" to reflect actual execution.

This change ships the **frontend** that makes the new backend visible: a dedicated subtask-board page in `ui/web/`, a deeper Task Detail "Engineering" tab inside the existing `TaskDetailDialog`, and a markdown viewer modal for engineering documents.

## What Changes

- Add new TypeScript types in `ui/web/src/types/engineering.ts` for subtasks, documents, repo links, comments, activity, progress.
- Add API client at `ui/web/src/api/engineering.ts` covering all task-scoped + global engineering routes from the backend change.
- Add a new `/engineering` route serving an **Engineering Kanban Page** that renders one column per subtask status (9 columns: DRAFT, NEED_CLARIFICATION, READY, IN_PROGRESS, IN_REVIEW, QA_TESTING, BLOCKED, COMPLETED, CANCELLED). Cards show parent task identifier, subtask title + type, owner, blocked reason, last updated, and a PR indicator if a `link_type=pr` repo link exists.
- Add right-rail panel on the engineering page (Project Overview ring, Active Subtasks, Recent Activity); collapses at ≤1180px.
- Extend the existing `TaskDetailDialog` in `ui/web/src/pages/teams/task-sections/task-detail-dialog.tsx` with a conditional **Engineering** tab. The tab is hidden when the parent task has zero subtasks (engineering-disabled). When visible, it renders: subtask list with inline status badges, document summary with "View" buttons, repo links panel, engineering comments list + add form, progress bar with step label, recent agent activity feed.
- Add `EngineeringMarkdownModal` at `ui/web/src/pages/engineering/engineering-markdown-modal.tsx` with tabs per `doc_type` (Architecture, Coding Plan, Review Notes, QA Report, Rollout Plan, Retrospective), view + edit modes, version display, and save via `PATCH /v1/tasks/:taskId/engineering/documents/:documentId`.
- Add `EngineeringWorkflowSection` wired into the Engineering tab; reuse the project's existing markdown renderer (no new rendering stack).
- Wire the existing `team.task.updated` WebSocket event to refresh the engineering board and task detail panel.
- Apply existing mobile rules: `h-dvh` not `h-screen`, inputs `text-base md:text-sm`, safe areas, portal dropdown `pointer-events-auto`, `useParams()` as source of truth, `stableErrorBoundaryKey(pathname)`.
- Add i18n strings for all new user-facing text in `ui/web/src/i18n/locales/{en,vi,zh}/`.

## Capabilities

### New Capabilities

- `engineering-frontend`: Subtask-level kanban page at `/engineering`, conditional Engineering tab in `TaskDetailDialog`, markdown document viewer modal, real-time refresh wiring, mobile-correct layout.

### Modified Capabilities

<!-- TaskDetailDialog gains a conditional tab; existing tabs unchanged. Not a contract change. -->

## Impact

- New: `ui/web/src/pages/engineering/*` (page + columns + cards + toolbar + markdown modal), `ui/web/src/types/engineering.ts`, `ui/web/src/api/engineering.ts`, `ui/web/src/pages/teams/task-sections/engineering-workflow-section.tsx`.
- Modified: `ui/web/src/routes.tsx` (new `/engineering` route), `ui/web/src/pages/teams/task-sections/task-detail-dialog.tsx` (conditional tab), `ui/web/src/i18n/locales/{en,vi,zh}/*` (new keys).
- Bundle: minor — markdown modal reuses existing renderer; kanban reuses existing column styling primitives.
- No backend changes (the backend ships in `engineering-workflow-backend`).
- No changes to `ui/engineering/` (Phase A SPA) — that remains the dedicated standalone surface for power users; this change targets the embedded `ui/web/` Teams experience.

## Dependencies

- Blocked by: `engineering-workflow-backend` (needs the HTTP API and WS event semantics to exist).
- Blocks: nothing. Agent integration and data migration can ship in parallel once backend lands.

## Out of Scope

- Agent-facing `engineering_workflow` tool → `engineering-workflow-agent-integration`.
- Backfill of legacy `metadata.workflowStatus` → `engineering-workflow-data-migration`.
- GitHub PR enrichment UI (PR state, CI checks) → `engineering-integrations-github` (this change shows only the basic repo link list).
- Google Drive doc picker + iframe viewer → `engineering-integrations-drive`.
- Engineering-specific WebSocket events (`engineering.subtask.updated`) → deferred; this change relies on the existing `team.task.updated` event.
