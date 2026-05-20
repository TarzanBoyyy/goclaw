// Wire format types — must match Go pkg/protocol/.

export const PROTOCOL_VERSION = 3;

// --- Frame types ---

export interface RequestFrame {
  type: "req";
  id: string;
  method: string;
  params?: Record<string, unknown>;
}

export interface ResponseFrame {
  type: "res";
  id: string;
  ok: boolean;
  payload?: unknown;
  error?: ErrorShape;
}

export interface EventFrame {
  type: "event";
  event: string;
  payload?: unknown;
  seq?: number;
}

export interface ErrorShape {
  code: string;
  message: string;
  details?: unknown;
  retryable?: boolean;
  retryAfterMs?: number;
}

// --- RPC method names (subset relevant to engineering Phase A) ---
// Mirror pkg/protocol/methods.go exactly. Adding new methods here is fine,
// but DO NOT diverge from the Go constant value.

export const Methods = {
  CONNECT: "connect",
  HEALTH: "health",

  TEAMS_LIST: "teams.list",
  TEAMS_GET: "teams.get",

  TEAMS_TASK_LIST: "teams.tasks.list",
  TEAMS_TASK_GET: "teams.tasks.get",
  TEAMS_TASK_GET_LIGHT: "teams.tasks.get-light",
  TEAMS_TASK_COMMENT: "teams.tasks.comment",
  TEAMS_TASK_COMMENTS: "teams.tasks.comments",
  TEAMS_TASK_EVENTS: "teams.tasks.events",
  TEAMS_TASK_CREATE: "teams.tasks.create",
  TEAMS_TASK_DELETE: "teams.tasks.delete",
  TEAMS_TASK_ASSIGN: "teams.tasks.assign",
  TEAMS_TASK_UPDATE_WORKFLOW_STATUS: "teams.tasks.update-workflow-status",

  TEAMS_EVENTS_LIST: "teams.events.list",

  AGENTS_LIST: "agents.list",
} as const;

// --- Event names ---
// Mirror pkg/protocol/events.go.

export const Events = {
  TEAM_TASK_CREATED: "team.task.created",
  TEAM_TASK_UPDATED: "team.task.updated",
  TEAM_TASK_CLAIMED: "team.task.claimed",
  TEAM_TASK_COMPLETED: "team.task.completed",
  TEAM_TASK_CANCELLED: "team.task.cancelled",
  TEAM_TASK_FAILED: "team.task.failed",
  TEAM_TASK_REVIEWED: "team.task.reviewed",
  TEAM_TASK_APPROVED: "team.task.approved",
  TEAM_TASK_REJECTED: "team.task.rejected",
  TEAM_TASK_PROGRESS: "team.task.progress",
  TEAM_TASK_COMMENTED: "team.task.commented",
  TEAM_TASK_ASSIGNED: "team.task.assigned",
  TEAM_TASK_DISPATCHED: "team.task.dispatched",
  TEAM_TASK_DELETED: "team.task.deleted",
  TEAM_TASK_ATTACHMENT_ADDED: "team.task.attachment_added",
} as const;

export const TEAM_TASK_EVENTS: Set<string> = new Set([
  Events.TEAM_TASK_CREATED,
  Events.TEAM_TASK_UPDATED,
  Events.TEAM_TASK_CLAIMED,
  Events.TEAM_TASK_COMPLETED,
  Events.TEAM_TASK_CANCELLED,
  Events.TEAM_TASK_FAILED,
  Events.TEAM_TASK_REVIEWED,
  Events.TEAM_TASK_APPROVED,
  Events.TEAM_TASK_REJECTED,
  Events.TEAM_TASK_PROGRESS,
  Events.TEAM_TASK_COMMENTED,
  Events.TEAM_TASK_ASSIGNED,
  Events.TEAM_TASK_DISPATCHED,
  Events.TEAM_TASK_DELETED,
  Events.TEAM_TASK_ATTACHMENT_ADDED,
]);
