// Shape mirrors internal/store/team_store.go TeamData and TeamTaskData.
// Keep these aligned by hand with the Go structs; the WS protocol is JSON.

export interface TeamData {
  id: string;
  name: string;
  lead_agent_id: string;
  lead_agent_key?: string;
  lead_display_name?: string;
  description?: string;
  status: "active" | "archived";
  settings?: Record<string, unknown>;
  created_by: string;
  created_at?: string;
  updated_at?: string;
  member_count?: number;
}

export type TeamTaskStatus =
  | "pending"
  | "in_progress"
  | "completed"
  | "blocked"
  | "failed"
  | "in_review"
  | "cancelled";

export interface TeamTaskData {
  id: string;
  team_id: string;
  subject: string;
  description?: string;
  status: TeamTaskStatus;
  owner_agent_id?: string;
  owner_agent_key?: string;
  blocked_by?: string[];
  priority: number;
  result?: string;
  user_id?: string;
  channel?: string;
  created_at?: string;
  updated_at?: string;
  task_type?: string;
  task_number?: number;
  identifier?: string;
  created_by_agent_id?: string;
  created_by_agent_key?: string;
  parent_id?: string;
  chat_id?: string;
  locked_at?: string;
  lock_expires_at?: string;
  progress_percent?: number;
  progress_step?: string;
  comment_count?: number;
  attachment_count?: number;
  metadata?: Record<string, unknown>;
}

export interface TeamTaskComment {
  id: string;
  task_id: string;
  agent_id?: string;
  user_id?: string;
  agent_key?: string;
  content: string;
  created_at: string;
}

export interface TeamTaskEvent {
  id: string;
  task_id: string;
  event_type: string;
  actor_type: "agent" | "human";
  actor_id: string;
  data?: Record<string, unknown>;
  created_at: string;
}

export interface TeamTaskAttachment {
  id: string;
  task_id: string;
  team_id: string;
  path: string;
  file_size: number;
  mime_type?: string;
  created_at: string;
  download_url?: string;
}

export interface AgentSummary {
  id: string;
  name?: string;
  display_name?: string;
  emoji?: string;
  agent_key?: string;
}

// --- Workflow status helpers on a task ---

export function getWorkflowStatus(task: TeamTaskData): string {
  const meta = task.metadata as Record<string, unknown> | undefined;
  const ws = meta?.workflowStatus;
  return typeof ws === "string" ? ws : "";
}

export function isEngineeringTask(task: TeamTaskData): boolean {
  return getWorkflowStatus(task) !== "";
}

export interface UpdateWorkflowStatusResult {
  task: TeamTaskData;
  fromStatus: string;
  toStatus: string;
  parentStatus: TeamTaskStatus;
}
