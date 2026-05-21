# GoClaw Project Hub — Redesigned Plan

> Supersedes `GOCLAW_ENGINEERING_WORKFLOW_EXTENSION_PLAN.md`.
> Same engineering primitives (subtasks, docs, repo links, gates), but lifted out of the Team dashboard into a **separated top-level app** with first-class `Project` entities, a pluggable **integration provider** registry, and a pluggable **workflow template** registry.

---

## 0. What changed vs the previous plan

| Concern | Old plan | This plan |
|---|---|---|
| Where it lives in UI | Tab inside `TaskDetailDialog` + nested under `/teams/:teamId/engineering/*` | New top-level app at `/projects/*`, sibling of Teams in the sidebar. Team dashboard untouched. |
| Top-level entity | None — engineering attached directly to `team_tasks` rows | New `projects` entity. Tasks are *adopted* into a project via `project_task_membership` (UNIQUE on team_task_id). |
| Engineering scope detection | "Has any `engineering_subtask` row?" | "Is this task in any `project_task_membership`?" — a clean, declarative opt-in. |
| Integrations (GitHub, Drive, …) | Hardcoded packages `internal/integrations/github/` + `internal/integrations/drive/` | Pluggable `IntegrationProvider` registry, mirroring how LLM providers are registered. Built-ins ship in-tree (`github`, `gdrive`); third-party providers can register the same way. |
| Workflow templates | Hardcoded `template_service.go` switch on `task_type` | Pluggable `WorkflowPlugin` registry + `project_workflow_template` table. Each project picks a template; templates can be cloned and edited. |
| Coupling to goclaw core | Direct calls into `internal/store/team_store.go` | Loosely coupled via the existing `DomainEventBus`. Project Hub subscribes to task events, project hub aggregator is the *only* writer back into `team_tasks.status` for member tasks. |
| Aggregator scope | Runs for any task with subtasks | Runs **only** for tasks in `project_task_membership`. Tasks outside a project follow existing `TaskStore` behavior, untouched. |
| Team task dialog impact | New "Engineering" tab + conditional logic | Single small "Add to project" / "Open in Project Hub" button. No rendering branches inside team UI. |

Everything else (subtask status model, history, gates, mirror to `metadata.workflowStatus`, dual-DB rule, i18n discipline) is preserved.

---

## 1. Architecture overview

```
                        ┌──────────────────────────────┐
                        │   Top-level UI: /projects    │
                        │  (separate from /teams/*)    │
                        └──────────────┬───────────────┘
                                       │
                                       ▼
        ┌──────────────────────── Project Hub backend ───────────────────────┐
        │                                                                    │
        │  internal/projecthub/                                              │
        │   ├─ project_service.go     (CRUD: projects, members, settings)   │
        │   ├─ membership_service.go  (adopt / release team_tasks)          │
        │   ├─ subtask_service.go     (engineering subtasks, gates)         │
        │   ├─ document_service.go                                          │
        │   ├─ comment_service.go                                           │
        │   ├─ repo_link_service.go                                         │
        │   ├─ activity_service.go                                          │
        │   ├─ progress_service.go                                          │
        │   ├─ aggregator.go          (sole writer of team_tasks.status     │
        │   │                          for member tasks)                    │
        │   ├─ kanban_query_service.go                                      │
        │   │                                                                │
        │   ├─ integrations/                                                │
        │   │   ├─ registry.go        (IntegrationProvider registry)       │
        │   │   ├─ types.go           (Provider, Capability, ProviderKind) │
        │   │   ├─ github/            (built-in: vcs)                      │
        │   │   └─ gdrive/            (built-in: doc)                      │
        │   │                                                                │
        │   └─ workflows/                                                    │
        │       ├─ registry.go        (WorkflowPlugin registry)            │
        │       ├─ types.go                                                │
        │       └─ builtins/          (fullstack, backend, frontend, …)    │
        │                                                                    │
        │  internal/tools/                                                   │
        │   └─ engineering_workflow_tool.go  (agent tool, project-scoped)   │
        │                                                                    │
        └─────────────────┬──────────────────────────────┬───────────────────┘
                          │                              │
                          ▼                              ▼
            ┌──────────────────────┐       ┌───────────────────────────┐
            │  internal/eventbus/  │       │   internal/store/team_*   │
            │  DomainEventBus      │       │   (unchanged behavior     │
            │  • subscribes to     │       │    for non-member tasks)  │
            │    task.* events     │       └───────────────────────────┘
            │  • publishes         │
            │    project.* events  │
            └──────────────────────┘
```

**Connection rules**

1. **Adoption is opt-in.** A task only becomes a Project Hub task when an admin adds it to a project (`project_task_membership` row exists).
2. **One project per task.** UNIQUE on `project_task_membership.team_task_id`. If a user wants to move a task to a different project, they release first.
3. **Aggregator is the single writer.** For tasks in any project membership, `team_tasks.status` and `metadata.workflowStatus` are written exclusively by the project hub aggregator. For all other tasks, existing `TaskStore` continues unchanged.
4. **Bus-only feedback.** Project Hub never reaches into team store internals beyond the aggregator's atomic write. Notifications flow over `DomainEventBus`.

---

## 2. Top-level entity model

### 2.1 `projects`

```sql
CREATE TABLE projects (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    tenant_id       UUID NOT NULL,
    slug            TEXT NOT NULL,           -- short URL key, unique within tenant
    name            TEXT NOT NULL,
    description     TEXT,
    workflow_template_id UUID REFERENCES project_workflow_template(id) ON DELETE SET NULL,
    settings        JSONB NOT NULL DEFAULT '{}',
    archived_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by      UUID,
    UNIQUE (tenant_id, slug)
);
CREATE INDEX idx_projects_tenant ON projects(tenant_id) WHERE archived_at IS NULL;
```

### 2.2 `project_members`

Project membership is independent of team membership. A project member can be a user, an agent, or both.

```sql
CREATE TABLE project_members (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    project_id  UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    member_kind TEXT NOT NULL,        -- 'user' | 'agent'
    user_id     TEXT,                 -- when member_kind='user' (opaque, see identity model)
    agent_id    UUID,                 -- when member_kind='agent', FK to agents(id) ON DELETE CASCADE
    role        TEXT NOT NULL,        -- 'owner' | 'admin' | 'contributor' | 'viewer'
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (project_id, member_kind, user_id, agent_id)
);
CREATE INDEX idx_project_members_user  ON project_members(user_id) WHERE user_id IS NOT NULL;
CREATE INDEX idx_project_members_agent ON project_members(agent_id) WHERE agent_id IS NOT NULL;
```

### 2.3 `project_task_membership`

```sql
CREATE TABLE project_task_membership (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    project_id      UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    team_task_id    UUID NOT NULL REFERENCES team_tasks(id) ON DELETE CASCADE,
    adopted_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    adopted_by      UUID,
    released_at     TIMESTAMPTZ,
    UNIQUE (team_task_id) WHERE released_at IS NULL    -- enforced via partial unique index
);
CREATE UNIQUE INDEX idx_ptm_active_team_task
    ON project_task_membership(team_task_id) WHERE released_at IS NULL;
CREATE INDEX idx_ptm_project ON project_task_membership(project_id) WHERE released_at IS NULL;
```

The partial unique index is the canonical enforcement of "one project per task at a time". SQLite supports partial unique indexes from 3.8+, so dual-DB parity holds.

---

## 3. Engineering tables (revised)

All existing engineering tables from the previous plan are kept, with one structural change: each is scoped by both `project_id` and `parent_task_id`, so engineering data lives inside a project.

### 3.1 `engineering_subtask` (revised)

```sql
CREATE TABLE engineering_subtask (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    project_id       UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    parent_task_id   UUID NOT NULL REFERENCES team_tasks(id) ON DELETE CASCADE,
    tenant_id        UUID NOT NULL,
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
CREATE INDEX idx_eng_subtask_project ON engineering_subtask(project_id, status);
CREATE INDEX idx_eng_subtask_parent  ON engineering_subtask(parent_task_id);
CREATE INDEX idx_eng_subtask_owner   ON engineering_subtask(owner_agent_id) WHERE owner_agent_id IS NOT NULL;
CREATE INDEX idx_eng_subtask_updated ON engineering_subtask(updated_at DESC);
```

`engineering_subtask_status_history`, `engineering_task_document`, `engineering_task_comment`, `engineering_repo_link`, `engineering_agent_activity`, `engineering_progress_snapshot` all gain a `project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE` column with a matching index. Schema is otherwise as the previous plan defined.

### 3.2 Aggregator scope (revised)

```go
// internal/projecthub/aggregator.go

func (a *aggregator) Aggregate(ctx context.Context, parentTaskID uuid.UUID) (*AggregateResult, error) {
    // 1. Look up active project membership; bail out if none — preserves goclaw default behavior
    pm, err := a.store.GetActiveMembership(ctx, parentTaskID)
    if err != nil { return nil, err }
    if pm == nil { return nil, nil } // not a project hub task

    // 2. Load all subtasks scoped by (project_id, parent_task_id)
    subs, err := a.store.ListSubtasks(ctx, pm.ProjectID, parentTaskID)

    // 3..8 same precedence + progress + mirror logic as before, in one tx
}
```

The aggregator is invoked from `subtask_service.go` after every subtask mutation, AND on adoption / release events to recompute initial state.

---

## 4. Pluggable Integration Providers

This replaces the hardcoded `internal/integrations/github/` + `internal/integrations/drive/` packages with a registry, modeled on the LLM provider pattern.

### 4.1 Provider interface

```go
// internal/projecthub/integrations/types.go

type ProviderKind string
const (
    KindVCS     ProviderKind = "vcs"     // github, gitlab, bitbucket
    KindDoc     ProviderKind = "doc"     // gdrive, confluence, notion
    KindTracker ProviderKind = "tracker" // linear, jira (future)
    KindCI      ProviderKind = "ci"      // standalone CI providers (future)
)

type Capability string
const (
    CapEnrichRepoLink Capability = "vcs.enrich_repo_link"
    CapListRepos      Capability = "vcs.list_repos"
    CapCreateBranch   Capability = "vcs.create_branch"
    CapSyncDocument   Capability = "doc.sync_document"
    CapPickerToken    Capability = "doc.picker_token"
    CapWebhook        Capability = "common.webhook"
)

type IntegrationProvider interface {
    Name() string
    Kind() ProviderKind
    Capabilities() []Capability
    Configure(ctx context.Context, cfg ProviderConfig) error
    Health(ctx context.Context) error
}

// Optional capability interfaces; providers implement only what they support.
type RepoLinkEnricher interface {
    EnrichRepoLink(ctx context.Context, link *RepoLink) (*Enrichment, error)
}
type DocumentSyncer interface {
    SyncDocument(ctx context.Context, doc *Document) (*DocumentMeta, error)
    PickerToken(ctx context.Context) (*PickerToken, error)
}
type WebhookHandler interface {
    HandleWebhook(ctx context.Context, payload []byte, headers http.Header) error
}
```

### 4.2 Registry

```go
// internal/projecthub/integrations/registry.go

type Registry struct {
    mu        sync.RWMutex
    providers map[string]IntegrationProvider
}

func (r *Registry) Register(p IntegrationProvider) error
func (r *Registry) Get(name string) (IntegrationProvider, bool)
func (r *Registry) List() []IntegrationProvider
func (r *Registry) Enrich(ctx context.Context, link *RepoLink) (*Enrichment, error)
func (r *Registry) Sync(ctx context.Context, doc *Document) (*DocumentMeta, error)
```

The registry resolves provider by `repo_link.provider` (`"github"`, `"gitlab"`, …) or `doc.provider` (`"gdrive"`, `"confluence"`, …) before dispatching. Capability checks return typed errors when an installed provider doesn't support an operation.

### 4.3 Built-in providers (Phase 1)

- `internal/projecthub/integrations/github/` — implements `RepoLinkEnricher`, `WebhookHandler` (CI status), `vcs.list_repos`
- `internal/projecthub/integrations/gdrive/` — implements `DocumentSyncer`

### 4.4 Per-project provider config

```sql
CREATE TABLE project_integration_config (
    id                 UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    project_id         UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    provider_name      TEXT NOT NULL,            -- 'github', 'gdrive', ...
    enabled            BOOLEAN NOT NULL DEFAULT TRUE,
    auth_credential_id UUID,                     -- FK to oauth_credentials(id)
    config             JSONB NOT NULL DEFAULT '{}',  -- provider-specific (org, default_repo, picker_developer_key, ...)
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (project_id, provider_name)
);
```

OAuth credentials reuse the existing `oauth_credentials` table + `internal/crypto` AES-256-GCM. The new `auth_credential_id` FK keeps tokens out of `config`.

### 4.5 Repo link / document binding

`engineering_repo_link` gains a `provider TEXT NOT NULL` column (default `'github'` for migration). `engineering_task_document` gains `provider TEXT` (NULL means in-app markdown, otherwise `'gdrive'` etc.). The provider name is the registry key.

`engineering_github_enrichment` and `engineering_drive_doc` from Part B of the previous plan are preserved as-is — they're side caches keyed by `repo_link_id` / `document_id`. Other providers can add their own side-cache tables when needed (e.g. `engineering_gitlab_enrichment`).

### 4.6 Provider isolation

Each provider:
- Runs its own outbound HTTP client with its own rate limiter.
- Receives a tenant-scoped credential, not the global config.
- Cannot read other providers' credentials.
- Failures are stored in side-cache `*_error` columns, not as silent log lines.

---

## 5. Pluggable Workflow Templates

Subtask templates and gates also become pluggable, replacing the hardcoded switch in `template_service.go`.

### 5.1 Template registry

```go
// internal/projecthub/workflows/types.go

type WorkflowPlugin interface {
    Name() string                 // 'fullstack' | 'backend' | 'frontend' | 'data-science'
    Description() string
    DefaultTemplate() Template
}

type Template struct {
    Subtasks []SubtaskSpec   // ordered
    Gates    []GateSpec      // human-approval gates
}

type SubtaskSpec struct {
    Type        string   // 'pm_analysis', 'architecture', 'implementation', ...
    Title       string
    SortOrder   int
    DependsOn   []string // by Type
    OwnerRole   string   // 'pm' | 'architect' | 'developer' | 'reviewer' | 'qa'
    InitialStatus string // usually DRAFT, first one is READY
}

type GateSpec struct {
    AfterSubtaskType string  // when this subtask completes via USER...
    AdvanceSubtaskType string // ...the next one moves to READY
    Label            string  // UI button label
}
```

### 5.2 Template store

```sql
CREATE TABLE project_workflow_template (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    tenant_id    UUID,                  -- NULL = global / built-in
    plugin_name  TEXT,                  -- if cloned from a built-in
    name         TEXT NOT NULL,
    description  TEXT,
    spec         JSONB NOT NULL,        -- serialized Template
    is_builtin   BOOLEAN NOT NULL DEFAULT FALSE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, name)
);
```

Built-ins are seeded with `is_builtin=true, tenant_id=NULL`. Tenant admins clone a built-in to customize, producing a tenant-scoped row. Projects pick one via `projects.workflow_template_id`.

### 5.3 Built-in templates (Phase 1)

`fullstack`, `backend`, `frontend`, `general` — same content as the previous plan's `template_service.go`, just expressed as `Template` data.

---

## 6. Loose coupling via the bus

### 6.1 Inbound — Project Hub subscribes

```go
// internal/projecthub/wiring.go (called from cmd/gateway_managed.go)

bus.Subscribe(eventbus.TopicTaskCreated, h.onTaskCreated)
bus.Subscribe(eventbus.TopicTaskUpdated, h.onTaskUpdated)
bus.Subscribe(eventbus.TopicTaskDeleted, h.onTaskDeleted)
```

Reactions:

| Inbound event | Project Hub action |
|---|---|
| `task.created` | No-op. Adoption is explicit. |
| `task.updated` | If task is a member, recompute relevant card metadata (subject, identifier, priority). Re-emit `project.task.updated`. |
| `task.deleted` | CASCADE handles it. Emit `project.task.released`. |
| `task.status.changed` | If task is a member and the status was *not* set by the aggregator, log a `slog.Warn("projecthub.unexpected_external_status_write")`. Reconcile by re-running aggregator. |

The aggregator's writes go through the same `TaskStore.UpdateTask` path so the bus emission is uniform — this gives a built-in echo. To avoid loops, the aggregator stamps a context flag (`ctx = projecthub.WithAggregatorWrite(ctx)`) that the subscriber checks via `projecthub.IsAggregatorWrite(ctx)`.

### 6.2 Outbound — Project Hub emits

```
project.created            { project_id, tenant_id, slug }
project.task.adopted       { project_id, team_task_id }
project.task.released      { project_id, team_task_id }
project.subtask.created    { project_id, parent_task_id, subtask_id }
project.subtask.status_changed { project_id, subtask_id, from, to, actor }
project.document.updated   { project_id, document_id, doc_type, version }
project.repo_link.added    { project_id, repo_link_id, provider }
project.integration.refreshed { project_id, kind, target_id, ok }
```

Channels and other goclaw services can subscribe to these for notifications (e.g. Telegram bot pings PM agent when a subtask hits `IN_REVIEW`).

---

## 7. HTTP API

### 7.1 Module layout

```
internal/http/projecthub.go      -- mounts under /v1/projects/...
```

Reuses `internal/http/auth.go` middleware, plus a new `requireProjectMember(role)` middleware.

### 7.2 Project routes

| Method | Route | Notes |
|---|---|---|
| `POST`   | `/v1/projects` | Create. Tenant admin or operator. |
| `GET`    | `/v1/projects` | List projects in current tenant. |
| `GET`    | `/v1/projects/:projectId` | Project home payload. |
| `PATCH`  | `/v1/projects/:projectId` | Update name / description / settings / template. Owner/admin only. |
| `DELETE` | `/v1/projects/:projectId` | Archive (soft). Owner only. |
| `GET`    | `/v1/projects/:projectId/members` | |
| `POST`   | `/v1/projects/:projectId/members` | Add user/agent. Admin+. |
| `DELETE` | `/v1/projects/:projectId/members/:memberId` | Admin+. |
| `POST`   | `/v1/projects/:projectId/tasks` | Adopt a `team_task_id`. Body: `{teamTaskId}`. |
| `DELETE` | `/v1/projects/:projectId/tasks/:teamTaskId` | Release. |
| `GET`    | `/v1/projects/:projectId/tasks` | List adopted tasks with engineering aggregate. |
| `GET`    | `/v1/projects/:projectId/tasks/:teamTaskId/engineering` | Aggregate (subtasks, docs, links, comments, activity). |

### 7.3 Subtask + engineering routes

Mirror the previous plan but scoped to `/v1/projects/:projectId/...`:

```
GET    /v1/projects/:projectId/board                     -- kanban query (subtask cards)
GET    /v1/projects/:projectId/activity
GET    /v1/projects/:projectId/tasks/:teamTaskId/engineering
POST   /v1/projects/:projectId/tasks/:teamTaskId/subtasks
PATCH  /v1/projects/:projectId/tasks/:teamTaskId/subtasks/:subtaskId
POST   /v1/projects/:projectId/tasks/:teamTaskId/subtasks/:subtaskId/status
DELETE /v1/projects/:projectId/tasks/:teamTaskId/subtasks/:subtaskId
GET    /v1/projects/:projectId/tasks/:teamTaskId/documents
POST   /v1/projects/:projectId/tasks/:teamTaskId/documents
PATCH  /v1/projects/:projectId/tasks/:teamTaskId/documents/:documentId
GET    /v1/projects/:projectId/tasks/:teamTaskId/comments
POST   /v1/projects/:projectId/tasks/:teamTaskId/comments
GET    /v1/projects/:projectId/tasks/:teamTaskId/repo-links
POST   /v1/projects/:projectId/tasks/:teamTaskId/repo-links
PATCH  /v1/projects/:projectId/tasks/:teamTaskId/repo-links/:repoLinkId
DELETE /v1/projects/:projectId/tasks/:teamTaskId/repo-links/:repoLinkId
GET    /v1/projects/:projectId/tasks/:teamTaskId/progress
POST   /v1/projects/:projectId/tasks/:teamTaskId/init      -- create default subtasks from template
```

### 7.4 Integration provider routes

```
GET  /v1/projects/:projectId/integrations               -- effective config per provider, redacted
PUT  /v1/projects/:projectId/integrations/:providerName -- enable/disable, set config + auth credential
DELETE /v1/projects/:projectId/integrations/:providerName

POST /v1/projects/:projectId/tasks/:teamTaskId/repo-links/:id/refresh
POST /v1/projects/:projectId/tasks/:teamTaskId/documents/:id/refresh
GET  /v1/projects/:projectId/integrations/:providerName/picker-token   -- if provider implements DocumentSyncer.PickerToken
POST /v1/integrations/oauth/:providerName/start
GET  /v1/integrations/oauth/:providerName/callback
```

OAuth start/callback live at the global tier because credentials are tenant- or user-scoped and a single OAuth flow can be reused across projects in a tenant.

### 7.5 Workflow template routes

```
GET    /v1/workflow-templates                              -- built-ins + tenant clones
POST   /v1/workflow-templates                              -- clone or author from scratch
PATCH  /v1/workflow-templates/:id
DELETE /v1/workflow-templates/:id
```

### 7.6 Authorization summary

| Resource | Read | Write |
|---|---|---|
| `projects` | tenant member | tenant admin |
| `project_members` | project member | project owner/admin |
| `project_task_membership` | project member | project admin+ |
| engineering_* | project member with role ≥ `viewer` | project member with role ≥ `contributor` |
| `project_integration_config` | project admin | project admin (master-scope only for global Google Picker key) |
| workflow templates | tenant member | tenant admin |

`requireProjectMember(role)` resolves role from `project_members` — falls back to `RoleAdmin` tenant-wide if no explicit row exists.

---

## 8. Frontend — separate top-level app

### 8.1 Routing (replace existing `/teams/:teamId/engineering/*` block)

```tsx
// ui/web/src/routes.tsx
<Route path="/projects" element={<ProjectsListPage />} />
<Route path="/projects/:projectId" element={<ProjectShell />}>
  <Route index element={<ProjectHomeRoute />} />
  <Route path="board" element={<ProjectBoardRoute />} />
  <Route path="tasks" element={<ProjectTasksListRoute />} />
  <Route path="tasks/:teamTaskId" element={<ProjectTaskDetailRoute />} />
  <Route path="integrations" element={<ProjectIntegrationsRoute />} />
  <Route path="integrations/:providerName" element={<ProviderConfigRoute />} />
  <Route path="settings" element={<ProjectSettingsRoute />} />
</Route>
```

### 8.2 Sidebar

Add a top-level `Projects` item in `ui/web/src/components/layout/sidebar.tsx`, sibling of `Teams` (above `Sessions`). Dropdown shows recent projects + "All projects" + "New project".

### 8.3 Pages

```
ui/web/src/pages/projects/
├── projects-list-page.tsx
├── project-shell.tsx                  -- inner layout: project nav (Home / Board / Tasks / Integrations / Settings)
├── home/
│   ├── project-home-page.tsx          -- summary cards: open tasks, blocked, in_review, recent activity
│   └── recent-activity-feed.tsx
├── board/
│   ├── project-board-page.tsx         -- engineering kanban (subtasks)
│   ├── project-board-column.tsx
│   ├── project-subtask-card.tsx
│   └── project-board-toolbar.tsx
├── tasks/
│   ├── project-tasks-list-page.tsx    -- adopted tasks, with adopt/release controls
│   ├── adopt-task-dialog.tsx          -- pick from team_tasks (filtered to tenant)
│   └── task-detail/
│       ├── project-task-detail-page.tsx       -- main detail view (NOT the team dialog)
│       ├── subtask-list.tsx
│       ├── document-panel.tsx
│       ├── repo-link-panel.tsx
│       ├── comment-panel.tsx
│       ├── activity-feed.tsx
│       ├── progress-bar.tsx
│       └── markdown-modal.tsx
├── integrations/
│   ├── integrations-overview-page.tsx
│   ├── provider-card.tsx
│   ├── provider-config-page.tsx       -- generic config UI driven by provider schema
│   └── builtin/
│       ├── github-config.tsx
│       └── gdrive-config.tsx
└── settings/
    ├── project-settings-page.tsx
    ├── members-section.tsx
    └── workflow-template-section.tsx
```

### 8.4 Touchpoint inside the team dashboard

Single non-invasive change: `ui/web/src/pages/teams/task-sections/task-detail-dialog.tsx` gains one button — `Open in Project Hub` if adopted, or `Add to project` if not. No tabs, no rendering branches inside the team UI.

```tsx
// inside TaskDetailDialog header
{membership ? (
  <Link to={`/projects/${membership.projectSlug}/tasks/${task.id}`}>
    Open in Project Hub
  </Link>
) : (
  <button onClick={openAdoptDialog}>Add to project</button>
)}
```

### 8.5 Mobile

Same project rules: `h-dvh`, 16px input fonts on mobile, full-screen dialogs on mobile, safe-area utilities. The project shell uses a slide-out side nav on mobile (`< sm`).

### 8.6 Realtime

Subscribe to existing `task.*` WebSocket events plus new `project.*` events. On any project event for the current `projectId`, debounced refetch of the affected scope (board cards, task detail, activity feed) — pattern reused from `useBoardTasks`.

---

## 9. Agent integration (revised)

Same `engineering_workflow` tool from the previous plan, with two scope changes:

1. **Tool resolves the project** via `project_task_membership` for the dispatched `parent_task_id`. If the task is not in any project, the tool returns an error message: *"This task is not in a Project Hub project. Ask a project admin to adopt it first."*
2. **Permission matrix** is unchanged conceptually, but lives in `internal/projecthub/permissions.go`.
3. **System prompt injection** condition becomes "agent has `agent_type` AND task is in a project membership". The injected section now names the project explicitly (so the agent reads context like `Project: payments-platform / Task: TSK-42`).

Agent membership in a project is optional — agents can act on tasks in projects they aren't members of, gated by `agent_type` permissions only. (Project membership for agents is informational and used for filtering recent-activity feeds.)

---

## 10. Migration strategy

### 10.1 New migration

`migrations/000062_project_hub.up.sql` creates:

- `projects`
- `project_members`
- `project_task_membership`
- `project_workflow_template`
- `project_integration_config`
- `engineering_subtask`
- `engineering_subtask_status_history`
- `engineering_task_document`
- `engineering_task_comment`
- `engineering_repo_link`
- `engineering_agent_activity`
- `engineering_progress_snapshot`

`migrations/000063_project_hub_integrations.up.sql` adds:

- `engineering_github_enrichment`
- `engineering_drive_doc`
- (`provider` columns on `engineering_repo_link` and `engineering_task_document`)

`RequiredSchemaVersion` bumps from `57` to `63`.

SQLite mirror in `internal/store/sqlitestore/schema.sql` + incremental patches in `schema.go` `migrations` map. `SchemaVersion` bumped.

### 10.2 Backfill

Optional one-time job:

1. Find tasks where `metadata->>'workflowStatus'` IS NOT NULL.
2. Group by team. For each team that has any such tasks, create one project named after the team (or prompt admin in setup wizard).
3. Adopt each such task into the new project.
4. Run the same `workflowStatus → subtasks` mapping from the previous plan.
5. Mark `metadata['projectHubMigrated'] = true`.

This backfill is **opt-in via CLI**:

```bash
goclaw projecthub backfill --tenant <id> --dry-run
goclaw projecthub backfill --tenant <id> --apply
```

Default install does *not* auto-migrate. Existing `metadata.workflowStatus` consumers continue to work in parallel.

---

## 11. Backward compatibility

| Surface | Behavior |
|---|---|
| Team dashboard `/teams/:teamId` | Untouched. Existing `WorkflowTimeline`, `WorkflowStageSummary` keep reading from `metadata.workflowStatus`. |
| `team_tasks` write path | Unchanged for non-member tasks. Member tasks go through aggregator only. |
| `/v1/tasks/:taskId` HTTP API | Unchanged. PATCH on a member task's `status` is rejected with HTTP 409 + body explaining the project hub aggregator owns it. |
| `metadata.workflowStatus` mirror | Maintained by aggregator on every subtask change for member tasks. Existing UI reads continue working. |
| WebSocket events | Existing `task.*` events keep firing. Project Hub adds additional `project.*` events without renaming. |

---

## 12. Phased rollout

Each phase is independently mergeable.

### Phase 1 — Schema and core
- Migrations `000062` (12 tables, no integrations)
- SQLite mirror + version bumps
- `internal/projecthub/store.go` interface + PG/SQLite adapters
- `internal/projecthub/types.go`, `errors.go`, `permissions.go`, `status_rules.go`

### Phase 2 — Domain services
- `project_service.go`, `membership_service.go`, `subtask_service.go`, `document_service.go`, `comment_service.go`, `repo_link_service.go`, `activity_service.go`, `progress_service.go`, `aggregator.go`, `kanban_query_service.go`
- Workflow template registry + 4 built-ins
- Bus wiring (subscribe to `task.*`, emit `project.*`)
- Unit tests for aggregator precedence, transitions, gates

### Phase 3 — HTTP API + tool
- `internal/http/projecthub.go` (routes from §7)
- `requireProjectMember` middleware
- `internal/tools/engineering_workflow_tool.go` rewritten for project scope
- System prompt injector update
- Integration tests: adopt/release/aggregate flow

### Phase 4 — Frontend (top-level app)
- Routes + sidebar entry
- `projects-list-page`, `project-shell`, home, board, tasks list, task detail, settings
- Adopt-task dialog
- "Open in Project Hub" / "Add to project" button on team dialog (single non-invasive touchpoint)
- i18n keys (en/vi/zh) added before handlers

### Phase 5 — Integration provider registry
- `internal/projecthub/integrations/{registry,types}.go`
- Built-in `github` provider (REST client, enrichment, webhook stub)
- Built-in `gdrive` provider (sync, picker token)
- `migrations/000063` for side-cache tables + `provider` columns
- Provider OAuth flows + per-project config UI
- Integrations overview + provider config pages

### Phase 6 — Polish
- Background refresher (cron lane)
- Webhook receiver routes
- Mobile QA
- `make test-critical` + `go build -tags sqliteonly ./...` green
- Backfill CLI

---

## 13. Risks and mitigations

| Risk | Mitigation |
|---|---|
| Two writers to `team_tasks.status` (existing `TaskStore` + new aggregator) | Aggregator stamps `ctx` flag; subscriber detects external writes and warns + reconciles. UNIQUE membership index ensures only one project per task. |
| Provider registry fragmentation (every team writes their own, integrations diverge) | First-class provider interface + shared HTTP retry/rate-limit helpers in `internal/projecthub/integrations/common/`. Built-ins are the reference impl. |
| Workflow template explosion | Built-ins are the curated set. Tenant clones live in `project_workflow_template` and can be deleted. UI nudges users to start from a built-in. |
| Project Hub becomes a parallel teams system | Sidebar copy makes the distinction: "Teams = agent collaboration; Projects = engineering execution." Explicit membership model and adoption gate keep them decoupled. |
| Migration churn for existing `metadata.workflowStatus` users | Backfill is opt-in, idempotent, dry-runnable. Existing `WorkflowTimeline` UI keeps working with no change. |
| Desktop / Lite edition complexity | Tables exist (dual-DB rule). Project Hub feature itself is gated by `edition.Current().AllowProjectHub`; Lite returns `ErrNotSupported` on project routes but the schema is present so DB upgrades cleanly. |

---

## 14. Acceptance summary

- [ ] `/projects` is a top-level route, separate from `/teams/*`. Sidebar has a `Projects` entry.
- [ ] Team task dialog gains exactly one button — open / add to project. No tabs, no conditional rendering inside.
- [ ] A team task is in at most one project at a time, enforced by partial unique index.
- [ ] Aggregator is the only writer of `team_tasks.status` for member tasks. Direct PATCH writes are rejected.
- [ ] `metadata.workflowStatus` and `metadata.workflowStatusHistory` continue to be populated for member tasks (compat mirror).
- [ ] Integration providers register through the registry. Adding a new VCS provider does not require touching `engineering_repo_link` SQL.
- [ ] Workflow templates are pluggable. Built-ins ship in-tree; tenants can clone and edit.
- [ ] `engineering_workflow` tool refuses to act on tasks outside any project, with a clear message.
- [ ] `go build ./...` and `go build -tags sqliteonly ./...` both pass. `make test-critical` green.
- [ ] All new user-facing strings have i18n keys in en/vi/zh on both backend and frontend.

---

*Generated: 2026-05-19. Replaces the prior plan's nested-under-Teams design with a separated top-level Project Hub app, pluggable integration providers, and pluggable workflow templates while preserving all engineering primitives, gates, dual-DB rule, and backward compatibility with `metadata.workflowStatus`.*
