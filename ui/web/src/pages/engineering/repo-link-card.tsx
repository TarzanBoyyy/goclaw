import { IntegrationStatusBadge } from './integration-status-badge'
import { CIDot } from './ci-dot'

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

interface RepoLinkCardProps { link: RepoLinkWithEnrichment; onRefresh?: (id: string) => void }

export function RepoLinkCard({ link, onRefresh }: RepoLinkCardProps) {
  const e = link.enrichment
  const syncState = e?.enrichError ? 'error' : e?.enrichedAt ? 'synced' : 'stale'
  return (
    <div className="flex flex-col gap-2 p-3 rounded-lg border bg-card">
      <div className="flex items-center gap-2 flex-wrap">
        <a href={link.pullRequestUrl ?? link.repoUrl} target="_blank" rel="noopener noreferrer"
          className="text-sm font-medium text-blue-600 hover:underline truncate max-w-[200px]">
          {e?.prTitle ?? link.repoName ?? link.repoUrl}
        </a>
        {e?.prState && <span className={`px-2 py-0.5 rounded-full text-xs font-medium ${e.prState==='merged'?'bg-purple-100 text-purple-700':e.prState==='closed'?'bg-red-100 text-red-700':'bg-green-100 text-green-700'}`}>{e.prState}</span>}
        {e?.reviewState && <span className={`px-2 py-0.5 rounded-full text-xs font-medium ${e.reviewState==='approved'?'bg-green-100 text-green-700':e.reviewState==='changes_requested'?'bg-red-100 text-red-700':'bg-gray-100 text-gray-600'}`}>{e.reviewState.replace('_',' ')}</span>}
        {e?.ciState && <CIDot state={e.ciState} url={e.ciUrl} />}
        <IntegrationStatusBadge state={syncState} errorMessage={e?.enrichError} className="ml-auto" />
      </div>
      {e && <div className="flex items-center gap-3 text-xs text-muted-foreground">
        {e.prAuthor && <span>by {e.prAuthor}</span>}
        <span className="text-green-600">+{e.additions}</span>
        <span className="text-red-600">-{e.deletions}</span>
        <span>{e.changedFiles} files</span>
      </div>}
      {e?.enrichError && <p className="text-xs text-red-600 bg-red-50 rounded px-2 py-1">{e.enrichError}</p>}
      {onRefresh && link.linkType === 'pr' && (
        <button onClick={() => onRefresh(link.id)} className="self-end text-xs text-muted-foreground hover:text-foreground flex items-center gap-1">
          <svg className="w-3 h-3" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" /></svg>
          Refresh
        </button>
      )}
    </div>
  )
}
