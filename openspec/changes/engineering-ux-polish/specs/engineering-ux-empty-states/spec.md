## ADDED Requirements

### Requirement: Engineering kanban shows empty state with CTA when no subtasks exist

When the engineering board has zero subtasks matching the current filter, the system SHALL render a meaningful empty state with an icon, a descriptive message, and a "Initialize workflow" CTA button that calls the init endpoint.

#### Scenario: Empty board with no filter
- **WHEN** the engineering kanban loads and returns zero subtasks
- **THEN** an empty state renders with message "No subtasks yet" and an "Initialize workflow" button

#### Scenario: Empty board with active filter
- **WHEN** the user applies a status filter and no subtasks match
- **THEN** an empty state renders with message "No subtasks match this filter" and a "Clear filters" button

### Requirement: Each tab in EngineeringWorkflowSection has a context-aware empty state

Each tab (Subtasks, Documents, Repo, Comments, Activity) SHALL show a meaningful empty state when its data is empty — not a generic "No items" message.

#### Scenario: Subtasks tab empty
- **WHEN** the Subtasks tab renders with zero subtasks
- **THEN** the empty state shows "No subtasks yet" with a hint about initializing the workflow

#### Scenario: Documents tab empty
- **WHEN** the Documents tab renders with zero documents
- **THEN** the empty state shows "No documents yet" with a hint that agents write documents during workflow execution

#### Scenario: Repo tab empty
- **WHEN** the Repo tab renders with zero repo links
- **THEN** the empty state shows "No repository links" with a hint to attach a GitHub PR URL

#### Scenario: Comments tab empty
- **WHEN** the Comments tab renders with zero comments
- **THEN** the empty state shows "No comments yet" with the add-comment form still visible

#### Scenario: Activity tab empty
- **WHEN** the Activity tab renders with zero activity entries
- **THEN** the empty state shows "No activity yet" with a hint that agent actions appear here

### Requirement: Hook history table renders real execution data

The hook history table SHALL display real `HookExecution` rows from the backend. The "History pagination lands in phase 4" placeholder message SHALL NOT appear anywhere in the UI or i18n files.

#### Scenario: History table with executions
- **WHEN** the hooks history tab loads and the backend returns execution rows
- **THEN** the table renders rows with decision, duration, error, and timestamp columns

#### Scenario: History table empty
- **WHEN** the hooks history tab loads and the backend returns zero executions
- **THEN** the empty state shows "No executions yet" — not a phase placeholder message
