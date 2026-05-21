import type { HttpClient } from "./http-client";
import type {
  EngineeringActivityResult,
  EngineeringBoardResult,
  EngineeringComment,
  EngineeringCommentsResult,
  EngineeringDocument,
  EngineeringDocumentsResult,
  EngineeringListResult,
  EngineeringProgressSnapshot,
  EngineeringRepoLink,
  EngineeringRepoLinksResult,
  EngineeringSubtask,
  KanbanFilter,
} from "@/types/engineering";

type QueryValue = string | number | boolean | null | undefined;

function compactQuery(params: Record<string, QueryValue>): Record<string, string> {
  const out: Record<string, string> = {};
  for (const [key, value] of Object.entries(params)) {
    if (value === undefined || value === null || value === "") continue;
    out[key] = String(value);
  }
  return out;
}

function taskPath(taskId: string, path: string): string {
  return `/v1/tasks/${encodeURIComponent(taskId)}/engineering${path}`;
}

export const engineeringApi = {
  listBoard(http: HttpClient, filter: KanbanFilter = {}): Promise<EngineeringBoardResult> {
    return http.get("/v1/engineering/board", compactQuery(filter as Record<string, QueryValue>));
  },

  listSubtasks(http: HttpClient, taskId: string): Promise<EngineeringListResult> {
    return http.get(taskPath(taskId, "/subtasks"));
  },

  listGlobalSubtasks(http: HttpClient, parentTaskId: string): Promise<EngineeringListResult> {
    return http.get("/v1/engineering/subtasks", { parentTaskId });
  },

  createSubtask(http: HttpClient, taskId: string, input: Partial<EngineeringSubtask>): Promise<EngineeringSubtask> {
    return http.post(taskPath(taskId, "/subtasks"), input);
  },

  updateSubtask(http: HttpClient, taskId: string, subtaskId: string, input: Partial<EngineeringSubtask>): Promise<EngineeringSubtask> {
    return http.patch(taskPath(taskId, `/subtasks/${encodeURIComponent(subtaskId)}`), input);
  },

  changeStatus(http: HttpClient, taskId: string, subtaskId: string, toStatus: string, reason?: string): Promise<EngineeringSubtask> {
    return http.patch(taskPath(taskId, `/subtasks/${encodeURIComponent(subtaskId)}/status`), { toStatus, reason });
  },

  deleteSubtask(http: HttpClient, taskId: string, subtaskId: string): Promise<{ status: string }> {
    return http.delete(taskPath(taskId, `/subtasks/${encodeURIComponent(subtaskId)}`));
  },

  listDocuments(http: HttpClient, taskId: string): Promise<EngineeringDocumentsResult> {
    return http.get(taskPath(taskId, "/documents"));
  },

  upsertDocument(http: HttpClient, taskId: string, input: Pick<EngineeringDocument, "docType" | "title" | "contentMarkdown"> & { agentType?: string }): Promise<EngineeringDocument> {
    return http.post(taskPath(taskId, "/documents"), input);
  },

  listComments(http: HttpClient, taskId: string): Promise<EngineeringCommentsResult> {
    return http.get(taskPath(taskId, "/comments"));
  },

  addComment(http: HttpClient, taskId: string, input: Pick<EngineeringComment, "body"> & Partial<Pick<EngineeringComment, "subtaskId" | "commentType">>): Promise<EngineeringComment> {
    return http.post(taskPath(taskId, "/comments"), input);
  },

  listRepoLinks(http: HttpClient, taskId: string): Promise<EngineeringRepoLinksResult> {
    return http.get(taskPath(taskId, "/repo-links"));
  },

  addRepoLink(http: HttpClient, taskId: string, input: Partial<EngineeringRepoLink>): Promise<EngineeringRepoLink> {
    return http.post(taskPath(taskId, "/repo-links"), input);
  },

  updateRepoLink(http: HttpClient, taskId: string, repoLinkId: string, input: Partial<EngineeringRepoLink>): Promise<EngineeringRepoLink> {
    return http.patch(taskPath(taskId, `/repo-links/${encodeURIComponent(repoLinkId)}`), input);
  },

  deleteRepoLink(http: HttpClient, taskId: string, repoLinkId: string): Promise<{ status: string }> {
    return http.delete(taskPath(taskId, `/repo-links/${encodeURIComponent(repoLinkId)}`));
  },

  refreshRepoLink(http: HttpClient, taskId: string, repoLinkId: string): Promise<{ status: string }> {
    return http.post(taskPath(taskId, `/repo-links/${encodeURIComponent(repoLinkId)}/refresh`), {});
  },

  addDocument(http: HttpClient, taskId: string, input: Partial<EngineeringDocument> & { driveFileId?: string }): Promise<EngineeringDocument> {
    return http.post(taskPath(taskId, "/documents"), input);
  },

  refreshDriveDoc(http: HttpClient, taskId: string, documentId: string): Promise<{ status: string }> {
    return http.post(taskPath(taskId, `/documents/${encodeURIComponent(documentId)}/refresh`), {});
  },

  getProgress(http: HttpClient, taskId: string): Promise<EngineeringProgressSnapshot> {
    return http.get(taskPath(taskId, "/progress"));
  },

  initEngineering(http: HttpClient, taskId: string): Promise<EngineeringListResult & { created: number }> {
    return http.post(taskPath(taskId, "/init"));
  },

  listActivity(http: HttpClient, parentTaskId: string): Promise<EngineeringActivityResult> {
    return http.get("/v1/engineering/activity", { parentTaskId });
  },
};
