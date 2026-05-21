import { GitBranch, GitPullRequest, Link2 } from "lucide-react";
import type { EngineeringRepoLink } from "@/types/engineering";

export function EngineeringRepoLinksPanel({ repoLinks }: { repoLinks: EngineeringRepoLink[] }) {
  return (
    <div className="space-y-3">
      {repoLinks.map((link) => (
        <div key={link.id} className="flex items-start gap-3 rounded-2xl border border-white/8 bg-black/10 p-4">
          <div className="rounded-xl border border-white/8 bg-white/5 p-2 text-[var(--eng-text)]">
            {link.linkType === "pr" ? <GitPullRequest className="h-4 w-4" /> : link.linkType === "branch" ? <GitBranch className="h-4 w-4" /> : <Link2 className="h-4 w-4" />}
          </div>
          <div className="min-w-0 flex-1">
            <div className="text-sm font-medium text-[var(--eng-text)]">{link.repoName}</div>
            <div className="mt-1 break-all text-sm text-[var(--eng-muted)]">{link.repoUrl}</div>
            <div className="mt-2 flex flex-wrap gap-3 text-xs text-[var(--eng-muted)]">
              {link.branchName ? <span>{link.branchName}</span> : null}
              {link.pullRequestNumber ? <span>PR #{link.pullRequestNumber}</span> : null}
              {link.commitSha ? <span>{link.commitSha}</span> : null}
            </div>
          </div>
        </div>
      ))}
    </div>
  );
}
