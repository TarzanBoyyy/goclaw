## ADDED Requirements

### Requirement: Project dashboard displays key metrics
The system SHALL render a metric grid showing Total Tasks, Active Subtasks, Completed Milestones, Lead Time Median, Blockers, and Team Throughput with trend indicators.

#### Scenario: Metrics render with data
- **WHEN** the project dashboard screen is mounted with team data
- **THEN** six metric cards are displayed in a responsive grid (6 columns desktop, 3 tablet, 1 mobile)

#### Scenario: Blocker count highlights in red
- **WHEN** the blockers metric value is greater than zero
- **THEN** the value is rendered in red color using `var(--red)`

### Requirement: Project dashboard shows milestone roadmap
The system SHALL display a milestone roadmap panel listing milestones with date ranges and progress bars.

#### Scenario: Completed milestone shows full progress bar
- **WHEN** a milestone has 100% completion
- **THEN** its progress bar fill spans the full width and the label is styled green

#### Scenario: In-progress milestone shows partial fill
- **WHEN** a milestone has partial completion percentage
- **THEN** its progress bar fill width matches the percentage value

### Requirement: Project dashboard shows team velocity and sprint breakdown
The system SHALL render a velocity panel and a sprint breakdown panel with task counts by status.

#### Scenario: Sprint breakdown lists all statuses
- **WHEN** the sprint breakdown panel renders
- **THEN** it shows counts for Completed, In Progress, In Review, Blocked, and To Do

### Requirement: Project dashboard shows top blockers list
The system SHALL display a top blockers panel listing blocked tasks with task ID, title, and blocked reason.

#### Scenario: Blocked task shows reason
- **WHEN** a task has a blocked reason string
- **THEN** the reason is displayed beneath the task title in muted color

### Requirement: Project dashboard is responsive
The system SHALL adapt layout across all viewport breakpoints without horizontal overflow.

#### Scenario: Mobile layout stacks metric grid
- **WHEN** viewport width is 760px or less
- **THEN** metric grid renders as single column with no horizontal scroll
