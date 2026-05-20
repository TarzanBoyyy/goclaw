## 1. Database migrations

- [x] 1.1 Create `migrations/000062_engineering_workflow.up.sql` with all 7 tables, indexes, FK constraints (`ON DELETE CASCADE` from `team_tasks(id)`).
- [x] 1.2 Create `migrations/000062_engineering_workflow.down.sql` (drop in reverse FK order).
- [x] 1.3 Bump `RequiredSchemaVersion` from `57` to `62` in `internal/upgrade/version.go`.
- [x] 1.4 Update `internal/store/sqlitestore/schema.sql` with all 7 tables (SQLite-compatible DDL — no `JSONB`, use `TEXT`; no `uuid_generate_v7()`, generate in app layer).
- [x] 1.5 Add incremental migration patch in `internal/store/sqlitestore/schema.go` migrations map.
- [x] 1.6 Bump `SchemaVersion` constant in SQLite store.
- [x] 1.7 Verify both fresh DBs (PG empty, SQLite empty) initialize cleanly with the new tables present.

## 2. Internal package skeleton

- [x] 2.1 Create `internal/engineering/types.go` with subtask status constants, `EngineeringSubtask`, `EngineeringDocument`, `EngineeringComment`, `EngineeringRepoLink`, `EngineeringActivity`, `ProgressResult`.
- [x] 2.2 Create `internal/engineering/errors.go` with `ErrUnauthorizedTransition`, `ErrInvalidTransition`, `ErrSubtaskNotFound`, `ErrParentTaskNotFound`, `ErrGateRequiresHuman`.
- [x] 2.3 Create `internal/engineering/store.go` with persistence interface covering all 7 tables.
- [x] 2.4 Implement `internal/engineering/store_pg.go` (database/sql + sqlx).
- [x] 2.5 Implement `internal/engineering/store_sqlite.go` (modernc.org/sqlite).

## 3. Status rules and permissions

- [x] 3.1 `internal/engineering/status_rules.go` — transition validation map per spec §5.3, `ValidateTransition(from, to string) error`.
- [x] 3.2 `internal/engineering/permissions.go` — `AgentPermission` struct + `AgentPermissions` map for `pm`, `architect`, `developer`, `reviewer`, `qa`, `admin`. `CheckPermission(agentType, action, target) error`.
- [x] 3.3 Unit tests: every entry in transition map (valid + invalid combinations).
- [x] 3.4 Unit tests: every agent type × every transition target.

## 4. Progress and aggregation

- [x] 4.1 `internal/engineering/progress_service.go` — `Calculate(subtasks []EngineeringSubtask) ProgressResult` per weight table §6.6.
- [x] 4.2 `internal/engineering/aggregator.go` — `Aggregate(ctx, parentTaskID) (*AggregateResult, error)` implementing precedence rules §6.4.
- [x] 4.3 Aggregator runs in same transaction as caller's subtask write (`ON CONFLICT` SAFE under READ COMMITTED).
- [x] 4.4 Aggregator updates `metadata.workflowStatus` mirror per §6.5 mapping.
- [x] 4.5 Aggregator appends `metadata.workflowStatusHistory` entry only when mirror stage changes.
- [x] 4.6 Aggregator inserts `engineering_progress_snapshot` row.
- [x] 4.7 Unit test: every precedence rule (12 cases per §16.1).
- [x] 4.8 Unit test: progress calc with cancelled subtasks excluded from denominator.

## 5. Subtask service

- [x] 5.1 `internal/engineering/subtask_service.go` — interface + impl: `Create`, `Update`, `ChangeStatus`, `List`, `Get`, `Delete`.
- [x] 5.2 `ChangeStatus` validates transition, enforces permission, writes history, calls aggregator — all in one transaction.
- [x] 5.3 `ChangeStatus` rejects agent attempts to set `COMPLETED` with `ErrGateRequiresHuman`.
- [x] 5.4 Unit test: invalid transition returns `ErrInvalidTransition`.
- [x] 5.5 Unit test: unauthorized agent returns `ErrUnauthorizedTransition`.

## 6. Document, comment, repo-link, activity services

- [x] 6.1 `document_service.go` — `Upsert`, `Get(parentTaskID, docType)`, `List`. Version increments on update; `is_active=true` per `(parent_task_id, doc_type)`.
- [x] 6.2 `comment_service.go` — `Add`, `List`, `ListBySubtask`. Engineering comments separate from `TaskCommentStore`.
- [x] 6.3 `repo_link_service.go` — full CRUD; consistency check `link_type` matches populated fields.
- [x] 6.4 `agent_activity_service.go` — `Record`, `ListByParentTask`.
- [x] 6.5 Unit tests for each service: create + read + update + idempotency.

## 7. Kanban query and templates

- [x] 7.1 `kanban_query_service.go` — `QueryBoard(ctx, KanbanFilter)` with status, subtask_type, owner, search, blocked, hasPR, pagination.
- [x] 7.2 `template_service.go` — default subtasks per task_type (fullstack, backend, frontend, general). First subtask (`pm_analysis`) initialised to `READY`.

## 8. HTTP API

- [x] 8.1 `internal/http/engineering.go` — handler struct + route registration on the existing HTTP server.
- [x] 8.2 Mount task-scoped routes `/v1/tasks/:taskId/engineering/*` per spec §8.3.
- [x] 8.3 Mount global routes `/v1/engineering/*` per spec §8.2.
- [x] 8.4 Reuse existing auth middleware from `internal/http/auth.go`.
- [x] 8.5 Verify caller has team/tenant access to parent task before invoking service.
- [x] 8.6 Map `ErrUnauthorizedTransition` → 403, `ErrInvalidTransition` / `ErrGateRequiresHuman` → 422.
- [x] 8.7 Reuse parent task `team.task.updated` WS event for realtime (no new event types yet).
- [x] 8.8 Integration tests: each route happy path + auth fail.

## 9. i18n

- [x] 9.1 Add keys to `internal/i18n/keys.go` for every new error/user-facing string.
- [x] 9.2 Add translations to `catalog_en.go`, `catalog_vi.go`, `catalog_zh.go` BEFORE handler code references the keys.
- [x] 9.3 Verify no missing-key crash via spot-check on each error path.

## 10. Build verification

- [x] 10.1 `go build ./...` passes.
- [x] 10.2 `go build -tags sqliteonly ./...` passes.
- [x] 10.3 `go vet ./...` passes.
- [x] 10.4 `go fix ./...` reports no source changes.
- [x] 10.5 `make test` passes (unit tests).
- [x] 10.6 `make test-invariants` passes (P0 tenant isolation).
- [x] 10.7 Integration tests pass against pgvector pg18.

## 11. Backward compatibility

- [x] 11.1 Verify non-engineering tasks (no `engineering_subtask` rows) follow existing `team_tasks` write path with no aggregator call.
- [x] 11.2 Verify Phase A frontend (`WorkflowTimeline`, kanban grouping) continues to render unchanged on engineering-enabled tasks (mirror update keeps `metadata.workflowStatus` current).
- [x] 11.3 Verify desktop edition (`-tags sqliteonly`) starts cleanly with new tables and no engineering data present.
