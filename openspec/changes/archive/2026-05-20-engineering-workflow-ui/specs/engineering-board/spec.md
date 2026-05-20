## ADDED Requirements

### Requirement: Engineering board renders kanban columns
The system SHALL render kanban columns for statuses: DRAFT, NEED_CLARIFICATION, READY, IN_PROGRESS, IN_REVIEW, QA_TESTING, BLOCKED, COMPLETED, CANCELLED. Each column SHALL show a header with status label, colored dot, task count badge, and an add button.

#### Scenario: Column count badge reflects card count
- **WHEN** a column contains 3 task cards
- **THEN** the column header badge displays "3"

#### Scenario: Blocked column uses red color variant
- **WHEN** the BLOCKED column renders
- **THEN** the column title and badge use the red color variant

### Requirement: Engineering board task cards show task metadata
Each task card SHALL display: task ID, discipline badge, title, parent task reference, owner avatar with name, time indicator, and progress badge where applicable.

#### Scenario: Blocked card shows blocked reason
- **WHEN** a task card has a blocked reason
- **THEN** a red blocked-note section is displayed at the bottom of the card

#### Scenario: Progress badge shows percentage for in-progress tasks
- **WHEN** a task card has a progress value
- **THEN** a cyan badge with the percentage is shown in the card meta row

### Requirement: Engineering board supports drag-and-drop between columns
The system SHALL allow task cards to be dragged from one column and dropped into another. On successful drop a toast notification SHALL appear.

#### Scenario: Card drag shows visual feedback
- **WHEN** user starts dragging a task card
- **THEN** the card reduces opacity and scales down slightly

#### Scenario: Drop triggers toast
- **WHEN** user drops a card into a different column
- **THEN** a toast notification appears stating human gate approval is required

### Requirement: Engineering board has a blocked-only filter
The system SHALL provide a toggle button that hides all columns except BLOCKED when active.

#### Scenario: Blocked filter hides non-blocked columns
- **WHEN** user clicks the Only Blocked button
- **THEN** all columns except BLOCKED are hidden and a toast confirms the filter

#### Scenario: Blocked filter toggle restores all columns
- **WHEN** user clicks the Only Blocked button again while filter is active
- **THEN** all columns are shown again

### Requirement: Engineering board has global search
The system SHALL provide a search input that filters visible task cards by matching text content.

#### Scenario: Search hides non-matching cards
- **WHEN** user types a query in the search input
- **THEN** only task cards whose text content includes the query remain visible

### Requirement: Engineering board has a right-rail panel
The system SHALL render a right-rail sidebar (304px wide, hidden below 1180px) with: Project Overview ring chart, Active Subtasks list, and Recent Activity list.

#### Scenario: Progress ring shows correct percentage
- **WHEN** the right-rail renders with 64% project completion
- **THEN** the conic-gradient ring fills 64% and the center label reads "64%"

#### Scenario: Right-rail hides on tablet breakpoint
- **WHEN** viewport width is 1180px or less
- **THEN** the right-rail is not displayed

### Requirement: Engineering board has filter controls
The system SHALL render filter selects for Task Type, Discipline, Workflow Status, and Owner, plus a More Filters button.

#### Scenario: Filter bar renders all selects
- **WHEN** the board screen mounts
- **THEN** four filter selects and the More Filters button are visible
