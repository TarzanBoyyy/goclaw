## ADDED Requirements

### Requirement: Workflow settings has a settings sidebar nav
The system SHALL render a sidebar navigation with items: General, Workflow, Status Mapping, Automation Rules, Notifications, Permissions, Integrations, Webhooks, Audit Logs. The active item SHALL be visually highlighted.

#### Scenario: Active nav item is highlighted
- **WHEN** the Workflow settings item is active
- **THEN** it uses the primary button style with accent background

### Requirement: Workflow settings shows workflow stages table
The system SHALL render a Workflow Stages panel with a table listing stages: Order, Status, Description, Active toggle, Human Gate indicator, and Edit/Delete actions.

#### Scenario: Active stage shows green badge
- **WHEN** a workflow stage has active status On
- **THEN** its Active cell shows a green badge labeled "On"

#### Scenario: Human gate stage shows indicator
- **WHEN** a workflow stage requires human gate approval
- **THEN** the Human Gate column shows "Human" text

#### Scenario: Edit button is present per stage row
- **WHEN** the workflow stages table renders
- **THEN** each row has Edit and Delete action buttons

### Requirement: Workflow settings shows status mapping panel
The system SHALL render a Status Mapping panel showing how internal workflow statuses map to external tool statuses (e.g. GitHub PR states).

#### Scenario: Status mapping panel renders
- **WHEN** the settings screen mounts with the Workflow nav item active
- **THEN** the Status Mapping panel is visible below the Workflow Stages panel

### Requirement: Workflow settings shows automation rules panel
The system SHALL render an Automation Rules panel listing configured rules with trigger, action, and enabled/disabled state.

#### Scenario: Automation rules panel renders
- **WHEN** the settings screen mounts
- **THEN** the Automation Rules panel is visible with at least the column headers

### Requirement: Workflow settings has a right-rail preview panel
The system SHALL render a 330px right-rail panel showing a live preview or summary of the current settings configuration.

#### Scenario: Right-rail preview renders
- **WHEN** the settings screen mounts at desktop width
- **THEN** a right-rail panel is visible alongside the main settings content

#### Scenario: Right-rail hides on tablet breakpoint
- **WHEN** viewport width is 1180px or less
- **THEN** the settings layout collapses to single column

### Requirement: Workflow settings Save Changes button triggers toast
The system SHALL render a Save Changes primary button in the page header. Clicking it SHALL show a toast confirmation.

#### Scenario: Save button shows toast
- **WHEN** user clicks the Save Changes button
- **THEN** a toast notification confirms the settings were saved
