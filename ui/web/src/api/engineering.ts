import type { HttpClient } from "./http-client";
import {
  USE_ENGINEERING_MOCKS,
  addComment as addMockComment,
  addRepoLink as addMockRepoLink,
  changeSubtaskStatus,
  createSubtask as createMockSubtask,
  getTaskWorkspace,
  getProgress as getMockProgress,
  listActivity as listMockActivity,
  listBoard as listMockBoard,
  listComments as listMockComments,
  listDocuments as listMockDocuments,
  listGlobalSubtasks as listMockGlobalSubtasks,
  listRepoLinks as listMockRepoLinks,
  refreshDocument as refreshMockDocument,
  refreshRepoLink as refreshMockRepoLink,
  updateRepoLink as updateMockRepoLink,
  updateSubtask as updateMockSubtask,
  upsertDocument as upsertMockDocument,
} from "@/pages/engineering/mock-data";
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
  EngineeringTaskWorkspace,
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
    return withFallback(() => http.get("/v1/engineering/board", compactQuery(filter as Record<string, QueryValue>)), () => listMockBoard(filter));
  },

  listSubtasks(http: HttpClient, taskId: string): Promise<EngineeringListResult> {
    return withFallback(() => http.get(taskPath(taskId, "/subtasks")), () => listMockGlobalSubtasks(taskId));
  },

  listGlobalSubtasks(http: HttpClient, parentTaskId: string): Promise<EngineeringListResult> {
    return withFallback(() => http.get("/v1/engineering/subtasks", { parentTaskId }), () => listMockGlobalSubtasks(parentTaskId));
  },

  createSubtask(http: HttpClient, taskId: string, input: Partial<EngineeringSubtask>): Promise<EngineeringSubtask> {
    return withFallback(() => http.post(taskPath(taskId, "/subtasks"), input), () => createMockSubtask(taskId, input));
  },

  updateSubtask(http: HttpClient, taskId: string, subtaskId: string, input: Partial<EngineeringSubtask>): Promise<EngineeringSubtask> {
    return withFallback(() => http.patch(taskPath(taskId, `/subtasks/${encodeURIComponent(subtaskId)}`), input), () => updateMockSubtask(taskId, subtaskId, input));
  },

  changeStatus(http: HttpClient, taskId: string, subtaskId: string, toStatus: string, reason?: string): Promise<EngineeringSubtask> {
    return withFallback(() => http.post(taskPath(taskId, `/subtasks/${encodeURIComponent(subtaskId)}/status`), { toStatus, reason }), () => changeSubtaskStatus(taskId, subtaskId, toStatus, reason));
  },

  deleteSubtask(http: HttpClient, taskId: string, subtaskId: string): Promise<{ status: string }> {
    return http.delete(taskPath(taskId, `/subtasks/${encodeURIComponent(subtaskId)}`));
  },

  listDocuments(http: HttpClient, taskId: string): Promise<EngineeringDocumentsResult> {
    return withFallback(() => http.get(taskPath(taskId, "/documents")), () => listMockDocuments(taskId));
  },

  upsertDocument(http: HttpClient, taskId: string, input: Pick<EngineeringDocument, "docType" | "title" | "contentMarkdown"> & { agentType?: string }): Promise<EngineeringDocument> {
    return withFallback(() => http.post(taskPath(taskId, "/documents"), input), () => upsertMockDocument(taskId, input));
  },

  listComments(http: HttpClient, taskId: string): Promise<EngineeringCommentsResult> {
    return withFallback(() => http.get(taskPath(taskId, "/comments")), () => listMockComments(taskId));
  },

  addComment(http: HttpClient, taskId: string, input: Pick<EngineeringComment, "body"> & Partial<Pick<EngineeringComment, "subtaskId" | "commentType">>): Promise<EngineeringComment> {
    return withFallback(() => http.post(taskPath(taskId, "/comments"), input), () => addMockComment(taskId, input));
  },

  listRepoLinks(http: HttpClient, taskId: string): Promise<EngineeringRepoLinksResult> {
    return withFallback(() => http.get(taskPath(taskId, "/repo-links")), () => listMockRepoLinks(taskId));
  },

  addRepoLink(http: HttpClient, taskId: string, input: Partial<EngineeringRepoLink>): Promise<EngineeringRepoLink> {
    return withFallback(() => http.post(taskPath(taskId, "/repo-links"), input), () => addMockRepoLink(taskId, input));
  },

  updateRepoLink(http: HttpClient, taskId: string, repoLinkId: string, input: Partial<EngineeringRepoLink>): Promise<EngineeringRepoLink> {
    return withFallback(() => http.patch(taskPath(taskId, `/repo-links/${encodeURIComponent(repoLinkId)}`), input), () => updateMockRepoLink(taskId, repoLinkId, input));
  },

  deleteRepoLink(http: HttpClient, taskId: string, repoLinkId: string): Promise<{ status: string }> {
    return http.delete(taskPath(taskId, `/repo-links/${encodeURIComponent(repoLinkId)}`));
  },

  getProgress(http: HttpClient, taskId: string): Promise<EngineeringProgressSnapshot> {
    return withFallback(() => http.get(taskPath(taskId, "/progress")), () => getMockProgress(taskId));
  },

  initEngineering(http: HttpClient, taskId: string): Promise<EngineeringListResult & { created: number }> {
    return http.post(taskPath(taskId, "/init"));
  },

  listActivity(http: HttpClient, parentTaskId: string): Promise<EngineeringActivityResult> {
    return withFallback(() => http.get("/v1/engineering/activity", { parentTaskId }), () => listMockActivity(parentTaskId));
  },

  getTaskWorkspace(http: HttpClient, taskId: string): Promise<EngineeringTaskWorkspace> {
    return withFallback(() => http.get(taskPath(taskId, "")), () => getTaskWorkspace(taskId));
  },

  refreshDocument(http: HttpClient, taskId: string, documentId: string): Promise<{ status: string }> {
    return withFallback(() => http.post(taskPath(taskId, `/documents/${encodeURIComponent(documentId)}/refresh`)), () => refreshMockDocument(documentId));
  },

  refreshRepoLink(http: HttpClient, taskId: string, repoLinkId: string): Promise<{ status: string }> {
    return withFallback(() => http.post(taskPath(taskId, `/repo-links/${encodeURIComponent(repoLinkId)}/refresh`)), () => refreshMockRepoLink(repoLinkId));
  },
};

async function withFallback<T>(live: () => Promise<T>, fallback: () => T): Promise<T> {
  if (USE_ENGINEERING_MOCKS) {
    try {
      return await live();
    } catch {
      return fallback();
    }
  }
  return live();
}
