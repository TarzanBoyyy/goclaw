# engineering-workflow-backend Specification

## Purpose
TBD - created by archiving change engineering-workflow-backend. Update Purpose after archive.
## Requirements
### Requirement: Engineering subtask schema

The system SHALL define an `engineering_subtask` table referencing `team_tasks(id)` with `ON DELETE CASCADE`, containing fields per `GOCLAW_ENGINEERING_WORKFLOW_EXTENSION_PLAN.md` §4.3 (id, parent_task_id, tenant_id, team_id, subtask_type, title, description, status, owner_agent_id, sort_order, priority, blocked_reason, metadata, started_at, completed_at, created_at, updated_at, created_by, updated_by). The table SHALL have indexes on `parent_task_id`, `(team_id, status)`, `(tenant_id, parent_task_id)`, `owner_agent_id` (partial), and `updated_at DESC`.

#### Scenario: Migration applies on PG and SQLite
- **WHEN** migration 000062 runs against a fresh PostgreSQL DB and the SQLite schema is initialised on a fresh desktop install
- **THEN** the `engineering_subtask` table exists in both with all columns and indexes.

#### Scenario: Cascade delete from parent task
- **WHEN** a parent `team_tasks` row is deleted
- **THEN** all `engineering_subtask` rows referencing it are removed automatically.

### Requirement: Engineering subtask status lifecycle

Subtask status MUST be one of `DRAFT`, `NEED_CLARIFICATION`, `READY`, `IN_PROGRESS`, `IN_REVIEW`, `QA_TESTING`, `BLOCKED`, `COMPLETED`, `CANCELLED`. Transitions SHALL be validated per the table in `GOCLAW_ENGINEERING_WORKFLOW_EXTENSION_PLAN.md` §5.3. `COMPLETED` and `CANCELLED` are terminal; reopen requires explicit admin action.

#### Scenario: Invalid transition rejected
- **WHEN** a service caller attempts `COMPLETED → IN_PROGRESS`
- **THEN** `SubtaskService.ChangeStatus` returns `ErrInvalidTransition` and writes nothing.

### Requirement: Status history is append-only audit log

Every successful subtask status change SHALL insert exactly one row into `engineering_subtask_status_history` with `subtask_id`, `parent_task_id`, `from_status`, `to_status`, `changed_by`, `changed_by_type`, `changed_at`, optional `reason`, and `metadata`. The table is the authoritative timeline for engineering execution.

#### Scenario: Every change leaves a trace
- **WHEN** a subtask transitions through DRAFT → READY → IN_PROGRESS → IN_REVIEW
- **THEN** `engineering_subtask_status_history` contains exactly 3 rows in chronological order, each with the correct `from_status` / `to_status` pair.

### Requirement: Aggregator owns parent task status

The `EngineeringTaskStatusAggregator` SHALL be the sole writer of `team_tasks.status` for engineering-enabled tasks. Engineering-enabled is defined as `EXISTS (SELECT 1 FROM engineering_subtask WHERE parent_task_id = $1)`. For non-engineering tasks the aggregator is never invoked.

#### Scenario: Aggregator runs after every subtask mutation
- **WHEN** any subtask write occurs (create, status change, cancel)
- **THEN** the aggregator computes the new parent status, progress percent, mirror metadata, history entry (if mirror stage changed), and snapshot — all in the same DB transaction.

#### Scenario: Non-engineering task is never aggregated
- **WHEN** a generic task without engineering subtasks is mutated
- **THEN** the aggregator is not invoked and the task's `status` is updated by the existing `TaskStore` path with no engineering side-effects.

### Requirement: Parent status precedence rules

Aggregation SHALL apply the precedence rules per `GOCLAW_ENGINEERING_WORKFLOW_EXTENSION_PLAN.md` §6.4. First match wins.

#### Scenario: All subtasks completed
- **WHEN** every subtask status equals `COMPLETED`
- **THEN** `team_tasks.status` is `completed`.

#### Scenario: Any subtask blocked, none active
- **WHEN** at least one subtask is `BLOCKED` and none are `IN_PROGRESS` or `IN_REVIEW`
- **THEN** `team_tasks.status` is `blocked`.

#### Scenario: In-progress beats blocked
- **WHEN** one subtask is `IN_PROGRESS` and another is `BLOCKED`
- **THEN** `team_tasks.status` is `in_progress`.

### Requirement: Compatibility mirror for metadata.workflowStatus

The aggregator SHALL update `metadata.workflowStatus` per the mapping in `GOCLAW_ENGINEERING_WORKFLOW_EXTENSION_PLAN.md` §6.5 and append `metadata.workflowStatusHistory` only when the mirror stage transitions to a different value. Phase A frontend readers MUST continue to function without modification.

#### Scenario: Phase A timeline still renders
- **WHEN** a subtask change updates the mirror stage from `IN_DEV` to `IN_REVIEW`
- **THEN** `metadata.workflowStatus = "IN_REVIEW"`, `metadata.workflowStatusHistory` gains one entry with `from = "IN_DEV"` and `to = "IN_REVIEW"`, and the existing Phase A `WorkflowTimeline` component renders correctly without code changes.

### Requirement: Permission matrix per agent type

The system SHALL define `AgentPermission` rules for `pm`, `architect`, `developer`, `reviewer`, `qa`, and `admin` per `GOCLAW_ENGINEERING_WORKFLOW_EXTENSION_PLAN.md` §11.4. Service-layer enforcement happens in `subtask_service.go` and `document_service.go` BEFORE any DB write.

#### Scenario: Agent type cannot edit unauthorised doc_type
- **WHEN** an agent of type `pm` calls `DocumentService.Upsert` with `doc_type = "architecture_plan"`
- **THEN** the call returns `ErrUnauthorizedTransition` and no row is written.

#### Scenario: Agent cannot complete own subtask
- **WHEN** any non-admin agent calls `ChangeStatus(subtask, COMPLETED)` regardless of subtask type
- **THEN** the call returns `ErrGateRequiresHuman` and the subtask is unchanged.

### Requirement: Document, comment, repo-link, activity services

The system SHALL expose four service interfaces:
- `DocumentService` with `Upsert`, `Get(parentTaskID, docType)`, `List`. Version increments on update; only one `is_active=true` row per `(parent_task_id, doc_type)`.
- `CommentService` with `Add`, `List`, `ListBySubtask`. Engineering comments are stored in `engineering_task_comment` separate from generic `TaskCommentStore`.
- `RepoLinkService` with `Add`, `Update`, `List`, `Delete`. Supports `link_type` of `repo`, `branch`, `pr`, `commit`. Field consistency enforced.
- `AgentActivityService` with `Record` and `ListByParentTask(limit)`. Activity types: `subtask_created`, `subtask_status_changed`, `document_created`, `document_updated`, `comment_added`, `repo_link_added`, `aggregation_updated`.

#### Scenario: Document upsert versions correctly
- **WHEN** an architect upserts `architecture_plan` twice with different content
- **THEN** the table contains exactly one active row with `version = 2` and the latest content; older versions are not retained in this phase.

### Requirement: HTTP API mounted under engineering routes

The system SHALL expose two route groups:
- Task-scoped: `/v1/tasks/:taskId/engineering/*` covering subtasks, documents, comments, repo-links, progress, init.
- Global: `/v1/engineering/*` covering board query, subtask list, activity feed.

All routes SHALL reuse existing auth middleware. Auth checks SHALL verify caller access to the parent `team_tasks` row before invoking any engineering service.

#### Scenario: Cross-team access blocked
- **WHEN** a caller without access to team A's task attempts `POST /v1/tasks/{taskID}/engineering/subtasks`
- **THEN** the response is HTTP 403 and no engineering rows are written.

### Requirement: Realtime via existing parent task event

In this phase, engineering mutations SHALL trigger the existing `team.task.updated` WebSocket event with the parent task ID. Engineering-specific events (`engineering.subtask.updated`) are deferred to a later change.

#### Scenario: Subtask change refreshes board
- **WHEN** a subtask transitions and the aggregator commits
- **THEN** the existing `team.task.updated` event fires with the parent task ID and connected clients refetch the parent task to observe the new mirror state.

### Requirement: SQLite parity

Every backend behaviour required for the desktop edition SHALL work with `-tags sqliteonly`. The SQLite schema SHALL mirror the PG schema with adjusted types (`TEXT` for JSONB, app-layer UUID generation). The aggregator and services SHALL operate identically on either backend.

#### Scenario: Desktop edition starts with new tables
- **WHEN** a fresh desktop install boots with `-tags sqliteonly`
- **THEN** the SQLite migrations create all 7 engineering tables and the gateway starts cleanly.

#### Scenario: Aggregator behaves identically on SQLite
- **WHEN** the same subtask sequence is applied to a PG-backed gateway and a SQLite-backed gateway
- **THEN** the resulting `team_tasks.status`, `metadata.workflowStatus`, history rows, and progress snapshots match.

