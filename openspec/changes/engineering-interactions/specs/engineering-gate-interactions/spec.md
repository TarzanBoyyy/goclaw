## ADDED Requirements

### Requirement: Gate buttons use authenticated HTTP client

The `EngineeringGateButtons` component SHALL use the `useHttp()` hook for all gate API calls. Raw `fetch()` without auth headers SHALL NOT be used. Every gate call SHALL include the gateway auth token automatically.

#### Scenario: Gate button fires authenticated request
- **WHEN** a user clicks a gate button
- **THEN** the HTTP request includes the gateway auth token and the server processes it (not 401)

#### Scenario: Gate button shows loading state
- **WHEN** a gate API call is in flight
- **THEN** the button shows a spinner and is disabled to prevent double-submission

### Requirement: Gate buttons show success feedback with next-step hint

After a successful gate transition, the system SHALL show a success toast with a message describing what was advanced (e.g. "PM Scope approved — Architecture is now ready").

#### Scenario: PM scope approved
- **WHEN** the "Approve PM Scope" gate succeeds
- **THEN** a success toast shows "PM Scope approved — Architecture subtask is now READY"

#### Scenario: Gate fails with error
- **WHEN** a gate API call returns an error
- **THEN** the error message is shown inline below the button (not just a toast)

### Requirement: Destructive gates require confirmation

Gates that complete a terminal phase (Pass QA, Mark Deploy Complete) SHALL show a Radix AlertDialog confirmation before firing.

#### Scenario: Pass QA confirmation
- **WHEN** a user clicks "Pass QA"
- **THEN** a confirmation dialog appears asking "Are you sure? This will mark QA complete."
- **WHEN** the user confirms
- **THEN** the gate API call fires

#### Scenario: Non-destructive gate fires immediately
- **WHEN** a user clicks "Approve PM Scope"
- **THEN** no confirmation dialog appears — the gate fires immediately with a loading spinner

### Requirement: Gate buttons resolve subtask ID from subtask list

Gate buttons SHALL receive the subtask list as a prop and resolve the correct subtask ID by matching `subtask_type` to the gate's target type. If no matching subtask is found, the button SHALL be hidden.

#### Scenario: Correct subtask targeted
- **WHEN** the gate is "approve-pm-scope" and a `pm_analysis` subtask exists
- **THEN** the API call targets that subtask's ID

#### Scenario: No matching subtask hides button
- **WHEN** the gate is "approve-architecture" but no `architecture` subtask exists
- **THEN** the gate button is not rendered
