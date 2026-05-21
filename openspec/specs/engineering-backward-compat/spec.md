## ADDED Requirements

### Requirement: Non-engineering tasks use existing TaskStore path unchanged

For any `team_tasks` row that has zero `engineering_subtask` rows, the system SHALL use the existing `TaskStore` methods (complete, cancel, fail, review, approve, reject, progress) to update `team_tasks.status`. The `EngineeringTaskStatusAggregator` SHALL NOT be invoked for these tasks.

#### Scenario: Generic task status update bypasses aggregator
- **WHEN** a generic task (no engineering subtasks) is updated via `TaskStore.Complete()`
- **THEN** `team_tasks.status` is set to `completed` by `TaskStore` and the aggregator is never called

#### Scenario: Engineering task blocks direct TaskStore status write
- **WHEN** a task with at least one `engineering_subtask` row receives a direct `TaskStore.Complete()` call
- **THEN** the aggregator is the sole writer and the direct call either defers to the aggregator or is rejected

---

### Requirement: Existing team board at /teams/:teamId is unaffected

The team board at `/teams/:teamId` SHALL render identically for non-engineering tasks after the engineering extension is deployed. Board columns, card fields, filter chips, and realtime behavior MUST NOT change for tasks without engineering subtasks.

#### Scenario: Non-engineering task renders on team board unchanged
- **WHEN** a team board loads tasks that have no `engineering_subtask` rows
- **THEN** the board renders with the same columns (pending, blocked, in_progress, completed, failed, cancelled) and card fields as before the engineering extension

#### Scenario: Engineering-enabled task shows on team board with aggregated status
- **WHEN** a task with engineering subtasks appears on the team board
- **THEN** its `team_tasks.status` reflects the aggregated value and the card renders in the correct column

---

### Requirement: WorkflowTimeline and WorkflowStageSummary continue reading from metadata

The existing `WorkflowTimeline` and `WorkflowStageSummary` frontend components SHALL continue to render correctly from `task.metadata.workflowStatus` and `task.metadata.workflowStatusHistory` without any code changes to those components.

#### Scenario: WorkflowTimeline renders after subtask status change
- **WHEN** an engineering subtask transitions status and the aggregator updates `metadata.workflowStatus`
- **THEN** `WorkflowTimeline` renders the new stage in the timeline without requiring a component code change

#### Scenario: WorkflowStageSummary shows current stage
- **WHEN** `metadata.workflowStatus` is `IN_DEV`
- **THEN** `WorkflowStageSummary` displays the IN_DEV stage as active, same as before the engineering extension

---

### Requirement: Existing task comments, attachments, and timeline tabs are unaffected

The existing `TaskDetailComments`, `TaskDetailAttachments`, and `TaskDetailTimeline` sections in `TaskDetailDialog` SHALL render identically for all tasks regardless of engineering enablement. Engineering comments (in `engineering_task_comment`) are separate and do not appear in the generic comments tab.

#### Scenario: Generic comments tab shows only TaskCommentStore comments
- **WHEN** a user opens the Comments tab of an engineering-enabled task
- **THEN** only comments from `task_comments` (generic) are shown — engineering comments from `engineering_task_comment` do not appear here

#### Scenario: Attachments tab unaffected
- **WHEN** a user opens the Attachments tab of an engineering-enabled task
- **THEN** the tab renders identically to a non-engineering task with the same attachments

---

### Requirement: Direct PATCH of team_tasks.status is blocked for engineering-enabled tasks

A direct HTTP `PATCH /v1/tasks/:taskId` that attempts to set `status` on an engineering-enabled task SHALL be rejected with HTTP 409. The response body SHALL explain that the project hub aggregator owns status for this task.

#### Scenario: Direct status write rejected
- **WHEN** a caller sends `PATCH /v1/tasks/:taskId` with `{"status": "completed"}` on a task with engineering subtasks
- **THEN** the API returns HTTP 409 with a body indicating the aggregator owns this task's status

#### Scenario: Direct status write allowed for non-engineering task
- **WHEN** a caller sends `PATCH /v1/tasks/:taskId` with `{"status": "completed"}` on a task with no engineering subtasks
- **THEN** the API returns HTTP 200 and the status is updated normally

---

### Requirement: metadata.workflowStatus mirror is maintained for engineering-enabled tasks

For every engineering-enabled task, the aggregator SHALL update `metadata.workflowStatus` and append `metadata.workflowStatusHistory` on every subtask status change, per the mapping in `GOCLAW_ENGINEERING_WORKFLOW_EXTENSION_PLAN.md` §6.5. The mirror MUST be updated in the same transaction as the subtask mutation.

#### Scenario: Mirror updated atomically with subtask change
- **WHEN** a subtask transitions from `IN_PROGRESS` to `IN_REVIEW`
- **THEN** `metadata.workflowStatus` is updated to `IN_REVIEW` and `metadata.workflowStatusHistory` gains one entry — both in the same DB transaction as the subtask row update

#### Scenario: Mirror not touched for non-engineering tasks
- **WHEN** a generic task (no subtasks) is updated via TaskStore
- **THEN** `metadata.workflowStatus` and `metadata.workflowStatusHistory` are not modified by the aggregator

---

### Requirement: go build passes for both PG and SQLite targets

After the engineering extension is deployed, `go build ./...` (PostgreSQL target) and `go build -tags sqliteonly ./...` (desktop/SQLite target) SHALL both compile without errors. The desktop edition SHALL start without crashing on a fresh SQLite DB.

#### Scenario: PG build passes
- **WHEN** `go build ./...` is run after all engineering extension code is merged
- **THEN** the build exits with code 0 and no compilation errors

#### Scenario: SQLite build passes
- **WHEN** `go build -tags sqliteonly ./...` is run
- **THEN** the build exits with code 0 and no compilation errors

#### Scenario: Desktop starts on fresh DB
- **WHEN** the desktop edition starts with no existing SQLite DB
- **THEN** the full schema (including all engineering tables) is applied and the app starts without crashing
