## Why

Every interaction in the engineering workflow UI must have real, wired behavior. Currently several interactions are stubs: the "Create task" button on the team board fires a `toast.info("Create via chat")` instead of doing anything useful; the engineering kanban has no empty state or "Initialize workflow" CTA when a task has no subtasks; gate buttons use raw `fetch` without auth headers so they silently fail in production; task panel cards are not clickable; drag-and-drop has no drop target highlight and no error rollback toast. These stubs make the feature feel unfinished and confuse users who expect clicks to produce results.

## What Changes

- **Gate buttons** — fix auth header (use `useHttp` hook instead of raw `fetch`), add confirmation dialog for destructive gates, add success toast with next-step hint
- **"Create task" stub** — replace `toast.info("Create via chat")` with a real `CreateTaskDialog` that lets users create a task directly from the board
- **Engineering kanban empty state** — when a task has no subtasks, show an "Initialize workflow" CTA that calls `engineeringApi.initEngineering()` and picks a workflow template
- **Drag-and-drop** — add drop target column highlight (`ring-2 ring-primary/40`), add error toast with rollback on failed status change
- **Task panel clickable cards** — clicking a task card navigates to `/teams/:teamId` (team board)
- **Subtask card click** — clicking a subtask card in the kanban opens the task detail dialog for the parent task
- **Markdown modal save** — verify save actually calls the API and shows success/error feedback
- **Repo link add** — verify the add-link form submits correctly and shows the new card immediately
- **Drive doc picker** — verify the Google Picker flow completes and shows the new doc card

## Capabilities

### New Capabilities
- `engineering-gate-interactions`: Gate buttons with auth, confirmation, success feedback
- `engineering-kanban-interactions`: Empty state + init CTA, drag-and-drop feedback, subtask card click
- `engineering-task-creation`: Real task creation dialog from team board

### Modified Capabilities
- `engineering-workflow-frontend`: Task panel clickable cards, markdown modal save feedback
- `engineering-frontend-integration-panels`: Repo link add + Drive picker completion feedback

## Impact

- `ui/web/src/pages/engineering/engineering-gate-buttons.tsx` — fix auth, add confirmation + success toast
- `ui/web/src/pages/engineering/engineering-kanban-page.tsx` — empty state + init CTA
- `ui/web/src/pages/engineering/engineering-kanban-column.tsx` — drop target highlight
- `ui/web/src/pages/engineering/engineering-kanban-board.tsx` — drag-and-drop error toast
- `ui/web/src/pages/teams/board/board-container.tsx` — replace stub with real CreateTaskDialog
- `ui/web/src/components/chat/task-panel.tsx` — clickable task cards
- `ui/web/src/pages/engineering/engineering-markdown-modal.tsx` — save feedback
- `ui/web/src/pages/engineering/integrations/repo-link-panel.tsx` — add link feedback
- `ui/web/src/i18n/locales/{en,vi,zh}/engineering.json` — new interaction strings
