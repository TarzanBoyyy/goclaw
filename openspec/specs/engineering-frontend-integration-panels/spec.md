## ADDED Requirements

### Requirement: RepoLinkPanel displays and manages repository links
The `RepoLinkPanel` component SHALL display all `engineering_repo_link` rows for a task, show GitHub enrichment data (PR state, CI status, review state, diff stats) when available, and provide an "Add link" dialog for pasting a GitHub URL.

#### Scenario: Panel shows PR enrichment
- **WHEN** a repo link has `link_type=pr` and enrichment data exists
- **THEN** the card shows PR state, CI status dot, review state, additions/deletions, and last enriched time

#### Scenario: Add link dialog validates URL
- **WHEN** a user pastes a non-GitHub URL in the add-link dialog
- **THEN** the dialog shows a validation error and does not submit

#### Scenario: Stale enrichment shows warning
- **WHEN** enrichment data exists but `enrich_error` is set
- **THEN** an `IntegrationStatusBadge` with error state is shown on the card with the error text in a tooltip

### Requirement: DriveDocPanel displays and manages Google Drive documents
The `DriveDocPanel` component SHALL display all `engineering_task_document` rows with `doc_type=drive`, show Drive metadata (thumbnail, owner, modified time, sync state), provide a "Pick from Drive" button that opens the Google Picker JS, and allow opening the `DriveDocViewer` modal.

#### Scenario: Pick from Drive opens Picker
- **WHEN** a user clicks "Pick from Drive" and has a valid Google OAuth token
- **THEN** the Google Picker JS dialog opens scoped to the user's Drive

#### Scenario: No Google OAuth redirects to connect
- **WHEN** a user clicks "Pick from Drive" and has no Google OAuth token
- **THEN** the user is redirected to the Google OAuth connect flow and returned to the panel after authorization

#### Scenario: Drive doc card opens viewer
- **WHEN** a user clicks a Drive doc card
- **THEN** the `DriveDocViewer` modal opens with the Drive iframe embedded

### Requirement: EngineeringWorkflowSection wires integration panels
The `EngineeringWorkflowSection` component SHALL include two collapsible sections: **Repositories** (renders `RepoLinkPanel`) and **Documents** (renders `DriveDocPanel` for Drive docs alongside existing in-app markdown docs).

#### Scenario: Repositories section renders repo links
- **WHEN** the Engineering tab is open and repo links exist
- **THEN** the Repositories collapsible section shows all repo link cards

#### Scenario: Documents section renders Drive docs
- **WHEN** the Engineering tab is open and Drive docs exist
- **THEN** the Documents collapsible section shows Drive doc cards alongside in-app doc view buttons

### Requirement: EngineeringSubtaskCard shows integration indicators
The `EngineeringSubtaskCard` SHALL display small indicator icons when the parent task has linked integrations: a GitHub icon if any PR is linked, a Drive icon if any Drive doc is attached, and a CI status dot if the PR has a CI state.

#### Scenario: Card shows GitHub PR indicator
- **WHEN** the parent task has at least one repo link with `link_type=pr`
- **THEN** a GitHub icon is shown on the subtask card

#### Scenario: Card shows CI status dot
- **WHEN** the linked PR has `ciState=success`
- **THEN** a green CI dot is shown; `failure` shows red; `pending` shows yellow
