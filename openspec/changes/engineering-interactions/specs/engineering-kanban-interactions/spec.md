## ADDED Requirements

### Requirement: Engineering kanban shows init CTA when task has no subtasks

When the engineering board is filtered to a specific task and that task has zero subtasks, the system SHALL render an empty state with an "Initialize workflow" button. Clicking it opens a template picker dialog and calls `engineeringApi.initEngineering()`.

#### Scenario: Empty board with task filter
- **WHEN** the engineering kanban loads with a `taskId` filter and returns zero subtasks
- **THEN** an empty state renders with "No subtasks yet" and an "Initialize workflow" button

#### Scenario: Template picker opens on init click
- **WHEN** a user clicks "Initialize workflow"
- **THEN** a dialog opens with template options: Fullstack, Backend, Frontend, General

#### Scenario: Init creates subtasks and refreshes board
- **WHEN** a user selects a template and confirms
- **THEN** `engineeringApi.initEngineering(http, taskId)` is called, the dialog closes, and the board refreshes showing the new subtasks

### Requirement: Drag-and-drop shows drop target column highlight

When a subtask card is dragged over a status column, that column SHALL highlight with a ring and tinted background.

#### Scenario: Column highlights on drag-over
- **WHEN** a user drags a subtask card over a column
- **THEN** the column shows `ring-2 ring-primary/40 bg-primary/5` highlight

#### Scenario: Highlight clears on drag-leave
- **WHEN** a user drags a card away from a column
- **THEN** the highlight is removed immediately

#### Scenario: Drop triggers status change
- **WHEN** a user drops a card on a column
- **THEN** `onStatusChange` is called with the subtask ID and target status

### Requirement: Drag-and-drop shows error toast on failed status change

When a drag-and-drop status change fails, the system SHALL show an error toast and the card SHALL revert to its original column.

#### Scenario: Status change fails
- **WHEN** the status change API call returns an error after a drop
- **THEN** the card reverts to its original column and a toast shows the error message

### Requirement: Subtask card click opens parent task detail

Clicking a subtask card in the engineering kanban SHALL navigate to or open the parent task detail for that subtask.

#### Scenario: Subtask card clicked
- **WHEN** a user clicks a subtask card (not drags)
- **THEN** the parent task detail dialog opens or the user navigates to the parent task

### Requirement: Task panel cards navigate to team board on click

Each task card in the `TaskPanel` SHALL be clickable. Clicking navigates to `/teams/:teamId`.

#### Scenario: Task card clicked with teamId
- **WHEN** a user clicks a task card and `teamId` is known
- **THEN** the browser navigates to `/teams/{teamId}`

#### Scenario: Task card not clickable without teamId
- **WHEN** no `teamId` is available
- **THEN** the card has no click handler and no pointer cursor
