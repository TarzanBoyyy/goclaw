import { GitBranch } from "lucide-react";
import type { GitRepositorySummary } from "@/types/integrations";
import { IntegrationStatusBadge } from "../integration-status-badge";

export function RepoLinkCard({ repository }: { repository: GitRepositorySummary }) {
  return (
    <div className="rounded-[24px] border border-white/8 bg-black/10 p-4">
      <div className="flex items-start justify-between gap-3">
        <div>
          <div className="text-base font-medium text-[var(--eng-text)]">{repository.owner}/{repository.name}</div>
          <div className="mt-1 text-sm text-[var(--eng-muted)]">{repository.lastCommitMessage}</div>
        </div>
        <IntegrationStatusBadge status={repository.ciState === "passing" ? "healthy" : repository.ciState === "pending" ? "warning" : "error"} />
      </div>
      <div className="mt-4 flex flex-wrap gap-4 text-xs text-[var(--eng-muted)]">
        <span className="flex items-center gap-1"><GitBranch className="h-3.5 w-3.5" /> {repository.defaultBranch}</span>
        <span>{repository.branchHealth}</span>
        <span>{repository.pullRequestCount} PRs</span>
      </div>
    </div>
  );
}
