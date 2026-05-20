import { wsClient } from "../api/auth";
import { Methods } from "../api/protocol";
import type { TeamTaskComment, TeamTaskData, UpdateWorkflowStatusResult } from "../types/team";

export async function changeWorkflowStatus(
  teamId: string,
  taskId: string,
  toStatus: string,
  note?: string,
): Promise<UpdateWorkflowStatusResult> {
  return wsClient.call<UpdateWorkflowStatusResult>(Methods.TEAMS_TASK_UPDATE_WORKFLOW_STATUS, {
    teamId,
    taskId,
    toStatus,
    note,
  });
}

export async function addComment(
  teamId: string,
  taskId: string,
  content: string,
): Promise<TeamTaskComment> {
  const res = await wsClient.call<{ comment?: TeamTaskComment } | TeamTaskComment>(
    Methods.TEAMS_TASK_COMMENT,
    { teamId, taskId, content },
  );
  if ("comment" in (res as Record<string, unknown>) && (res as { comment?: TeamTaskComment }).comment) {
    return (res as { comment: TeamTaskComment }).comment;
  }
  return res as TeamTaskComment;
}

/** Light fetch for a single task — used by board card refresh after WS event echo. */
export async function getTaskLight(teamId: string, taskId: string): Promise<TeamTaskData> {
  const res = await wsClient.call<{ task?: TeamTaskData } | TeamTaskData>(Methods.TEAMS_TASK_GET_LIGHT, { teamId, taskId });
  if ("task" in (res as Record<string, unknown>) && (res as { task?: TeamTaskData }).task) {
    return (res as { task: TeamTaskData }).task;
  }
  return res as TeamTaskData;
}
