## ADDED Requirements

### Requirement: Task detail overview tab displays task metadata
The system SHALL render a meta-bar with Project, Owner, Priority, Parent Task, and Status fields for the selected task.

#### Scenario: High priority renders in red
- **WHEN** a task has priority "High"
- **THEN** the priority value is styled with `var(--red)`

#### Scenario: Status badge uses correct color class
- **WHEN** a task has status IN_PROGRESS
- **THEN** the status badge uses the cyan color variant

### Requirement: Task detail overview tab shows description and acceptance criteria
The system SHALL render a Task Description panel with body text and bullet list, and an Acceptance Criteria panel with checkable items.

#### Scenario: Acceptance criteria items render as list
- **WHEN** the overview tab mounts with acceptance criteria data
- **THEN** each criterion is displayed as a list item with a checkmark prefix

### Requirement: Task detail overview tab shows progress ring
The system SHALL render a conic-gradient progress ring showing completion percentage with a centered label.

#### Scenario: Progress ring reflects percentage
- **WHEN** a task has 68% completion
- **THEN** the ring's conic-gradient fills 68% and the center label reads "68%"

### Requirement: Task detail has tabbed navigation
The system SHALL render tabs: Overview, Comments, Timeline, Attachments, Engineering. Clicking a tab navigates to the corresponding view.

#### Scenario: Engineering tab navigates to engineering screen
- **WHEN** user clicks the Engineering tab
- **THEN** the task detail engineering tab screen is displayed

#### Scenario: Active tab is visually distinguished
- **WHEN** a tab is active
- **THEN** it has a bottom border in `var(--accent)` color

### Requirement: Task detail engineering tab shows subtask table
The system SHALL render a table of subtasks with columns: #, Subtask, Status, Owner, Updated, Actions.

#### Scenario: Subtask status badge uses correct color
- **WHEN** a subtask has status BLOCKED
- **THEN** its badge uses the red color variant

#### Scenario: Move action button is present per row
- **WHEN** the subtask table renders
- **THEN** each row has a move action button in the Actions column

### Requirement: Task detail engineering tab shows human gate action buttons
The system SHALL render gate action buttons: Approve PM Scope, Approve Architecture, Move to Review, Approve Review, Pass QA, Block Task.

#### Scenario: Gate button click shows toast notification
- **WHEN** user clicks any gate button
- **THEN** a toast notification appears confirming the action was recorded

### Requirement: Task detail engineering tab shows agent activity panel
The system SHALL render an Agent Activity panel with metric cards for Commits, PRs, Runs, and Tests over the last 7 days.

#### Scenario: Agent activity metrics render
- **WHEN** the engineering tab mounts
- **THEN** four metric cards are displayed with numeric values

### Requirement: Task detail engineering tab shows repository and PR links
The system SHALL render a Repository & PR Links panel listing connected repos and open/merged PRs with status badges.

#### Scenario: Merged PR shows green badge
- **WHEN** a PR has status MERGED
- **THEN** its badge uses the green color variant
