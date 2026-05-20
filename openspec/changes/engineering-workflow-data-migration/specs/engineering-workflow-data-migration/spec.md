## ADDED Requirements

### Requirement: One-time CLI backfill command

The system SHALL expose a CLI subcommand `goclaw engineering migrate-workflow-status` that backfills `engineering_subtask` rows from existing `team_tasks.metadata.workflowStatus` values. The command MUST be opt-in (not auto-run on startup) and MUST support a `--dry-run` flag.

#### Scenario: Dry-run reports without writing
- **WHEN** an operator runs `goclaw engineering migrate-workflow-status --dry-run`
- **THEN** the command logs every task it would migrate with the planned subtask set and writes nothing to the database.

#### Scenario: Live run migrates eligible tasks
- **WHEN** the operator runs the command without `--dry-run`
- **THEN** every eligible task gains `engineering_subtask` rows, the marker `metadata.engineeringWorkflowMigrated = true` is set, and the command returns a report with counts.

### Requirement: Mapping table from workflowStatus to subtasks

The system SHALL implement the mapping defined in `GOCLAW_ENGINEERING_WORKFLOW_EXTENSION_PLAN.md` §12.3. Each legacy `workflowStatus` value MUST map to a deterministic set of subtasks with initial statuses.

#### Scenario: IN_DEV maps to architecture (COMPLETED) + implementation (IN_PROGRESS)
- **WHEN** a task has `metadata.workflowStatus = "IN_DEV"`
- **THEN** the backfill creates an architecture subtask in `COMPLETED` and an implementation subtask in `IN_PROGRESS`.

#### Scenario: BLOCKED_TECHNICAL maps to nearest active subtask blocked
- **WHEN** a task has `metadata.workflowStatus = "BLOCKED_TECHNICAL"`
- **THEN** the backfill creates the relevant subtask set with the active subtask in `BLOCKED` and `blocked_reason` set to a derived value.

### Requirement: Idempotency guard

The backfill SHALL skip tasks that already have at least one `engineering_subtask` row OR have `metadata.engineeringWorkflowMigrated = true`. Re-running the command MUST be safe.

#### Scenario: Re-run produces no new rows
- **WHEN** the command runs twice on the same database
- **THEN** the second run reports zero migrations and the database state is unchanged.

### Requirement: Tasks without workflowStatus are untouched

The backfill SHALL ignore any task whose `metadata.workflowStatus` is missing, empty, or unknown. Generic non-engineering tasks MUST NOT receive any engineering rows.

#### Scenario: Generic task is skipped
- **WHEN** a task with `metadata = {"foo": "bar"}` (no `workflowStatus` key) is encountered
- **THEN** the backfill skips it and increments the "skipped — no workflowStatus" count.

### Requirement: History preservation

The backfill SHALL leave `metadata.workflowStatusHistory` unchanged on every migrated task. Reconstructing `engineering_subtask_status_history` rows from the legacy JSON history is out of scope; only current state is migrated.

#### Scenario: workflowStatusHistory remains intact
- **WHEN** a task with prior history JSON is migrated
- **THEN** the JSON history is preserved verbatim and the new `engineering_subtask_status_history` table contains rows only for the post-migration current state (one row per created subtask).

### Requirement: Aggregator continues to update metadata mirror

After backfill, every subsequent subtask change MUST trigger the aggregator (per `engineering-workflow-backend`), which updates `metadata.workflowStatus` and appends `metadata.workflowStatusHistory` as before. Phase A frontend behaviour is preserved.

#### Scenario: Mirror updates after migration
- **WHEN** a backfilled task's subtask transitions from IN_PROGRESS to IN_REVIEW
- **THEN** `metadata.workflowStatus` updates to the corresponding mirror stage and Phase A timeline renders the new entry.

### Requirement: Backfill report

The command SHALL return a structured report containing: total tasks scanned, tasks migrated, tasks skipped (already migrated), tasks skipped (no workflowStatus), error count, and an array of error details (task_id + error message).

#### Scenario: Operator sees actionable report
- **WHEN** the command completes
- **THEN** the operator can read counts and a list of any tasks that failed migration with their error messages.

### Requirement: Rollback procedure

The system SHALL document a rollback procedure: `DELETE FROM engineering_subtask WHERE parent_task_id IN (...)` for migrated tasks plus removal of the `engineeringWorkflowMigrated` marker. Existing `metadata.workflowStatus` behaviour resumes unchanged after rollback.

#### Scenario: Rollback restores legacy behaviour
- **WHEN** an operator runs the documented rollback steps
- **THEN** the affected tasks return to the pre-migration state and the Phase A overlay continues to drive the kanban.
