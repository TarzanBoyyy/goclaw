# GoClaw Engineering Workflow Extension Plan

## 1. Executive Summary

This document defines a production-ready engineering workflow extension for GoClaw that introduces a dedicated subtask system, engineering-specific documents and comments, repository linkage, agent activity tracking, and progress aggregation — while preserving full compatibility with the existing task architecture.

The current task system is centered on `TeamTaskData` in `internal/store/team_store.go`, backed by the `team_tasks` table. Workflow-specific stage tracking currently exists only as metadata in `internal/store/workflow_status.go`, where `metadata["workflowStatus"]` and `metadata["workflowStatusHistory"]` are stored in the parent task JSONB field. That design is lightweight and backward compatible, but it is not a normalized workflow model and is not yet wired into gateway handlers or tools.

The proposed extension adds a dedicated engineering workflow subsystem under `internal/engineering/`, with database tables beginning at migration `000062`, plus matching PostgreSQL and SQLite schema updates per the project's dual-DB rule. The extension introduces `engineering_subtask` as the primary execution unit for engineering-enabled tasks and adds supporting tables for status history, markdown documents, engineering comments, repo links, agent activity, and progress snapshots.

A new service, `EngineeringTaskStatusAggregator` in `internal/engineering/aggregator.go`, will be the sole authority for updating `team_tasks.status` on engineering-enabled tasks. This ensures a single, deterministic parent-status aggregation model and prevents drift between parent task state and engineering subtask execution state.

The frontend will receive a dedicated engineering workspace under `ui/web/src/pages/engineering/` and a new Engineering tab inside the existing `TaskDetailDialog` in `ui/web/src/pages/teams/task-sections/task-detail-dialog.tsx`. Existing board behavior for non-engineering tasks will remain unchanged. Compatibility with `metadata.workflowStatus` will be preserved through a mirror mechanism maintained by the aggregator.

**Implementation is phased to reduce risk:**
- Phase 1: DB migrations + store interfaces
- Phase 2: Internal services (aggregator + subtask service)
- Phase 3: HTTP API handlers
- Phase 4: Frontend Engineering Kanban page
- Phase 5: Task detail panel Engineering tab + human approval buttons
- Phase 6: Markdown modal + document viewer
- Phase 7: Agent integration — `engineering_workflow` tool + system prompt injection
- Phase 8: Migration from `metadata.workflowStatus`
- Phase 9: Testing + polish

---

## 2. Existing GoClaw Code Inspection Result

### 2.1 Core Parent Task Model

- **Entity:** `TeamTaskData` in `internal/store/team_store.go`
- **Table:** `team_tasks` (PostgreSQL), created in `migrations/000003_agent_teams.up.sql`
- **Current schema version:** `RequiredSchemaVersion = 57` in `internal/upgrade/version.go`
- **Latest migration:** `000061_fix_vault_team_delete_race.up.sql`

Parent task fields:

| Field | Type | Notes |
|---|---|---|
| `id` | UUID | PK |
| `team_id` | UUID | FK to `agent_teams` |
| `tenant_id` | UUID | Multi-tenant scope |
| `subject` | string | Task title |
| `description` | string | Optional body |
| `status` | string | `pending`, `in_progress`, `completed`, `blocked`, `failed`, `in_review`, `cancelled`, `stale` |
| `owner_agent_id` | *UUID | Assigned agent |
| `blocked_by` | []UUID | Blocking task IDs |
| `priority` | int | 0-3 |
| `result` | *string | Completion result |
| `metadata` | map[string]any | JSONB — includes `workflowStatus`, `workflowStatusHistory` |
| `task_type` | string | `general`, etc. |
| `task_number` | int | Per-team sequential |
| `identifier` | string | e.g. `TSK-42` |
| `parent_id` | *UUID | Subtask hierarchy (existing) |
| `chat_id` | string | Scope |
| `locked_at` | *time.Time | Agent lock |
| `lock_expires_at` | *time.Time | Lock expiry |
| `progress_percent` | int | 0-100 |
| `progress_step` | string | Current step label |
| `followup_*` | various | Reminder fields |
| `comment_count` | int | Denormalized |
| `attachment_count` | int | Denormalized |

### 2.2 Existing Store Interfaces

Defined in `internal/store/team_store.go`, composed into `TeamStore`:

- `TeamCRUDStore` — team/member CRUD
- `TaskStore` — task lifecycle (create, update, claim, complete, cancel, fail, review, approve, reject, progress, lock, reset)
- `TaskCommentStore` — comments, events, attachments
- `TaskRecoveryStore` — stale task recovery
- `TaskFollowupStore` — reminder scheduling
- `TeamAccessStore` — user-level access grants

### 2.3 Existing Metadata-Based Workflow Status

**File:** `internal/store/workflow_status.go`

**Storage:** `task.metadata["workflowStatus"]` and `task.metadata["workflowStatusHistory"]`

**Constants defined:**
- TODO group: `DRAFT`, `WAITING_PM_ANALYSIS`, `READY_FOR_ENGINEERING`
- IN_PROGRESS group: `PM_REVIEW`, `ARCHITECTURE_PLANNING`, `ARCHITECTURE_READY`, `CODING_PLAN_READY`, `IN_DEV`, `IN_REVIEW`, `READY_TO_MERGE`
- BLOCKED group: `BLOCKED_REQUIREMENT`, `BLOCKED_TECHNICAL`, `BLOCKED_DEPENDENCY`, `BLOCKED_REVIEW`
- DONE group: `MERGED`, `DEPLOYED`, `COMPLETED`, `CANCELLED`

**Helper functions:**
- `ParentStatusFromWorkflow(workflowStatus string) string`
- `IsValidWorkflowStatus(s string) bool`
- `AppendWorkflowHistory(metadata map[string]any, from, to, actor, note string)`

**Critical finding:** This metadata logic exists in the store package only. It is **not yet wired into any gateway method or tool handler**. The frontend reads it from `task.metadata`.

### 2.4 Existing Frontend Board

**Location:** `ui/web/src/pages/teams/board/`

**Files:** `kanban-board.tsx`, `kanban-column.tsx`, `kanban-card.tsx`, `board-utils.ts`, `use-board-tasks.ts`, `board-container.tsx`, `board-header.tsx`, `board-toolbar.tsx`, `create-task-dialog.tsx`

**Board statuses:** `pending`, `blocked`, `in_progress`, `completed`, `failed`, `cancelled`

**Column width:** 280px fixed, vertical scroll, horizontal board scroll

**Card features:** identifier, priority badge, subject, blocked-by, owner emoji+name, task_type badge, comment_count, attachment_count, V2 progress bar, running indicator (locked)

**Realtime:** WebSocket events via `useBoardTasks` hook — debounced fetch-one on task events

### 2.5 Existing Task Detail

**File:** `ui/web/src/pages/teams/task-sections/task-detail-dialog.tsx`

**Dialog:** Radix Dialog, `max-h-[85vh]`, `w-[95vw] sm:max-w-4xl`

**Existing sections:**
- `TaskDetailContent` — description + result
- `TaskDetailAttachments` — file attachments (V2)
- `TaskDetailComments` — comments with add form (V2)
- `TaskDetailTimeline` — audit events (V2)
- `WorkflowTimeline` / `WorkflowStageSummary` — reads `metadata.workflowStatusHistory`

**File:** `ui/web/src/pages/teams/task-sections/workflow-timeline.tsx`

This component already renders workflow history from metadata. The engineering extension should augment this, not replace it.

---

## 3. Current Board / Task / Status Architecture

### 3.1 Parent-Task-Centric Model

Today the GoClaw board is parent-task-centric. Board columns map directly to `team_tasks.status`. This works for generic tasks but is too coarse for engineering execution, which involves multiple parallel or sequential workflow units (planning, implementation, review, QA, deployment).

### 3.2 Metadata-Based Workflow Overlay

The existing `metadata.workflowStatus` system is an overlay on the parent task. It allows richer stage display but does not define a normalized execution model.

**Limitations:**
- no first-class subtask entity
- no relational history
- no direct query capability for stage-specific filtering
- no structured permissions by subtask type
- no dedicated document/comment/activity entities
- difficult reporting and auditing

### 3.3 Scope Boundary

The new workflow system must affect only engineering-enabled tasks. Non-engineering tasks must continue to use existing parent-task status behavior, existing team board rendering, and existing comments/attachments/timeline flows.

### 3.4 Architecture Diagram

```
GoClaw Agent (PM / Architect / Developer / Reviewer / QA)
    │
    │  uses tool (agent_type from agents.other_config)
    ▼
engineering_workflow tool          (internal/tools/engineering_workflow_tool.go)
    │  actions: get_context, update_subtask_status, write_document,
    │           add_comment, add_repo_link, request_clarification
    │
    │  calls service (permission-checked)
    ▼
internal/engineering/              (SubtaskService, DocumentService, CommentService, RepoLinkService)
    │
    │  after every mutation
    ▼
EngineeringTaskStatusAggregator    (sole writer of team_tasks.status for eng tasks)
    │
    │  atomic DB write
    ▼
┌─────────────────────────────────────────────────────────────┐
│                    GoClaw Task (parent)                      │
│  team_tasks: id, status, metadata.workflowStatus (mirror)   │
└──────────────────────────┬──────────────────────────────────┘
                           │ parent_task_id FK
           ┌───────────────┼───────────────┐
           ▼               ▼               ▼
   engineering_subtask  engineering_    engineering_
   (architecture,       task_document   task_comment
    coding, review,     (pm_analysis,   (GENERAL/CLARIFICATION/
    qa, deploy,         arch_package,   DECISION/REVIEW_COMMENT/
    pm_analysis)        coding_plan,    QA_COMMENT/AGENT_NOTE)
                        qa_result, …)
           │
           ▼
   engineering_subtask_status_history
   (changed_by_type: USER / PM_AGENT / ARCHITECTURE_AGENT /
    CODING_AGENT / REVIEW_AGENT / QA_AGENT / SYSTEM_AGGREGATOR)
           │
           ▼
   EngineeringTaskStatusAggregator
           │
           ▼
   team_tasks.status (updated atomically)
   metadata.workflowStatus (mirror updated)

Human approval gates (UI buttons) advance subtasks to READY/COMPLETED.
Agents cannot advance another agent's subtask or set parent task status.
```

---

## 4. New Engineering Workflow Database Design

### 4.1 Design Goals

- Normalize engineering workflow state into first-class tables
- Preserve referential integrity with `team_tasks` via `ON DELETE CASCADE`
- Support auditing, history, documents, comments, repo links, activity, progress
- Maintain compatibility with `metadata.workflowStatus`
- Respect PostgreSQL and SQLite dual-DB rule

### 4.2 New Tables Overview

| Table | Purpose |
|---|---|
| `engineering_subtask` | First-class engineering execution units |
| `engineering_subtask_status_history` | Immutable history of every status change |
| `engineering_task_document` | Structured markdown documents (arch plan, coding plan, QA report, etc.) |
| `engineering_task_comment` | Engineering-specific discussion separate from generic task comments |
| `engineering_repo_link` | Repository / branch / PR / commit linkage |
| `engineering_agent_activity` | Action-level activity stream per agent |
| `engineering_progress_snapshot` | Aggregated progress snapshots over time |

All tables reference `parent_task_id UUID REFERENCES team_tasks(id) ON DELETE CASCADE`.

### 4.3 `engineering_subtask` Schema

```sql
CREATE TABLE engineering_subtask (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    parent_task_id   UUID NOT NULL REFERENCES team_tasks(id) ON DELETE CASCADE,
    tenant_id        UUID NOT NULL,
    team_id          UUID NOT NULL,
    subtask_type     TEXT NOT NULL,
    title            TEXT NOT NULL,
    description      TEXT,
    status           TEXT NOT NULL DEFAULT 'DRAFT',
    owner_agent_id   UUID REFERENCES agents(id) ON DELETE SET NULL,
    sort_order       INTEGER NOT NULL DEFAULT 0,
    priority         TEXT,
    blocked_reason   TEXT,
    metadata         JSONB NOT NULL DEFAULT '{}',
    started_at       TIMESTAMPTZ,
    completed_at     TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by       UUID,
    updated_by       UUID
);

CREATE INDEX idx_eng_subtask_parent  ON engineering_subtask(parent_task_id);
CREATE INDEX idx_eng_subtask_team_st ON engineering_subtask(team_id, status);
CREATE INDEX idx_eng_subtask_tenant  ON engineering_subtask(tenant_id, parent_task_id);
CREATE INDEX idx_eng_subtask_owner   ON engineering_subtask(owner_agent_id) WHERE owner_agent_id IS NOT NULL;
CREATE INDEX idx_eng_subtask_updated ON engineering_subtask(updated_at DESC);
```

`subtask_type` values: `pm_analysis`, `architecture`, `backend_implementation`, `frontend_implementation`, `implementation`, `review`, `code_review`, `qa`, `qa_testing`, `deploy`, `planning`, `custom`

### 4.4 `engineering_subtask_status_history` Schema

```sql
CREATE TABLE engineering_subtask_status_history (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    subtask_id       UUID NOT NULL REFERENCES engineering_subtask(id) ON DELETE CASCADE,
    parent_task_id   UUID NOT NULL,
    from_status      TEXT,
    to_status        TEXT NOT NULL,
    reason           TEXT,
    changed_by       UUID,
    changed_by_type  TEXT NOT NULL DEFAULT 'USER',
    changed_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    metadata         JSONB NOT NULL DEFAULT '{}'
);
-- changed_by_type values: USER, PM_AGENT, ARCHITECTURE_AGENT, CODING_AGENT,
--                         REVIEW_AGENT, QA_AGENT, SYSTEM_AGGREGATOR

CREATE INDEX idx_eng_sth_subtask ON engineering_subtask_status_history(subtask_id, changed_at DESC);
CREATE INDEX idx_eng_sth_parent  ON engineering_subtask_status_history(parent_task_id, changed_at DESC);
```

### 4.5 `engineering_task_document` Schema

```sql
CREATE TABLE engineering_task_document (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    parent_task_id   UUID NOT NULL REFERENCES team_tasks(id) ON DELETE CASCADE,
    tenant_id        UUID NOT NULL,
    team_id          UUID NOT NULL,
    doc_type         TEXT NOT NULL,
    title            TEXT NOT NULL,
    content_markdown TEXT NOT NULL DEFAULT '',
    version          INTEGER NOT NULL DEFAULT 1,
    is_active        BOOLEAN NOT NULL DEFAULT TRUE,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by       UUID,
    updated_by       UUID
);

CREATE INDEX idx_eng_doc_parent ON engineering_task_document(parent_task_id);
CREATE INDEX idx_eng_doc_type   ON engineering_task_document(parent_task_id, doc_type) WHERE is_active = TRUE;
```

`doc_type` values: `pm_analysis`, `full_description`, `architecture_plan`, `architecture_package`, `coding_plan`, `implementation_result`, `review_notes`, `review_result`, `qa_report`, `qa_result`, `rollout_plan`, `release_note`, `retrospective`, `custom`

### 4.6 `engineering_task_comment` Schema

```sql
CREATE TABLE engineering_task_comment (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    parent_task_id  UUID NOT NULL REFERENCES team_tasks(id) ON DELETE CASCADE,
    subtask_id      UUID REFERENCES engineering_subtask(id) ON DELETE SET NULL,
    tenant_id       UUID NOT NULL,
    team_id         UUID NOT NULL,
    author_agent_id UUID REFERENCES agents(id) ON DELETE SET NULL,
    author_user_id  TEXT,
    comment_type    TEXT NOT NULL DEFAULT 'GENERAL',
    body            TEXT NOT NULL,
    metadata        JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
-- comment_type values: GENERAL, CLARIFICATION, DECISION, REVIEW_COMMENT, QA_COMMENT, AGENT_NOTE

CREATE INDEX idx_eng_comment_parent  ON engineering_task_comment(parent_task_id, created_at DESC);
CREATE INDEX idx_eng_comment_subtask ON engineering_task_comment(subtask_id) WHERE subtask_id IS NOT NULL;
```

### 4.7 `engineering_repo_link` Schema

```sql
CREATE TABLE engineering_repo_link (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    parent_task_id      UUID NOT NULL REFERENCES team_tasks(id) ON DELETE CASCADE,
    subtask_id          UUID REFERENCES engineering_subtask(id) ON DELETE SET NULL,
    repo_url            TEXT NOT NULL,
    repo_name           TEXT,
    branch_name         TEXT,
    pull_request_url    TEXT,
    pull_request_number TEXT,
    commit_sha          TEXT,
    link_type           TEXT NOT NULL DEFAULT 'repo',
    is_primary          BOOLEAN NOT NULL DEFAULT FALSE,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_eng_repo_parent ON engineering_repo_link(parent_task_id);
```

`link_type` values: `repo`, `branch`, `pr`, `commit`

### 4.8 `engineering_agent_activity` Schema

```sql
CREATE TABLE engineering_agent_activity (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    parent_task_id UUID NOT NULL REFERENCES team_tasks(id) ON DELETE CASCADE,
    subtask_id     UUID REFERENCES engineering_subtask(id) ON DELETE SET NULL,
    agent_id       UUID REFERENCES agents(id) ON DELETE SET NULL,
    activity_type  TEXT NOT NULL,
    summary        TEXT,
    metadata       JSONB NOT NULL DEFAULT '{}',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_eng_activity_parent ON engineering_agent_activity(parent_task_id, created_at DESC);
CREATE INDEX idx_eng_activity_agent  ON engineering_agent_activity(agent_id) WHERE agent_id IS NOT NULL;
```

`activity_type` values: `subtask_created`, `subtask_status_changed`, `document_created`, `document_updated`, `comment_added`, `repo_link_added`, `aggregation_updated`

### 4.9 `engineering_progress_snapshot` Schema

```sql
CREATE TABLE engineering_progress_snapshot (
    id                 UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    parent_task_id     UUID NOT NULL REFERENCES team_tasks(id) ON DELETE CASCADE,
    progress_percent   INTEGER NOT NULL CHECK (progress_percent BETWEEN 0 AND 100),
    progress_step      TEXT,
    open_subtasks      INTEGER NOT NULL DEFAULT 0,
    completed_subtasks INTEGER NOT NULL DEFAULT 0,
    blocked_subtasks   INTEGER NOT NULL DEFAULT 0,
    in_review_subtasks INTEGER NOT NULL DEFAULT 0,
    captured_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    metadata           JSONB NOT NULL DEFAULT '{}'
);

CREATE INDEX idx_eng_progress_parent ON engineering_progress_snapshot(parent_task_id, captured_at DESC);
```

### 4.10 Migration Files

Next migration number: **000062**

Files to create:
- `migrations/000062_engineering_workflow.up.sql`
- `migrations/000062_engineering_workflow.down.sql`

Bump `RequiredSchemaVersion` in `internal/upgrade/version.go` from `57` to `62`.

SQLite: update `internal/store/sqlitestore/schema.sql` (full schema) and add incremental patch in `schema.go` migrations map. Bump `SchemaVersion` constant.

---

## 5. Subtask Status Model

### 5.1 Engineering Subtask Statuses

```go
// internal/engineering/types.go
const (
    SubtaskStatusDraft             = "DRAFT"
    SubtaskStatusNeedClarification = "NEED_CLARIFICATION"
    SubtaskStatusReady             = "READY"
    SubtaskStatusInProgress        = "IN_PROGRESS"
    SubtaskStatusInReview          = "IN_REVIEW"
    SubtaskStatusQATesting         = "QA_TESTING"
    SubtaskStatusBlocked           = "BLOCKED"
    SubtaskStatusCompleted         = "COMPLETED"
    SubtaskStatusCancelled         = "CANCELLED"
)
```

### 5.2 Status Semantics

| Status | Meaning | Typical Actor |
|---|---|---|
| `DRAFT` | Created, not yet actionable | PM / system template |
| `NEED_CLARIFICATION` | Blocked on missing context | Any assigned agent |
| `READY` | Fully actionable, waiting to start | Assigned engineering actor |
| `IN_PROGRESS` | Active work underway | Developer / agent |
| `IN_REVIEW` | Implementation complete, under review | Reviewer |
| `QA_TESTING` | Awaiting or undergoing validation | QA / reviewer |
| `BLOCKED` | Cannot proceed due to dependency or issue | Any actor |
| `COMPLETED` | Done and accepted | Final responsible actor |
| `CANCELLED` | Intentionally abandoned | Authorized actor |

### 5.3 Valid Transitions

```
DRAFT              → NEED_CLARIFICATION, READY, CANCELLED
NEED_CLARIFICATION → READY, CANCELLED
READY              → IN_PROGRESS, BLOCKED, CANCELLED
IN_PROGRESS        → IN_REVIEW, BLOCKED, NEED_CLARIFICATION, CANCELLED
IN_REVIEW          → IN_PROGRESS, QA_TESTING, BLOCKED, CANCELLED
QA_TESTING         → IN_PROGRESS, COMPLETED, BLOCKED, CANCELLED
BLOCKED            → READY, IN_PROGRESS, NEED_CLARIFICATION, CANCELLED
COMPLETED          → (terminal)
CANCELLED          → (terminal)
```

Terminal states require an explicit admin-only reopen path if ever needed. Transition enforcement lives in `internal/engineering/subtask_service.go`.

### 5.4 History Requirement

Every status change must insert a row in `engineering_subtask_status_history` with `from_status`, `to_status`, `changed_by`, `changed_at`, and optional `reason`. This table is the authoritative timeline for engineering execution.

### 5.5 Relationship to `metadata.workflowStatus`

The new subtask statuses are the source of truth. `metadata.workflowStatus` is a derived compatibility mirror updated by `EngineeringTaskStatusAggregator` after each subtask change. It must never be manually authored for engineering-enabled tasks.

---

## 6. Parent Task Status Aggregation Design

### 6.1 Aggregator Ownership

**File:** `internal/engineering/aggregator.go`  
**Type:** `EngineeringTaskStatusAggregator`

This service is called after every subtask status change. It is the **only** component allowed to update `team_tasks.status` for engineering-enabled tasks.

### 6.2 Engineering-Enabled Detection

```sql
EXISTS (SELECT 1 FROM engineering_subtask WHERE parent_task_id = $1)
```

If false: aggregator is never called, existing task behavior is unchanged.

### 6.3 Aggregation Algorithm

```
1. Load all engineering_subtask rows for parent_task_id
2. Count by status
3. Determine parent team_tasks.status using precedence rules
4. Compute progress_percent via ProgressService
5. Derive metadata.workflowStatus mirror
6. Append workflowStatusHistory entry if mirror stage changed (AppendWorkflowHistory)
7. UPDATE team_tasks atomically (status, progress_percent, progress_step, metadata)
8. INSERT engineering_progress_snapshot
```

### 6.4 Parent Status Precedence Rules

Applied in order — first matching rule wins:

| Priority | Condition | Parent `team_tasks.status` |
|---|---|---|
| 1 | All subtasks `CANCELLED` | `cancelled` |
| 2 | All subtasks `COMPLETED` | `completed` |
| 3 | Any subtask `BLOCKED` | `blocked` |
| 4 | Any subtask `IN_REVIEW` or `QA_TESTING` | `in_review` |
| 5 | Any subtask `IN_PROGRESS` | `in_progress` |
| 6 | Any subtask `READY` or `NEED_CLARIFICATION` | `pending` |
| 7 | All subtasks `DRAFT` | `pending` |
| 8 | Default | `pending` |

### 6.5 `metadata.workflowStatus` Mirror Mapping

| Aggregate Condition | Mirror `metadata.workflowStatus` |
|---|---|
| All `DRAFT` | `DRAFT` |
| Any `NEED_CLARIFICATION` early | `WAITING_PM_ANALYSIS` |
| Architecture `IN_PROGRESS` | `ARCHITECTURE_PLANNING` |
| Architecture `COMPLETED`, implementation not started | `ARCHITECTURE_READY` |
| Implementation `IN_PROGRESS` | `IN_DEV` |
| Review `IN_REVIEW` | `IN_REVIEW` |
| Review `COMPLETED`, QA active | `READY_TO_MERGE` |
| All `COMPLETED` | `COMPLETED` |
| All `CANCELLED` | `CANCELLED` |
| Any `BLOCKED` | nearest `BLOCKED_*` variant |

### 6.6 Progress Calculation

Cancelled subtasks are excluded from the denominator.

| Status | Weight |
|---|---|
| `DRAFT` | 0% |
| `NEED_CLARIFICATION` | 5% |
| `READY` | 10% |
| `IN_PROGRESS` | 50% |
| `IN_REVIEW` | 75% |
| `QA_TESTING` | 90% |
| `BLOCKED` | 50% (retain) |
| `COMPLETED` | 100% |
| `CANCELLED` | excluded |

### 6.7 Atomicity

All five steps (UPDATE subtask, INSERT history, aggregate, UPDATE team_tasks, INSERT snapshot) must execute in a single database transaction. If any step fails, the entire transaction rolls back.

### 6.8 Go Interface Sketch

```go
// internal/engineering/aggregator.go

type AggregateResult struct {
    ParentStatus    string
    WorkflowStatus  string
    ProgressPercent int
    ProgressStep    string
}

type EngineeringTaskStatusAggregator interface {
    Aggregate(ctx context.Context, parentTaskID uuid.UUID) (*AggregateResult, error)
}
```

---

## 7. Internal Service / Module Design

### 7.1 Package Layout

```
internal/engineering/
├── types.go                  -- shared types, constants, enums
├── errors.go                 -- domain errors
├── permissions.go            -- agent permission matrix + CheckPermission()
├── status_rules.go           -- transition validation
├── aggregator.go             -- EngineeringTaskStatusAggregator
├── subtask_service.go        -- subtask CRUD + status transitions + gate advancement
├── document_service.go       -- markdown document CRUD
├── comment_service.go        -- engineering comments
├── repo_link_service.go      -- repo/branch/PR links
├── agent_activity_service.go -- activity stream
├── progress_service.go       -- progress calculation
├── kanban_query_service.go   -- kanban board queries
├── template_service.go       -- default subtask templates
└── store.go                  -- persistence interface + adapters

internal/tools/
└── engineering_workflow_tool.go  -- new agent-facing tool (Approach A)
```

### 7.2 `subtask_service.go`

```go
type SubtaskService interface {
    CreateSubtask(ctx context.Context, input CreateSubtaskInput) (*EngineeringSubtask, error)
    UpdateSubtask(ctx context.Context, input UpdateSubtaskInput) (*EngineeringSubtask, error)
    ChangeStatus(ctx context.Context, input ChangeStatusInput) (*EngineeringSubtask, error)
    ListByParentTask(ctx context.Context, parentTaskID uuid.UUID) ([]EngineeringSubtask, error)
    GetSubtask(ctx context.Context, subtaskID uuid.UUID) (*EngineeringSubtask, error)
    DeleteSubtask(ctx context.Context, subtaskID uuid.UUID) error
}
```

Responsibilities: validate transitions via `status_rules.go`, enforce permissions via `permissions.go`, write history, invoke aggregator, log activity.

### 7.3 `document_service.go`

```go
type DocumentService interface {
    UpsertDocument(ctx context.Context, input UpsertDocumentInput) (*EngineeringDocument, error)
    GetDocument(ctx context.Context, parentTaskID uuid.UUID, docType string) (*EngineeringDocument, error)
    ListDocuments(ctx context.Context, parentTaskID uuid.UUID) ([]EngineeringDocument, error)
}
```

One active document per `(parent_task_id, doc_type)`. Version increments on every update.

### 7.4 `comment_service.go`

```go
type CommentService interface {
    AddComment(ctx context.Context, input AddCommentInput) (*EngineeringComment, error)
    ListComments(ctx context.Context, parentTaskID uuid.UUID) ([]EngineeringComment, error)
    ListSubtaskComments(ctx context.Context, subtaskID uuid.UUID) ([]EngineeringComment, error)
}
```

Engineering comments are separate from generic `TaskCommentStore` comments and do not affect non-engineering tasks.

### 7.5 `repo_link_service.go`

```go
type RepoLinkService interface {
    AddRepoLink(ctx context.Context, input AddRepoLinkInput) (*EngineeringRepoLink, error)
    UpdateRepoLink(ctx context.Context, input UpdateRepoLinkInput) (*EngineeringRepoLink, error)
    ListRepoLinks(ctx context.Context, parentTaskID uuid.UUID) ([]EngineeringRepoLink, error)
    DeleteRepoLink(ctx context.Context, repoLinkID uuid.UUID) error
}
```

### 7.6 `agent_activity_service.go`

```go
type AgentActivityService interface {
    Record(ctx context.Context, input RecordActivityInput) error
    ListByParentTask(ctx context.Context, parentTaskID uuid.UUID, limit int) ([]EngineeringActivity, error)
}
```

### 7.7 `progress_service.go`

```go
type ProgressService interface {
    Calculate(subtasks []EngineeringSubtask) ProgressResult
}

type ProgressResult struct {
    Percent int
    Step    string
}
```

Cancelled subtasks excluded from denominator. Called by aggregator on every run.

### 7.8 `kanban_query_service.go`

```go
type KanbanFilter struct {
    TeamID      *uuid.UUID
    TenantID    *uuid.UUID
    Status      []string
    SubtaskType []string
    OwnerID     *uuid.UUID
    SearchText  string
    OnlyBlocked bool
    HasPR       bool
    Limit       int
    Offset      int
}

type KanbanQueryService interface {
    QueryBoard(ctx context.Context, filter KanbanFilter) ([]EngineeringSubtaskCard, error)
}
```

Returns compact card DTOs for efficient board rendering.

### 7.9 `template_service.go`

Default subtask templates by task type:

| Task Type | Default Subtasks (in sort_order) |
|---|---|
| `fullstack` | pm_analysis, architecture, backend_implementation, frontend_implementation, code_review, qa_testing, deploy |
| `backend` | pm_analysis, architecture, backend_implementation, code_review, qa_testing |
| `frontend` | pm_analysis, architecture, frontend_implementation, code_review, qa_testing |
| `general` | pm_analysis, implementation, code_review |

All subtasks start as `DRAFT`. The first subtask (`pm_analysis`) is immediately set to `READY` on workflow initialization so the PM agent can begin work.

### 7.10 `permissions.go`

```go
type AgentPermission struct {
    AllowedSubtaskTypes []string
    AllowedToStatuses   []string
    CanEditDocTypes     []string
    CanAddRepoLinks     bool
    CanResolveBlocked   bool
}

var AgentPermissions = map[string]AgentPermission{
    "pm":        { AllowedSubtaskTypes: []string{"planning"}, AllowedToStatuses: []string{"DRAFT","NEED_CLARIFICATION","READY","CANCELLED"}, ... },
    "architect": { AllowedSubtaskTypes: []string{"architecture"}, AllowedToStatuses: []string{"DRAFT","READY","IN_PROGRESS","IN_REVIEW","COMPLETED","BLOCKED"}, ... },
    "developer": { AllowedSubtaskTypes: []string{"implementation"}, AllowedToStatuses: []string{"READY","IN_PROGRESS","IN_REVIEW","BLOCKED","NEED_CLARIFICATION"}, ... },
    "reviewer":  { AllowedSubtaskTypes: []string{"review"}, AllowedToStatuses: []string{"IN_REVIEW","QA_TESTING","BLOCKED","COMPLETED"}, ... },
    "qa":        { AllowedSubtaskTypes: []string{"qa"}, AllowedToStatuses: []string{"QA_TESTING","BLOCKED","COMPLETED","NEED_CLARIFICATION"}, ... },
    "admin":     { /* all */ },
}
```

Enforcement happens in `subtask_service.go` before any mutation. Unauthorized transitions return a typed error from `errors.go`.

---

## 8. API Design

### 8.1 HTTP Module Location

Create: `internal/http/engineering.go`

Routes mounted under:
- `/v1/engineering/` — global board/query routes
- `/v1/tasks/:taskId/engineering/` — task-scoped routes

Use existing auth middleware pattern from `internal/http/auth.go`.

### 8.2 Global Routes

| Method | Route | Purpose |
|---|---|---|
| `GET` | `/v1/engineering/board` | Global engineering kanban query |
| `GET` | `/v1/engineering/subtasks` | Filtered subtask list |
| `GET` | `/v1/engineering/activity` | Global activity feed |

### 8.3 Task-Scoped Routes

| Method | Route | Purpose |
|---|---|---|
| `GET` | `/v1/tasks/:taskId/engineering` | Aggregate engineering detail payload |
| `GET` | `/v1/tasks/:taskId/engineering/subtasks` | List subtasks |
| `POST` | `/v1/tasks/:taskId/engineering/subtasks` | Create subtask |
| `PATCH` | `/v1/tasks/:taskId/engineering/subtasks/:subtaskId` | Update subtask fields |
| `POST` | `/v1/tasks/:taskId/engineering/subtasks/:subtaskId/status` | Change subtask status |
| `DELETE` | `/v1/tasks/:taskId/engineering/subtasks/:subtaskId` | Delete subtask |
| `GET` | `/v1/tasks/:taskId/engineering/documents` | List documents |
| `POST` | `/v1/tasks/:taskId/engineering/documents` | Create/upsert document |
| `PATCH` | `/v1/tasks/:taskId/engineering/documents/:documentId` | Update document |
| `GET` | `/v1/tasks/:taskId/engineering/comments` | List engineering comments |
| `POST` | `/v1/tasks/:taskId/engineering/comments` | Add engineering comment |
| `GET` | `/v1/tasks/:taskId/engineering/repo-links` | List repo links |
| `POST` | `/v1/tasks/:taskId/engineering/repo-links` | Create repo link |
| `PATCH` | `/v1/tasks/:taskId/engineering/repo-links/:repoLinkId` | Update repo link |
| `DELETE` | `/v1/tasks/:taskId/engineering/repo-links/:repoLinkId` | Delete repo link |
| `GET` | `/v1/tasks/:taskId/engineering/progress` | Current progress + snapshots |
| `POST` | `/v1/tasks/:taskId/engineering/init` | Initialize engineering workflow (create default subtasks) |

### 8.4 Example DTOs

Subtask response:
```json
{
  "id": "uuid",
  "parentTaskId": "uuid",
  "subtaskType": "implementation",
  "title": "Implement API handlers",
  "status": "IN_PROGRESS",
  "ownerAgentId": "uuid",
  "sortOrder": 20,
  "blockedReason": null,
  "createdAt": "2026-05-17T17:00:00Z",
  "updatedAt": "2026-05-17T17:20:00Z"
}
```

Aggregate task engineering payload:
```json
{
  "parentTaskId": "uuid",
  "parentStatus": "in_review",
  "workflowStatus": "IN_REVIEW",
  "progressPercent": 78,
  "progressStep": "Code review and QA",
  "subtasks": [],
  "documents": [],
  "repoLinks": [],
  "comments": [],
  "activity": []
}
```

Kanban board query params:
```
GET /v1/engineering/board?teamId=&status=IN_PROGRESS,IN_REVIEW&subtaskType=implementation&onlyBlocked=false&hasPr=true&search=auth&limit=50&offset=0
```

### 8.5 Authorization Pattern

1. Authenticate via existing middleware
2. Verify caller has access to the parent `team_tasks` row (team membership or tenant admin)
3. Invoke engineering service
4. Service enforces agent-type permission rules

Authorization for engineering data is always bounded by access to the underlying parent task. No engineering route bypasses team/tenant scoping.

### 8.6 Server-Side Validation

- `taskId` exists and is accessible to caller
- `subtaskId` belongs to `taskId`
- status transitions are valid per `status_rules.go`
- `doc_type` is a known value
- repo link fields are internally consistent (`link_type` matches populated fields)
- agent type is authorized for the requested mutation

### 8.7 Realtime Strategy

First version reuses existing parent task WebSocket events:
- subtask changes trigger parent task update
- board/detail refetches via existing `useBoardTasks` debounced fetch-one

Future optimization: add engineering-specific WS events (`engineering.subtask.updated`, `engineering.document.updated`) when needed.

---

## 9. Frontend UI Design

### 9.1 New Engineering Page

**Location:** `ui/web/src/pages/engineering/`

**Route:** `/engineering`

**Key components:**

| Component | File | Purpose |
|---|---|---|
| `EngineeringKanbanPage` | `engineering-kanban-page.tsx` | Page shell, filters, data loading |
| `EngineeringKanbanBoard` | `engineering-kanban-board.tsx` | Board layout, column rendering |
| `EngineeringKanbanColumn` | `engineering-kanban-column.tsx` | Single status column |
| `EngineeringSubtaskCard` | `engineering-subtask-card.tsx` | Compact subtask card |
| `EngineeringBoardToolbar` | `engineering-board-toolbar.tsx` | Filters, search, view controls |

### 9.2 Board Columns

Columns map to engineering subtask statuses in display order:

```
DRAFT | NEED_CLARIFICATION | READY | IN_PROGRESS | IN_REVIEW | QA_TESTING | BLOCKED | COMPLETED | CANCELLED
```

Column layout reuses the same pattern as `ui/web/src/pages/teams/board/kanban-column.tsx`:
- fixed width `280px`
- vertical scroll
- horizontal board scroll with `overflow-x-auto`
- count badge per column

### 9.3 `EngineeringSubtaskCard` Content

Each card shows:
- subtask title
- parent task identifier (e.g. `TSK-42`)
- parent task subject (truncated)
- subtask type badge
- status badge
- owner emoji + name (if assigned)
- PR indicator icon (if repo link with `link_type=pr` exists)
- blocked reason snippet (if `BLOCKED`)
- last updated time

Card design follows the same density as `KanbanCard` in `ui/web/src/pages/teams/board/kanban-card.tsx`.

### 9.4 Filters

```tsx
type EngineeringBoardFilter = {
  teamId?: string;
  status?: string[];
  subtaskType?: string[];
  ownerId?: string;
  searchText?: string;
  onlyBlocked?: boolean;
  hasPR?: boolean;
};
```

### 9.5 Task Detail Integration

Extend `TaskDetailDialog` in `ui/web/src/pages/teams/task-sections/task-detail-dialog.tsx`.

Add a new tab: **Engineering** — visible only when `isEngineeringEnabled` is true (detected from API response or subtask existence).

**`EngineeringWorkflowSection` content:**
- progress bar with percent + step label
- subtask list with inline status badges
- document summary (list of available doc types with view buttons)
- repo links panel
- engineering comments
- recent agent activity feed

### 9.6 `isEngineeringEnabled` Detection

```tsx
// Derived from aggregate detail payload
const isEngineeringEnabled = detail?.subtasks?.length > 0;
```

The Engineering tab is hidden for non-engineering tasks — no UI change for existing generic tasks.

### 9.7 Mobile Considerations

Follow existing project mobile rules:
- use `h-dvh` not `h-screen`
- all inputs use `text-base md:text-sm`
- Engineering tab content uses collapsible panels to avoid deep nested scroll
- Markdown modal is full-screen on mobile (`max-sm:inset-0`)

### 9.8 TypeScript Types

```ts
// ui/web/src/types/engineering.ts

export type EngineeringSubtask = {
  id: string;
  parentTaskId: string;
  subtaskType: string;
  title: string;
  description?: string;
  status: EngineeringSubtaskStatus;
  ownerAgentId?: string;
  sortOrder: number;
  blockedReason?: string;
  startedAt?: string;
  completedAt?: string;
  createdAt: string;
  updatedAt: string;
};

export type EngineeringSubtaskStatus =
  | "DRAFT" | "NEED_CLARIFICATION" | "READY"
  | "IN_PROGRESS" | "IN_REVIEW" | "QA_TESTING"
  | "BLOCKED" | "COMPLETED" | "CANCELLED";

export type EngineeringDocument = {
  id: string;
  parentTaskId: string;
  docType: string;
  title: string;
  contentMarkdown: string;
  version: number;
  updatedAt: string;
};

export type EngineeringRepoLink = {
  id: string;
  parentTaskId: string;
  repoUrl: string;
  repoName?: string;
  branchName?: string;
  pullRequestUrl?: string;
  pullRequestNumber?: string;
  linkType: "repo" | "branch" | "pr" | "commit";
  isPrimary: boolean;
};
```

---

## 10. Markdown Modal Design

### 10.1 Component

**File:** `ui/web/src/pages/engineering/engineering-markdown-modal.tsx`

**Component:** `EngineeringMarkdownModal`

Uses Radix Dialog. Full-screen on mobile, large centered modal on desktop — same pattern as existing `ui/dialog.tsx`.

### 10.2 Props

```tsx
interface EngineeringMarkdownModalProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  parentTaskId: string;
  documents: EngineeringDocument[];
  onSave?: (docType: string, content: string) => Promise<void>;
  readOnly?: boolean;
}
```

### 10.3 Tab Model

Tabs are rendered dynamically from available active documents. Each tab corresponds to one `doc_type`:

| Tab Label | `doc_type` |
|---|---|
| Architecture | `architecture_plan` |
| Coding Plan | `coding_plan` |
| Review Notes | `review_notes` |
| QA Report | `qa_report` |
| Rollout Plan | `rollout_plan` |
| Retrospective | `retrospective` |

Tabs with no document show an empty state with a "Create" button.

### 10.4 View / Edit Mode

- Default: view mode (rendered markdown)
- Edit mode: raw textarea with save/cancel buttons
- Version number shown in footer: `v3 · last updated 2026-05-17`
- Save triggers `PATCH /v1/tasks/:taskId/engineering/documents/:documentId`

### 10.5 Markdown Renderer

Must reuse the project's existing markdown renderer — do not add a new rendering stack. Locate the existing renderer via:

```bash
grep -r "markdown\|remark\|react-markdown" ui/web/src --include="*.tsx" --include="*.ts" -l
```

Use whatever component/utility is already in use for consistency.

### 10.6 Trigger Points

The modal can be opened from:
- "View Architecture Plan" button in Engineering tab of `TaskDetailDialog`
- "View Coding Plan" button
- "View QA Report" button
- Any document card in the Engineering section

---

## 11. Agent Integration Design

### 11.1 Overview: Approach A — Dedicated `engineering_workflow` Tool

Agents interact with the engineering workflow exclusively through a new tool: `engineering_workflow`. This tool is separate from the existing `team_tasks` tool. The `team_tasks` tool remains unchanged and continues to handle generic task operations.

The `engineering_workflow` tool is the **only** agent entry point into the engineering layer. It is registered only for agents that have `agent_type` set in `agents.other_config`. Agents without `agent_type` do not see the tool.

```
GoClaw Agent
    │  uses engineering_workflow tool
    ▼
internal/tools/engineering_workflow_tool.go
    │  resolves agent_type from agents.other_config
    │  calls permissions.CheckPermission()
    ▼
internal/engineering/ services
    │  SubtaskService, DocumentService, CommentService, RepoLinkService
    ▼
EngineeringTaskStatusAggregator
    │  sole writer of team_tasks.status for engineering tasks
    ▼
team_tasks.status updated atomically
```

### 11.2 Tool Actions

**File:** `internal/tools/engineering_workflow_tool.go`
**Tool name (LLM-facing):** `engineering_workflow`

| Action | Who can call | What it does |
|---|---|---|
| `get_context` | all agent types | Read current subtask state, documents, comments for a parent task. Used by agent to orient itself when dispatched. |
| `update_subtask_status` | role-scoped | Transition own subtask to a new status. Agent type determines allowed subtasks and target statuses. |
| `write_document` | role-scoped | Upsert a markdown document. `doc_type` must be in agent's allowed list. Content is full markdown string. |
| `add_comment` | all agent types | Add an engineering comment with `comment_type` (`AGENT_NOTE`, `CLARIFICATION`, `DECISION`, etc.). |
| `add_repo_link` | `developer`, `admin` | Save a repo/branch/PR/commit link against a coding subtask. |
| `request_clarification` | all agent types | Shorthand: sets own subtask to `NEED_CLARIFICATION` and adds a `CLARIFICATION` comment in one atomic call. |

**What the tool does NOT expose:**
- No action to set `team_tasks.status` directly
- No action to complete another agent's subtask
- No action to approve a human gate
- No `complete_parent_task` action of any kind

### 11.3 Agent Type Resolution

`agent_type` is stored in `agents.other_config` JSONB, key `"agent_type"`. This follows the existing pattern used for `tts_voice_id`, `v3_pipeline_enabled`, etc.

```go
// Resolution in engineering_workflow_tool.go
agentID := store.AgentIDFromCtx(ctx)
agent, _ := store.GetAgent(ctx, agentID)
agentType, _ := agent.OtherConfig["agent_type"].(string)
// fallback: "admin" if not set (safe for existing agents not yet configured)
```

| `agent_type` value | Role in workflow | Allowed subtask types |
|---|---|---|
| `pm` | PM Agent | `pm_analysis`, `planning` |
| `architect` | Architecture Agent | `architecture` |
| `developer` | Coding Agent | `implementation`, `backend_implementation`, `frontend_implementation` |
| `reviewer` | Review Agent | `review`, `code_review` |
| `qa` | QA Agent | `qa`, `qa_testing` |
| `admin` | System / admin | all |

### 11.4 Permission Matrix

**File:** `internal/engineering/permissions.go`

```go
type AgentPermission struct {
    AllowedSubtaskTypes []string
    AllowedToStatuses   []string
    CanEditDocTypes     []string
    CanAddRepoLinks     bool
    CanResolveBlocked   bool
}

var AgentPermissions = map[string]AgentPermission{
    "pm": {
        AllowedSubtaskTypes: []string{"pm_analysis", "planning"},
        AllowedToStatuses:   []string{"DRAFT", "NEED_CLARIFICATION", "IN_PROGRESS", "BLOCKED", "CANCELLED"},
        CanEditDocTypes:     []string{"pm_analysis", "full_description"},
        CanAddRepoLinks:     false,
        CanResolveBlocked:   false,
    },
    "architect": {
        AllowedSubtaskTypes: []string{"architecture"},
        AllowedToStatuses:   []string{"DRAFT", "READY", "IN_PROGRESS", "NEED_CLARIFICATION", "BLOCKED", "CANCELLED"},
        CanEditDocTypes:     []string{"architecture_plan", "architecture_package"},
        CanAddRepoLinks:     false,
        CanResolveBlocked:   true,
    },
    "developer": {
        AllowedSubtaskTypes: []string{"implementation", "backend_implementation", "frontend_implementation"},
        AllowedToStatuses:   []string{"READY", "IN_PROGRESS", "IN_REVIEW", "BLOCKED", "NEED_CLARIFICATION", "CANCELLED"},
        CanEditDocTypes:     []string{"coding_plan", "implementation_result"},
        CanAddRepoLinks:     true,
        CanResolveBlocked:   true,
    },
    "reviewer": {
        AllowedSubtaskTypes: []string{"review", "code_review"},
        AllowedToStatuses:   []string{"IN_REVIEW", "BLOCKED", "CANCELLED"},
        CanEditDocTypes:     []string{"review_notes", "review_result"},
        CanAddRepoLinks:     false,
        CanResolveBlocked:   true,
    },
    "qa": {
        AllowedSubtaskTypes: []string{"qa", "qa_testing"},
        AllowedToStatuses:   []string{"QA_TESTING", "IN_PROGRESS", "BLOCKED", "NEED_CLARIFICATION", "CANCELLED"},
        CanEditDocTypes:     []string{"qa_report", "qa_result"},
        CanAddRepoLinks:     false,
        CanResolveBlocked:   true,
    },
    "admin": { /* all permissions */ },
}
```

Enforcement happens in `subtask_service.go` before any mutation. Unauthorized transitions return a typed error from `errors.go`.

**Note on COMPLETED transitions:** Agents cannot directly set their own subtask to `COMPLETED`. `COMPLETED` is a human-gate-only transition — it is set by the human via the UI approval buttons (HTTP endpoint with `changed_by_type=USER`). This enforces all 7 human-in-the-loop gates.

### 11.5 Human Gate Enforcement

Human approval gates are enforced through the subtask status model. Agents cannot advance another agent's subtask or trigger gate advancement.

| Gate | Human UI action | System effect |
|---|---|---|
| Gate 2: PM approval | "Approve PM Scope" button | `pm_analysis` subtask → `COMPLETED` (USER actor). Architecture subtask → `READY` in same tx. |
| Gate 3: Architecture approval | "Approve Architecture" button | `architecture` subtask → `COMPLETED` (USER). Coding subtask → `READY`. |
| Gate 4: Coding plan approval | "Move to Review" button | Coding subtask → `IN_REVIEW`. Review subtask → `READY`. |
| Gate 5: Code review approval | "Approve Review" button | `code_review` subtask → `COMPLETED` (USER). QA subtask → `READY`. |
| Gate 6: QA pass | "Pass QA" button | `qa_testing` subtask → `COMPLETED` (USER). Aggregator runs → if all required COMPLETED, parent → `completed`. |

**Gate advancement logic** lives in `SubtaskService.ChangeStatus()`: when a subtask transitions to `COMPLETED` with `changed_by_type=USER`, the service checks for the next `DRAFT` subtask in `sort_order` sequence with no incomplete blockers and transitions it to `READY` in the same transaction.

**`changed_by_type`** in `engineering_subtask_status_history` records the actor:
- `USER` — human via HTTP API
- `PM_AGENT`, `ARCHITECTURE_AGENT`, `CODING_AGENT`, `REVIEW_AGENT`, `QA_AGENT` — agent via `engineering_workflow` tool
- `SYSTEM_AGGREGATOR` — internal aggregation logic

### 11.6 System Prompt Injection

When an agent with `agent_type` set is dispatched to an engineering-enabled task, the system prompt gains an **Engineering Role** section. This injection is wired in `internal/agent/resolver_helpers.go` via an `EngineeringRoleInjector`.

**Injection conditions:**
1. Agent has `agent_type` in `other_config`
2. Dispatched task is engineering-enabled (`IsEngineeringEnabled` returns true)
3. Agent has an assigned subtask (by `owner_agent_id` or `subtask_type` match)

**Example injected section (architect agent):**
```
## Your Engineering Role
You are acting as: ARCHITECT
Your assigned subtask: Architecture Design (READY)
Parent task: TSK-100 — Add markdown modal viewer

You may use the engineering_workflow tool to:
- get_context: read the full task context and PM Analysis document
- write_document: create or update the ARCHITECTURE_PACKAGE document (doc_type: architecture_package)
- update_subtask_status: move your subtask to IN_PROGRESS, NEED_CLARIFICATION, or BLOCKED
- add_comment: leave technical decision notes (comment_type: AGENT_NOTE or DECISION)
- request_clarification: ask for clarification (sets subtask to NEED_CLARIFICATION)

You may NOT:
- Complete your subtask directly (human approval required)
- Update other agents' subtasks
- Set the parent task status directly
When your work is ready for human review, set status to IN_PROGRESS and write your document.
The human will review and approve, which advances the workflow.
```

### 11.7 Tool Registration

The `engineering_workflow` tool is registered in `internal/gateway/gateway_tools_wiring.go` alongside `NewTeamTasksTool`. Registration is conditional:

```go
// Only register for agents with agent_type set
if agentType, ok := agent.OtherConfig["agent_type"].(string); ok && agentType != "" {
    registry.Register(NewEngineeringWorkflowTool(engineeringServices, agentType))
}
```

Agents without `agent_type` do not see the tool — no noise for non-engineering agents.

### 11.8 Invariants

These must hold regardless of agent type:

- No agent may directly set `team_tasks.status` for engineering-enabled tasks — only the aggregator may
- No agent may mark a parent task `completed` directly
- No agent may set a subtask to `COMPLETED` — only `USER` actor via HTTP can do this
- No agent may advance another agent's subtask to `READY`
- Terminal states (`COMPLETED`, `CANCELLED`) for gate-protected subtasks require `changed_by_type=USER`
- Non-engineering tasks are never affected by the `engineering_workflow` tool

### 11.9 Error Handling

```go
// internal/engineering/errors.go
var ErrUnauthorizedTransition = errors.New("agent type not authorized for this status transition")
var ErrInvalidTransition      = errors.New("invalid status transition")
var ErrSubtaskNotFound        = errors.New("engineering subtask not found")
var ErrParentTaskNotFound     = errors.New("parent task not found")
var ErrGateRequiresHuman      = errors.New("this transition requires human approval via the UI")
```

HTTP mappings: `ErrUnauthorizedTransition` → 403, `ErrInvalidTransition` / `ErrGateRequiresHuman` → 422.

---

## 12. Migration from `metadata.workflowStatus`

### 12.1 Goal

Perform a one-time backfill that reads `task.metadata["workflowStatus"]` from existing `team_tasks` rows and creates corresponding `engineering_subtask` records. After migration, `engineering_subtask` is the source of truth. `metadata.workflowStatus` is kept as a compatibility mirror updated by the aggregator.

### 12.2 Migration Scope

Only migrate tasks that meet all of:
- `metadata->>'workflowStatus'` IS NOT NULL
- no existing `engineering_subtask` rows for that `parent_task_id` (idempotency guard)
- task is not in a terminal state that makes migration irrelevant (optional: migrate `COMPLETED`/`CANCELLED` too for history)

Non-engineering tasks (no `workflowStatus` in metadata) are never touched.

### 12.3 Mapping: `workflowStatus` → Initial Subtasks

| Existing `workflowStatus` | Subtasks Created | Initial Status |
|---|---|---|
| `DRAFT` | planning | `DRAFT` |
| `WAITING_PM_ANALYSIS` | planning | `NEED_CLARIFICATION` |
| `READY_FOR_ENGINEERING` | architecture | `READY` |
| `PM_REVIEW` | planning | `IN_PROGRESS` |
| `ARCHITECTURE_PLANNING` | architecture | `IN_PROGRESS` |
| `ARCHITECTURE_READY` | architecture (COMPLETED), implementation | `READY` |
| `CODING_PLAN_READY` | architecture (COMPLETED), implementation | `READY` |
| `IN_DEV` | architecture (COMPLETED), implementation | `IN_PROGRESS` |
| `IN_REVIEW` | architecture (COMPLETED), implementation (COMPLETED), review | `IN_REVIEW` |
| `READY_TO_MERGE` | architecture (COMPLETED), implementation (COMPLETED), review | `QA_TESTING` |
| `MERGED` | architecture (COMPLETED), implementation (COMPLETED), review (COMPLETED) | all `COMPLETED` |
| `DEPLOYED` | all subtasks | `COMPLETED` |
| `COMPLETED` | all subtasks | `COMPLETED` |
| `CANCELLED` | all inferred subtasks | `CANCELLED` |
| `BLOCKED_*` | nearest active subtask | `BLOCKED` |

### 12.4 Migration Execution

Recommended approach:
1. Migration `000062` creates the tables (schema only)
2. A separate one-time upgrade step or startup job runs the backfill
3. Mark migrated tasks: `metadata["engineeringWorkflowMigrated"] = true`
4. Aggregator skips mirror update if `engineeringWorkflowMigrated` is not yet set (safe fallback)

### 12.5 Idempotency

The backfill must be safe to re-run:
- skip tasks where `engineering_subtask` rows already exist for `parent_task_id`
- skip tasks where `metadata["engineeringWorkflowMigrated"] == true`
- log skipped vs migrated counts

### 12.6 History Preservation

`metadata["workflowStatusHistory"]` is preserved as-is in the JSONB field. It continues to be read by `WorkflowTimeline` and `WorkflowStageSummary` in the frontend. The aggregator appends new entries to it going forward, maintaining continuity.

Reconstructing `engineering_subtask_status_history` from old metadata history is best-effort and optional in the first implementation — current state migration is sufficient.

### 12.7 Rollback

If migration needs to be rolled back:
- delete `engineering_subtask` rows for migrated tasks
- remove `metadata["engineeringWorkflowMigrated"]` marker
- existing `metadata.workflowStatus` behavior resumes unchanged

---

## 13. Backward Compatibility Plan

### 13.1 Core Principle

The engineering extension is purely additive. Non-engineering tasks must continue to work exactly as before — same board, same status behavior, same comments/attachments/timeline.

### 13.2 Engineering-Enabled Detection

Single canonical check used everywhere:

```go
// backend
func IsEngineeringEnabled(ctx context.Context, db DB, parentTaskID uuid.UUID) (bool, error) {
    var exists bool
    err := db.QueryRowContext(ctx,
        "SELECT EXISTS(SELECT 1 FROM engineering_subtask WHERE parent_task_id = $1)",
        parentTaskID,
    ).Scan(&exists)
    return exists, err
}
```

```tsx
// frontend
const isEngineeringEnabled = (detail?.subtasks?.length ?? 0) > 0;
```

### 13.3 Aggregator Guard

The aggregator checks `IsEngineeringEnabled` before running. For non-engineering tasks:
- aggregator is never called
- `team_tasks.status` is updated by existing `TaskStore` methods as before
- `metadata.workflowStatus` is not touched by the aggregator

### 13.4 `metadata.workflowStatus` Mirror

For engineering-enabled tasks, the aggregator always updates `metadata.workflowStatus` after each subtask change. This ensures:
- `WorkflowTimeline` in `workflow-timeline.tsx` continues to render correctly
- `WorkflowStageSummary` continues to show current stage
- No frontend code needs to change to benefit from the new subtask model

### 13.5 API Compatibility

All existing task endpoints remain unchanged:
- `GET /v1/tasks/:taskId` — unchanged
- `PATCH /v1/tasks/:taskId` — unchanged (but for engineering tasks, direct `status` writes are blocked by aggregator guard)
- Existing board queries — unchanged

Engineering routes are additive under `/v1/engineering/` and `/v1/tasks/:taskId/engineering/`.

### 13.6 Frontend Compatibility

- Existing team board at `/teams/:teamId` — unchanged
- `TaskDetailDialog` — Engineering tab added conditionally, existing tabs unchanged
- `WorkflowTimeline` / `WorkflowStageSummary` — continue reading from `metadata`, no changes needed
- New `/engineering` route is additive

### 13.7 SQLite / Desktop Edition

The desktop edition uses SQLite. All new tables must be added to:
- `internal/store/sqlitestore/schema.sql` (full schema for fresh DBs)
- `schema.go` migrations map (incremental patch)
- `SchemaVersion` constant bumped

Desktop edition does not need to support the full engineering workflow in v1 if feature-gating is applied via `edition.Current()`. The tables must exist to avoid startup crashes, but engineering API routes can return `ErrNotSupported` on Lite edition if desired.

---

## 14. Risk Analysis

### 14.1 Schema Risk

**Risk:** Seven new tables increase migration complexity.

**Mitigation:**
- Keep schema minimal — only necessary columns and indexes
- Provide matching SQLite updates
- Test upgrade/downgrade paths
- `ON DELETE CASCADE` ensures no orphaned rows

### 14.2 Parent/Child Status Drift

**Risk:** `team_tasks.status` diverges from subtask states if aggregator is bypassed.

**Mitigation:**
- Only `EngineeringTaskStatusAggregator` updates parent status for engineering tasks
- Aggregation runs in same transaction as subtask mutation
- Unit-test all precedence rules and edge cases
- Add a periodic reconciliation job as a safety net (Phase 9)

### 14.3 Backward Compatibility Drift

**Risk:** Old `metadata` readers display stale or inconsistent workflow stage.

**Mitigation:**
- Aggregator always updates `metadata.workflowStatus` and appends `workflowStatusHistory`
- Existing frontend timeline readers continue to work unchanged
- Mirror update is part of the atomic transaction

### 14.4 SQLite Divergence

**Risk:** PostgreSQL and SQLite implementations behave differently.

**Mitigation:**
- Keep enum validation in service layer (not DB constraints)
- Keep JSON usage simple
- Run both DB paths in integration tests
- Align schema semantics closely between PG and SQLite

### 14.5 Overreach Into Non-Engineering Tasks

**Risk:** Generic tasks accidentally enter engineering logic.

**Mitigation:**
- Explicit `IsEngineeringEnabled` check before any engineering operation
- Engineering routes scoped under separate URL prefix
- Aggregator guard prevents non-engineering tasks from being affected

### 14.6 Permission Bugs

**Risk:** Unauthorized agents mutate restricted subtasks.

**Mitigation:**
- Enforce rules in `subtask_service.go` (backend authoritative)
- Comprehensive transition/authorization unit tests
- Frontend gating is convenience only

### 14.7 Migration Misclassification

**Risk:** Tasks with metadata workflow stages but not truly engineering-related are migrated incorrectly.

**Mitigation:**
- Conservative selection criteria
- Idempotent migration with dry-run/reporting mode
- Manual override list if needed
- Migration marker prevents double-processing

### 14.8 UI Complexity

**Risk:** `TaskDetailDialog` becomes overloaded.

**Mitigation:**
- Engineering content isolated in its own tab
- Heavy markdown content in separate `EngineeringMarkdownModal`
- Collapsible panels for secondary content
- Engineering tab hidden for non-engineering tasks

### 14.9 Transaction Size

**Risk:** Large atomic transactions (subtask + history + aggregate + parent update + snapshot) may cause lock contention under high concurrency.

**Mitigation:**
- Engineering subtask mutations are user-initiated, not high-frequency automated events
- Snapshot writes can be deferred to async if needed
- Monitor query times in production

---

## 15. Implementation Task Breakdown

### Phase 1: DB Migrations + Store Interfaces

**Estimated scope:** 2-3 days

Tasks:
- [ ] Create `migrations/000062_engineering_workflow.up.sql` with all 7 tables
- [ ] Create `migrations/000062_engineering_workflow.down.sql`
- [ ] Update `internal/upgrade/version.go`: `RequiredSchemaVersion = 62`
- [ ] Update `internal/store/sqlitestore/schema.sql` with all 7 tables (SQLite-compatible DDL)
- [ ] Add incremental patch in `internal/store/sqlitestore/schema.go` migrations map
- [ ] Bump `SchemaVersion` constant in SQLite store
- [ ] Define persistence interface in `internal/engineering/store.go`
- [ ] Implement PostgreSQL adapter in `internal/engineering/store_pg.go`
- [ ] Implement SQLite adapter in `internal/engineering/store_sqlite.go`

### Phase 2: Internal Services

**Estimated scope:** 3-4 days

Tasks:
- [ ] `internal/engineering/types.go` — all constants, enums, structs
- [ ] `internal/engineering/errors.go` — domain errors
- [ ] `internal/engineering/status_rules.go` — transition validation map + `ValidateTransition()`
- [ ] `internal/engineering/permissions.go` — agent permission matrix + `CheckPermission()`
- [ ] `internal/engineering/progress_service.go` — `Calculate()` with weight table
- [ ] `internal/engineering/aggregator.go` — `EngineeringTaskStatusAggregator` implementation
- [ ] `internal/engineering/subtask_service.go` — full CRUD + `ChangeStatus()` + aggregator call
- [ ] `internal/engineering/document_service.go` — upsert + list + version increment
- [ ] `internal/engineering/comment_service.go` — add + list
- [ ] `internal/engineering/repo_link_service.go` — CRUD
- [ ] `internal/engineering/agent_activity_service.go` — record + list
- [ ] `internal/engineering/kanban_query_service.go` — filtered board query
- [ ] `internal/engineering/template_service.go` — default subtask generation
- [ ] Unit tests for aggregation precedence rules (all edge cases)
- [ ] Unit tests for status transition validation
- [ ] Unit tests for permission enforcement

### Phase 3: HTTP API Handlers

**Estimated scope:** 2-3 days

Tasks:
- [ ] `internal/http/engineering.go` — handler struct + route registration
- [ ] Implement all task-scoped routes (`/v1/tasks/:taskId/engineering/...`)
- [ ] Implement global board routes (`/v1/engineering/...`)
- [ ] Wire auth middleware (reuse existing pattern from `internal/http/auth.go`)
- [ ] Request validation and error mapping
- [ ] Integration tests for key routes (auth, task scoping, status change flow)

### Phase 4: Frontend Engineering Kanban Page

**Estimated scope:** 2-3 days

Tasks:
- [ ] `ui/web/src/types/engineering.ts` — TypeScript types
- [ ] `ui/web/src/api/engineering.ts` — API client functions
- [ ] `ui/web/src/pages/engineering/engineering-subtask-card.tsx`
- [ ] `ui/web/src/pages/engineering/engineering-kanban-column.tsx`
- [ ] `ui/web/src/pages/engineering/engineering-kanban-board.tsx`
- [ ] `ui/web/src/pages/engineering/engineering-board-toolbar.tsx`
- [ ] `ui/web/src/pages/engineering/engineering-kanban-page.tsx`
- [ ] Register `/engineering` route in app router
- [ ] Add navigation link to sidebar/nav

### Phase 5: Task Detail Panel Engineering Tab

**Estimated scope:** 2 days

Tasks:
- [ ] `ui/web/src/pages/teams/task-sections/engineering-workflow-section.tsx`
- [ ] Extend `TaskDetailDialog` to conditionally render Engineering tab
- [ ] Subtask list with status badges and owner display
- [ ] Document summary with "View" buttons
- [ ] Repo links panel
- [ ] Engineering comments list + add form
- [ ] Progress bar + step label
- [ ] Recent agent activity feed

### Phase 6: Markdown Modal + Document Viewer

**Estimated scope:** 1-2 days

Tasks:
- [ ] `ui/web/src/pages/engineering/engineering-markdown-modal.tsx`
- [ ] Tab navigation by `doc_type`
- [ ] View mode with existing markdown renderer
- [ ] Edit mode with textarea + save/cancel
- [ ] Version display in footer
- [ ] Wire "View" buttons from Engineering tab

### Phase 7: Agent Integration — `engineering_workflow` Tool + System Prompt

**Estimated scope:** 2-3 days

Tasks:
- [ ] `internal/tools/engineering_workflow_tool.go` — implement `EngineeringWorkflowTool` with 6 actions: `get_context`, `update_subtask_status`, `write_document`, `add_comment`, `add_repo_link`, `request_clarification`
- [ ] Finalize `internal/engineering/permissions.go` — full `AgentPermissions` map with all 5 agent types + admin
- [ ] Add `ErrGateRequiresHuman` to `internal/engineering/errors.go`
- [ ] Wire `changed_by_type` into `SubtaskService.ChangeStatus()` — derive from caller context (agent vs user)
- [ ] Implement gate advancement logic in `SubtaskService.ChangeStatus()` — when `changed_by_type=USER` and subtask → `COMPLETED`, advance next `DRAFT` subtask to `READY` in same transaction
- [ ] Add `EngineeringRoleInjector` in `internal/agent/resolver_helpers.go` — inject Engineering Role section into system prompt when agent has `agent_type` and task is engineering-enabled
- [ ] Register `engineering_workflow` tool conditionally in `internal/gateway/gateway_tools_wiring.go` — only for agents with `agent_type` set in `other_config`
- [ ] Add `agent_type` field documentation to `agents.other_config` JSONB conventions
- [ ] Unit tests: `engineering_workflow` tool — each action, permission enforcement, gate rejection
- [ ] Unit tests: gate advancement — completing subtask with USER actor advances next subtask to READY
- [ ] Unit tests: agent cannot set subtask to COMPLETED (ErrGateRequiresHuman)
- [ ] Integration test: full agent flow — PM agent writes doc → human approves → architect agent dispatched → writes arch doc → human approves → coding agent dispatched

### Phase 8: Migration from `metadata.workflowStatus`

**Estimated scope:** 1-2 days

Tasks:
- [ ] Write backfill function in `internal/engineering/migration.go`
- [ ] Implement `workflowStatus` → subtask mapping table
- [ ] Add idempotency guard (check existing subtasks + migration marker)
- [ ] Add dry-run mode that reports what would be migrated
- [ ] Wire into startup upgrade sequence or provide as CLI command
- [ ] Test migration on sample tasks with various `workflowStatus` values
- [ ] Verify `metadata.workflowStatus` mirror continues to update after migration

### Phase 9: Testing + Polish

**Estimated scope:** 2-3 days

Tasks:
- [ ] End-to-end integration test: create subtask → change status → verify parent updated
- [ ] Integration test: all subtasks completed → parent `completed`
- [ ] Integration test: one blocked → parent `blocked`
- [ ] Integration test: non-engineering task unaffected
- [ ] Migration idempotency test
- [ ] Frontend: Engineering board renders and filters correctly
- [ ] Frontend: Engineering tab shows/hides correctly
- [ ] Frontend: Markdown modal opens and saves
- [ ] Add i18n keys to `internal/i18n/keys.go` for all new user-facing strings
- [ ] Add translations to `catalog_en.go`, `catalog_vi.go`, `catalog_zh.go`
- [ ] Add UI strings to `ui/web/src/i18n/locales/{en,vi,zh}/`
- [ ] Run `go build ./...` and `go build -tags sqliteonly ./...`
- [ ] Run `go vet ./...`
- [ ] Run `make test-critical`

---

## 16. Testing Strategy

### 16.1 Backend Unit Tests

**File:** `internal/engineering/*_test.go`

Critical unit tests:

| Test | Expected Result |
|---|---|
| All subtasks `COMPLETED` | Parent → `completed` |
| One subtask `BLOCKED`, none active | Parent → `blocked` |
| One subtask `IN_REVIEW` | Parent → `in_review` |
| One subtask `IN_PROGRESS` | Parent → `in_progress` |
| All subtasks `DRAFT` | Parent → `pending` |
| All subtasks `CANCELLED` | Parent → `cancelled` |
| Mix: one `IN_PROGRESS`, one `BLOCKED` | Parent → `in_progress` (in_progress wins over blocked) |
| Mix: one `IN_REVIEW`, one `IN_PROGRESS` | Parent → `in_review` (in_review wins) |
| Invalid transition `COMPLETED` → `IN_PROGRESS` | Error returned |
| Unauthorized agent type transition | `ErrUnauthorizedTransition` |
| Progress: 2 subtasks, one `COMPLETED`, one `IN_PROGRESS` | 75% |
| Progress: all `CANCELLED` | 0% (empty denominator) |

### 16.2 Backend Integration Tests

**Tag:** `integration`

Cover:
- Full flow: create subtask → change status → verify `team_tasks.status` updated
- History rows written on every status change
- Progress snapshots inserted after aggregation
- Engineering API route auth (401 without token, 403 without team access)
- Task isolation by team/tenant (cannot access another team's subtasks)
- PostgreSQL and SQLite parity for core operations

### 16.3 Migration Tests

- Tasks with `metadata.workflowStatus` backfill correctly to expected subtask set
- Re-run is idempotent (no duplicate subtasks)
- Non-engineering tasks (no `workflowStatus`) remain unchanged
- `metadata.workflowStatus` mirror continues to update after subsequent subtask changes
- Migration marker prevents double-processing

### 16.4 Frontend Tests

Using existing test framework (vitest):
- `/engineering` board renders columns for all 9 statuses
- Column grouping by subtask status is correct
- Engineering tab is hidden for non-engineering tasks
- Engineering tab is visible for engineering-enabled tasks
- Markdown modal opens, switches tabs, and saves
- Filter controls update board query params

### 16.5 Realtime / Refresh Tests

- Parent task WebSocket event triggers board card refresh
- Engineering tab reloads after subtask status change
- Stale state resolves after mutations

### 16.6 i18n Coverage

All new user-facing strings must be added before handler code per project rule:
1. Add key to `internal/i18n/keys.go`
2. Add translation to `internal/i18n/catalog_en.go`
3. Add translation to `internal/i18n/catalog_vi.go`
4. Add translation to `internal/i18n/catalog_zh.go`
5. Add UI strings to `ui/web/src/i18n/locales/en/`, `vi/`, `zh/`

Missing key = runtime crash. This step must precede handler implementation.

---

## 17. Final Acceptance Criteria

The engineering workflow extension is complete when all of the following are true:

### 17.1 Database and Migration

- [ ] Migration `000062` applies successfully on PostgreSQL
- [ ] Matching SQLite schema update exists and applies on fresh DB
- [ ] All 7 engineering tables are present with correct columns and indexes
- [ ] `ON DELETE CASCADE` from `team_tasks(id)` works correctly
- [ ] `RequiredSchemaVersion` and `SchemaVersion` bumped correctly

### 17.2 Backend Domain Behavior

- [ ] Engineering subtasks can be created, listed, updated, and deleted
- [ ] Subtask status transitions are validated against the defined lifecycle
- [ ] Invalid transitions return typed errors
- [ ] Every subtask status change writes a row to `engineering_subtask_status_history`
- [ ] `EngineeringTaskStatusAggregator` runs after every subtask status change
- [ ] Only the aggregator updates `team_tasks.status` for engineering-enabled tasks
- [ ] Progress percent and step are recalculated and stored on every aggregation
- [ ] `metadata.workflowStatus` remains updated as a compatibility mirror
- [ ] `metadata.workflowStatusHistory` is appended on mirror stage changes

### 17.3 API

- [ ] All task-scoped engineering routes respond correctly
- [ ] Global board query route responds with filtered subtask cards
- [ ] Auth middleware enforces team/tenant access
- [ ] Unauthorized agent type transitions return HTTP 403
- [ ] Invalid transitions return HTTP 422

### 17.4 Frontend Engineering Board

- [ ] `/engineering` route renders kanban board with 9 status columns
- [ ] Subtask cards show correct content (title, parent ID, type, status, owner, PR indicator)
- [ ] Filters work (status, type, owner, search, blocked-only, has-PR)
- [ ] Board is horizontally scrollable and columns vertically scrollable
- [ ] Board is usable on mobile (280px columns, `h-dvh`, touch targets ≥44px)

### 17.5 Task Detail Engineering Tab

- [ ] Engineering tab is hidden for non-engineering tasks
- [ ] Engineering tab is visible for engineering-enabled tasks
- [ ] Subtask list renders with status badges and owner
- [ ] Document summary shows available doc types with "View" buttons
- [ ] Repo links panel shows linked repos/branches/PRs
- [ ] Engineering comments list and add form work
- [ ] Progress bar reflects current aggregate progress

### 17.6 Markdown Modal

- [ ] Modal opens from "View" buttons in Engineering tab
- [ ] Tabs render for each available `doc_type`
- [ ] View mode renders markdown correctly using existing renderer
- [ ] Edit mode allows content editing and saving
- [ ] Version number shown in footer
- [ ] Full-screen on mobile, large centered on desktop

### 17.7 Backward Compatibility

- [ ] Non-engineering tasks continue to work exactly as before
- [ ] Existing team board at `/teams/:teamId` is unaffected
- [ ] `WorkflowTimeline` and `WorkflowStageSummary` continue to render from metadata
- [ ] Existing task comments/attachments/timeline tabs are unaffected
- [ ] `go build ./...` passes
- [ ] `go build -tags sqliteonly ./...` passes
- [ ] `go vet ./...` passes
- [ ] `make test-critical` passes

### 17.8 Migration

- [ ] Backfill creates correct subtask records from `metadata.workflowStatus`
- [ ] Migration is idempotent (safe to re-run)
- [ ] Non-engineering tasks are not affected by migration
- [ ] `metadata.workflowStatus` mirror continues to update after migration

### 17.9 i18n

- [ ] All new user-facing strings have keys in `internal/i18n/keys.go`
- [ ] All 3 backend catalogs have translations
- [ ] All 3 frontend locale dirs have UI string translations

### 17.10 Agent Integration

- [ ] `engineering_workflow` tool is registered only for agents with `agent_type` set in `other_config`
- [ ] `get_context` returns full subtask list, documents, comments, and repo links for a parent task
- [ ] `update_subtask_status` enforces agent type permission — wrong agent type returns 403
- [ ] `update_subtask_status` rejects `COMPLETED` transition from agent with `ErrGateRequiresHuman` (422)
- [ ] `write_document` enforces `doc_type` permission per agent type
- [ ] `add_repo_link` is only callable by `developer` and `admin` agent types
- [ ] `request_clarification` sets subtask to `NEED_CLARIFICATION` and adds `CLARIFICATION` comment atomically
- [ ] `changed_by_type` is correctly recorded in `engineering_subtask_status_history` for every mutation
- [ ] Gate advancement: when human approves (USER actor sets subtask → `COMPLETED`), next `DRAFT` subtask advances to `READY` in same transaction
- [ ] No agent can advance another agent's subtask to `READY` or `COMPLETED`
- [ ] No agent can set `team_tasks.status` directly
- [ ] Engineering Role section is injected into system prompt when agent has `agent_type` and task is engineering-enabled
- [ ] Agents without `agent_type` do not see the `engineering_workflow` tool
- [ ] Non-engineering tasks are completely unaffected by the tool

---

*Document generated: 2026-05-17. Updated: 2026-05-18 — added agent integration design (Approach A: dedicated `engineering_workflow` tool, agent type resolution via `agents.other_config`, human-in-the-loop gate enforcement, system prompt injection, `changed_by_type` audit trail). Based on codebase inspection of GoClaw at schema version 57 (migration 000061).*

---


---

# Part B: Integrations Layer (Git + Google Drive)

This part extends the engineering workflow with two integrations:
- **Git integration** — read-only GitHub enrichment of `engineering_repo_link` rows (PR state, CI checks, diff stats, review state)
- **Google Drive integration** — OAuth picker + embedded iframe viewer + content sync, surfaced via `engineering_task_document` rows of `doc_type='drive'`

Both layers are side-caches keyed to existing engineering tables. No changes to the core 7 tables defined in Part A.

---

## 18. Integration Data Model

### 18.1 New Tables

Migration: `000063_engineering_integrations.up.sql`. Bump `RequiredSchemaVersion` from `62` to `63`.

```sql
-- GitHub PR/commit enrichment, one row per engineering_repo_link with link_type='pr'
CREATE TABLE engineering_github_enrichment (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    repo_link_id    UUID NOT NULL UNIQUE REFERENCES engineering_repo_link(id) ON DELETE CASCADE,
    pr_state        TEXT,           -- open, closed, merged, draft
    pr_title        TEXT,
    pr_author       TEXT,
    commits_ahead   INTEGER,
    commits_behind  INTEGER,
    additions       INTEGER,
    deletions       INTEGER,
    changed_files   INTEGER,
    review_state    TEXT,           -- pending, approved, changes_requested, commented
    ci_state        TEXT,           -- pending, success, failure, cancelled
    ci_url          TEXT,
    merged_at       TIMESTAMPTZ,
    closed_at       TIMESTAMPTZ,
    enriched_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    enrich_error    TEXT,
    raw             JSONB           -- full GitHub response for future fields + consecutiveFailures counter
);

-- Google Drive doc binding, one row per engineering_task_document with doc_type='drive'
CREATE TABLE engineering_drive_doc (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    document_id     UUID NOT NULL UNIQUE REFERENCES engineering_task_document(id) ON DELETE CASCADE,
    drive_file_id   TEXT NOT NULL,
    drive_mime      TEXT NOT NULL,  -- application/vnd.google-apps.document/.spreadsheet/.presentation
    drive_url       TEXT NOT NULL,
    embed_url       TEXT NOT NULL,  -- /edit?embedded=true&rm=minimal variant for iframe
    thumbnail_url   TEXT,
    owner_email     TEXT,
    drive_modified  TIMESTAMPTZ,
    last_synced_at  TIMESTAMPTZ,
    sync_error      TEXT,
    raw             JSONB
);

CREATE INDEX idx_eng_gh_repo_link  ON engineering_github_enrichment(repo_link_id);
CREATE INDEX idx_eng_drive_doc     ON engineering_drive_doc(document_id);
CREATE INDEX idx_eng_drive_file_id ON engineering_drive_doc(drive_file_id);
```

Drive doc content still flows into `engineering_task_document.content_markdown` for vault search. The new `engineering_drive_doc` table holds Drive-specific binding fields only.

`engineering_task_document.doc_type` gains a new value: `drive` (alongside `architecture_plan`, `coding_plan`, etc.).

SQLite mirror: update `internal/store/sqlitestore/schema.sql` and `schema.go` migrations map. Bump `SchemaVersion`.

---

## 19. Backend Services

### 19.1 Package Layout

```
internal/integrations/
├── github/
│   ├── client.go        -- REST + GraphQL HTTP client, retry + rate-limit aware
│   ├── enrichment.go    -- EnrichRepoLink(repoLinkID) → writes engineering_github_enrichment
│   ├── parser.go        -- parse owner/repo/PR# from URL
│   ├── types.go
│   └── errors.go
└── drive/
    ├── client.go        -- google.golang.org/api/drive/v3 wrapper
    ├── picker_token.go  -- mints short-lived tokens for the JS Picker
    ├── sync.go          -- SyncDocument(documentID) → metadata + content_markdown
    ├── parser.go        -- file ID from URL
    ├── types.go
    └── errors.go
```

### 19.2 Auth Storage

Reuses existing `internal/oauth/` and `oauth_credentials` table:

| Provider | Scope | Per | Storage |
|---|---|---|---|
| GitHub | PAT or GitHub App, `repo:read` | Tenant | `oauth_credentials` row, AES-256-GCM via `internal/crypto/` |
| Google Drive | `drive.readonly` + `drive.file` | User | Same table. Refresh token persisted; access token minted on demand, never persisted |

Validations at save time:
- GitHub PAT must have `repo:read`. Reject if `repo:write` and tenant policy forbids write scope.
- Google `refresh_token` revalidated on first use; if `invalid_grant` 3 times consecutively, marked invalid.

### 19.3 Sync Strategy — Three Trigger Paths

1. **On-attach** (synchronous): when a new repo link or Drive doc is created, enrichment fires once before the API response returns. The card never renders empty.
2. **On-demand** (synchronous): user clicks refresh icon → `POST .../refresh`. Fresh fetch, response includes new state.
3. **Background** (cron lane): job `engineeringIntegrationRefresher` every 5 min — refreshes only enrichments where `enriched_at < now() - 5m` AND parent task status ∈ (`in_progress`, `in_review`). Caps at 100 refreshes per tick. After 3 consecutive errors, refresh frequency drops to hourly until next manual refresh.

### 19.4 Failure Handling

- Errors stored in `enrich_error` / `sync_error` columns (not in logs alone)
- UI shows stale state with warning icon and tooltip with error text
- No retries inside the worker — next tick handles it
- `raw` JSONB stores `{consecutiveFailures: int, lastErrorAt: timestamp}` for backoff

### 19.5 GitHub Rate-Limit Handling

| Trigger | Action |
|---|---|
| `X-RateLimit-Remaining` < 200 | Background refresher pauses for that token; on-demand still allowed with warning toast |
| 403 secondary rate limit | Exponential backoff per Octokit guidance, max 3 retries |
| 404 | Mark `enrich_error="pr_deleted"`, stop retrying, UI offers "delete link" button |

### 19.6 Drive Error Handling

| HTTP Code | Meaning | Action |
|---|---|---|
| 401 `invalid_grant` | Token expired/revoked | Mark `sync_error`, prompt re-authorize on next view. Invalidate stored refresh token only after 3 consecutive failures |
| 403 `storageQuotaExceeded` | Owner over quota | Permanent error, refresh button disabled |
| 404 `fileNotFound` | File deleted/lost access | Permanent error, UI offers "remove" button |
| 503 | Google transient | Exponential backoff, retry up to 3x |

---

## 20. Integration API Routes

Extend `internal/http/engineering.go`:

| Method | Route | Purpose |
|---|---|---|
| `POST` | `/v1/tasks/:taskId/engineering/repo-links/:id/refresh` | Force GitHub re-fetch |
| `POST` | `/v1/tasks/:taskId/engineering/documents/:id/refresh` | Force Drive re-sync |
| `GET` | `/v1/integrations/drive/picker-token` | Short-lived (1h) token for Picker JS |
| `GET` | `/v1/integrations/oauth/google/start` | OAuth redirect start (state CSRF token) |
| `GET` | `/v1/integrations/oauth/google/callback` | OAuth callback, persists refresh token |
| `GET` | `/v1/integrations/oauth/github/status` | Returns `{configured: bool, scope: string, tokenLastUsed?: string}` |
| `POST` | `/v1/integrations/oauth/github/token` | Tenant admin sets PAT (admin-only, master-scope guard) |
| `DELETE` | `/v1/integrations/oauth/github/token` | Revoke stored PAT |
| `DELETE` | `/v1/integrations/oauth/google/token` | Revoke stored Google refresh token |

### 20.1 Authorization

- Refresh routes: caller needs access to parent task (existing engineering route pattern)
- OAuth routes:
  - GitHub PAT writes → `requireTenantAdmin` (PAT is tenant-scoped)
  - Google connect → any authenticated user (token is user-scoped)
- Picker token route: any authenticated user with valid Google OAuth

### 20.2 Updated DTOs

`GET /v1/tasks/:taskId/engineering` aggregate payload gains:

```json
{
  "parentTaskId": "uuid",
  "parentStatus": "in_review",
  "subtasks": [],
  "repoLinks": [
    {
      "id": "uuid",
      "repoUrl": "https://github.com/org/repo",
      "pullRequestUrl": "https://github.com/org/repo/pull/123",
      "linkType": "pr",
      "enrichment": {
        "prState": "open",
        "prTitle": "Add engineering integrations",
        "prAuthor": "alice",
        "additions": 412,
        "deletions": 87,
        "changedFiles": 14,
        "reviewState": "approved",
        "ciState": "success",
        "ciUrl": "https://github.com/org/repo/pull/123/checks",
        "enrichedAt": "2026-05-18T10:32:14Z"
      }
    }
  ],
  "documents": [
    {
      "id": "uuid",
      "docType": "drive",
      "title": "Architecture Plan",
      "drive": {
        "driveFileId": "1AbCxyz...",
        "driveMime": "application/vnd.google-apps.document",
        "driveUrl": "https://docs.google.com/document/d/1AbCxyz...",
        "embedUrl": "https://docs.google.com/document/d/1AbCxyz.../edit?embedded=true&rm=minimal",
        "thumbnailUrl": "https://lh3.googleusercontent.com/...",
        "ownerEmail": "alice@example.com",
        "driveModified": "2026-05-17T14:22:00Z",
        "lastSyncedAt": "2026-05-18T10:30:00Z"
      }
    },
    {
      "id": "uuid",
      "docType": "architecture_plan",
      "title": "In-app Architecture",
      "contentMarkdown": "...",
      "version": 3
    }
  ]
}
```

Repo links without enrichment (link_type ≠ 'pr', or enrichment failed) omit the `enrichment` field. Documents of `doc_type='drive'` have a `drive` field; in-app docs don't.

---

## 21. Frontend Integration Components

### 21.1 New Components

Under `ui/web/src/pages/engineering/integrations/`:

| Component | File | Purpose |
|---|---|---|
| `RepoLinkCard` | `repo-link-card.tsx` | Single repo/PR card with enrichment overlay |
| `RepoLinkPanel` | `repo-link-panel.tsx` | List of cards in Engineering tab + "Add link" dialog |
| `DriveDocCard` | `drive-doc-card.tsx` | Drive doc card: thumbnail, name, owner, modified, sync state |
| `DriveDocPanel` | `drive-doc-panel.tsx` | List of cards + "Pick from Drive" button (Google Picker JS) |
| `DriveDocViewer` | `drive-doc-viewer.tsx` | Full-screen modal with Drive iframe, metadata sidebar |
| `IntegrationStatusBadge` | `integration-status-badge.tsx` | Reusable stale/error/syncing badge |
| `OAuthSetupSection` | `oauth-setup-section.tsx` | Settings page section: GitHub PAT input + Google connect button |

### 21.2 Existing Components Augmented

- `EngineeringWorkflowSection` (Engineering tab in `TaskDetailDialog`) — adds two collapsible panels: **Repositories** (uses `RepoLinkPanel`) and **Documents** (uses `DriveDocPanel` for Drive docs, existing markdown viewer for in-app docs)
- `EngineeringSubtaskCard` (kanban) — gains tiny indicators: GitHub octicon if any PR linked, Drive icon if any Drive doc attached, plus a CI status dot if PR has CI state

### 21.3 Google Picker Flow

```
1. User clicks "Pick from Drive" in DriveDocPanel
2. Frontend calls GET /v1/integrations/drive/picker-token
   - If 401 (no Google OAuth): redirect to /v1/integrations/oauth/google/start
   - On callback, retry picker
3. Frontend loads Google Picker JS from https://apis.google.com/js/api.js (one-time, cached)
4. Picker opens with developerKey + token, scoped to user's Drive
5. On selection, frontend POSTs:
     POST /v1/tasks/:taskId/engineering/documents
     body: {docType: "drive", driveFileId, title}
6. Backend syncs metadata + content_markdown immediately, returns full doc payload
7. Frontend renders DriveDocCard
```

### 21.4 Iframe Embed Security

```html
<iframe
  src="https://docs.google.com/document/d/{fileId}/edit?embedded=true&rm=minimal"
  sandbox="allow-scripts allow-same-origin allow-popups allow-forms"
  referrerpolicy="no-referrer-when-downgrade"
  loading="lazy"
></iframe>
```

CSP header gains: `frame-src https://docs.google.com https://drive.google.com` only (no wildcards).

### 21.5 SSRF Guards

URL validation at link-creation time:
- GitHub: `^https://github\.com/[\w.-]+/[\w.-]+(/pull/\d+)?$`
- Google Drive: `^https://(docs|drive)\.google\.com/`

Reject anything else with HTTP 400.

---

## 22. End-to-End Data Flows

### 22.1 Flow A — Attach a GitHub PR

```
User pastes https://github.com/org/repo/pull/123 in RepoLinkPanel
  ↓
Frontend POST /v1/tasks/:taskId/engineering/repo-links
  body: {repoUrl, pullRequestUrl, linkType: "pr"}
  ↓
Handler creates engineering_repo_link row
  ↓
Synchronously calls github.EnrichRepoLink(id)
  ├── parser.ParsePRURL → {owner, repo, number}
  ├── client.GetPR(owner, repo, number) → REST /repos/{o}/{r}/pulls/{n}
  ├── client.GetPRReviews + GetPRChecks → review_state, ci_state
  └── INSERT engineering_github_enrichment
  ↓
Aggregator runs (parent task may transition pending → in_progress if PR is open)
  ↓
Response: {repoLink, enrichment} → frontend renders card with full state
```

### 22.2 Flow B — Attach a Drive Doc

```
User clicks "Pick from Drive" in DriveDocPanel
  ↓
Frontend GET /v1/integrations/drive/picker-token
  ↓ (if no Google OAuth)
Redirect to /v1/integrations/oauth/google/start, callback returns
  ↓
Picker opens, user selects file
  ↓
Frontend POST /v1/tasks/:taskId/engineering/documents
  body: {docType: "drive", driveFileId, title}
  ↓
Handler creates engineering_task_document row (doc_type="drive")
  ↓
Synchronously calls drive.SyncDocument(documentId)
  ├── client.Files.Get(fileId, fields=...) → metadata
  ├── client.Files.Export(fileId, "text/markdown") → content_markdown
  ├── UPDATE engineering_task_document SET content_markdown, updated_at
  └── INSERT engineering_drive_doc binding row
  ↓
Response: {document, driveDoc} → frontend renders card
  ↓
User clicks card → DriveDocViewer modal opens with iframe(embedUrl)
```

### 22.3 Flow C — Background Refresh (5-min Cron)

```
Cron job picks up to 100 stale rows where
  enriched_at < now() - 5m AND parent task in (in_progress, in_review)
  ↓
Fan out to worker pool (size 10) with rate limit 50 req/min per provider
  ↓
On error: increment raw.consecutiveFailures
  After 3 fails → next refresh deferred to +1h
  ↓
On success: clear counter, update enriched_at
  ↓
WebSocket broadcast: engineering.repo_link.updated / engineering.drive_doc.updated
  ↓
Frontend useBoardTasks listener refreshes affected card
```

---

## 23. Integration Implementation Phases

Add to existing 9-phase plan in Part A:

### Phase 10: Integration DB + Auth Storage

**Estimated scope:** 1-2 days

- [ ] Migration `000063_engineering_integrations.up.sql` (2 new tables)
- [ ] Bump `RequiredSchemaVersion = 63`
- [ ] SQLite mirror in `schema.sql` + migrations map
- [ ] Verify `oauth_credentials` table supports per-user scoping for Google tokens
- [ ] Add `internal/integrations/types.go` shared structs

### Phase 11: GitHub Enrichment Service

**Estimated scope:** 2-3 days

- [ ] `internal/integrations/github/client.go` — REST + GraphQL, rate-limit handler
- [ ] `internal/integrations/github/parser.go` — URL → (owner, repo, PR#)
- [ ] `internal/integrations/github/enrichment.go` — `EnrichRepoLink(id)` + error storage
- [ ] Wire into `repo_link_service.go` — call on create, expose `Refresh()`
- [ ] HTTP route: `POST /v1/tasks/:taskId/engineering/repo-links/:id/refresh`
- [ ] OAuth admin routes: GET/POST/DELETE `/v1/integrations/oauth/github/token`
- [ ] Unit tests for parser, retry logic, rate-limit handling

### Phase 12: Google Drive Sync Service

**Estimated scope:** 3-4 days

- [ ] `internal/integrations/drive/client.go` — Drive v3 wrapper, scoped to refresh-token user
- [ ] `internal/integrations/drive/parser.go` — Drive URL → fileId
- [ ] `internal/integrations/drive/sync.go` — `SyncDocument(documentId)` (metadata + content)
- [ ] `internal/integrations/drive/picker_token.go` — mint 1h JWT for Picker JS
- [ ] OAuth flow: `/v1/integrations/oauth/google/start` + `/callback`
- [ ] HTTP route: `POST /v1/tasks/:taskId/engineering/documents/:id/refresh`
- [ ] HTTP route: `GET /v1/integrations/drive/picker-token`
- [ ] Unit tests for OAuth flow, doc export, error mapping

### Phase 13: Background Refresher

**Estimated scope:** 1-2 days

- [ ] Cron job `engineeringIntegrationRefresher` registered in scheduler
- [ ] Worker pool with per-provider rate limiting
- [ ] Backoff logic via `raw.consecutiveFailures` JSONB field
- [ ] WS event publishing on successful refresh

### Phase 14: Frontend Integration UI

**Estimated scope:** 4-5 days

- [ ] TypeScript types: `ui/web/src/types/integrations.ts`
- [ ] API client: `ui/web/src/api/integrations.ts`
- [ ] `IntegrationStatusBadge` component
- [ ] `RepoLinkCard` + `RepoLinkPanel` + add-link dialog with URL paste validation
- [ ] `DriveDocCard` + `DriveDocPanel` with Google Picker JS integration
- [ ] `DriveDocViewer` full-screen modal with iframe + metadata sidebar
- [ ] `OAuthSetupSection` for Settings page (PAT input, Google connect/disconnect)
- [ ] Integrate panels into `EngineeringWorkflowSection`
- [ ] Add tiny indicators on `EngineeringSubtaskCard` (GitHub icon, Drive icon, CI dot)

### Phase 15: Integration Polish + Testing

**Estimated scope:** 1-2 days

- [ ] End-to-end test: attach PR → enrichment renders → refresh updates state
- [ ] End-to-end test: Drive picker → doc syncs → iframe opens → content searchable
- [ ] Error path tests: revoked tokens, deleted PRs, rate limits
- [ ] CSP header verification (`frame-src` correctly scoped)
- [ ] i18n keys for all new user-facing strings
- [ ] Build verification: `go build ./...` + `go build -tags sqliteonly ./...`

---

## 24. Integration Acceptance Criteria

### 24.1 GitHub
- [ ] User can paste a GitHub PR URL on a task and see PR state, CI status, review state, diff stats within 5s
- [ ] Refresh button updates within 2s
- [ ] Rate-limit-aware (no 429 cascades when many tasks have PRs)
- [ ] Tenant admin can configure / rotate / revoke PAT via Settings UI
- [ ] Failed enrichments show readable error, not silently empty cards
- [ ] Background refresh keeps active task PRs current within 5 min of upstream change

### 24.2 Google Drive
- [ ] User authorizes Google once, then can attach Drive docs via Picker
- [ ] Drive doc content lands in `content_markdown` for vault search
- [ ] Iframe viewer opens inside task detail with full Google Docs editing UI
- [ ] Re-sync button refreshes both metadata and content
- [ ] Revoking Google token cleanly disables future syncs (existing data preserved)
- [ ] CSP locks iframes to `docs.google.com` + `drive.google.com` only

### 24.3 Cross-cutting
- [ ] No PII leaks: tokens never returned in API responses, never logged
- [ ] Tenant isolation: GitHub token A cannot enrich tenant B's data
- [ ] SSRF protection: only GitHub + Google Drive URL prefixes accepted
- [ ] Build passes with `-tags sqliteonly` (desktop edition)
