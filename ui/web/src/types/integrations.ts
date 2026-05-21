export type IntegrationHealth = "healthy" | "degraded" | "warning" | "error" | "disconnected";

export interface GitRepositorySummary {
  id: string;
  name: string;
  owner: string;
  defaultBranch: string;
  branchHealth: string;
  lastCommitMessage: string;
  lastCommitAt: string;
  pullRequestCount: number;
  ciState: "passing" | "failing" | "pending";
}

export interface PullRequestSummary {
  id: string;
  repository: string;
  number: number;
  title: string;
  author: string;
  reviewers: string[];
  status: "open" | "merged" | "changes_requested" | "approved";
  ciState: "passing" | "failing" | "pending";
  changedFiles: number;
  additions: number;
  deletions: number;
  updatedAt: string;
  url: string;
}

export interface DriveDocumentSummary {
  id: string;
  title: string;
  ownerEmail: string;
  mimeType: string;
  driveFileId: string;
  syncStatus: "connected" | "stale" | "permission_denied" | "not_found" | "token_revoked" | "sync_failed";
  driveModifiedAt: string;
  lastSyncedAt: string;
  indexed: boolean;
  url: string;
  syncError?: string;
}

export interface IntegrationOverviewMetric {
  label: string;
  value: string;
  tone?: "default" | "success" | "warning" | "danger";
}

export interface IntegrationOverview {
  systemHealth: IntegrationHealth;
  githubStatus: IntegrationHealth;
  driveStatus: IntegrationHealth;
  repositories: GitRepositorySummary[];
  pullRequests: PullRequestSummary[];
  driveDocuments: DriveDocumentSummary[];
  recentSyncActivity: string[];
  analytics: IntegrationOverviewMetric[];
  securityNotes: string[];
}

export interface OAuthConnectionState {
  provider: "github" | "google";
  connected: boolean;
  accountLabel?: string;
  lastValidatedAt?: string;
}
