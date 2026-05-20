# engineering-workflow-frontend Specification

## Purpose

Frontend for the engineering workflow system. Provides a dedicated subtask-level kanban board at `/engineering`, a conditional Engineering tab inside `TaskDetailDialog`, and a markdown document viewer/editor modal. Connects to the `engineering-workflow-backend` HTTP API and uses the existing `team.task.updated` WebSocket event for real-time refresh.

## Requirements

### Requirement: Engineering kanban page

The web UI SHALL expose a dedicated route `/engineering` rendering a kanban board with one column per engineering subtask status (DRAFT, NEED_CLARIFICATION, READY, IN_PROGRESS, IN_REVIEW, QA_TESTING, BLOCKED, COMPLETED, CANCELLED). Each card represents one `engineering_subtask` row.

#### Scenario: Columns reflect all 9 statuses
- **WHEN** the page loads with at least one subtask in each status
- **THEN** all 9 columns render with the correct count badges and cards.

#### Scenario: Card fields are real
- **WHEN** a card renders
- **THEN** the card shows parent task identifier, subtask title, subtask type badge, status badge, owner display name (resolved from agents cache), blocked reason if status is BLOCKED, last updated time, and a PR indicator only if a `link_type=pr` repo link exists for the subtask. No placeholder or mock fields are shown.

### Requirement: Drag-and-drop changes subtask status

Dragging a card to another column SHALL invoke `engineering.changeStatus` and apply optimistic UI. On error the card reverts and a toast surfaces the message.

#### Scenario: Successful transition
- **WHEN** a user drags a `READY` card to `IN_PROGRESS`
- **THEN** the card moves immediately, the API call succeeds, and the WS event echo confirms the new state.

#### Scenario: Rejected transition
- **WHEN** a transition is rejected by the backend (e.g. invalid status path)
- **THEN** the card reverts to its prior column and a toast displays the error.

### Requirement: Right-rail panels reflect real data

The engineering page SHALL render a 304px right-rail at viewports >1180px containing: Project Overview ring (aggregate progress from the currently filtered subtask set), Active Subtasks list (latest 10 with status `IN_PROGRESS`), Recent Activity (last 20 entries via `agent_activity_service`). Below 1180px the rail collapses.

#### Scenario: Mobile viewport
- **WHEN** the viewport width is ≤1180px
- **THEN** the right-rail is not rendered and the kanban occupies the full width.

### Requirement: Conditional Engineering tab in TaskDetailDialog

The existing `TaskDetailDialog` SHALL render an Engineering tab if and only if the parent task has one or more `engineering_subtask` rows. For non-engineering tasks the tab MUST NOT appear.

#### Scenario: Engineering-enabled task
- **WHEN** a user opens the detail of a task with subtasks
- **THEN** the dialog shows tabs Overview and Engineering — with Engineering selectable.

#### Scenario: Non-engineering task
- **WHEN** a user opens the detail of a task with zero subtasks
- **THEN** the dialog shows only the legacy content (Overview) and no Engineering tab.

### Requirement: Engineering tab content

When visible, the Engineering tab SHALL render: subtask list (title, status, owner, blocked reason), document summary (active documents per `doc_type` with View button), repo links panel (basic data — link_type, URL, branch, PR#), engineering comments (list + add form), progress bar with step label, recent agent activity feed.

#### Scenario: Document view button opens modal
- **WHEN** a user clicks "View" on a document card
- **THEN** the markdown modal opens to that doc_type's tab.

### Requirement: Markdown document modal

The system SHALL provide `EngineeringMarkdownModal` rendering active documents per `doc_type` as Radix Dialog tabs. The modal SHALL be full-screen on mobile (`max-sm:inset-0`) and centered on desktop (`sm:max-w-4xl`). The modal SHALL support View and Edit modes; Edit replaces the rendered surface with a textarea and Save/Cancel buttons. Save calls `engineering.upsertDocument` and refreshes the visible content. Footer shows `v{version} · updated {timestamp}`.

#### Scenario: Modal renders with active doc_types only
- **WHEN** a parent task has documents `architecture_plan` and `coding_plan` only
- **THEN** the modal shows tabs only for those two doc_types; other doc_types are absent.

#### Scenario: Save updates version
- **WHEN** a user edits and saves the architecture plan
- **THEN** the visible content updates and the footer shows `v{N+1}`.

### Requirement: Realtime refresh from existing event

The frontend SHALL listen for the existing `team.task.updated` WebSocket event and reconcile both the engineering kanban and the task detail panel by parent task id. Engineering-specific events are not emitted in this phase.

#### Scenario: Two clients connected to same team
- **WHEN** client A drags a subtask card and the API call succeeds
- **THEN** client B receives `team.task.updated` and the affected subtask card reflects the new status without a manual reload.

### Requirement: Mobile correctness

The engineering pages SHALL follow the project's mobile rules: `h-dvh` not `h-screen`; all input controls use `text-base md:text-sm`; safe-area utilities applied to edge-anchored elements; portal dropdowns inside Radix Dialog get `pointer-events-auto`; `useParams()` is the sole source of truth for any URL params; `stableErrorBoundaryKey(pathname)` on ErrorBoundary keys.

#### Scenario: iOS auto-zoom suppressed
- **WHEN** the user focuses an input on iOS Safari
- **THEN** the page does not auto-zoom (input has `text-base md:text-sm`).

### Requirement: Build and lint verification

`pnpm build`, `pnpm lint`, and `tsc -b --noEmit` MUST all succeed in `ui/web/` after the change.

#### Scenario: CI parity
- **WHEN** CI runs the standard ui/web pipeline
- **THEN** no errors and no warnings are introduced by this change.
