## ADDED Requirements

### Requirement: GitHub PR enrichment renders within 5 seconds of attachment

When a user attaches a GitHub PR URL to an engineering task, the card SHALL display PR state, CI status, review state, and diff stats (additions, deletions, changed files) within 5 seconds of the API response returning.

#### Scenario: PR card renders with full enrichment on attach
- **WHEN** a user pastes `https://github.com/org/repo/pull/123` and submits
- **THEN** the API response includes enrichment data and the card renders PR state, CI dot, review state, and diff stats without a separate refresh

#### Scenario: Enrichment failure shows readable error
- **WHEN** the GitHub API returns an error during on-attach enrichment
- **THEN** the card renders with an error badge showing the error message — not a silently empty card

---

### Requirement: GitHub rate-limit awareness prevents 429 cascades

The GitHub enrichment system SHALL pause background refreshes for a tenant token when `X-RateLimit-Remaining < 200`. On-demand refreshes (user-triggered) SHALL still be allowed. The system SHALL NOT cascade 429 errors to multiple tasks simultaneously.

#### Scenario: Background refresher pauses on low rate limit
- **WHEN** a GitHub API response returns `X-RateLimit-Remaining: 150`
- **THEN** the background refresher skips further requests for that token until the rate limit resets, and no 429 errors are logged

#### Scenario: On-demand refresh proceeds during pause
- **WHEN** the background refresher is paused for a token and a user clicks the refresh icon
- **THEN** the on-demand refresh proceeds and returns the result (or a rate-limit warning)

---

### Requirement: Drive doc content lands in content_markdown for vault search

When a Google Drive document is attached and synced, the system SHALL export the document content as markdown and store it in `engineering_task_document.content_markdown`. This makes the document content searchable via the vault hybrid search.

#### Scenario: Drive doc content is searchable after sync
- **WHEN** a Drive document is attached and `SyncDocument` completes
- **THEN** `engineering_task_document.content_markdown` contains the exported markdown content and the document is discoverable via vault search

#### Scenario: Re-sync updates content_markdown
- **WHEN** a user clicks the refresh button on a Drive doc card
- **THEN** `content_markdown` is updated with the latest exported content from Drive

---

### Requirement: CSP restricts iframe sources to Google domains only

The HTTP response headers for the web UI SHALL include a `Content-Security-Policy` header that restricts `frame-src` to `https://docs.google.com` and `https://drive.google.com` only. No wildcard frame sources are permitted.

#### Scenario: CSP header is present and scoped
- **WHEN** any page of the web UI is loaded
- **THEN** the `Content-Security-Policy` response header contains `frame-src https://docs.google.com https://drive.google.com` with no wildcards

#### Scenario: Google Picker JS is allowed by script-src
- **WHEN** the Drive doc panel loads the Google Picker JS from `https://apis.google.com/js/api.js`
- **THEN** the script loads without a CSP violation (script-src includes `https://apis.google.com`)

---

### Requirement: OAuth tokens are never returned in API responses or logged

GitHub PATs and Google OAuth refresh tokens SHALL never appear in any API response body, log line, or error message. Status endpoints return only `{configured: bool, scope?: string, tokenLastUsed?: string}`.

#### Scenario: GitHub status endpoint returns no token value
- **WHEN** a tenant admin calls `GET /v1/integrations/oauth/github/status`
- **THEN** the response contains `configured`, `scope`, and optionally `tokenLastUsed` — never the PAT value

#### Scenario: Google status endpoint returns no token value
- **WHEN** a user calls `GET /v1/integrations/oauth/google/status`
- **THEN** the response contains `connected` and optionally `email` — never the refresh token

#### Scenario: Token not logged on error
- **WHEN** a GitHub API call fails with an auth error
- **THEN** the error log contains the error message and tenant ID but not the PAT value

---

### Requirement: Tenant isolation — GitHub token cannot enrich another tenant's data

A GitHub PAT configured for tenant A SHALL only be used to enrich `engineering_repo_link` rows belonging to tenant A. Cross-tenant enrichment MUST be impossible.

#### Scenario: Enrichment scoped to tenant
- **WHEN** the background refresher runs for tenant A's PAT
- **THEN** only `engineering_github_enrichment` rows whose `engineering_repo_link` belongs to tenant A are refreshed

#### Scenario: Tenant B cannot trigger enrichment with tenant A's token
- **WHEN** a user from tenant B requests enrichment of a repo link
- **THEN** the system uses tenant B's configured PAT (or returns unconfigured error) — never tenant A's PAT

---

### Requirement: SSRF guard rejects non-GitHub and non-Google URLs

The system SHALL validate URLs at creation time. GitHub repo link URLs MUST match `^https://github\.com/[\w.-]+/[\w.-]+`. Google Drive document URLs MUST match `^https://(docs|drive)\.google\.com/`. Any other URL MUST return HTTP 400 with no DB write.

#### Scenario: Non-GitHub URL rejected for repo link
- **WHEN** a caller posts `repo_url = "https://evil.example.com/foo"` with `link_type=pr`
- **THEN** the API returns HTTP 400 and no `engineering_repo_link` row is written

#### Scenario: Non-Google URL rejected for Drive doc
- **WHEN** a caller posts a Drive document URL of `https://evil.example.com/doc`
- **THEN** the API returns HTTP 400 and no `engineering_task_document` row is written

#### Scenario: Valid GitHub PR URL accepted
- **WHEN** a caller posts `repo_url = "https://github.com/org/repo/pull/42"` with `link_type=pr`
- **THEN** the API returns HTTP 201 and the repo link row is created

---

### Requirement: devops agent type has defined permissions

The system SHALL define an `AgentPermission` entry for `agent_type = "devops"` covering `AllowedSubtaskTypes`, `AllowedToStatuses`, `CanEditDocTypes`, `CanAddRepoLinks`, and `CanResolveBlocked`. The `devops` type SHALL own `deploy` subtasks and SHALL NOT be able to touch implementation or review subtasks.

#### Scenario: DevOps agent can update deploy subtask status
- **WHEN** an agent with `agent_type=devops` calls `update_subtask_status` on a subtask of `subtask_type=deploy`
- **THEN** the call succeeds for allowed target statuses (READY, IN_PROGRESS, BLOCKED, COMPLETED via human gate, CANCELLED)

#### Scenario: DevOps agent cannot touch implementation subtasks
- **WHEN** an agent with `agent_type=devops` calls `update_subtask_status` on a subtask of `subtask_type=backend_implementation`
- **THEN** the call returns `ErrUnauthorizedTransition` and the subtask is unchanged

#### Scenario: DevOps agent can write rollout plan document
- **WHEN** an agent with `agent_type=devops` calls `write_document` with `doc_type=rollout_plan`
- **THEN** the call succeeds and the document is created or updated
