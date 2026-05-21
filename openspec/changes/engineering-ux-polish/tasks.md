## 1. i18n Keys (add before any component work)

- [x] 1.1 Add empty state strings to `ui/web/src/i18n/locales/en/engineering.json`: `emptyBoard`, `emptyBoardFilter`, `clearFilters`, `initWorkflow`, `emptySubtasks`, `emptyDocuments`, `emptyRepo`, `emptyActivity`, `gate.approvePM`, `gate.approveArchitecture`, `gate.moveToReview`, `gate.approveReview`, `gate.passQA`
- [x] 1.2 Add same keys to `ui/web/src/i18n/locales/vi/engineering.json`
- [x] 1.3 Add same keys to `ui/web/src/i18n/locales/zh/engineering.json`

## 2. Engineering Kanban Empty States

- [x] 2.1 Read `ui/web/src/pages/engineering/engineering-kanban-page.tsx` and `engineering-kanban-board.tsx`
- [x] 2.2 Add empty state to `engineering-kanban-page.tsx` when `board.subtasks.length === 0` — show `EmptyState` with "Initialize workflow" button calling `engineeringApi.initEngineering(http, taskId)`
- [x] 2.3 Add "no filter results" empty state when subtasks exist but none match the current filter

## 3. Drag-and-Drop Polish

- [x] 3.1 Read `ui/web/src/pages/engineering/engineering-kanban-column.tsx`
- [x] 3.2 Add `isDragOver` state + `onDragOver`/`onDragLeave`/`onDrop` handlers to `engineering-kanban-column.tsx`
- [x] 3.3 Apply `ring-2 ring-primary/40 bg-primary/5` highlight class when `isDragOver === true`
- [x] 3.4 Verify `engineering-kanban-page.tsx` `handleStatusChange` already does optimistic update + rollback — add `toast.error()` on the catch branch if missing

## 4. Gate Button Labels

- [x] 4.1 Read `ui/web/src/pages/engineering/engineering-gate-buttons.tsx`
- [x] 4.2 Map each gate type to its specific label using i18n keys from task 1.1
- [x] 4.3 Ensure buttons are disabled when the gate condition is not met (subtask not in correct state)

## 5. Task Panel Clickable Cards

- [x] 5.1 Read `ui/web/src/components/chat/task-panel.tsx`
- [x] 5.2 Add `onClick` to `TaskCard` that navigates to `/teams/{teamId}` when `teamId` is available
- [x] 5.3 Add `cursor-pointer` and hover state to task cards when clickable

## 6. EngineeringWorkflowSection Tab Empty States

- [x] 6.1 Read `ui/web/src/pages/teams/task-sections/engineering-workflow-section.tsx`
- [x] 6.2 Replace generic empty state messages in each tab with context-aware `EmptyState` components using i18n keys from task 1.1
- [x] 6.3 Subtasks tab: show "No subtasks yet" with workflow init hint
- [x] 6.4 Documents tab: show "No documents yet" with agent hint
- [x] 6.5 Repo tab: show "No repository links" with GitHub URL hint
- [x] 6.6 Activity tab: show "No activity yet" with agent actions hint

## 7. Hook History Table Verification

- [x] 7.1 Read `ui/web/src/pages/hooks/components/hook-history-table.tsx`
- [x] 7.2 Verify `data?.note` branch is removed and table renders real execution rows
- [x] 7.3 Verify `phaseFourNote` key is no longer referenced anywhere in component code

## 8. Final Verification

- [x] 8.1 Run `pnpm lint` in `ui/web/` — passes clean
- [x] 8.2 Run `pnpm build` in `ui/web/` — passes clean
- [x] 8.3 Rebuild Docker container: `docker compose up -d --build goclaw`
