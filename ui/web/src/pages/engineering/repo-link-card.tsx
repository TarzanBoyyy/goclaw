import { RefreshCw } from "lucide-react";
import { IntegrationStatusBadge } from './integration-status-badge';
import { CIDot } from './ci-dot';
import { cn } from "@/lib/utils";

export interface GithubEnrichment {
  prState?: string; prTitle?: string; prAuthor?: string
  additions: number; deletions: number; changedFiles: number
  reviewState?: string; ciState?: string; ciUrl?: string
  enrichedAt?: string; enrichError?: string
}
export interface RepoLinkWithEnrichment {
  id: string; repoUrl: string; repoName?: string; pullRequestUrl?: string
  linkType: string; enrichment?: GithubEnrichment
}

const PR_STATE_CLASSES: Record<string, string> = {
  open:   "border-emerald-400/40 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400",
  merged: "border-violet-400/40 bg-violet-500/10 text-violet-700 dark:text-violet-400",
  closed: "border-zinc-400/30 bg-zinc-500/10 text-zinc-600 dark:text-zinc-400",
  draft:  "border-slate-400/40 bg-slate-500/10 text-slate-600 dark:text-slate-400",
};

const REVIEW_STATE_CLASSES: Record<string, string> = {
  approved:          "border-emerald-400/40 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400",
  changes_requested: "border-red-400/40 bg-red-500/10 text-red-700 dark:text-red-400",
  commented:         "border-slate-400/40 bg-slate-500/10 text-slate-600 dark:text-slate-400",
  pending:           "border-slate-400/40 bg-slate-500/10 text-slate-600 dark:text-slate-400",
};

interface RepoLinkCardProps { link: RepoLinkWithEnrichment; onRefresh?: (id: string) => void }

export function RepoLinkCard({ link, onRefresh }: RepoLinkCardProps) {
  const e = link.enrichment;
  const syncState = e?.enrichError ? 'error' : e?.enrichedAt ? 'synced' : 'stale';
  const prState = e?.prState?.toLowerCase() ?? "";
  const reviewState = e?.reviewState?.toLowerCase() ?? "";

  return (
    <div className={cn(
      "group relative flex flex-col gap-2 rounded-lg border bg-card p-3 transition-colors hover:border-primary/20",
      e?.enrichError && "border-red-200 dark:border-red-900/40",
    )}>
      {/* Refresh button — hover-revealed top-right */}
      {onRefresh && link.linkType === "pr" && (
        <button
          onClick={() => onRefresh(link.id)}
          className="absolute right-2 top-2 rounded p-1 text-muted-foreground opacity-0 transition-opacity hover:bg-accent hover:text-accent-foreground group-hover:opacity-100"
          title="Refresh from GitHub"
        >
          <RefreshCw className="h-3 w-3" />
        </button>
      )}

      {/* Top row: PR title + state badge */}
      <div className="flex flex-wrap items-start gap-2 pr-6">
        <a
          href={link.pullRequestUrl ?? link.repoUrl}
          target="_blank"
          rel="noopener noreferrer"
          className="min-w-0 flex-1 truncate text-sm font-medium text-foreground hover:text-primary hover:underline underline-offset-2"
          onClick={(e) => e.stopPropagation()}
        >
          {e?.prTitle ?? link.repoName ?? link.repoUrl}
        </a>
        {prState && (
          <span className={cn(
            "shrink-0 rounded-full border px-2 py-0.5 text-[10px] font-medium capitalize",
            PR_STATE_CLASSES[prState] ?? "border-muted-foreground/30 bg-muted text-muted-foreground",
          )}>
            {prState}
          </span>
        )}
      </div>

      {/* Second row: review state + CI dot + sync badge */}
      {e && (
        <div className="flex flex-wrap items-center gap-2">
          {reviewState && reviewState !== "pending" && (
            <span className={cn(
              "rounded-full border px-2 py-0.5 text-[10px] font-medium",
              REVIEW_STATE_CLASSES[reviewState] ?? "border-muted-foreground/30 bg-muted text-muted-foreground",
            )}>
              {reviewState.replace(/_/g, " ")}
            </span>
          )}
          {e.ciState && <CIDot state={e.ciState} url={e.ciUrl} />}
          <IntegrationStatusBadge state={syncState} errorMessage={e.enrichError} className="ml-auto" />
        </div>
      )}

      {/* Diff stats row */}
      {e && (e.additions > 0 || e.deletions > 0) && (
        <div className="flex items-center gap-3 font-mono text-xs">
          {e.prAuthor && <span className="text-muted-foreground">by {e.prAuthor}</span>}
          <span className="text-emerald-600 dark:text-emerald-400">+{e.additions}</span>
          <span className="text-red-600 dark:text-red-400">−{e.deletions}</span>
          <span className="text-muted-foreground">{e.changedFiles} files</span>
        </div>
      )}

      {/* Error message */}
      {e?.enrichError && (
        <p className="rounded-md border border-red-200 bg-red-50 px-2 py-1 text-xs text-red-700 dark:border-red-900/40 dark:bg-red-950/30 dark:text-red-400">
          {e.enrichError}
        </p>
      )}

      {/* Fallback: plain URL when no enrichment */}
      {!e && (
        <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
          <span className="font-mono">{link.linkType}</span>
          <a href={link.repoUrl} target="_blank" rel="noreferrer"
            className="truncate max-w-[200px] hover:text-primary hover:underline"
            onClick={(ev) => ev.stopPropagation()}>
            {link.repoUrl}
          </a>
        </div>
      )}
    </div>
  );
}
