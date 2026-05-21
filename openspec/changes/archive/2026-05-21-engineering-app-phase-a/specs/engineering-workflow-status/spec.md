## ADDED Requirements

### Requirement: WebSocket method teams.tasks.update-workflow-status

The system SHALL expose a WebSocket RPC method named `teams.tasks.update-workflow-status` that is the sole supported write path for `team_tasks.metadata.workflowStatus` and the parent `team_tasks.status` it implies. The method MUST be registered in the gateway router and MUST NOT bypass the existing tenant scoping or team-write authorization predicates that apply to `teams.tasks.assign` and `teams.tasks.comment`.

#### Scenario: Method is registered and discoverable
- **WHEN** a client lists or invokes the method
- **THEN** the gateway router resolves it and the method name appears in `pkg/protocol/methods.go` as `MethodTeamsTaskUpdateWorkflowStatus = "teams.tasks.update-workflow-status"`.

#### Scenario: Caller without team write access
- **WHEN** an authenticated user without write access to the target team invokes the method
- **THEN** the method returns `protocol.ErrForbidden` and does not modify any task.

### Requirement: Validate substatus against WorkflowStatusParentMap

The method SHALL reject any `to_status` value that is not present as a key in `store.WorkflowStatusParentMap`. Validation SHALL use the existing `store.IsValidWorkflowStatus` predicate.

#### Scenario: Unknown substatus
- **WHEN** the caller sends `to_status: "BANANAS"`
- **THEN** the method returns a validation error and does not modify the task.

#### Scenario: Known substatus
- **WHEN** the caller sends `to_status: "IN_DEV"`
- **THEN** validation passes and the method proceeds to update.

### Requirement: Append history via store.AppendWorkflowHistory

The method SHALL call `store.AppendWorkflowHistory(metadata, fromStatus, toStatus, actor, note)` exactly once per successful transition, with `actor` set to the authenticated `user_id` and `note` set to the optional `note` parameter. The method MUST NOT append history when `fromStatus == toStatus`.

#### Scenario: Real transition appends one history entry
- **WHEN** a task moves from `DRAFT` to `IN_DEV`
- **THEN** `metadata.workflowStatusHistory` gains exactly one new entry with `from = "DRAFT"`, `to = "IN_DEV"`, `actor = user_id`, and an RFC3339 `at` timestamp.

#### Scenario: Idempotent same-state transition
- **WHEN** the caller sends `to_status` equal to the current substatus
- **THEN** the method returns success without appending a history entry and without changing `task.status`.

### Requirement: Mirror parent task.status from substatus

The method SHALL set `task.status` to `store.ParentStatusFromWorkflow(toStatus)` in the same write transaction that updates `metadata.workflowStatus` and `metadata.workflowStatusHistory`.

#### Scenario: Substatus implies parent change
- **WHEN** a task moves from `DRAFT` (parent `pending`) to `IN_DEV` (parent `in_progress`)
- **THEN** `task.status` is updated to `in_progress` in the same persisted update as `metadata.workflowStatus`.

#### Scenario: Substatus implies same parent
- **WHEN** a task moves from `IN_DEV` (parent `in_progress`) to `IN_REVIEW` (parent `in_progress`)
- **THEN** `task.status` remains `in_progress` and the metadata reflects the new substatus.

### Requirement: Emit team.task.updated event

On successful substatus transition, the method SHALL emit the existing `team.task.updated` event over the goclaw event bus. The event payload MUST allow other clients to refresh the affected task by id.

#### Scenario: Other client sees update
- **WHEN** client A invokes the method and succeeds
- **THEN** any other client subscribed to the team receives `team.task.updated` with the affected `task_id`.

### Requirement: Atomic write with optimistic concurrency

The method SHALL persist both `metadata.workflowStatus` (and the appended history) and `task.status` atomically. If the underlying store supports an optimistic concurrency check based on the previous substatus, the method SHOULD use it; otherwise the method SHALL serialise concurrent writes via the existing TaskStore update mechanism.

#### Scenario: Two concurrent transitions
- **WHEN** two clients invoke the method on the same task with different `to_status` values at the same time
- **THEN** the writes are serialised and both produce valid history entries; the final substatus is the one applied last.

### Requirement: Response shape

A successful response SHALL include the updated `TeamTaskData`, the previous substatus (which MAY be empty), the new substatus, and the resulting parent task status.

#### Scenario: Successful response
- **WHEN** the method succeeds
- **THEN** the response contains fields `task`, `from_status`, `to_status`, and `parent_status`, and the values of `task.status` and `parent_status` agree.

### Requirement: Authorization parity with other task writes

The method SHALL apply the same authorization checks as `teams.tasks.assign` for the target team and tenant. The method MUST NOT widen the access surface relative to existing task write methods.

#### Scenario: Cross-tenant attempt
- **WHEN** a user authenticated against tenant A invokes the method on a task belonging to tenant B
- **THEN** the method returns a forbidden error and the task in tenant B is not modified.
