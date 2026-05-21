## 1. Migration package

- [x] 1.1 Create `internal/engineering/migration.go` with `BackfillFromWorkflowStatus(ctx context.Context, db *sql.DB, opts BackfillOptions) (BackfillReport, error)`.
- [x] 1.2 Define `BackfillOptions{DryRun bool, BatchSize int}` and `BackfillReport{TotalScanned, Migrated, SkippedAlreadyMigrated, SkippedNoWorkflowStatus, Errors int, ErrorDetails []TaskError}`.
- [x] 1.3 Define mapping table per spec §12.3 as a single `var workflowStatusToSubtasks = map[string][]SubtaskTemplate{...}`.
- [x] 1.4 Implement scanner: stream `team_tasks` in batches of 500 ordered by `id` with `metadata->>'workflowStatus' IS NOT NULL`.
- [x] 1.5 Per-task: check idempotency guard (existing `engineering_subtask` rows OR `engineeringWorkflowMigrated=true`); skip if either is true.
- [x] 1.6 Per-task: build subtask templates from mapping; insert in one transaction; set `metadata.engineeringWorkflowMigrated = true`.
- [x] 1.7 Aggregator runs once per migrated task to populate progress snapshot + parent status.
- [x] 1.8 Errors per-task are captured in report; processing continues.

## 2. Mapping table

- [x] 2.1 Implement DRAFT, WAITING_PM_ANALYSIS, READY_FOR_ENGINEERING entries.
- [x] 2.2 Implement PM_REVIEW, ARCHITECTURE_PLANNING, ARCHITECTURE_READY, CODING_PLAN_READY entries.
- [x] 2.3 Implement IN_DEV, IN_REVIEW, READY_TO_MERGE entries.
- [x] 2.4 Implement MERGED, DEPLOYED, COMPLETED, CANCELLED entries.
- [x] 2.5 Implement BLOCKED_REQUIREMENT, BLOCKED_TECHNICAL, BLOCKED_DEPENDENCY, BLOCKED_REVIEW entries — set the appropriate active subtask to BLOCKED with `blocked_reason` derived from the legacy stage.
- [x] 2.6 Unit tests: every mapping entry produces the expected subtask set.

## 3. Idempotency

- [x] 3.1 Verify re-run produces zero new rows.
- [x] 3.2 Unit test: task with existing `engineering_subtask` rows is skipped.
- [x] 3.3 Unit test: task with `metadata.engineeringWorkflowMigrated = true` is skipped.

## 4. Dry-run

- [x] 4.1 In dry-run, no SQL writes occur. Log intended actions per task.
- [x] 4.2 Report counts are still produced.
- [x] 4.3 Unit test: dry-run does not write any subtask rows.

## 5. CLI wiring

- [x] 5.1 Add `goclaw engineering migrate-workflow-status` subcommand under `cmd/` (Cobra).
- [x] 5.2 Flags: `--dry-run`, `--batch-size`.
- [x] 5.3 Output: human-readable summary + machine-readable JSON when `--json` flag is added (optional).
- [x] 5.4 Reuse existing DB connection setup from `cmd/`.

## 6. Operational docs

- [x] 6.1 Document the command in `docs/00-architecture-overview.md` under operational tools.
- [x] 6.2 Document rollback procedure (DELETE engineering_subtask + clear marker) with exact SQL in `docs/`.
- [x] 6.3 Add a CHANGELOG entry referencing the migration.

## 7. Tests

- [x] 7.1 Integration test (tag `integration`): seed 5 tasks across different `workflowStatus` values + 5 tasks with no workflowStatus + 1 task already migrated. Run backfill. Assert counts: 5 migrated, 1 skipped (already), 5 skipped (no status). Assert subtask rows match the expected mapping per task.
- [x] 7.2 Integration test: re-run on the same data. Assert all 5 newly-migrated tasks now appear as "skipped — already migrated".
- [x] 7.3 Integration test: dry-run produces same counts as live run but no DB writes.
- [x] 7.4 Integration test: aggregator updates `metadata.workflowStatus` correctly after migration when a subtask is later changed.

## 8. Build verification

- [x] 8.1 `go build ./...`, `go build -tags sqliteonly ./...`, `go vet ./...` clean.
- [x] 8.2 SQLite parity: backfill works on `-tags sqliteonly` desktop builds (small data sets only — desktop not expected to have many engineering tasks pre-migration).
