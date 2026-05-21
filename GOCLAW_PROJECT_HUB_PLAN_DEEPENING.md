# GoClaw Project Hub — Deepening Addendum

> Companion to `GOCLAW_PROJECT_HUB_PLAN.md`. Concrete details for the five areas the high-level plan was deliberately vague on.

This document does not replace the high-level plan. It's the implementation rails for whoever picks up Phase 1. Every section is grounded in code that already ships in goclaw, with file paths cited.

---

## A. Integration provider interface — concretely

Mirrors the existing LLM provider pattern in `internal/providers/registry.go` (tenant-scoped, master fallback, `io.Closer` lifecycle).

### A.1 Files

```
internal/projecthub/integrations/
├── types.go            -- ProviderKind, Capability, IntegrationProvider, optional capability ifaces
├── registry.go         -- Registry (mirror of internal/providers/registry.go)
├── config.go           -- ProviderConfig struct + load/save via project_integration_config
├── errors.go           -- ErrCapabilityNotSupported, ErrProviderNotConfigured, etc.
├── common/
│   ├── http_client.go  -- shared retry/rate-limit/SSRF wrapper
│   └── webhook.go      -- shared HMAC verifier + replay protection
├── github/
│   ├── provider.go     -- struct GithubProvider; implements IntegrationProvider, RepoLinkEnricher, WebhookHandler
│   ├── client.go       -- HTTP wrapper (uses common.http_client)
│   ├── enricher.go     -- EnrichRepoLink impl
│   ├── parser.go       -- URL → {owner, repo, prNumber}
│   └── types.go
└── gdrive/
    ├── provider.go
    ├── client.go
    ├── syncer.go       -- SyncDocument, PickerToken
    └── parser.go
```

### A.2 Types

```go
// internal/projecthub/integrations/types.go
package integrations

type ProviderKind string

const (
    KindVCS     ProviderKind = "vcs"
    KindDoc     ProviderKind = "doc"
    KindTracker ProviderKind = "tracker"
    KindCI      ProviderKind = "ci"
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

// ProviderConfig is the per-(tenant, project) instance config.
// It carries the decrypted credential and provider-specific JSON config.
type ProviderConfig struct {
    TenantID         uuid.UUID
    ProjectID        uuid.UUID
    Credential       *Credential        // decrypted at construction time
    Config           map[string]any     // provider-specific (org, default_repo, picker_developer_key)
}

// Credential is the decrypted form of an oauth_credentials row.
type Credential struct {
    ID           uuid.UUID
    Provider     string         // matches provider name ("github", "gdrive")
    Scope        string
    AccessToken  string         // decrypted; never logged, never returned in API
    RefreshToken string         // decrypted
    ExpiresAt    *time.Time
    Metadata     map[string]any // e.g. PAT vs GitHub App, login user
}

// Core interface — every provider implements this.
type IntegrationProvider interface {
    Name() string
    Kind() ProviderKind
    Capabilities() []Capability
    Configure(ctx context.Context, cfg ProviderConfig) error
    Health(ctx context.Context) error
    io.Closer // optional cleanup; registry handles nil-safe close
}

// Optional capability interfaces — providers implement only what they support.
// The registry uses interface assertions, exactly like internal/providers
// uses adapter_registry assertions today.

type RepoLinkEnricher interface {
    EnrichRepoLink(ctx context.Context, link RepoLinkRef) (*Enrichment, error)
}

type DocumentSyncer interface {
    SyncDocument(ctx context.Context, ref DocumentRef) (*DocumentSync, error)
    PickerToken(ctx context.Context) (*PickerToken, error)
}

type WebhookHandler interface {
    HandleWebhook(ctx context.Context, payload []byte, headers http.Header) (*WebhookResult, error)
}

// Cross-cutting refs (decoupled from store types so providers don't import store)

type RepoLinkRef struct {
    ID                uuid.UUID
    RepoURL           string
    PullRequestURL    string
    PullRequestNumber string
    LinkType          string // "repo" | "branch" | "pr" | "commit"
}

type Enrichment struct {
    PRState       string
    PRTitle       string
    PRAuthor      string
    Additions     int
    Deletions     int
    ChangedFiles  int
    ReviewState   string
    CIState       string
    CIURL         string
    MergedAt      *time.Time
    ClosedAt      *time.Time
    Raw           map[string]any
    EnrichError   string // empty on success
}
```

### A.3 Registry — exact mirror of `internal/providers/registry.go`

```go
// internal/projecthub/integrations/registry.go
package integrations

type Registry struct {
    mu        sync.RWMutex
    providers map[string]IntegrationProvider // key: "tenantID/providerName"

    tenantFromCtx func(context.Context) uuid.UUID // injected to avoid store import cycle
}

func NewRegistry(tenantFromCtx func(context.Context) uuid.UUID) *Registry {
    return &Registry{
        providers:     make(map[string]IntegrationProvider),
        tenantFromCtx: tenantFromCtx,
    }
}

// Register adds a provider under the master tenant (built-ins).
func (r *Registry) Register(p IntegrationProvider) {
    r.RegisterForTenant(providers.MasterTenantID, p) // reuse the same constant
}

// RegisterForTenant adds a tenant-specific instance, replacing any existing
// instance and Closing the old one (same lifecycle as providers.Registry).
func (r *Registry) RegisterForTenant(tenantID uuid.UUID, p IntegrationProvider) {
    r.mu.Lock()
    defer r.mu.Unlock()
    key := compoundKey(tenantID, p.Name())
    if old, ok := r.providers[key]; ok {
        _ = old.Close()
    }
    r.providers[key] = p
}

// Get resolves with tenant-then-master fallback, like internal/providers.
func (r *Registry) Get(ctx context.Context, name string) (IntegrationProvider, error) {
    return r.GetForTenant(r.tenantFromContext(ctx), name)
}

// EnrichRepoLink dispatches to the right provider by name and capability.
func (r *Registry) EnrichRepoLink(ctx context.Context, providerName string, link RepoLinkRef) (*Enrichment, error) {
    p, err := r.Get(ctx, providerName)
    if err != nil { return nil, err }
    e, ok := p.(RepoLinkEnricher)
    if !ok { return nil, ErrCapabilityNotSupported }
    return e.EnrichRepoLink(ctx, link)
}
```

Why mirror this exactly: the LLM provider registry already solves "tenant-specific instance with master fallback, replace-and-close on re-register, race-safe reads under load". Reusing the shape buys consistency across Provider concepts in the codebase.

### A.4 Built-in registration

```go
// cmd/gateway_managed.go (existing wiring file)
intRegistry := integrations.NewRegistry(store.TenantIDFromContext)
intRegistry.Register(github.New(httpClient, secrets))
intRegistry.Register(gdrive.New(httpClient, secrets))

// At runtime, when a tenant connects their GitHub via Settings UI,
// a tenant-scoped instance is constructed with the decrypted credential
// and Register-ForTenant'd. Master instance still serves anyone without
// a tenant-specific override (for read-only public repo cases, etc.).
intRegistry.RegisterForTenant(tenantID, github.NewConfigured(httpClient, cred))
```

### A.5 Adding a third-party provider (e.g. GitLab)

```go
// internal/projecthub/integrations/gitlab/provider.go
type Provider struct { /* ... */ }

func (p *Provider) Name() string                { return "gitlab" }
func (p *Provider) Kind() integrations.ProviderKind { return integrations.KindVCS }
func (p *Provider) Capabilities() []integrations.Capability {
    return []integrations.Capability{integrations.CapEnrichRepoLink}
}
func (p *Provider) Configure(ctx context.Context, cfg integrations.ProviderConfig) error { /* ... */ }
func (p *Provider) Health(ctx context.Context) error { /* ... */ }
func (p *Provider) Close() error { return nil }

func (p *Provider) EnrichRepoLink(ctx context.Context, link integrations.RepoLinkRef) (*integrations.Enrichment, error) { /* ... */ }
```

**No SQL changes.** `engineering_repo_link.provider = "gitlab"` is enough. The registry routes by name. Same for any new doc provider (Confluence, Notion).

### A.6 Capability checks at the call site

```go
// internal/projecthub/repo_link_service.go
func (s *service) AddRepoLink(ctx context.Context, in AddRepoLinkInput) (*RepoLink, error) {
    // ... insert row ...

    // Sync enrichment if provider supports it; otherwise leave null.
    enrichment, err := s.intRegistry.EnrichRepoLink(ctx, in.Provider, ref)
    if errors.Is(err, integrations.ErrCapabilityNotSupported) {
        // Not all providers (e.g. raw "repo" link) support enrichment. Skip silently.
        return out, nil
    }
    if err != nil {
        // Persist failure to side-cache; surface in API response.
        s.store.SetEnrichmentError(ctx, ref.ID, err.Error())
        return out, nil
    }
    s.store.UpsertEnrichment(ctx, ref.ID, enrichment)
    return out, nil
}
```

---

## B. Aggregator transaction order — concretely

The aggregator is the most failure-prone piece in this design (multi-table atomic write). Spell out the order, the locks, and the ctx flag that prevents loops.

### B.1 Files

```
internal/projecthub/aggregator.go      -- aggregator service
internal/projecthub/ctx_flags.go       -- WithAggregatorWrite / IsAggregatorWrite
internal/projecthub/store/atomic.go    -- AggregateAndUpdateTx (single tx wrapper)
```

### B.2 Ctx flag pattern

```go
// internal/projecthub/ctx_flags.go
package projecthub

type ctxKey int
const aggregatorWriteKey ctxKey = 1

func WithAggregatorWrite(ctx context.Context) context.Context {
    return context.WithValue(ctx, aggregatorWriteKey, true)
}

func IsAggregatorWrite(ctx context.Context) bool {
    v, _ := ctx.Value(aggregatorWriteKey).(bool)
    return v
}
```

The bus subscriber for `task.updated` checks `projecthub.IsAggregatorWrite(ctx)` — if true, it's the aggregator's own write, skip reconciliation. If false on a member task, log `slog.Warn("projecthub.unexpected_external_status_write", "task_id", id)` and reconcile.

### B.3 Single transaction wrapper

```go
// internal/projecthub/store/atomic.go
package phstore

// AggregateAndUpdateTx is the only public path that mutates team_tasks.status
// for a project-member task. All projecthub writes that affect parent status
// go through here. The function itself is db-agnostic — both PG and SQLite
// adapters provide a tx-bound implementation.
type AggregateAndUpdateTxInput struct {
    ProjectID    uuid.UUID
    ParentTaskID uuid.UUID

    // Subtask change being applied. Optional — when nil, the function only
    // re-aggregates without applying a new mutation (used for adopt/release).
    SubtaskMutation *SubtaskStatusMutation
}

type SubtaskStatusMutation struct {
    SubtaskID     uuid.UUID
    FromStatus    string
    ToStatus      string
    Reason        string
    ChangedBy     *uuid.UUID
    ChangedByType string // USER, PM_AGENT, ...
}

type AggregateAndUpdateTxResult struct {
    ParentStatus    string
    WorkflowStatus  string
    ProgressPercent int
    ProgressStep    string
    GateAdvance     *SubtaskStatusMutation // if a gate auto-advanced a follow-up
}

func (s *store) AggregateAndUpdateTx(ctx context.Context, in AggregateAndUpdateTxInput) (*AggregateAndUpdateTxResult, error)
```

### B.4 Tx body (pseudocode, exact step order)

This is the canonical order. Any deviation is a correctness bug.

```
BEGIN;

-- 1. Lock the parent task to serialize aggregations.
--    PG: SELECT ... FOR UPDATE
--    SQLite: BEGIN IMMEDIATE (already held)
SELECT id FROM team_tasks WHERE id = $parent_task_id FOR UPDATE;

-- 2. Verify membership is active. If not, abort — this means a release
--    landed mid-tx; subtask mutation goes through anyway, but parent
--    status writes are skipped (aggregator no longer owns it).
SELECT 1 FROM project_task_membership
WHERE project_id = $project_id
  AND team_task_id = $parent_task_id
  AND released_at IS NULL;

-- 3. Apply the subtask mutation (if provided).
UPDATE engineering_subtask
SET status = $to, updated_at = NOW(), updated_by = $changed_by,
    started_at   = COALESCE(started_at,   CASE WHEN $to = 'IN_PROGRESS' THEN NOW() END),
    completed_at = CASE WHEN $to IN ('COMPLETED','CANCELLED') THEN NOW() ELSE completed_at END
WHERE id = $subtask_id AND status = $from;
-- Use status = $from in WHERE for optimistic concurrency. If 0 rows
-- updated, raise ErrInvalidTransition (someone else moved the row first).

-- 4. Insert status history.
INSERT INTO engineering_subtask_status_history
  (subtask_id, parent_task_id, project_id, from_status, to_status,
   reason, changed_by, changed_by_type, changed_at, metadata)
VALUES (...);

-- 5. Gate advancement.
--    When changed_by_type = 'USER' AND to_status = 'COMPLETED', look up
--    the next DRAFT subtask in sort_order with all its DependsOn
--    subtasks in COMPLETED state, and transition it to READY in this tx.
--    Record that as a second history row with changed_by_type = 'SYSTEM_AGGREGATOR'.

-- 6. Re-load all subtasks for the parent for the aggregation step.
SELECT id, subtask_type, status FROM engineering_subtask
WHERE project_id = $project_id AND parent_task_id = $parent_task_id
ORDER BY sort_order ASC;

-- 7. Compute parent status (precedence rules) + progress (weighted) +
--    workflowStatus mirror string. Pure functions, no DB.

-- 8. Update team_tasks. metadata JSONB is read-modify-write, so we read
--    the current value first (still inside the same tx + row lock from step 1).
SELECT metadata FROM team_tasks WHERE id = $parent_task_id;
-- in Go: append workflowStatusHistory using AppendWorkflowHistory()
-- (preserves exact behavior of internal/store/workflow_status.go)
UPDATE team_tasks
SET status            = $parent_status,
    progress_percent  = $progress_percent,
    progress_step     = $progress_step,
    metadata          = $merged_metadata,
    updated_at        = NOW()
WHERE id = $parent_task_id;
-- This UPDATE is what gets observed on the bus. The caller is invoked
-- with WithAggregatorWrite(ctx), so the bus subscriber treats it as a
-- self-write and skips reconciliation.

-- 9. Insert progress snapshot (for time-series).
INSERT INTO engineering_progress_snapshot (...) VALUES (...);

-- 10. Insert agent activity row.
INSERT INTO engineering_agent_activity (...) VALUES (...);

COMMIT;
```

### B.5 Concurrency model

| Concern | Handling |
|---|---|
| Two agents mutate two different subtasks of the same parent simultaneously | `SELECT ... FOR UPDATE` on `team_tasks` row in step 1 serializes them. The second waits, then re-aggregates with the latest state. |
| Same subtask transitioned twice in parallel | Step 3's optimistic `WHERE status = $from` clause: second transaction sees 0 rows, returns `ErrInvalidTransition`. |
| Membership released mid-aggregation | Step 2 returns 0 rows; subtask mutation is rolled back. The release path itself is also gated by the same row lock. |
| Aggregator write triggers a `task.updated` bus event that re-enters projecthub | Ctx flag from §B.2 is checked in the subscriber; self-writes are no-op. |
| Bus retries (worker pool retries failed handlers per `bus_impl.go`) | All aggregator paths idempotent: re-running with the same mutation either re-applies (if the row didn't yet move — handled by optimistic lock) or no-ops (already at target). DomainEvent dedup TTL = 5 min from `Config.DedupTTL`, so duplicate emissions within 5 min are dropped at the bus level. |

### B.6 SQLite specifics

- SQLite has only one writer at a time per DB connection. `BEGIN IMMEDIATE` (which `database/sql` issues for write transactions) gives global write-lock semantics, so step 1's `FOR UPDATE` is implicit.
- SQLite supports partial unique indexes (3.8+, modernc.org/sqlite carries this); the `project_task_membership` UNIQUE-WHERE-released_at-IS-NULL holds.
- `ON CONFLICT` upsert syntax differs in SQLite; the store adapter uses dialect-specific helpers (existing pattern via `internal/store/base/dialect.go`).

### B.7 Direct PATCH protection on member tasks

```go
// internal/http/tasks.go (existing handler)
// Before applying the patch, check membership:
isMember, _ := projecthub.IsActiveMember(ctx, parentTaskID)
if isMember && patch.HasField("status") && !projecthub.IsAggregatorWrite(ctx) {
    writeJSON(w, 409, map[string]any{
        "error":  "task is owned by Project Hub aggregator",
        "code":   "PROJECT_HUB_AGGREGATOR_OWNS_STATUS",
        "hint":   "use POST /v1/projects/:projectId/tasks/:taskId/subtasks/:subtaskId/status",
    })
    return
}
```

The `HasField` test ensures other patches (description, priority) still work for member tasks. Only `status` is locked.

---

## C. Frontend shell layout — concretely

The Project Hub is a separate app inside the same SPA. Same auth, same WebSocket, same i18n; different shell.

### C.1 Top-level shell

```
ui/web/src/pages/projects/
├── projects-list-page.tsx              -- /projects
├── project-shell.tsx                   -- /projects/:projectId  (renders <Outlet/> + project nav)
├── project-not-found.tsx
├── home/...
├── board/...
├── tasks/...
├── integrations/...
├── settings/...
├── shared/
│   ├── project-context.tsx             -- React context: current project + member role
│   ├── use-project.ts                  -- hook: resolves :projectId → project + membership
│   └── ph-api.ts                       -- typed fetch wrappers for /v1/projects/*
└── shared/styles.css
```

### C.2 ProjectShell layout

```
┌────────────────────────────────────────────────────────────────┐
│  AppLayout sidebar (existing)                                  │
│  ┌────────────────────────────────────────────────────────┐    │
│  │  Project breadcrumb + name + status + integrations dot │    │
│  ├────────────────────────────────────────────────────────┤    │
│  │  Project subnav: Home  Board  Tasks  Integrations  ⚙   │    │
│  ├────────────────────────────────────────────────────────┤    │
│  │                                                        │    │
│  │  <Outlet/>  ← active route renders here                │    │
│  │                                                        │    │
│  └────────────────────────────────────────────────────────┘    │
└────────────────────────────────────────────────────────────────┘
```

`ProjectShell` is wrapped in `ErrorBoundary` keyed by `stableErrorBoundaryKey(pathname)` (per project mobile rules) so navigation between board/tasks/etc. doesn't full-remount.

### C.3 Mobile-specific breakdown

| Breakpoint | Shell layout |
|---|---|
| `< sm` (mobile) | Project subnav becomes a horizontal scroll bar with snap. Sidebar is the existing slide-out drawer. Task detail opens as a full-page route, not a dialog. |
| `≥ sm` (tablet+) | Subnav is a horizontal pill row. Task detail is a full-page route (not a dialog) — distinct from team dashboard which keeps its dialog. |

Why a route instead of a dialog for task detail: project hub task detail has ~6 sections (subtasks, docs, repo links, comments, activity, progress). Forcing it into a dialog produces nested scrolls; a route plays better on mobile and gives shareable URLs.

### C.4 Routes (final list)

```tsx
<Route path="/projects" element={<ProjectsListPage />} />
<Route path="/projects/:projectId" element={<ProjectShell />}>
  <Route index element={<ProjectHomeRoute />} />
  <Route path="board" element={<ProjectBoardRoute />} />
  <Route path="tasks" element={<ProjectTasksListRoute />} />
  <Route path="tasks/:teamTaskId" element={<ProjectTaskDetailRoute />} />
  <Route path="tasks/:teamTaskId/docs/:docId" element={<DocumentEditorRoute />} />
  <Route path="integrations" element={<ProjectIntegrationsRoute />} />
  <Route path="integrations/:providerName" element={<ProviderConfigRoute />} />
  <Route path="settings" element={<ProjectSettingsRoute />} />
</Route>
```

`DocumentEditorRoute` is a route, not a modal — same reasoning as task detail. The previous plan's `EngineeringMarkdownModal` becomes a route component with optional in-place "open in modal" trigger only from the team dashboard's existing dialog.

### C.5 Shared API client shape

```ts
// ui/web/src/pages/projects/shared/ph-api.ts
export const phApi = {
  listProjects: (signal?: AbortSignal) => api.get<ProjectSummary[]>("/v1/projects", { signal }),
  getProject: (id: string) => api.get<Project>(`/v1/projects/${id}`),
  // ...
  listSubtasks: (projectId: string, taskId: string) =>
    api.get<EngineeringSubtask[]>(`/v1/projects/${projectId}/tasks/${taskId}/subtasks`),
  changeStatus: (projectId: string, taskId: string, subtaskId: string, body: ChangeStatusBody) =>
    api.post<EngineeringSubtask>(`/v1/projects/${projectId}/tasks/${taskId}/subtasks/${subtaskId}/status`, body),
  // integrations
  listProviders: (projectId: string) =>
    api.get<ProjectIntegration[]>(`/v1/projects/${projectId}/integrations`),
  putProvider: (projectId: string, name: string, body: ProviderConfigBody) =>
    api.put<ProjectIntegration>(`/v1/projects/${projectId}/integrations/${name}`, body),
};
```

Reuses the existing `ui/web/src/api/index.ts` `api.get/post/put/delete` helpers (no new HTTP stack).

### C.6 Realtime wiring

```ts
// ui/web/src/pages/projects/shared/use-project-events.ts
export function useProjectEvents(projectId: string, onEvent: (e: ProjectEvent) => void) {
  useEffect(() => {
    const off = wsClient.subscribe((msg) => {
      if (msg.type !== "event") return;
      // Existing task.* events still flow; project.* events are new
      if (msg.event.startsWith("task.") || msg.event.startsWith("project.")) {
        const payload = msg.payload;
        if (payload.projectId === projectId || payload.project_id === projectId) {
          onEvent(msg);
        }
      }
    });
    return off;
  }, [projectId, onEvent]);
}
```

`useBoardTasks` debounce-fetch pattern (existing) is reused as-is on the project board — only the topic filter changes.

### C.7 Sidebar entry

```tsx
// ui/web/src/components/layout/sidebar.tsx
{
  group: "work",
  items: [
    { to: "/teams",    label: t("nav.teams"),    icon: UsersIcon },
    { to: "/projects", label: t("nav.projects"), icon: KanbanIcon },  // NEW
    { to: "/sessions", label: t("nav.sessions"), icon: ChatIcon },
    // ...
  ],
}
```

Two i18n keys added: `nav.projects` (top-level) + `projects.empty.title` and friends inside the page.

### C.8 Touchpoint inside team dashboard (final)

Exactly two changes in `ui/web/src/pages/teams/task-sections/task-detail-dialog.tsx`:

```tsx
const { membership, isLoading } = useTaskProjectMembership(task.id);

// In the dialog header, next to the existing identifier badge:
{!isLoading && (
  membership ? (
    <Link
      to={`/projects/${membership.projectSlug}/tasks/${task.id}`}
      className="text-xs text-blue-600 hover:underline"
    >
      {t("teams.task.openInProjectHub")}
    </Link>
  ) : (
    <button
      onClick={() => setAdoptDialogOpen(true)}
      className="text-xs text-muted-foreground hover:text-foreground"
    >
      {t("teams.task.addToProject")}
    </button>
  )
)}

<AdoptToProjectDialog
  open={adoptDialogOpen}
  onOpenChange={setAdoptDialogOpen}
  taskId={task.id}
/>
```

No conditional rendering of any other section. No new tab. No `WorkflowTimeline` swap. The team dashboard keeps reading `metadata.workflowStatus` exactly as today.

---

## D. OAuth credential reuse — concretely

Reuse `oauth_credentials` (already exists per `internal/oauth/`) and `internal/crypto` AES-256-GCM. No new credential infrastructure.

### D.1 Existing table (reuse)

```sql
-- existing table from internal/oauth/, simplified relevant columns
oauth_credentials (
  id              UUID PK,
  tenant_id       UUID,                  -- nullable for user-scoped tokens
  user_id         TEXT,                  -- nullable for tenant-scoped tokens
  provider        TEXT NOT NULL,         -- 'github' | 'google' | ...
  scope           TEXT,
  access_token    BYTEA NOT NULL,        -- AES-256-GCM encrypted
  refresh_token   BYTEA,                 -- AES-256-GCM encrypted
  expires_at      TIMESTAMPTZ,
  metadata        JSONB,                 -- e.g. {"login":"alice","kind":"pat"}
  created_at      TIMESTAMPTZ,
  updated_at      TIMESTAMPTZ
);
```

### D.2 New linkage (added in `000063`)

```sql
ALTER TABLE project_integration_config
  ADD COLUMN auth_credential_id UUID REFERENCES oauth_credentials(id) ON DELETE SET NULL;
```

The credential is referenced, not duplicated. When a tenant rotates a token, all projects using it get the new value automatically.

### D.3 Scoping rules

| Provider kind | Credential scoping | Why |
|---|---|---|
| `github` (PAT or App) | Tenant-scoped (`oauth_credentials.tenant_id` set, `user_id` NULL) | One PAT typically authorizes the org's repos for the whole tenant. Set + revoked by tenant admin. |
| `gdrive` | User-scoped (`user_id` set, `tenant_id` NULL) | Drive permissions are per-user. Each project member connects their own Drive. The project picks up the active member's credential at request time. |
| `gitlab`, future | Provider-declared via `Provider.PreferredScope()` returning `"tenant"` or `"user"`. Defaults to `"tenant"`. |

### D.4 Resolve-time decryption

```go
// internal/projecthub/integrations/config.go
func (s *configService) Build(ctx context.Context, projectID uuid.UUID, providerName string) (ProviderConfig, error) {
    row, err := s.store.GetIntegrationConfig(ctx, projectID, providerName)
    if err != nil { return ProviderConfig{}, err }
    if !row.Enabled { return ProviderConfig{}, ErrProviderNotConfigured }

    cred, err := s.oauthStore.GetByID(ctx, row.AuthCredentialID)
    if err != nil { return ProviderConfig{}, err }

    accessToken, err := s.crypto.Decrypt(cred.AccessToken)
    if err != nil { return ProviderConfig{}, err }
    refreshToken := ""
    if len(cred.RefreshToken) > 0 {
        refreshToken, err = s.crypto.Decrypt(cred.RefreshToken)
        if err != nil { return ProviderConfig{}, err }
    }

    return ProviderConfig{
        TenantID:  store.TenantIDFromContext(ctx),
        ProjectID: projectID,
        Credential: &Credential{
            ID:           cred.ID,
            Provider:     cred.Provider,
            Scope:        cred.Scope,
            AccessToken:  accessToken,  // never leaves the provider boundary
            RefreshToken: refreshToken,
            ExpiresAt:    cred.ExpiresAt,
            Metadata:     cred.Metadata,
        },
        Config: row.Config,
    }, nil
}
```

### D.5 Logging discipline

- Decrypted token values **never** appear in logs. Existing `slog.Warn("security.*")` convention is reused for auth events: `slog.Warn("security.oauth.token_refresh_failed", "provider", "github", "credential_id", id)`.
- `Credential.AccessToken` is redacted in `MaskedCopy()`-style helpers when serializing for API responses (mirrors `MaskedCopy()` from `internal/config/`).
- `enrich_error` / `sync_error` columns store messages **without** token substring matches. Provider error helpers strip query params and `Authorization` headers from any error context.

### D.6 Rotation + revocation

```
PUT  /v1/integrations/oauth/:providerName/token   -- replace credential, leaves project_integration_config rows linked
DELETE /v1/integrations/oauth/:providerName/token -- delete credential; project_integration_config.auth_credential_id becomes NULL via ON DELETE SET NULL
```

After deletion, `Build()` returns `ErrProviderNotConfigured`; UI shows the "reconnect" CTA on each affected project.

### D.7 Multi-credential-per-tenant

Some teams want a separate GitHub App per repo group. Schema already allows multiple `oauth_credentials` rows per `(tenant_id, provider)` pair. Resolution:

1. `project_integration_config.auth_credential_id` is the **explicit** binding for the project.
2. If NULL, fall back to the most recently used credential for `(tenant_id, provider)`.
3. Lookup is `SELECT ... ORDER BY updated_at DESC LIMIT 1`; result is cached per-tenant for 60s in memory to avoid hot-path DB hits.

---

## E. DomainEventBus integration — concretely

Tied to `internal/eventbus/event_types.go` (read above), `domain_event_bus.go`, and the `Config.DedupTTL` mechanism.

### E.1 New event types

Add to `internal/eventbus/event_types.go`:

```go
const (
    // Project Hub events (Phase 2)
    EventProjectCreated       EventType = "project.created"
    EventProjectArchived      EventType = "project.archived"
    EventProjectTaskAdopted   EventType = "project.task.adopted"
    EventProjectTaskReleased  EventType = "project.task.released"
    EventProjectSubtaskCreated      EventType = "project.subtask.created"
    EventProjectSubtaskStatusChange EventType = "project.subtask.status_changed"
    EventProjectDocumentUpdated     EventType = "project.document.updated"
    EventProjectRepoLinkAdded       EventType = "project.repo_link.added"
    EventProjectIntegrationRefreshed EventType = "project.integration.refreshed"
    EventProjectAggregated          EventType = "project.aggregated"
)
```

### E.2 Typed payloads

```go
type ProjectSubtaskStatusChangePayload struct {
    ProjectID     string
    ParentTaskID  string
    SubtaskID     string
    SubtaskType   string
    FromStatus    string
    ToStatus      string
    Actor         string // changed_by_type
    GateAdvance   *GateAdvancePayload
}

type GateAdvancePayload struct {
    AdvancedSubtaskID   string
    AdvancedSubtaskType string
    NewStatus           string
}

type ProjectIntegrationRefreshedPayload struct {
    ProjectID  string
    Provider   string
    Kind       string // "vcs" | "doc"
    TargetID   string // repo_link.id or document.id
    Success    bool
    ErrorText  string
}

type ProjectAggregatedPayload struct {
    ProjectID       string
    ParentTaskID    string
    ParentStatus    string
    WorkflowStatus  string
    ProgressPercent int
}
```

### E.3 Wiring (Phase 2)

```go
// cmd/gateway_managed.go (existing wiring)

// Subscribe Project Hub to upstream task events.
unsubTaskUpdated := bus.Subscribe(eventbus.EventRunCompleted, ph.OnRunCompleted)
unsubTaskCreated := bus.Subscribe(eventbus.EventVaultDocUpserted, ph.OnVaultDocUpserted)
// ... existing event types

// Project Hub publishes its own events; channel manager etc. subscribe.
unsubChannelOnGate := bus.Subscribe(eventbus.EventProjectSubtaskStatusChange, channelMgr.OnGateChange)
```

`task.*` events: goclaw uses `internal/bus` for the legacy task event stream and `internal/eventbus` for the typed v3 events. Project Hub bridges the gap by subscribing to both — `bus.Subscribe(...)` for `task.created/updated/deleted`, `eventbus.Subscribe(...)` for the typed events. This is a one-time bridging cost; no migration of the task stream is required.

### E.4 SourceID dedup discipline

`Config.DedupTTL = 5m` in `eventbus/domain_event_bus.go`. Guidelines for Project Hub events:

| Event | SourceID |
|---|---|
| `project.subtask.status_changed` | `subtask_id + ":" + history_row_id` (history row is unique → no dedup loss for distinct mutations, but retries within 5m collapse) |
| `project.aggregated` | `parent_task_id + ":" + agg_seq` where `agg_seq` is `engineering_progress_snapshot.id` (unique) |
| `project.integration.refreshed` | `target_id + ":" + enriched_at` (timestamp truncated to seconds) |
| `project.task.adopted` / `released` | `team_task_id + ":" + adopted_at` |

Dedup discipline matters: the bus retries failing handlers up to `Config.RetryAttempts = 3`. A bad SourceID causes downstream subscribers to act on stale state.

### E.5 Self-loop avoidance — concrete flow

```
Aggregator runs (with WithAggregatorWrite ctx)
  ↓
Tx commits, including UPDATE team_tasks
  ↓
TaskStore.UpdateTask emits task.updated on internal/bus (legacy)
  ↓
Project Hub subscriber receives the event via bus.Subscribe
  ↓
Subscriber inspects ctx — but ctx from a bus delivery is bus's own ctx, NOT the
  aggregator's ctx. So the ctx flag alone isn't enough.
  ↓
Mitigation: aggregator does NOT call TaskStore.UpdateTask.
  AggregateAndUpdateTx writes to team_tasks DIRECTLY using the same dialect,
  WITHOUT publishing via the legacy bus. Project Hub publishes its own
  project.aggregated event instead.
  ↓
External writers (e.g. someone using PATCH /v1/tasks/:id/status outside Project Hub)
  still go through TaskStore.UpdateTask and emit on the legacy bus. Project Hub
  subscriber sees those, validates membership, and reconciles by re-running the
  aggregator.
```

This means the aggregator owns its own SQL path for `team_tasks` (status, progress_percent, progress_step, metadata fields it writes) and explicitly does **not** route through `TaskStore.UpdateTask`. Documenting this contract is critical: any future "convenience" refactor that pipes the aggregator through `TaskStore.UpdateTask` re-introduces the loop.

### E.6 Observability

- Aggregator emits `project.aggregated` on every successful tx, regardless of whether a status changed. Subscribers can filter by `from != to`.
- `internal/tracing` spans wrap each aggregator run: `projecthub.aggregate` parent span, child spans for `subtask.mutate`, `gate.advance`, `team_tasks.update`, `snapshot.insert`. Visible in the traces UI.
- `slog.Info("projecthub.aggregated", "project_id", ..., "task_id", ..., "to_status", ..., "duration_ms", d)` on success; `slog.Error("projecthub.aggregate_failed", "error", err, ...)` on rollback.

---

## F. Edition gating for Project Hub

Tied to `internal/edition/edition.go` (the struct already supports addition of new feature flags without breaking presets — see `TeamFullMode`, `KGEnabled`).

### F.1 New flag

```go
// internal/edition/edition.go
type Edition struct {
    // ... existing fields ...
    ProjectHubEnabled bool `json:"project_hub_enabled"`
    MaxProjects       int  `json:"max_projects"` // 0 = unlimited
}

var Standard = Edition{
    Name:              "standard",
    KGEnabled:         true,
    RBACEnabled:       true,
    TeamFullMode:      true,
    VectorSearch:      true,
    ProjectHubEnabled: true, // NEW
}

var Lite = Edition{
    // ... existing ...
    ProjectHubEnabled: false, // NEW; tables exist but routes return ErrNotSupported
    MaxProjects:       0,
}
```

### F.2 Gate at the route level

```go
// internal/http/projecthub.go
func (h *handler) requireProjectHub(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if !edition.Current().ProjectHubEnabled {
            writeError(w, 501, "project_hub_disabled", "Project Hub is not enabled in this edition")
            return
        }
        next(w, r)
    }
}
```

### F.3 Schema present, feature off

The schema (12 + 2 tables) is created on every edition by the migration system. Lite ships the tables empty. Rationale:

- Migration parity between editions stays simple — same DB schema everywhere.
- Upgrading Lite → Standard later is just an edition flip; data layer is ready.
- The `engineering_workflow` tool is conditionally registered in `internal/gateway/gateway_tools_wiring.go` only when `edition.Current().ProjectHubEnabled` is true (mirrors how `skill_manage` is gated today).

### F.4 UI gate

```tsx
// ui/web/src/pages/projects/projects-list-page.tsx
const { data: edition } = useEdition();
if (!edition?.projectHubEnabled) {
  return <FeatureNotAvailable feature="Project Hub" upgradeHint="standard" />;
}
```

The sidebar entry is hidden via the same flag — no broken links on Lite.

---

## G. Quick reference — files touched per phase

### Phase 1 (schema + store)
- `migrations/000062_project_hub.up.sql` + `.down.sql`
- `internal/store/sqlitestore/schema.sql` + `schema.go` migrations map
- `internal/upgrade/version.go` (`RequiredSchemaVersion = 62`)
- `internal/projecthub/store.go` + `internal/projecthub/store/{pg,sqlite}/` adapters
- `internal/projecthub/types.go`, `errors.go`, `permissions.go`, `status_rules.go`

### Phase 2 (services + bus + edition)
- `internal/projecthub/{project,membership,subtask,document,comment,repo_link,activity,progress,aggregator,kanban_query}_service.go`
- `internal/projecthub/ctx_flags.go`
- `internal/projecthub/workflows/{registry,types}.go` + `builtins/`
- `internal/eventbus/event_types.go` (new event types + payloads)
- `internal/edition/edition.go` (new flags)
- `cmd/gateway_managed.go` (wiring: registry creation, bus subscription, route mounting)

### Phase 3 (HTTP + tool)
- `internal/http/projecthub.go`
- `internal/http/oauth.go` (provider-agnostic `/v1/integrations/oauth/:providerName/{start,callback}` if not present)
- `internal/tools/engineering_workflow_tool.go`
- `internal/agent/resolver_helpers.go` (engineering role injector — only the conditional injection path)
- `internal/i18n/keys.go` + 3 catalogs

### Phase 4 (frontend)
- `ui/web/src/pages/projects/...`
- `ui/web/src/routes.tsx` (replace nested engineering routes with `/projects/*`)
- `ui/web/src/components/layout/sidebar.tsx` (top-level `Projects` entry)
- `ui/web/src/pages/teams/task-sections/task-detail-dialog.tsx` (single `Open in Project Hub` / `Add to project` button)
- 3 locale dirs

### Phase 5 (integration providers)
- `migrations/000063_project_hub_integrations.up.sql` + `.down.sql`
- `internal/projecthub/integrations/{registry,types,config,errors}.go`
- `internal/projecthub/integrations/common/{http_client,webhook}.go`
- `internal/projecthub/integrations/{github,gdrive}/...`
- HTTP routes for refresh + picker token + OAuth start/callback
- UI: `pages/projects/integrations/...`

### Phase 6 (polish)
- Background refresher cron (lane: `cron`)
- Webhook receiver routes
- `goclaw projecthub backfill` CLI command
- `make test-critical` green; `go build -tags sqliteonly ./...` green

---

*Generated: 2026-05-19. Concrete deepening of the GoClaw Project Hub plan, anchored in the existing provider registry pattern (`internal/providers/registry.go`), DomainEventBus (`internal/eventbus/`), Edition struct (`internal/edition/edition.go`), oauth credential storage (`internal/oauth/` + `internal/crypto/`), and the existing `AppendWorkflowHistory` mirror discipline (`internal/store/workflow_status.go`).*
