## ADDED Requirements

### Requirement: Team board "Create task" opens a real task creation dialog

The "Create task" button on the team board SHALL open a dialog that allows users to create a new task directly. It SHALL NOT show a toast saying "Create via chat".

#### Scenario: Create task button opens dialog
- **WHEN** a user clicks the "Create task" button on the team board
- **THEN** a dialog opens with fields: subject (required), description (optional), priority (select), owner agent (select)

#### Scenario: Task created successfully
- **WHEN** a user fills in the subject and submits
- **THEN** the task is created via the `teams.tasks.create` WS method, the dialog closes, and the board refreshes

#### Scenario: Task creation fails
- **WHEN** the API call returns an error
- **THEN** the error is shown inline in the dialog and the dialog stays open

#### Scenario: Cancel closes dialog without creating
- **WHEN** a user clicks Cancel or presses Escape
- **THEN** the dialog closes and no task is created

### Requirement: Markdown modal shows save feedback

The `EngineeringMarkdownModal` save button SHALL show a loading state while saving, a success toast on completion, and an inline error on failure.

#### Scenario: Save succeeds
- **WHEN** a user edits a document and clicks Save
- **THEN** the button shows a spinner, then a success toast "Document saved", and the modal returns to view mode

#### Scenario: Save fails
- **WHEN** the save API call returns an error
- **THEN** an inline error message appears below the textarea and the user can retry

#### Scenario: Unsaved changes guard
- **WHEN** a user has unsaved edits and tries to close the modal
- **THEN** a confirmation prompt warns "You have unsaved changes. Discard them?"
