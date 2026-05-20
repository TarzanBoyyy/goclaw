## ADDED Requirements

### Requirement: Integrations hub has four tabs
The system SHALL render tabs: Overview, Git Repositories, Pull Requests, Cloud Documents. Each tab navigates to its corresponding screen.

#### Scenario: Tab navigation works
- **WHEN** user clicks the Pull Requests tab
- **THEN** the pull requests screen is displayed and the tab is marked active

### Requirement: Integrations overview shows connected repositories
The system SHALL render a Connected Repositories panel listing repos with provider, sync status badge, and connection state.

#### Scenario: Connected repo shows green badge
- **WHEN** a repository has status Connected
- **THEN** its badge uses the green color variant

### Requirement: Integrations overview shows PR enrichment summary
The system SHALL render a Pull Request Enrichment panel with counts for Ready for Review, Needs Attention, and Draft.

#### Scenario: Needs attention count renders in red
- **WHEN** the needs attention count is greater than zero
- **THEN** the value is styled with red color

### Requirement: Integrations overview shows CI check status
The system SHALL render a CI Check Status panel with counts for Passed, Failed, and In Progress checks.

#### Scenario: Failed CI count renders in red
- **WHEN** failed CI count is greater than zero
- **THEN** the value is styled with red color

### Requirement: Git repositories tab shows repository table
The system SHALL render a table of connected repositories with columns: Repository, Provider, Default Branch, Last Sync, Status, Actions.

#### Scenario: Repository table renders all connected repos
- **WHEN** the git repositories tab mounts
- **THEN** all connected repositories appear as table rows

### Requirement: Pull requests tab shows PR table with filters
The system SHALL render a PR table with columns: PR, Title, Repository, Author, Reviewers, Status, CI Status, Updated. Filter selects for Repository, Status, Reviewer, CI State SHALL be present.

#### Scenario: PR status badge uses correct color
- **WHEN** a PR has status MERGED
- **THEN** its badge uses the purple color variant

#### Scenario: PR search filters table rows
- **WHEN** user types in the search input
- **THEN** only PR rows matching the query are visible

### Requirement: Cloud documents tab shows document grid
The system SHALL render a grid of cloud documents as doc-cards with thumbnail, title, sync status badge, and owner.

#### Scenario: Stale document shows yellow badge
- **WHEN** a document has sync status stale
- **THEN** its badge uses the yellow color variant

### Requirement: Drive document viewer modal opens on doc-card click
The system SHALL open a Drive viewer modal when user clicks a cloud document card. The modal SHALL show a sandboxed preview area and a metadata sidebar.

#### Scenario: Modal opens on card click
- **WHEN** user clicks a cloud document card
- **THEN** the drive viewer modal is displayed with overlay backdrop

#### Scenario: Modal closes on close button click
- **WHEN** user clicks the close button in the modal header
- **THEN** the modal is dismissed and the underlying screen is visible
