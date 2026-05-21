## ADDED Requirements

### Requirement: Background integration refresher runs on a schedule
The system SHALL register a cron job `engineeringIntegrationRefresher` that runs every 5 minutes on the cron scheduler lane. Each tick SHALL refresh up to 100 stale enrichments where `enriched_at < now() - 5m` AND the parent task status is in (`in_progress`, `in_review`).

#### Scenario: Refresher fires on schedule
- **WHEN** 5 minutes have elapsed since the last tick
- **THEN** the refresher queries for stale GitHub enrichments and Drive doc bindings and refreshes them

#### Scenario: Refresher caps at 100 per tick
- **WHEN** more than 100 stale enrichments exist
- **THEN** only the 100 oldest are refreshed in that tick; the rest are deferred to the next tick

#### Scenario: Refresher skips completed tasks
- **WHEN** a parent task has status `completed` or `cancelled`
- **THEN** its enrichments are not refreshed by the background job

### Requirement: Consecutive failure backoff
After 3 consecutive enrichment failures for a single row, the refresher SHALL defer that row's next refresh to at least 1 hour later. The failure count SHALL be stored in `raw` JSONB as `consecutiveFailures`. On a successful refresh, the counter SHALL be reset to 0.

#### Scenario: Three consecutive failures trigger backoff
- **WHEN** a GitHub enrichment fails 3 times in a row
- **THEN** `raw.consecutiveFailures` equals 3 and the row is skipped by the background refresher until `enriched_at < now() - 1h`

#### Scenario: Successful refresh resets failure counter
- **WHEN** a previously failing enrichment succeeds
- **THEN** `raw.consecutiveFailures` is reset to 0 and normal 5-minute refresh cadence resumes

### Requirement: Rate limit awareness
The GitHub refresher SHALL pause background refreshes for a token when `X-RateLimit-Remaining < 200`. On-demand refreshes (user-triggered) SHALL still be allowed with a warning. The Drive refresher SHALL respect Google's 503 backoff guidance with exponential retry up to 3 attempts.

#### Scenario: GitHub rate limit low
- **WHEN** a GitHub API response returns `X-RateLimit-Remaining: 150`
- **THEN** the background refresher pauses for that token until the rate limit resets

#### Scenario: On-demand refresh during rate limit pause
- **WHEN** a user clicks the refresh button while the background refresher is paused
- **THEN** the on-demand refresh proceeds and returns the result (or a rate-limit warning)

### Requirement: WebSocket broadcast on successful refresh
After a successful background refresh, the system SHALL broadcast a WebSocket event so connected clients can update their UI without polling.

#### Scenario: GitHub enrichment refreshed
- **WHEN** the background refresher successfully updates a GitHub enrichment
- **THEN** a `engineering.repo_link.updated` WebSocket event is broadcast to connected clients in the same tenant

#### Scenario: Drive doc refreshed
- **WHEN** the background refresher successfully syncs a Drive doc
- **THEN** a `engineering.drive_doc.updated` WebSocket event is broadcast to connected clients in the same tenant
