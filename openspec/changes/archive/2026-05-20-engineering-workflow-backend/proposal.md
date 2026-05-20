## Why

Phase A shipped a kanban + task detail surface backed only by `team_tasks.metadata.workflowStatus`. That metadata overlay is fine for a single-stage drag-drop, but it has no first-class subtask entity, no per-stage history table, no document/comment/repo-link tables, and no aggregator. Engineering-driven AI agents need a real execution model — multiple parallel subtasks, per-actor permissions, structured documents, an authoritative parent-status aggregator, and an audit-grade history.

This change ships the **backend foundation** for that model. It is the prerequisite for every other engineering-workflow change (frontend, agent integration, data migration, integrations).

## What Changes

- Add migration `000062_engineering_workflow.up.sql` introducing 7 new tables: `engineering_subtask`, `engineering_subtask_status_history`, `engineering_task_document`, `engineering_task_comment`, `engineering_repo_link`, `engineering_agent_activity`, `engineering_progress_snapshot`. All scoped by `parent_task_id` with `ON DELETE CASCADE`.
- Bump `RequiredSchemaVersion` from `57` to `62` in `internal/upgrade/version.go`.
- Mirror all 7 tables into `internal/store/sqlitestore/schema.sql`, add an incremental patch in `schema.go` migrations map, and bump `SchemaVersion` so the desktop edition starts cleanly.
- Create the `internal/engineering/` package with: `types.go`, `errors.go`, `status_rules.go`, `permissions.go`, `progress_service.go`, `aggregator.go`, `subtask_service.go`, `document_service.go`, `comment_service.go`, `repo_link_service.go`, `agent_activity_service.go`, `kanban_query_service.go`, `template_service.go`, and a persistence interface `store.go` with PG + SQLite adapters.
- Make `EngineeringTaskStatusAggregator` the **sole writer** of `team_tasks.status` for engineering-enabled tasks (detected by `EXISTS (SELECT 1 FROM engineering_subtask WHERE parent_task_id = $1)`). Aggregation runs in the same transaction as every subtask mutation.
- Maintain `metadata.workflowStatus` and `metadata.workflowStatusHistory` as compatibility mirrors so existing Phase A frontend (`WorkflowTimeline`, kanban grouping) keeps working unchanged.
- Add HTTP API in `internal/http/engineering.go` mounted at `/v1/engineering/*` (global) and `/v1/tasks/:taskId/engineering/*` (task-scoped). All routes reuse the existing auth middleware and team/tenant scoping; no auth bypass.
- Add `i18n` keys for every new user-facing error message in `internal/i18n/keys.go` and translations to `catalog_en.go`, `catalog_vi.go`, `catalog_zh.go` BEFORE handler code lands.
- Add unit tests for: aggregation precedence rules, status transition validation, permission enforcement, progress calculation. Add integration tests (tag `integration`) for: full subtask lifecycle, parent-status aggregation, history append atomicity, non-engineering tasks unaffected.
- **BREAKING**: none. The change is purely additive. Non-engineering tasks (no rows in `engineering_subtask`) follow the existing path with zero behaviour change.

## Capabilities

### New Capabilities

- `engineering-workflow-backend`: First-class engineering subtask model (7 tables), aggregator that owns `team_tasks.status` for engineering-enabled tasks, services for subtasks/documents/comments/repo-links/activity/progress, HTTP API under `/v1/engineering/*` and `/v1/tasks/:taskId/engineering/*`, full PG + SQLite parity.

### Modified Capabilities

<!-- No existing capability spec changes. Mirror logic on metadata.workflowStatus is additive observable behaviour, not a contract change. -->

## Impact

- New: migration 000062 (PG + SQLite mirror), `internal/engineering/` package (~13 files + tests), `internal/http/engineering.go`, ~17 i18n keys × 3 catalogs.
- Modified: `internal/upgrade/version.go` (`RequiredSchemaVersion = 62`), `internal/store/sqlitestore/schema.go` (`SchemaVersion` bump + migrations map entry).
- Storage cost: ~7 indexes per engineering-enabled task, dominated by `engineering_subtask_status_history` which grows linearly with transitions. Bounded by retention policy in Phase 9 (out of scope here).
- Performance: aggregator runs on every subtask mutation. Each run executes 4–5 SQL statements in one transaction. Acceptable for user-initiated mutations; not a high-frequency code path.
- Build: `go build ./...` and `go build -tags sqliteonly ./...` MUST both pass.

## Dependencies

- Blocks: `engineering-workflow-frontend`, `engineering-workflow-agent-integration`, `engineering-workflow-data-migration`, `engineering-integrations-github`, `engineering-integrations-drive`. All five require these tables and services to exist.
- Blocked by: nothing. Phase A is already shipped; this is the next layer.

## Out of Scope

- Frontend rendering of subtasks/docs/comments/repo-links → `engineering-workflow-frontend`.
- Agent-facing `engineering_workflow` tool + agent permission gating → `engineering-workflow-agent-integration`.
- Backfill from existing `metadata.workflowStatus` → `engineering-workflow-data-migration`.
- GitHub PR enrichment + Google Drive sync → `engineering-integrations-github` and `engineering-integrations-drive`.
- Periodic reconciliation job between subtask states and parent status → Phase 9 polish, separate change.
