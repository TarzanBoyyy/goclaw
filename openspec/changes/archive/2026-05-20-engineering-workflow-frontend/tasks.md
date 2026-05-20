## 1. Types and API client

- [x] 1.1 Add `ui/web/src/types/engineering.ts` exporting `EngineeringSubtask`, `EngineeringSubtaskStatus`, `EngineeringDocument`, `EngineeringComment`, `EngineeringRepoLink`, `EngineeringActivity`, `ProgressResult`, `KanbanFilter`.
- [x] 1.2 Add `ui/web/src/api/engineering.ts` with typed wrappers for every backend route: `listBoard`, `listSubtasks(taskId)`, `createSubtask`, `updateSubtask`, `changeStatus`, `deleteSubtask`, `listDocuments`, `upsertDocument`, `listComments`, `addComment`, `listRepoLinks`, `addRepoLink`, `updateRepoLink`, `deleteRepoLink`, `getProgress`, `initEngineering`.
- [x] 1.3 All API calls use the existing `wsClient` request/event pattern; no fetch.

## 2. Engineering kanban page

- [x] 2.1 Add `ui/web/src/pages/engineering/engineering-subtask-card.tsx`: parent identifier, subtask title, subtask type badge, status badge, owner emoji+name, PR indicator if any repo link `link_type=pr`, blocked reason snippet, updated time. No fake fields.
- [x] 2.2 Add `ui/web/src/pages/engineering/engineering-kanban-column.tsx`: 280px width, vertical scroll, count badge, status colour dot.
- [x] 2.3 Add `ui/web/src/pages/engineering/engineering-kanban-board.tsx`: 9 columns in display order, horizontal scroll, drag-drop calling `changeStatus`.
- [x] 2.4 Add `ui/web/src/pages/engineering/engineering-board-toolbar.tsx`: filter selects (status, subtask type, owner), search input, blocked-only toggle, hasPR toggle.
- [x] 2.5 Add `ui/web/src/pages/engineering/engineering-kanban-page.tsx`: page shell, fetch via `listBoard`, wire toolbar + board + right-rail.
- [x] 2.6 Implement right-rail (304px): Project Overview progress ring (aggregate from current page filter), Active Subtasks list, Recent Activity list. Hide at ≤1180px.
- [x] 2.7 Drag-drop on success: optimistic update + revert on error, toast on failure.
- [x] 2.8 Subscribe to `team.task.updated` event; reconcile cards by parent task id.

## 3. Routing and navigation

- [x] 3.1 Register `/engineering` route in `ui/web/src/routes.tsx`.
- [x] 3.2 Add a sidebar nav entry "Engineering" wired to the new route.
- [x] 3.3 Use `stableErrorBoundaryKey(pathname)` on the route's ErrorBoundary key (not `location.pathname`).

## 4. Task detail Engineering tab

- [x] 4.1 Add `ui/web/src/pages/teams/task-sections/engineering-workflow-section.tsx` containing: subtask list, document summary, repo links panel, engineering comments, progress bar, recent activity feed.
- [x] 4.2 Extend `TaskDetailDialog` to render an Engineering tab when `subtasks.length > 0`. Preserve all existing tabs.
- [x] 4.3 Subtask list: each row shows title, status badge, owner, blocked reason. Click expands to show documents + comments scoped to that subtask.
- [x] 4.4 Documents panel: list active documents per `doc_type`, "View" button opens markdown modal.
- [x] 4.5 Repo links panel: list rows with `link_type` badge, repo URL, branch, PR# if present. No enrichment data in this phase (Phase 11 ships that).
- [x] 4.6 Engineering comments: list + add form using `comment_service` (separate from generic `TaskCommentStore`).
- [x] 4.7 Progress: bar reflecting aggregate from `getProgress`, step label.
- [x] 4.8 Activity feed: last 20 entries via `agent_activity_service`.

## 5. Markdown viewer modal

- [x] 5.1 Add `ui/web/src/pages/engineering/engineering-markdown-modal.tsx` using Radix Dialog. Full-screen on mobile (`max-sm:inset-0`), large centered on desktop (`sm:max-w-4xl`).
- [x] 5.2 Tabs are derived from active documents on the parent task. Each tab corresponds to one `doc_type`.
- [x] 5.3 View mode renders markdown via the project's existing markdown renderer (locate via `grep -r "markdown\|remark\|react-markdown" ui/web/src --include="*.tsx" --include="*.ts" -l`).
- [x] 5.4 Edit mode replaces the rendered view with a full-height textarea + Save / Cancel.
- [x] 5.5 Footer shows version + last updated.
- [x] 5.6 Save calls `upsertDocument`; success closes edit mode and refreshes content.

## 6. Mobile rules

- [x] 6.1 Use `h-dvh`, never `h-screen`, on the engineering page shell.
- [x] 6.2 All `<input>`/`<textarea>`/`<select>` use `text-base md:text-sm` to avoid iOS auto-zoom.
- [x] 6.3 Apply safe-area utilities (`safe-top`, `safe-bottom`, `safe-left`, `safe-right`) to edge-anchored elements.
- [x] 6.4 Portal dropdowns inside Radix Dialog get `pointer-events-auto`.
- [x] 6.5 `useParams()` is the source of truth for any route params; no duplication into `useState`.
- [x] 6.6 Verify columns scroll horizontally; column body scrolls vertically.

## 7. i18n

- [x] 7.1 Add UI strings to `ui/web/src/i18n/locales/en/`, `vi/`, `zh/` for: subtask status labels, doc_type labels, engineering tab label, "View document", "Add comment", "Save", "Cancel", filter labels, empty states.

## 8. Build verification

- [x] 8.1 `pnpm install` succeeds in `ui/web/`.
- [x] 8.2 `pnpm build` succeeds in `ui/web/`.
- [x] 8.3 `pnpm lint` clean.
- [x] 8.4 `tsc -b --noEmit` clean.
- [x] 8.5 Vitest unit tests for: card field rendering, column grouping, mode switch in markdown modal, isEngineeringEnabled detection.

## 9. Visual + responsive QA

- [x] 9.1 Verify engineering board renders correctly at 360 / 768 / 1024 / 1440px.
- [x] 9.2 Verify Engineering tab is hidden on a non-engineering task and visible on an engineering-enabled task.
- [x] 9.3 Verify markdown modal opens, switches tabs, saves, and closes.
- [x] 9.4 Verify drag-drop optimistic update + error revert.
- [x] 9.5 Verify WS event echo refreshes a card without manual reload.
