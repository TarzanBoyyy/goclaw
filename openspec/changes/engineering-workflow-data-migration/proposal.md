## Why

Phase A landed `metadata.workflowStatus` as the active overlay for engineering-style tasks. Once `engineering-workflow-backend` ships, real subtask rows become the source of truth and `metadata.workflowStatus` becomes a compatibility mirror. Existing tasks with `metadata.workflowStatus` already populated need to be promoted into the new model so they get the kanban / agent / aggregator treatment.

This change ships a one-time, idempotent backfill that maps existing `metadata.workflowStatus` values to corresponding `engineering_subtask` rows. Tasks without `workflowStatus` are never touched.

## What Changes

- Add `internal/engineering/migration.go` with `BackfillFromWorkflowStatus(ctx, db) (Report, error)`.
- Implement the mapping table from `GOCLAW_ENGINEERING_WORKFLOW_EXTENSION_PLAN.md` §12.3 (workflowStatus → set of subtasks with initial statuses).
- Add idempotency guard: skip tasks that already have `engineering_subtask` rows OR have `metadata["engineeringWorkflowMigrated"] == true`.
- Add dry-run mode that logs intended changes without writing.
- Wire backfill as an opt-in CLI command (`goclaw engineering migrate-workflow-status [--dry-run]`) — NOT auto-applied at startup.
- Set `metadata["engineeringWorkflowMigrated"] = true` after each successful task migration.
- Preserve `metadata.workflowStatusHistory` as-is. Reconstructing `engineering_subtask_status_history` from old metadata history is best-effort and out of scope here; only current state is migrated.
- Aggregator continues to update `metadata.workflowStatus` after migration, so existing Phase A frontend code keeps working uninterrupted.
- **BREAKING**: none. Backfill is opt-in via CLI; nothing changes until invoked.

## Capabilities

### New Capabilities

- `engineering-workflow-data-migration`: One-time CLI-invoked backfill that maps legacy `metadata.workflowStatus` to `engineering_subtask` rows, idempotently, with a dry-run mode.

### Modified Capabilities

<!-- None. Aggregator behaviour is established in engineering-workflow-backend. -->

## Impact

- New: `internal/engineering/migration.go`, CLI subcommand wiring in `cmd/`.
- Migration safety: `metadata["engineeringWorkflowMigrated"]` flag prevents double-processing if the command is re-run.
- Rollback: documented procedure in tasks — delete `engineering_subtask` rows for migrated tasks and clear the marker. Existing `metadata.workflowStatus` behaviour resumes unchanged.
- Reporting: backfill returns counts (migrated, skipped — already migrated, skipped — no workflowStatus, errors) for operator visibility.

## Dependencies

- Blocked by: `engineering-workflow-backend`.
- Independent of: `engineering-workflow-frontend`, `engineering-workflow-agent-integration`, both integrations.
- Blocks: nothing strictly — but agent integration becomes more useful once historical tasks are migrated, since agents only see engineering-enabled tasks.

## Out of Scope

- Reconstructing `engineering_subtask_status_history` from old `workflowStatusHistory` JSON. Only current state is migrated.
- Auto-running the backfill on gateway startup. Operators invoke via CLI.
- Reverse migration (subtasks → workflowStatus). Use rollback procedure documented in tasks.md.
