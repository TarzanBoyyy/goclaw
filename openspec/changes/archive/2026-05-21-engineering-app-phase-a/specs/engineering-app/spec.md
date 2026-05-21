## ADDED Requirements

### Requirement: Separate engineering app at /engineering/

The system SHALL provide a separate Vite + React + TypeScript application located at `ui/engineering/` and served at the path `/engineering/` on the same origin as the main goclaw UI. The application MUST NOT depend on `ui/web/` source files at runtime; reuse SHALL happen by copy at build time, not by runtime imports.

#### Scenario: Visit /engineering/ on a fresh install
- **WHEN** an authenticated user navigates to `/engineering/`
- **THEN** the engineering app loads its own bundle (`ui/engineering/dist/`) without loading the main `ui/web` bundle.

#### Scenario: ui/web continues to work without ui/engineering
- **WHEN** the engineering app is broken or undeployed
- **THEN** the main `ui/web` site loads and operates without any visible regression.

### Requirement: Login flow with admin-issued API key

The engineering app SHALL accept an admin-issued API key plus an optional tenant slug at a login screen, persist both in browser `localStorage`, and use them to open a goclaw WebSocket session via the existing `connect` frame. The system MUST NOT require any new server-side auth endpoint in this phase.

#### Scenario: First launch, paste key, connect
- **WHEN** a user pastes a valid API key and submits
- **THEN** the app sends `connect { token, user_id, tenant_hint }` over the WebSocket and receives `protocol`, `role`, `user_id`, `tenant_id`, `tenant_name`, `tenant_slug`, `edition`.

#### Scenario: Persisted credentials reused on reload
- **WHEN** the user reloads the app after a successful login
- **THEN** the app reads token + tenant slug from `localStorage` and reconnects without prompting for credentials.

#### Scenario: Invalid key
- **WHEN** the user pastes an invalid or revoked API key
- **THEN** the WebSocket `connect` returns an unauthorized error and the login screen displays a clear message and clears the persisted credentials.

### Requirement: Engineering app uses goclaw's existing WebSocket protocol

The engineering app SHALL communicate with goclaw exclusively through the existing WebSocket method names declared in `pkg/protocol/methods.go` and consumed by `ui/web/src/api/protocol.ts`. The app MUST NOT introduce alternative method names for read paths in Phase A.

#### Scenario: Read teams
- **WHEN** the app needs to list teams
- **THEN** it calls `teams.list` with the existing parameter shape and renders the existing `TeamData` response.

#### Scenario: Read tasks
- **WHEN** the app needs the tasks for a team
- **THEN** it calls `teams.tasks.list` and renders the existing `TeamTaskData` response.

#### Scenario: Read task detail
- **WHEN** the app opens a task detail page
- **THEN** it calls `teams.tasks.get` and renders description, metadata, comments, events timeline, and attachments from the existing response.

### Requirement: Engineering filter via workflowStatus metadata

The engineering app SHALL display only tasks whose `metadata.workflowStatus` is a non-empty string. Filtering MAY be performed client-side in Phase A.

#### Scenario: Mixed task list
- **WHEN** `teams.tasks.list` returns tasks with and without `metadata.workflowStatus`
- **THEN** the engineering app shows only the tasks where `metadata.workflowStatus` is set.

#### Scenario: Promote a task into the engineering app
- **WHEN** a user calls the substatus update method (see `engineering-workflow-status` capability) on a task that previously had no substatus
- **THEN** the task subsequently appears in the engineering app's list views.

### Requirement: Engineering Board renders columns by workflowStatus

The engineering app SHALL render a kanban board whose columns are the substatus values defined by `internal/store/workflow_status.go`. Cards SHALL show identifier, subject, owner, priority, progress, comment count, and attachment count. Drag-and-drop between columns SHALL invoke the engineering substatus update method.

#### Scenario: Board groups tasks by substatus
- **WHEN** the board page loads with engineering tasks
- **THEN** each task appears in the column matching its `metadata.workflowStatus` value.

#### Scenario: Drag a card between columns
- **WHEN** the user drags a card from `DRAFT` to `IN_DEV`
- **THEN** the app calls `teams.tasks.update-workflow-status { task_id, to_status: "IN_DEV" }` and on success refreshes the card without a full page reload.

#### Scenario: Server rejects invalid transition
- **WHEN** the substatus update returns an error
- **THEN** the card returns to its original column and a user-visible error toast is shown.

### Requirement: Task Detail Overview renders real task data

The engineering app SHALL render a Task Detail Overview screen sourced from `teams.tasks.get`. The screen MUST show description, metadata fields (identifier, created/updated dates, priority, owner, status), comments, event timeline, and attachments. The screen MUST NOT show invented fields.

#### Scenario: Open a task
- **WHEN** the user navigates to `/task/:taskId/overview`
- **THEN** the page loads `teams.tasks.get` and renders the response.

#### Scenario: Add a comment
- **WHEN** the user submits a comment
- **THEN** the app calls `teams.tasks.comment`, the new comment appears in the list, and any other open client receives the `team.task.commented` event and updates.

### Requirement: Task Detail Engineering shell with Move-to-Review action

The engineering app SHALL render a Task Detail Engineering screen that contains: a Move-to-Review button (calls the substatus update method with `to_status: "IN_REVIEW"`), the existing task comments, and labelled empty states for subtasks, documents, repo links, and human gates. The screen MUST NOT render fake subtasks, fake documents, fake repo links, or fake gate buttons.

#### Scenario: Move to Review
- **WHEN** the user clicks "Move to Review"
- **THEN** the app calls `teams.tasks.update-workflow-status { to_status: "IN_REVIEW" }` and refreshes the task.

#### Scenario: Phase B sections shown as empty states
- **WHEN** the engineering tab renders
- **THEN** the Subtasks, Documents, Repo Links, and Gates sections each display a placeholder labelled "Available in Phase B" or "Phase C".

### Requirement: Project Dashboard shows only derivable metrics

The engineering app SHALL render a Project Dashboard with metric cards (Total tasks, In Progress, Blocked, In Review, Completed) derived from `teams.tasks.list`, a velocity chart derived from `teams.events.list`, and a Top Blockers list filtered to tasks whose `metadata.workflowStatus` starts with `BLOCKED_`. Milestone, Sprint, and Automation panels MUST NOT be shown.

#### Scenario: Metrics for a non-empty team
- **WHEN** the dashboard loads
- **THEN** every metric card shows a number computed from real task data.

#### Scenario: Empty team
- **WHEN** the dashboard loads for a team with no engineering tasks
- **THEN** every metric card shows zero, the velocity chart shows zero bars, and the blockers panel renders an empty state.

### Requirement: Workflow Settings page is read-only

The engineering app SHALL render a Workflow Settings page that displays the `WorkflowStatusParentMap` from `internal/store/workflow_status.go` as a read-only reference table. The page MUST NOT include automation rules or write controls in this phase.

#### Scenario: View status mapping
- **WHEN** the user opens Workflow Settings
- **THEN** the page lists every workflow substatus and the parent task status it maps to.

### Requirement: Integrations Hub hidden until Phase C

The engineering app SHALL NOT render an Integrations Hub navigation entry, and the routes for Git Repositories, Pull Requests, Cloud Documents, and Integrations Overview MUST NOT be reachable through the app's UI in Phase A.

#### Scenario: Phase A nav
- **WHEN** the layout renders the sidebar
- **THEN** no entry labelled Integrations is visible and the Git/PRs/Docs routes are not linked.

### Requirement: Layout user block shows real identity from connect response

The layout's user block SHALL display the `user_id` and `tenant_name` returned by the `connect` response. The block MUST NOT show invented display names, role titles, or organisation labels.

#### Scenario: Authenticated user block
- **WHEN** the user is authenticated against tenant `acme`
- **THEN** the layout shows `user_id` (truncated if longer than 18 characters) and `tenant_name = "Acme"` in the user block.

### Requirement: Honest empty-state policy

Every screen, panel, and tab in the engineering app SHALL either render real data sourced from goclaw, or render an explicit empty state labelled with the phase that will deliver it. The application MUST NOT include hardcoded fixtures, sample data, or placeholder content presented as real.

#### Scenario: Phase B feature placeholder
- **WHEN** a screen needs Subtasks, Documents, or Engineering-typed comments
- **THEN** it renders a labelled empty state mentioning Phase B, not example rows.

#### Scenario: Phase C feature placeholder
- **WHEN** a screen needs PR enrichment, repo lists, or Drive documents
- **THEN** the screen is hidden from nav until Phase C.

### Requirement: Reverse-proxy compatibility

The engineering app's bundler SHALL set `base: "/engineering/"` so the built assets resolve correctly when served behind a reverse proxy that maps `/engineering/*` to the SPA build directory and `/v1/*` plus the WebSocket upgrade to goclaw on the same origin.

#### Scenario: Built bundle assets
- **WHEN** the production bundle is built and served at `/engineering/`
- **THEN** all asset URLs in `index.html` start with `/engineering/`.
