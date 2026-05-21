# Engineering App — Screen-by-Screen Data Mapping

> Companion to `GOCLAW_PROJECT_HUB_PLAN.md` and `GOCLAW_PROJECT_HUB_PLAN_DEEPENING.md`.
> Goal: for every visible thing in the new `ui/engineering/` app, name the real data source, or admit it doesn't exist yet.
>
> **Phase legend**
> - **A** = real data today via existing goclaw WS + REST. Build now.
> - **B** = needs new schema + WS methods (subtasks, gates, repo links, docs). Backlog.
> - **C** = needs integration provider registry + side-cache tables (GitHub, GDrive). Backlog after B.

---

## 0. Transport baseline

| Concern | Decision | Source today |
|---|---|---|
| Same domain | yes — reverse-proxy `/engineering/` to SPA, `/v1/*` to goclaw | Vite `base: "/engineering/"` already set |
| WS | reuse goclaw protocol verbatim | `ui/web/src/api/protocol.ts` lifted to `ui/engineering/src/api/protocol.ts` |
| Auth | API-key flow → bearer token in WS `connect` frame | `internal/http/auth.go` `extractBearerToken`, `apiKeyCache`. Existing `/v1/api-keys` |
| Realtime | WS event subscriptions, same names | `Events.TEAM_TASK_*` constants in `protocol.ts` |
| Identity | `X-GoClaw-User-Id` header + `user_id` in `connect` | `extractUserID()` in `auth.go` |

**No new auth backend required for Phase A.** A user creates an API key in goclaw, pastes it into the engineering app's login screen, the engineering app stores it in `localStorage`, opens the WS, sends `connect { token, user_id }`. Same handshake `ui/web` already uses.

---

## 1. Strict-engineering filter (source of truth)

You said "strict engineering first." That maps to **Reading 1**:

> A task is engineering if `team_tasks.metadata.workflowStatus` is non-empty.

```
Engineering app shows only tasks satisfying:
   metadata.workflowStatus IS NOT NULL AND IS NOT ""

Promote a task into the engineering app:
   PATCH metadata.workflowStatus = "DRAFT"   (or any valid value)

Demote a task out of the engineering app:
   clear metadata.workflowStatus
```

Constants come from `internal/store/workflow_status.go`. We mirror them in `ui/engineering/src/lib/workflow-status.ts` (port, not duplicate logic).

**No new backend, no migration, no new method.** Just a client-side filter on `teams.tasks.list` results. This is concretely real today.

---

## 2. Existing methods we lean on

From `ui/web/src/api/protocol.ts`:

| Method | What it returns / does | Used by which screen |
|---|---|---|
| `teams.list` | `TeamData[]` | board team picker, settings |
| `teams.get` | `TeamData` | board header, settings |
| `teams.tasks.list` | `TeamTaskData[]` for a team | board, project dashboard |
| `teams.tasks.get` | `TeamTaskData` + comments + events + attachments | task detail |
| `teams.tasks.get-light` | task without expensive joins | board card refresh after WS event |
| `teams.tasks.comment` | add comment | task detail |
| `teams.tasks.comments` | list comments | task detail |
| `teams.tasks.events` | task event audit | task detail timeline, project dashboard activity |
| `teams.tasks.create` | create task | "Add Engineering Task" CTA |
| `teams.tasks.assign` | reassign owner | task detail menu |
| `teams.tasks.approve` / `reject` | task-level approve/reject | board card menu |
| `teams.events.list` | team-wide event stream | project dashboard activity |
| `teams.workspace.list` | files in team workspace | task attachments fallback |

WS events relevant to realtime:

```
team.task.created       team.task.completed     team.task.commented
team.task.claimed       team.task.cancelled     team.task.assigned
team.task.failed        team.task.reviewed      team.task.dispatched
team.task.approved      team.task.rejected      team.task.deleted
team.task.progress      team.task.attachment_added
```

These cover everything Phase A needs.

---

## 3. Screen-by-screen mapping

### 3.1 `engineering-layout.tsx` (chrome around every screen)

| Surface | Source | Phase |
|---|---|---|
| Logo + title `GoClaw / Engineering Workflow` | static | A |
| Search input | derived: filter `useTeamTasks` results client-side by `subject`, `identifier` | A |
| Nav buttons (Dashboard, Engineering Board, Tasks, Docs, Integrations, Settings) | static routes | A |
| `Project progress 64%` block in sidebar | aggregate over current team's tasks: `count(workflowStatus IN COMPLETED/MERGED/DEPLOYED) / count(workflowStatus != null)` | A — derived |
| `42 of 66 tasks` line | same aggregate | A — derived |
| Bell, sparkles, panel toggle, settings icons (top right) | bell ↔ unread events (Phase A1: `teams.events.list` count since last seen). others = stubs hidden | A1 / hide |
| Avatar `AC / Alex Chen / Platform Team` | from `connect` handshake response: user identity returned by goclaw + currently selected team | A — needs `agent.identity.get` or store on login |
| `GoClaw Board` button (top center) | hide for now | — |
| `Engineering Board` button | active route indicator | A |
| Docs modal markdown | static help | A |

**Deletions vs current shell:** the second toggle button "GoClaw Board" doesn't have a meaningful target in this app — drop it. The avatar block needs us to capture the logged-in user's display name during the API-key login step.

---

### 3.2 `engineering-board-screen.tsx` (Engineering Board)

#### Header

| Surface | Source | Phase |
|---|---|---|
| Title "Engineering Board" | static | A |
| Subtitle "Track engineering workflow…" | static | A |
| Project name pill (right side) | selected team's `name` from `teams.get` | A |
| `Add Engineering Task` button | calls `teams.tasks.create` with `metadata.workflowStatus = "DRAFT"` | A |

#### Columns

In the prototype, columns are subtask-status enums (`DRAFT`, `IN_PROGRESS`, `IN_REVIEW`, …). For Phase A we **switch the columns to `workflowStatus` values**, since subtasks don't exist yet:

```
columns = WorkflowStatusConstants in display order:
  DRAFT, WAITING_PM_ANALYSIS, READY_FOR_ENGINEERING,
  PM_REVIEW, ARCHITECTURE_PLANNING, ARCHITECTURE_READY,
  CODING_PLAN_READY, IN_DEV, IN_REVIEW, READY_TO_MERGE,
  BLOCKED_*  (collapsed into one "Blocked" column),
  MERGED, DEPLOYED, COMPLETED, CANCELLED
```

Display compaction: collapse the four `BLOCKED_*` into one column with a sub-badge for the variant.

| Surface | Source | Phase |
|---|---|---|
| Column count badge | `cards.filter(c => c.workflowStatus === col).length` | A |
| Card title | `task.subject` | A |
| Card task ID | `task.identifier` (e.g. TSK-42) | A |
| Card discipline badge ("Backend", "Frontend") | `task.task_type` if non-empty, else hidden | A |
| Card owner initials + name | resolve `task.owner_agent_id` → `agents.list` cache → `display_name` | A |
| Card priority badge (P0/P1/P2) | `task.priority` (0–3) → "P{priority}" | A |
| Card progress bar | `task.progress_percent` | A |
| Card "running" indicator | `task.locked_at` non-null AND `lock_expires_at > now` | A |
| Card blocked reason snippet | `task.metadata.blockedReason` if `workflowStatus.startsWith("BLOCKED_")` | A — additive metadata |
| Card comment count | `task.comment_count` | A |
| Card attachment count | `task.attachment_count` | A |
| Card "PR linked" icon | nothing today | C |
| Drag-and-drop between columns | on drop, PATCH `task.metadata.workflowStatus = newCol`. Reuses `teams.tasks.update` (verify method name) + `AppendWorkflowHistory` server-side | A — needs server hook OR client writes metadata via existing update method, see §4 |

#### Right sidebar

| Surface | Source | Phase |
|---|---|---|
| `Project Overview` panel | aggregate: total, in_progress, blocked, completed counts over team | A — derived |
| `Active Subtasks` panel | nothing today | B |
| `Recent Activity` panel | `teams.events.list { team_id, limit: 20 }` | A |

**Phase A board is a clean engineering kanban over `workflowStatus`. Subtasks panel returns empty state with a "Phase B" placeholder.**

---

### 3.3 `project-dashboard-screen.tsx` (Project Dashboard)

| Surface | Source | Phase |
|---|---|---|
| Page title (project name) | `teams.get(team_id).name` | A |
| Subtitle | static | A |
| `metrics` card row (Velocity, Tasks done, Blocked, In Review) | aggregate over `teams.tasks.list`. Velocity = (tasks moved to MERGED/DEPLOYED in last 7d, derived from `teams.events.list` filtered by event_type) | A |
| `Milestone Roadmap` panel | nothing — milestones aren't a concept in goclaw | B (new model) |
| `Sprint Breakdown` panel | nothing — sprints aren't a concept | B |
| `Team Velocity` chart | aggregate over `teams.events.list` by week | A — derived |
| `Top Blockers` panel | tasks where `workflowStatus.startsWith("BLOCKED_")`, ordered by `updated_at desc` | A |

**Phase A reality:** Velocity, blockers, and tasks-done counts are real. Milestones and sprints stay as Phase B because they need new schema. Replace those two panels with empty states or hide them until Phase B.

---

### 3.4 `task-detail-overview-screen.tsx` (Task Detail — Overview tab)

Triggered from a board card. Loads `teams.tasks.get(taskId)`.

| Surface | Source | Phase |
|---|---|---|
| Breadcrumb (`Engineering Board / WF-108`) | `task.identifier` | A |
| Page title | `task.subject` | A |
| Tabs (Overview, Activity, Files, Engineering) | static + counts | A |
| Detail tabs - Activity badge | `task.events.length` | A |
| Detail tabs - Files badge | `task.attachment_count` | A |
| `metaItems` (Owner, Priority, Status, Created) | `task.owner_*`, `task.priority`, `task.status`, `task.created_at` | A |
| Task Description panel | `task.description` (markdown rendered) | A |
| Key Metadata rows (Task ID, Created, Estimate, Component, tags) | `task.identifier`, `task.created_at`, `task.metadata.estimate?`, `task.metadata.component?`, `task.metadata.tags?` | A — these last three are additive metadata |
| Acceptance Criteria | `task.metadata.acceptanceCriteria?: string[]` | A — additive metadata |
| Progress card (ring, current step, range) | `task.progress_percent`, `task.progress_step`, `task.metadata.workflowStatus` for label, `task.created_at` and `task.metadata.estimateDueDate?` | A |
| Sidebar: Owner | resolve via agent registry | A |
| Sidebar: Current Workflow Stage | `task.metadata.workflowStatus` mapped via `workflow_status.go` constants | A |
| Sidebar: Blocked Dependencies | `task.blocked_by[]` → resolve to `task.identifier` of each | A |
| Sidebar: Related Subtasks | nothing today | B |
| `Open Engineering Tab` button | route to `/task/:taskId/engineering-tab` | A (renders empty state until B) |

---

### 3.5 `task-detail-engineering-screen.tsx` (Task Detail — Engineering tab)

This screen is **mostly Phase B**. Phase A renders an empty state.

| Surface | Source | Phase |
|---|---|---|
| Title + subtitle | `task.subject` + static | A |
| `Move to Review` action button | `teams.tasks.update { workflowStatus: "IN_REVIEW" }` | A — uses existing PATCH path |
| Tabs (Overview / Engineering) | route navigation | A |
| `Engineering Progress` panel | aggregate over subtasks | B |
| `Subtasks` list (DRAFT, IN_PROGRESS, IN_REVIEW, …) | `engineering.subtask.list` (Phase B WS method) | B |
| `Documents` list (Architecture Plan, Coding Plan, …) | `engineering.document.list` (Phase B) | B |
| `Repo Links` panel | `engineering.repo_link.list` (Phase C) | C |
| `Action buttons` (Approve PM, Approve Architecture, Pass QA, etc.) | gate transitions on subtasks | B |
| `Meta entries` (Owner, Priority, Reviewer) | task-level fields, partly redundant with overview tab | A |
| `Engineering Tabs` rendering | re-render of overview tabs, redundant. Drop in real impl. | — |
| `engineeringComments` | filter `task.comments` where comment body contains tag `[engineering]`? Or new `engineering.comment.list` (Phase B). Phase A: show all task comments | A (full task comments) → B (engineering-typed) |
| `activityMetrics` (Commits, PRs, Runs, Tests) | nothing today | C (commits + PRs from GitHub provider; runs + tests need CI provider) |
| `Open Markdown Modal` | document viewer — backed by Phase B docs | B |

**Phase A version of this screen** = a thin shell that says "Engineering subtasks are coming in Phase B" + a working `Move to Review` button + a comment list. Don't keep the dummy progress + dummy subtasks.

---

### 3.6 `integrations-overview-screen.tsx` (Integrations Hub — Overview)

Everything on this screen is **Phase C**. The provider registry doesn't exist.

| Surface | Source | Phase |
|---|---|---|
| Tabs (Overview, Git Repositories, Pull Requests, Cloud Documents, Workflow Settings) | route nav | A |
| `Connected Repositories` list | `engineering.repo_link.list` filtered to `link_type='repo'` | C |
| `PR Enrichment` panel | `engineering_github_enrichment` rows | C |
| `CI Check Status` panel | enrichment field `ci_state` aggregate | C |
| `Connected Cloud Documents` thumbnails | `engineering.document.list` filtered to `provider='gdrive'` | C |
| `Integration Analytics` (last 7 days) | aggregate over enrichment refreshes | C |
| `Git Access` status | `project_integration_config` row for github | C |
| `Drive Status` | `project_integration_config` row for gdrive | C |
| `Manage Integrations` button | route to provider config | C |

**Phase A version of this screen** = single "Integrations are coming in Phase C" empty state with a link to docs. Don't ship the page populated with anything until C.

---

### 3.7 `git-repositories-screen.tsx` (Integrations / Git)

100% **Phase C**. Repository search, branches, last-sync — none of these exist as concepts.

Phase A: hide route or show empty state.

---

### 3.8 `pull-requests-screen.tsx` (Integrations / PRs)

100% **Phase C**. PR rows, review load, CI badges — all from GitHub provider enrichment.

Phase A: hide route.

---

### 3.9 `cloud-documents-screen.tsx` (Integrations / Docs)

100% **Phase C**. Drive thumbnails, sync events, owner attribution — all from GDrive provider.

Phase A: hide route.

---

### 3.10 `workflow-settings-screen.tsx` (Workflow Settings)

| Surface | Source | Phase |
|---|---|---|
| Page title + Save button | static | A |
| Settings sections nav (Stages, Status, Automation, Preview) | static | A |
| `Workflow Stages` table | tenants can pick which `workflowStatus` values to expose. Stored as `tenant_settings.engineeringWorkflow.enabledStages` | A — needs one new tenant config method `tenants.config.set` (verify it exists; if not, route via `config.set`) |
| `Status Mapping` table (workflow → parent task status) | static, comes from `WorkflowStatusParentMap` in `workflow_status.go` | A — read-only |
| `Automation Rules` table (e.g. "When PR merged → MERGED") | nothing today | C (depends on integration events) |
| `Settings Preview` panel | derived from current selections | A |

**Phase A reality:** Stages picker is a real settings page. Status Mapping is a read-only reference. Automation rules section is hidden until C.

---

### 3.11 `task-detail-engineering-screen.tsx` — `MarkdownViewerModal`

| Surface | Source | Phase |
|---|---|---|
| Tabs by `doc_type` | `engineering.document.list` | B |
| Markdown content | `engineering.document.get` | B |
| Edit / Save | `engineering.document.upsert` | B |
| Version footer | `document.version`, `document.updated_at` | B |

100% **Phase B**.

---

## 4. The one tricky write path on Phase A

Drag-drop a card from one workflow column to another → updates `team_tasks.metadata.workflowStatus`.

Today goclaw exposes:
- `teams.tasks.update` (need to verify it accepts `metadata` patch — likely yes via the same JSONB merge)

What we **don't** have today: server-side automatic `workflowStatusHistory` append on metadata writes. `AppendWorkflowHistory` exists in Go but isn't called by any handler.

Two options for Phase A:

**Option 1 — client-side append (fast, slightly wrong)**
Engineering app reads current `task.metadata`, appends a history item locally, sends the full updated metadata in `teams.tasks.update`. Race risk if two clients write concurrently.

**Option 2 — small backend addition (1-day add)**
New WS method `teams.tasks.update-workflow-status { task_id, to_status, note? }` that:
1. Loads task
2. Validates `IsValidWorkflowStatus(to_status)`
3. Calls `AppendWorkflowHistory`
4. Updates `metadata.workflowStatus` and `metadata.workflowStatusHistory` and `task.status` (via `WorkflowStatusParentMap`)
5. Writes back atomically
6. Emits `team.task.updated` event

I'd push for Option 2. It's the smallest possible "real" Phase A backend, ~80 lines in `internal/gateway/methods/teams_tasks.go`, and it's the only thing missing for the engineering board to be a real working tool today.

---

## 5. Phase A scope — the buildable slice

```
┌────────────────────────────────────────────────────────────┐
│ Backend additions (smallest possible)                      │
├────────────────────────────────────────────────────────────┤
│ 1. New WS method: teams.tasks.update-workflow-status       │
│    Calls existing AppendWorkflowHistory + WorkflowStatus-  │
│    ParentMap. Wires to existing TaskStore.UpdateTask.      │
│ 2. Optional: tenants.config.set for engineering settings   │
│    (if no equivalent today)                                │
└────────────────────────────────────────────────────────────┘

┌────────────────────────────────────────────────────────────┐
│ Frontend (ui/engineering)                                  │
├────────────────────────────────────────────────────────────┤
│ A. API client                                              │
│    - lift wsClient + protocol.ts from ui/web               │
│    - login screen (paste API key, store, open WS)          │
│    - WorkflowStatus constants ported from workflow_status. │
│      go (single source of truth on the FE side)            │
│                                                            │
│ B. Real screens                                            │
│    - Engineering Layout (chrome, search, sidebar progress) │
│    - Engineering Board (columns by workflowStatus, drag-   │
│      drop, real cards)                                     │
│    - Task Detail Overview (description, metadata, comments,│
│      events timeline, attachments)                         │
│    - Task Detail Engineering (empty state + Move to Review)│
│    - Workflow Settings → Stages picker, read-only Status   │
│      Mapping                                               │
│                                                            │
│ C. Empty-state screens (honest)                            │
│    - Project Dashboard: only metrics + velocity panels     │
│      shown; milestones/sprints replaced with               │
│      "Available in Phase B" cards                          │
│    - Integrations Hub: single "Coming in Phase C" page     │
│      until ready                                           │
│    - Git/PR/Docs sub-routes hidden from nav until C        │
└────────────────────────────────────────────────────────────┘
```

What ships with Phase A:
- Login → real authenticated session
- See your teams → pick one
- See engineering tasks (filtered by workflowStatus) on a kanban
- Drag a card to change workflow stage → backend writes history → other browser tabs receive WS event and update
- Open task → real description, metadata, comments, events timeline, attachments
- Settings page picks which workflow stages your tenant uses

What doesn't ship until B:
- Subtasks
- Engineering documents (markdown viewer modal)
- Engineering-typed comments separate from generic task comments
- Gate buttons (Approve PM, etc.)
- Milestones, sprints

What doesn't ship until C:
- Repo links
- Pull request enrichment
- Cloud document picker / iframe viewer
- Integration provider registry
- All three Integrations Hub sub-pages

---

## 6. Open questions that block Phase A

1. **`teams.tasks.update` shape** — does it accept partial `metadata` patch or require the full task object? If partial, Option 2 in §4 is just "validate + apply". If full, the new method is more justified.
   *To verify:* read `internal/gateway/methods/teams_tasks.go` for the existing handler.
2. **Where does the user's display name come from?** `connect` response includes user_id but not display name. Do we have an endpoint that returns the current user's profile, or do we just show user_id?
   *To verify:* read `agent.identity.get` handler and connect response shape.
3. **API-key creation UX** — is there a self-serve flow today, or only admin-issued? Engineering app needs a key; if admin-only, we need a small docs note.
   *To verify:* check `/v1/api-keys` route.
4. **Workflow stage editing in Settings** — does goclaw have a tenants config WS method, or is everything edited via `config.set` (whole-config)? If the latter, Stages picker is a Phase A1, not blocking.

I deliberately stop here. None of those four questions need answers to ship the engineering board with real workflow data. They're refinements.

---

## 7. What this doc commits us to

- **No dummy data** in any shipped page. If a section can't be backed by real data in the current phase, it's an empty state with a phase label, not fake content.
- **Three integration sub-routes hidden from nav** until Phase C. The Integrations Hub overview page is a single empty state, not a populated dashboard.
- **The one "Move to Review" button is the entire Phase A engineering-tab content**, plus comments. Everything else there is Phase B.
- **Phase A backend cost = one new WS method** (~80 lines). Not a migration, not a new package.

Once you sign off on this scope, the next step (still in explore mode if you want) is reading the four open questions in §6 to confirm Phase A is truly buildable as described, then exiting explore mode to scope tasks.

---

## 8. Implementation notes (post-build, 2026-05-19)

These document deviations between the spec text and the shipped Phase A backend, captured while writing tests in §2 of `engineering-app-phase-a/tasks.md`.

- **Validation error code.** Spec text says invalid `to_status` returns `protocol.ErrValidation`. That error code does not exist in `pkg/protocol/errors.go`. The handler returns `protocol.ErrInvalidRequest` (the generic 400-class code used elsewhere for unknown enum values). The unit test pins the actual behaviour. Fixing this would require either renaming `ErrInvalidRequest` (broad blast radius) or introducing a new `ErrValidation` constant — neither is justified for one new method. Treat this as a doc correction, not a code change.
- **Cross-tenant rejection shape.** Spec text says "cross-tenant attempt returns forbidden". The handler returns `protocol.ErrNotFound` instead — the standard IDOR existence-hiding pattern (do not signal "this exists but you can't touch it"). The store layer's `WHERE tenant_id = $N` clause is the authoritative tenant guard; the handler's team-mismatch check is a defence-in-depth layer above that. The §2.5 unit test exercises team-mismatch (the closest analogue at unit-test scope) and asserts no write occurs.
- **History append on concurrent writes.** The handler's read-modify-write loop on `metadata.workflowStatusHistory` does not use a SELECT FOR UPDATE or an optimistic-concurrency guard. The integration test in §2.6 verifies that under PostgreSQL's default READ COMMITTED isolation with the existing `UpdateTask` JSONB merge, concurrent writes do not lose history entries — the test will fail if a future refactor weakens that guarantee.
