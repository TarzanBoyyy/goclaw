## ADDED Requirements

### Requirement: Drive doc binding table

The system SHALL define `engineering_drive_doc` with a 1:1 FK to `engineering_task_document(id)` `ON DELETE CASCADE` and `UNIQUE` constraint on `document_id`. Fields per `GOCLAW_ENGINEERING_WORKFLOW_EXTENSION_PLAN.md` §18.1: `drive_file_id`, `drive_mime`, `drive_url`, `embed_url`, `thumbnail_url`, `owner_email`, `drive_modified`, `last_synced_at`, `sync_error`, `raw` JSONB.

#### Scenario: Migration applies on PG and SQLite
- **WHEN** the Drive migration runs against fresh PG and the SQLite mirror is initialised on a fresh desktop install
- **THEN** the table exists in both with correct columns and indexes on `document_id` and `drive_file_id`.

### Requirement: doc_type "drive" recognised

The `engineering_task_document.doc_type` field SHALL accept the value `drive` alongside existing types. Documents of `doc_type=drive` MUST have a corresponding `engineering_drive_doc` row.

#### Scenario: Drive doc is a first-class engineering document
- **WHEN** a Drive doc is attached to a task
- **THEN** `engineering_task_document` has `doc_type=drive` and `engineering_drive_doc` has the binding row.

### Requirement: Per-user Google OAuth

The system SHALL store Google refresh tokens per user in `oauth_credentials`, AES-256-GCM encrypted via `internal/crypto/`. Access tokens MUST NOT be persisted; they are minted on demand from the refresh token. Scopes: `drive.readonly` + `drive.file`.

#### Scenario: Refresh token revoked after persistent failure only
- **WHEN** the first `invalid_grant` error occurs on a token
- **THEN** the system marks the affected sync row with an error but does NOT invalidate the refresh token.
- **WHEN** the third consecutive `invalid_grant` error occurs
- **THEN** the system invalidates the refresh token and prompts the user to re-authorize.

### Requirement: Drive URL validation (SSRF guard)

The system SHALL validate Drive URLs at document-creation time against `^https://(docs|drive)\.google\.com/`. Anything else MUST return HTTP 400 with no DB write.

#### Scenario: Non-Google URL rejected
- **WHEN** a caller posts `drive_url = "https://malicious.example.com/foo"` with `doc_type=drive`
- **THEN** the API returns 400 and no rows are written.

### Requirement: Picker token route

The system SHALL expose `GET /v1/integrations/drive/picker-token` returning a short-lived (1h) JWT scoped to the caller's Google OAuth, plus the project's developer key. Auth: any authenticated user with valid Google OAuth.

#### Scenario: Picker token issued
- **WHEN** an authenticated user with valid Google OAuth requests a picker token
- **THEN** the response contains `{ token, expiresAt, developerKey }` and `expiresAt` is roughly 1 hour from now.

#### Scenario: User without OAuth gets redirect hint
- **WHEN** an authenticated user without Google OAuth requests a picker token
- **THEN** the response is 401 with a body indicating to start OAuth at `/v1/integrations/oauth/google/start`.

### Requirement: On-attach synchronous sync

When a `doc_type=drive` document is created, the system SHALL synchronously call `drive.SyncDocument(ctx, documentID)` before returning the API response. Sync fetches metadata + exports `text/markdown` + writes the binding row + updates `engineering_task_document.content_markdown`.

#### Scenario: Picker selection lands fully synced
- **WHEN** a user picks a Drive doc via the Picker UI
- **THEN** the API response contains both the document and the binding with metadata + content already populated.

### Requirement: On-demand refresh route

The system SHALL expose `POST /v1/tasks/:taskId/engineering/documents/:id/refresh` that re-syncs the bound Drive doc. Auth: caller must have parent task access. On error, `content_markdown` MUST NOT be overwritten — the last good content is preserved.

#### Scenario: Refresh updates metadata and content
- **WHEN** a user clicks refresh on a Drive doc card
- **THEN** the API returns the updated binding with fresh `last_synced_at` and the document's `content_markdown` reflects the latest Drive content.

#### Scenario: Refresh failure preserves last good content
- **WHEN** the refresh fails (e.g. 503 from Google)
- **THEN** `sync_error` is set but `content_markdown` retains its previous value.

### Requirement: Iframe security

The frontend SHALL embed Drive docs via `<iframe>` with `sandbox="allow-scripts allow-same-origin allow-popups allow-forms"`, `referrerpolicy="no-referrer-when-downgrade"`, `loading="lazy"`. The server CSP SHALL include `frame-src https://docs.google.com https://drive.google.com` and no wildcards.

#### Scenario: CSP locks iframe origin
- **WHEN** the response includes a CSP header
- **THEN** `frame-src` lists exactly `https://docs.google.com` and `https://drive.google.com` and no other origins.

### Requirement: Vault searchability

Drive doc content SHALL flow into `engineering_task_document.content_markdown` so it is searchable via the existing vault hybrid search. The Drive binding (`engineering_drive_doc`) SHALL hold only Drive-specific fields; content does not duplicate.

#### Scenario: Drive doc surfaces in vault search
- **WHEN** a Drive doc is attached and synced
- **THEN** the document's content is searchable via `vault_documents` keyword and vector queries alongside in-app engineering documents.

### Requirement: Aggregate engineering payload includes Drive binding

`GET /v1/tasks/:taskId/engineering` SHALL include a `drive` object inside each `documents` entry where `doc_type=drive`. Documents of other types SHALL omit the field.

#### Scenario: Payload shape per spec §20.2
- **WHEN** the API returns the aggregate payload for a task with both an in-app architecture plan and a Drive coding plan
- **THEN** the architecture plan entry includes `contentMarkdown` and `version` only; the Drive entry includes `drive` with at minimum `driveFileId`, `driveMime`, `driveUrl`, `embedUrl`, `lastSyncedAt`.

### Requirement: Frontend Drive viewer modal

The system SHALL provide `DriveDocViewer`, a full-screen modal on mobile (`max-sm:inset-0`) and large centered modal on desktop (`sm:max-w-6xl`), embedding the Drive iframe and a metadata sidebar (title, owner, modified, sync state, file ID, View on Drive link).

#### Scenario: Viewer opens from doc card
- **WHEN** a user clicks a `DriveDocCard`
- **THEN** the viewer opens with the iframe loading the `embed_url` and the metadata sidebar populated.

### Requirement: Revocation flow

Revoking the user's Google token SHALL: call Google's revoke endpoint, remove the `oauth_credentials` row, and leave existing `engineering_drive_doc` rows intact (read-only — no further sync until reauth). UI MUST disable refresh buttons on cards bound to the revoked user.

#### Scenario: Revoke disables future syncs but preserves data
- **WHEN** a user revokes their Google token via Settings
- **THEN** existing Drive documents remain visible in the UI but their refresh button is disabled and a tooltip indicates re-authorization is required.

### Requirement: Error handling per status code

The system SHALL map Google API error codes per `GOCLAW_ENGINEERING_WORKFLOW_EXTENSION_PLAN.md` §19.6:
- 401 `invalid_grant`: mark `sync_error`, prompt reauth on next view, invalidate refresh token only after 3 consecutive failures.
- 403 `storageQuotaExceeded`: permanent error, refresh disabled.
- 404 `fileNotFound`: permanent error, UI offers "remove" button.
- 503 transient: exponential backoff up to 3 retries.

#### Scenario: 404 marks doc as removed
- **WHEN** a Drive doc is deleted on Google's side and the next sync returns 404
- **THEN** `sync_error="fileNotFound"`, the refresh button is disabled, and the UI exposes a remove action.
