## ADDED Requirements

### Requirement: Drag-and-drop shows drop target highlight

When a subtask card is being dragged, the destination column SHALL highlight with a ring and tinted background to indicate it is a valid drop target.

#### Scenario: Card dragged over valid column
- **WHEN** a user drags a subtask card over a status column
- **THEN** the column shows a `ring-2 ring-primary/40 bg-primary/5` highlight

#### Scenario: Card dragged away from column
- **WHEN** a user drags a card away from a column it was hovering over
- **THEN** the highlight is removed immediately

### Requirement: Drag-and-drop shows error toast on failed status change

When a drag-and-drop status change fails (API error), the system SHALL show an error toast and revert the card to its original column.

#### Scenario: Status change API fails
- **WHEN** a user drops a card in a new column and the API call returns an error
- **THEN** the card reverts to its original column and a toast shows the error message

#### Scenario: Status change succeeds
- **WHEN** a user drops a card in a new column and the API call succeeds
- **THEN** the card stays in the new column with no toast

### Requirement: Gate buttons are labeled per gate type

The `EngineeringGateButtons` component SHALL render buttons with specific labels per gate: "Approve PM Scope", "Approve Architecture", "Move to Review", "Approve Review", "Pass QA". Labels SHALL be i18n'd.

#### Scenario: PM gate button visible
- **WHEN** a `pm_analysis` subtask is in `IN_PROGRESS` or `IN_REVIEW` state
- **THEN** a button labeled "Approve PM Scope" is visible

#### Scenario: Architecture gate button visible
- **WHEN** an `architecture` subtask is in `IN_REVIEW` state
- **THEN** a button labeled "Approve Architecture" is visible

### Requirement: Task panel cards are clickable and navigate to team board

Each task card in the `TaskPanel` SHALL be clickable. Clicking navigates to the team board (`/teams/:teamId`) so the user can see the full task context.

#### Scenario: Task card clicked with teamId available
- **WHEN** a user clicks a task card in the panel and `teamId` is known
- **THEN** the browser navigates to `/teams/{teamId}`

#### Scenario: Task card clicked without teamId
- **WHEN** a user clicks a task card and no `teamId` is available
- **THEN** no navigation occurs (card is not clickable)
