## Why

The engineering workflow UI was built incrementally and has accumulated placeholder text, stub behaviors, and visual inconsistencies that make it feel like a prototype rather than a production tool. Specifically: the hooks history table had a "History pagination lands in phase 4" message (now fixed at backend but i18n keys remained), the engineering kanban and task panel lack cohesive visual language, and several UX flows (drag-and-drop feedback, empty states, gate button clarity, task panel auto-open) need polish to match the Linear/Plane-class developer tool standard the codebase is targeting.

## What Changes

- **Remove all remaining phase placeholder strings** — `phaseFourNote` keys removed from en/vi/zh hooks locale files
- **Engineering kanban UX** — proper empty state with CTA when no subtasks exist, drag-and-drop optimistic UI with rollback toast on error, board toolbar filters wired to actual board state
- **Engineering workflow section** — gate buttons clearly labeled per gate type (not generic "Approve"), each tab has meaningful empty states with context-aware hints
- **Task panel UX** — task cards are clickable (navigate to team board task), auto-open logic improved (reopens on new dispatch after quiet period), "View tasks" link in inline notifications
- **Engineering subtask card** — drag state visual feedback (opacity + scale), drop target highlight per column
- **Hook history table** — verify real data renders correctly now that backend stub is removed
- **i18n cleanup** — remove dead `phaseFourNote` keys from all 3 locale files

## Capabilities

### New Capabilities
- `engineering-ux-empty-states`: Meaningful empty states with CTAs across all engineering UI surfaces
- `engineering-ux-interactions`: Drag-and-drop feedback, optimistic UI, error rollback, clickable task cards

### Modified Capabilities
- `engineering-workflow-frontend`: Gate button labels, tab empty states, task panel click navigation
- `engineering-backward-compat`: Hook history table now shows real data (backend stub removed)

## Impact

- `ui/web/src/pages/engineering/` — kanban page, subtask card, kanban board/column
- `ui/web/src/components/chat/task-panel.tsx` — clickable task cards
- `ui/web/src/pages/teams/task-sections/engineering-workflow-section.tsx` — gate button labels, tab empty states
- `ui/web/src/pages/engineering/engineering-gate-buttons.tsx` — per-gate labels
- `ui/web/src/i18n/locales/{en,vi,zh}/hooks.json` — remove dead phaseFourNote key (done)
- `ui/web/src/i18n/locales/{en,vi,zh}/engineering.json` — new empty state strings
