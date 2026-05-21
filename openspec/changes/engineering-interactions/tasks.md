## 1. i18n Keys (add before any component work)

- [x] 1.1 Add to `ui/web/src/i18n/locales/en/engineering.json`: `gate.successPM`, `gate.successArchitecture`, `gate.successReview`, `gate.successQA`, `gate.successDeploy`, `gate.confirmQA`, `gate.confirmDeploy`, `gate.confirmTitle`, `gate.confirmCancel`, `gate.confirmProceed`, `init.title`, `init.description`, `init.templateFullstack`, `init.templateBackend`, `init.templateFrontend`, `init.templateGeneral`, `init.confirm`, `init.cancel`, `doc.saved`, `doc.unsavedChanges`, `doc.discardChanges`
- [x] 1.2 Add same keys to `ui/web/src/i18n/locales/vi/engineering.json`
- [x] 1.3 Add same keys to `ui/web/src/i18n/locales/zh/engineering.json`

## 2. Gate Buttons — Fix Auth + Add Feedback

- [x] 2.1 Read `ui/web/src/pages/engineering/engineering-gate-buttons.tsx`
- [x] 2.2 Replace raw `fetch()` with `useHttp()` hook — import `useHttp` from `@/hooks/use-ws`
- [x] 2.3 Update `EngineeringGateButtonsProps` to accept `subtasks: EngineeringSubtask[]` prop
- [x] 2.4 Resolve subtask ID from `subtasks` array by matching `subtask_type` to gate target type
- [x] 2.5 Call `engineeringApi.changeSubtaskStatus(http, taskId, subtaskId, { status: "COMPLETED", changedByType: "USER" })` — check if this method exists in `api/engineering.ts`, add if missing
- [x] 2.6 Add success toast with next-step hint using i18n keys from task 1.1
- [x] 2.7 Wrap "Pass QA" and "Mark Deploy Complete" gates in Radix `AlertDialog` confirmation
- [x] 2.8 Update call sites in `engineering-workflow-section.tsx` to pass `subtasks` prop to `EngineeringGateButtons`

## 3. Engineering Kanban — Empty State + Init CTA

- [x] 3.1 Read `ui/web/src/pages/engineering/engineering-kanban-page.tsx`
- [x] 3.2 Add empty state when `board.subtasks.length === 0` — use `EmptyState` from `@/components/shared/empty-state`
- [x] 3.3 Create `InitWorkflowDialog` component inline or in `engineering-kanban-page.tsx` — template picker (Fullstack/Backend/Frontend/General) + confirm button
- [x] 3.4 On confirm, call `engineeringApi.initEngineering(http, taskId)` then `loadBoard()`
- [x] 3.5 Add "no filter results" empty state when subtasks exist but none match current filter — show "Clear filters" button

## 4. Drag-and-Drop Column Highlight

- [x] 4.1 Read `ui/web/src/pages/engineering/engineering-kanban-column.tsx`
- [x] 4.2 Add `isDragOver` state + `onDragOver` (preventDefault + setTrue) + `onDragLeave` (setFalse) + `onDrop` (setFalse + call handler) handlers
- [x] 4.3 Apply `ring-2 ring-primary/40 bg-primary/5 transition-colors` when `isDragOver === true`
- [x] 4.4 Read `onDrop` data: `JSON.parse(event.dataTransfer.getData("application/json")).subtaskId`
- [x] 4.5 Call parent `onStatusChange(subtask, targetStatus)` from `onDrop`
- [x] 4.6 Verify `engineering-kanban-page.tsx` `handleStatusChange` catch branch calls `toast.error()` — add if missing

## 5. Task Panel Clickable Cards

- [x] 5.1 Read `ui/web/src/components/chat/task-panel.tsx`
- [x] 5.2 Add `useNavigate` import (already present — verify)
- [x] 5.3 Add `onClick` to `TaskCard` that navigates to `/teams/${task.teamId ?? teamId}` when teamId is available
- [x] 5.4 Add `cursor-pointer hover:border-primary/30 hover:shadow-md` to card when clickable
- [x] 5.5 Pass `teamId` prop down to `TaskCard` from `TaskPanel`

## 6. Team Board "Create Task" — Replace Stub

- [x] 6.1 Check if `ui/web/src/pages/teams/board/create-task-dialog.tsx` already exists
- [x] 6.2 If it exists, wire it to `handleCreateTask` in `board-container.tsx` — replace `toast.info()` with `setCreateOpen(true)`
- [x] 6.3 If it doesn't exist, create a minimal `CreateTaskDialog` with subject input + submit calling `teams.tasks.create` WS method
- [x] 6.4 On success, call `load()` to refresh the board

## 7. Markdown Modal Save Feedback

- [x] 7.1 Read `ui/web/src/pages/engineering/engineering-markdown-modal.tsx`
- [x] 7.2 Verify save button calls `engineeringApi.updateDocument` — add if missing
- [x] 7.3 Add loading spinner on save button during API call
- [x] 7.4 Add success toast on save using `t("doc.saved")` i18n key
- [x] 7.5 Add inline error display on save failure
- [x] 7.6 Add unsaved-changes guard: if `isDirty && onOpenChange(false)`, show confirmation dialog using i18n keys

## 8. Final Verification

- [x] 8.1 Run `pnpm lint` in `ui/web/` — passes clean
- [x] 8.2 Run `pnpm build` in `ui/web/` — passes clean
- [x] 8.3 Rebuild Docker container: `docker compose up -d --build goclaw`
