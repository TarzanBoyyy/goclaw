## MODIFIED Requirements

### Requirement: SQLite schema version matches binary requirements
The SQLite store `SchemaVersion` constant SHALL be set to 63 to match `RequiredSchemaVersion` in `internal/upgrade/version.go`. The desktop edition SHALL start without crashing when the schema is at version 63.

#### Scenario: Fresh desktop install
- **WHEN** a user installs the desktop edition for the first time
- **THEN** the SQLite migration runner applies the full schema from `schema.sql` and sets version to 63

#### Scenario: Existing desktop install upgrade
- **WHEN** a user upgrades from a version with SchemaVersion < 63
- **THEN** the migration runner applies all incremental patches from the current version up to 63 sequentially without error

#### Scenario: Already at version 63
- **WHEN** the desktop app starts and the DB is already at SchemaVersion 63
- **THEN** no migrations are applied and startup proceeds normally

### Requirement: Metadata backfill runs at gateway startup
The gateway SHALL run `engineering.RunBackfill()` in a background goroutine during startup after the engineering store is initialized. The backfill SHALL be non-blocking (does not delay server readiness). The backfill SHALL be idempotent — safe to run on every startup.

#### Scenario: First boot with existing workflow tasks
- **WHEN** the gateway starts and tasks exist with `metadata.workflowStatus` set but no `engineering_subtask` rows
- **THEN** the backfill creates `engineering_subtask` rows for each such task and sets `metadata["engineeringWorkflowMigrated"] = true`

#### Scenario: Subsequent boot after backfill
- **WHEN** the gateway starts and all eligible tasks already have `metadata["engineeringWorkflowMigrated"] = true`
- **THEN** the backfill skips all tasks and logs 0 migrated

#### Scenario: Backfill does not block startup
- **WHEN** the backfill is running
- **THEN** the HTTP and WebSocket servers are already accepting connections
