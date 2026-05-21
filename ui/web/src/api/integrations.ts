import type { HttpClient } from "./http-client";
import {
  USE_ENGINEERING_MOCKS,
  getIntegrationOverview,
  getOAuthConnections,
  refreshDocument,
  refreshRepoLink,
} from "@/pages/engineering/mock-data";
import type {
  IntegrationOverview,
  OAuthConnectionState,
} from "@/types/integrations";

export const integrationsApi = {
  getOverview(http: HttpClient): Promise<IntegrationOverview> {
    return withFallback(() => http.get("/v1/engineering/integrations/overview"), getIntegrationOverview);
  },

  refreshRepoLink(http: HttpClient, taskId: string, id: string): Promise<{ status: string }> {
    return withFallback(() => http.post(`/v1/tasks/${encodeURIComponent(taskId)}/engineering/repo-links/${encodeURIComponent(id)}/refresh`), () => refreshRepoLink(id));
  },

  refreshDocument(http: HttpClient, taskId: string, id: string): Promise<{ status: string }> {
    return withFallback(() => http.post(`/v1/tasks/${encodeURIComponent(taskId)}/engineering/documents/${encodeURIComponent(id)}/refresh`), () => refreshDocument(id));
  },

  getDrivePickerToken(http: HttpClient): Promise<{ token: string }> {
    return withFallback(() => http.get("/v1/integrations/drive/picker-token"), () => ({ token: "mock-drive-picker-token" }));
  },

  getGoogleOAuthStart(http: HttpClient): Promise<{ url: string }> {
    return withFallback(() => http.get("/v1/integrations/oauth/google/start"), () => ({ url: "https://accounts.google.com/mock/oauth/start" }));
  },

  getOAuthStatus(http: HttpClient): Promise<OAuthConnectionState[]> {
    return withFallback(() => http.get("/v1/integrations/oauth/github/status"), getOAuthConnections);
  },

  saveGithubToken(http: HttpClient, token: string): Promise<{ status: string; maskedToken: string }> {
    return withFallback(
      () => http.post("/v1/integrations/oauth/github/token", { token }),
      () => ({ status: "saved", maskedToken: `${token.slice(0, 4)}...${token.slice(-4)}` }),
    );
  },

  revokeGithubToken(http: HttpClient): Promise<{ status: string }> {
    return withFallback(() => http.delete("/v1/integrations/oauth/github/token"), () => ({ status: "deleted" }));
  },

  revokeGoogleToken(http: HttpClient): Promise<{ status: string }> {
    return withFallback(() => http.delete("/v1/integrations/oauth/google/token"), () => ({ status: "deleted" }));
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
