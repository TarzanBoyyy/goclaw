## Context

The engineering workflow UI has all 15 phases implemented. The visual layer (StatusChip, LinearProgress, tabs, slide-in animations) is in place. What's missing is **interaction completeness** — every button, card, and drag operation must produce a real, observable result.

Key findings from codebase audit:
- `engineering-gate-buttons.tsx` uses raw `fetch()` without auth headers — will return 401 silently in production. Must use `useHttp()` hook.
- `board-container.tsx:73` — `handleCreateTask` fires `toast.info("Create via chat")` — pure stub.
- `engineering-kanban-page.tsx` — no empty state when `board.subtasks.length === 0`.
- `engineering-kanban-column.tsx` — no `onDragOver`/`onDrop` handlers, no visual feedback.
- `task-panel.tsx` — `TaskCard` has no `onClick`.
- `engineering-markdown-modal.tsx` — save path needs verification.

## Goals / Non-Goals

**Goals:**
- Every clickable element produces a real result (API call, navigation, or dialog)
- Every async operation shows loading state + success/error feedback
- Gate buttons use authenticated HTTP client
- Drag-and-drop shows drop target + error rollback
- Task panel cards navigate to team board
- Engineering kanban has init CTA when empty
- Team board "Create task" opens a real dialog

**Non-Goals:**
- New backend endpoints (all needed endpoints already exist)
- Redesigning visual layout (done in previous session)
- Adding new workflow stages or gate types

## Decisions

### D1: Gate buttons — use useHttp hook
Replace raw `fetch()` with `useHttp()` from `@/hooks/use-ws`. This automatically includes the gateway auth token. Pattern: `const http = useHttp(); await http.post(...)`. The gate endpoint is `/v1/tasks/:taskId/engineering/subtasks/:subtaskId/status` with `{ status: "COMPLETED", changedByType: "USER" }`. Map gate names to the correct subtask type to find the subtask ID.

**Alternative considered:** Keep raw fetch but add auth header manually. Rejected — `useHttp` is the canonical pattern and handles token refresh.

### D2: Gate confirmation dialog
Destructive gates (Pass QA, Mark Deploy Complete) should show a Radix `AlertDialog` confirmation before firing. Non-destructive gates (Approve PM Scope, Approve Architecture, Move to Review, Approve Review) fire immediately with a loading spinner. This matches the UX pattern used in the team board's approve/reject actions.

### D3: Engineering kanban empty state + init CTA
When `board.subtasks.length === 0` AND a `taskId` filter is active, show `EmptyState` with "Initialize workflow" button. The button opens a small dialog to pick a workflow template (fullstack/backend/frontend/general) then calls `engineeringApi.initEngineering(http, taskId)`. If no `taskId` filter, show "No subtasks match your filters" with a "Clear filters" button.

### D4: Drag-and-drop column highlight
Add `isDragOver` state to `engineering-kanban-column.tsx`. On `onDragOver` (prevent default + set true), on `onDragLeave`/`onDrop` (set false). Apply `ring-2 ring-primary/40 bg-primary/5 transition-colors` when `isDragOver`. The `onDrop` handler reads `event.dataTransfer.getData("application/json")` to get `subtaskId`, then calls the parent's `onStatusChange`.

### D5: Task panel card navigation
Add `onClick` to `TaskCard` in `task-panel.tsx`. Navigate to `/teams/${task.teamId ?? teamId}`. Use `useNavigate` (already imported). Add `cursor-pointer hover:border-primary/30` to the card when `teamId` is available.

### D6: Team board "Create task" — real dialog
Replace `toast.info("Create via chat")` with a `CreateTaskDialog` component. The dialog has: subject input, description textarea, priority select, owner agent select. On submit calls `TeamStore.CreateTask` via the existing `teams.tasks.create` WS method. On success, refreshes the board. This is the same pattern as the existing `create-task-dialog.tsx` in `ui/web/src/pages/teams/board/` — check if it already exists before creating.

### D7: Markdown modal save feedback
Read `engineering-markdown-modal.tsx`. Verify the save button calls `engineeringApi.updateDocument`. Add success toast on save, error display on failure. Add unsaved-changes guard (warn before closing if dirty).

## Risks / Trade-offs

- **Gate button subtask ID resolution** — gates need the subtask ID, but `EngineeringGateButtons` currently only receives `taskId` and `workflowStatus`. Need to either pass subtasks as a prop or fetch them inside the component. Fetching inside is simpler but adds a network call. Passing as prop is cleaner — update the call sites in `engineering-workflow-section.tsx`.
- **Create task dialog** — `create-task-dialog.tsx` may already exist in `ui/web/src/pages/teams/board/`. Check before creating a new one.
- **Drag-and-drop onDrop** — the engineering kanban uses `handleStatusChange` which already does optimistic update + rollback. The column just needs to call it with the right subtask ID and target status.
