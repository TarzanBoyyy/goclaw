import type { TeamTaskData } from "./team";

export const ENGINEERING_STATUSES = [
  "DRAFT",
  "NEED_CLARIFICATION",
  "READY",
  "IN_PROGRESS",
  "IN_REVIEW",
  "QA_TESTING",
  "BLOCKED",
  "COMPLETED",
  "CANCELLED",
] as const;

export type EngineeringSubtaskStatus = (typeof ENGINEERING_STATUSES)[number];

export const ENGINEERING_SUBTASK_TYPES = [
  "pm_analysis",
  "planning",
  "architecture",
  "backend_implementation",
  "frontend_implementation",
  "implementation",
  "review",
  "code_review",
  "qa",
  "qa_testing",
  "deploy",
  "custom",
] as const;

export type EngineeringSubtaskType = (typeof ENGINEERING_SUBTASK_TYPES)[number];

export type EngineeringDocType =
  | "pm_analysis"
  | "full_description"
  | "architecture_plan"
  | "architecture_package"
  | "coding_plan"
  | "implementation_result"
  | "review_notes"
  | "review_result"
  | "qa_report"
  | "qa_result"
  | "rollout_plan"
  | "release_note"
  | "retrospective"
  | "custom"
  | "drive";

export const ENGINEERING_DOCUMENT_TYPES = [
  "pm_analysis",
  "full_description",
  "architecture_plan",
  "architecture_package",
  "coding_plan",
  "implementation_result",
  "review_notes",
  "review_result",
  "qa_report",
  "qa_result",
  "rollout_plan",
  "release_note",
  "retrospective",
  "custom",
  "drive",
] as const;

export const ENGINEERING_COMMENT_TYPES = [
  "GENERAL",
  "CLARIFICATION",
  "DECISION",
  "REVIEW_COMMENT",
  "QA_COMMENT",
  "AGENT_NOTE",
] as const;

export type EngineeringCommentType = (typeof ENGINEERING_COMMENT_TYPES)[number];

export const ENGINEERING_ACTOR_TYPES = [
  "USER",
  "PM_AGENT",
  "ARCHITECTURE_AGENT",
  "CODING_AGENT",
  "REVIEW_AGENT",
  "QA_AGENT",
  "SYSTEM_AGGREGATOR",
] as const;

export type EngineeringActorType = (typeof ENGINEERING_ACTOR_TYPES)[number];

export type EngineeringRepoLinkType = "repo" | "branch" | "pr" | "commit";

export interface EngineeringSubtask {
  id: string;
  parentTaskId: string;
  tenantId: string;
  teamId: string;
  subtaskType: EngineeringSubtaskType | string;
  title: string;
  description?: string;
  status: EngineeringSubtaskStatus;
  ownerAgentId?: string;
  sortOrder: number;
  priority?: string;
  blockedReason?: string;
  metadata?: Record<string, unknown>;
  startedAt?: string;
  completedAt?: string;
  createdAt: string;
  updatedAt: string;
  createdBy?: string;
  updatedBy?: string;
  parentTask?: Pick<TeamTaskData, "id" | "identifier" | "subject" | "team_id">;
  ownerAgentKey?: string;
  ownerDisplayName?: string;
  ownerEmoji?: string;
  repoLinks?: EngineeringRepoLink[];
}

export interface EngineeringDocument {
  id: string;
  parentTaskId: string;
  tenantId: string;
  teamId: string;
  docType: EngineeringDocType | string;
  title: string;
  contentMarkdown: string;
  version: number;
  isActive: boolean;
  createdAt: string;
  updatedAt: string;
  createdBy?: string;
  updatedBy?: string;
}

export interface EngineeringComment {
  id: string;
  parentTaskId: string;
  subtaskId?: string;
  tenantId: string;
  teamId: string;
  authorAgentId?: string;
  authorUserId?: string;
  commentType: EngineeringCommentType | string;
  body: string;
  metadata?: Record<string, unknown>;
  createdAt: string;
  updatedAt: string;
  authorDisplayName?: string;
  actorType?: EngineeringActorType;
}

export interface EngineeringRepoLink {
  id: string;
  parentTaskId: string;
  subtaskId?: string;
  repoUrl: string;
  repoName?: string;
  branchName?: string;
  pullRequestUrl?: string;
  pullRequestNumber?: string;
  commitSha?: string;
  linkType: EngineeringRepoLinkType;
  isPrimary: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface EngineeringActivity {
  id: string;
  parentTaskId: string;
  subtaskId?: string;
  agentId?: string;
  activityType: string;
  summary?: string;
  metadata?: Record<string, unknown>;
  createdAt: string;
  actorName?: string;
  actorAvatar?: string;
  actorType?: EngineeringActorType;
  fromStatus?: EngineeringSubtaskStatus;
  toStatus?: EngineeringSubtaskStatus;
  reason?: string;
  parentTaskLabel?: string;
  subtaskLabel?: string;
}

export interface EngineeringProgressSnapshot {
  id: string;
  parentTaskId: string;
  progressPercent: number;
  progressStep?: string;
  openSubtasks: number;
  completedSubtasks: number;
  blockedSubtasks: number;
  inReviewSubtasks: number;
  capturedAt: string;
  metadata?: Record<string, unknown>;
}

export interface ProgressResult {
  percent: number;
  step: string;
}

export interface KanbanFilter {
  teamId?: string;
  status?: EngineeringSubtaskStatus | "";
  subtaskType?: string;
  ownerAgentId?: string;
  search?: string;
  blocked?: boolean;
  hasPR?: boolean;
  limit?: number;
  offset?: number;
}

export interface EngineeringBoardResult {
  subtasks: EngineeringSubtask[];
  count: number;
}

export interface EngineeringParentTask {
  id: string;
  identifier: string;
  subject: string;
  description: string;
  acceptanceCriteria: string[];
  currentWorkflowStage: string;
  projectName: string;
  projectInitiative: string;
  ownerDisplayName: string;
  ownerAvatar?: string;
  priority: string;
  status: EngineeringSubtaskStatus | "ACTIVE";
  progressPercent: number;
  blockedDependencies: string[];
  relatedSubtasks: string[];
}

export interface EngineeringGate {
  id: string;
  label: string;
  description: string;
  currentStatus: EngineeringSubtaskStatus;
  nextStatus: EngineeringSubtaskStatus;
  nextSubtaskLabel?: string;
  approverRoles: string[];
  isBlocked?: boolean;
}

export interface EngineeringTaskWorkspace {
  parentTask: EngineeringParentTask;
  subtasks: EngineeringSubtask[];
  documents: EngineeringDocument[];
  comments: EngineeringComment[];
  repoLinks: EngineeringRepoLink[];
  activity: EngineeringActivity[];
  progress: EngineeringProgressSnapshot;
  gates: EngineeringGate[];
}

export interface EngineeringListResult {
  subtasks: EngineeringSubtask[];
  count: number;
}

export interface EngineeringDocumentsResult {
  documents: EngineeringDocument[];
  count: number;
}

export interface EngineeringCommentsResult {
  comments: EngineeringComment[];
  count: number;
}

export interface EngineeringRepoLinksResult {
  repoLinks: EngineeringRepoLink[];
  count: number;
}

export interface EngineeringActivityResult {
  activity: EngineeringActivity[];
  count: number;
}

export function hasEngineeringSubtasks(subtasks: EngineeringSubtask[] | null | undefined): boolean {
  return Array.isArray(subtasks) && subtasks.length > 0;
}

export function isPRLink(link: EngineeringRepoLink): boolean {
  return link.linkType === "pr";
}
