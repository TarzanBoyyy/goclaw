## Context

The engineering workflow UI has been built across multiple sessions. The shared components (`StatusChip`, `IdLabel`, `LinearProgress`, `SectionHeader`) are in place. The `engineering-workflow-section.tsx` now uses tabs. The `task-panel.tsx` has filter tabs and slide-in animation. The `engineering-subtask-card.tsx` has left-border status accents.

What remains is interaction polish and UX completeness — the difference between "it works" and "it feels right."

**Current state of known gaps:**
- `phaseFourNote` i18n keys removed (done in this session)
- Drag-and-drop has no visual feedback on the drop target column
- Empty states are generic (`"No subtasks found"`) with no CTAs
- Gate buttons in `engineering-gate-buttons.tsx` may have generic labels
- Task cards in the task panel are not clickable (no navigation to team board)
- The engineering kanban has no empty state when zero subtasks exist

## Goals / Non-Goals

**Goals:**
- Every empty state has a meaningful message + optional CTA
- Drag-and-drop shows optimistic UI (card moves immediately) with rollback toast on error
- Drop target columns highlight when a card is dragged over them
- Gate buttons are labeled per gate type (e.g. "Approve PM Scope", "Approve Architecture")
- Task panel cards navigate to the team board task on click
- Hook history table renders real execution data (no stub fallback)
- All i18n keys for new strings added to en/vi/zh before implementation

**Non-Goals:**
- New backend APIs
- New database tables
- Changing the engineering data model
- Redesigning the overall layout (done in previous session)

## Decisions

### D1: Drag-and-drop optimistic UI pattern
Use the existing `handleStatusChange` in `engineering-kanban-page.tsx` which already does optimistic updates (`setBoard` before API call, rollback on error). The missing piece is visual feedback on the **drop target column**. Add `onDragOver`/`onDragLeave`/`onDrop` handlers to `engineering-kanban-column.tsx` with a `isDragOver` state that applies a `ring-2 ring-primary/40 bg-primary/5` highlight. On drop error, use the existing `toast.error()` pattern.

### D2: Empty states with CTAs
Use the existing `EmptyState` component from `@/components/shared/empty-state`. For the engineering kanban with zero subtasks, show an empty state with a "Initialize workflow" button that calls `engineeringApi.initEngineering()`. For individual tab empty states in `engineering-workflow-section.tsx`, show context-aware messages (e.g. "No subtasks yet — initialize the workflow to get started").

### D3: Gate button labels
Read `engineering-gate-buttons.tsx` to understand current label structure. Map each gate to its human-readable action: PM approval → "Approve PM Scope", Architecture → "Approve Architecture", Coding → "Move to Review", Review → "Approve Review", QA → "Pass QA". Labels come from i18n keys.

### D4: Clickable task panel cards
Add `onClick` to `TaskCard` in `task-panel.tsx` that navigates to `/teams/{teamId}` (the team board). Since individual task deep-links aren't available from the panel data, navigate to the team board which shows all tasks. If `teamId` is available on the task (it's stored on `ActiveTeamTask.teamId`), use it; otherwise fall back to the panel's `teamId` prop.

### D5: i18n-first
Add all new user-facing strings to `internal/i18n/keys.go` is NOT needed here (these are frontend-only strings). Add to `ui/web/src/i18n/locales/{en,vi,zh}/engineering.json` before implementing the components that use them.

## Risks / Trade-offs

- **Optimistic UI rollback** — if the drag-and-drop API call fails after the card has moved, the rollback must restore the exact previous position. The existing `setBoard` pattern in `engineering-kanban-page.tsx` already handles this correctly; we just need to wire the error toast.
- **Gate button labels** — if `engineering-gate-buttons.tsx` uses dynamic gate detection from subtask data, the labels must match the actual subtask types present. Don't hardcode gate order — derive from the subtask list.
- **Task card navigation** — navigating to the team board loses the specific task context. This is acceptable for now; a future improvement would deep-link to the task detail dialog.
