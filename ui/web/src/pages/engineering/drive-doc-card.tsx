export interface DriveDocBinding {
  id: string; documentId: string; driveFileId: string; driveMime?: string
  driveUrl?: string; embedUrl?: string; thumbnailUrl?: string
  ownerEmail?: string; driveModified?: string; lastSyncedAt?: string; syncError?: string
}

interface DriveDocCardProps { binding: DriveDocBinding; title: string; onRefresh?: (id: string) => void; onClick?: () => void }

export function DriveDocCard({ binding, title, onRefresh, onClick }: DriveDocCardProps) {
  const hasError = !!binding.syncError
  return (
    <div className="flex items-center gap-3 p-3 rounded-lg border bg-card hover:bg-accent/5 cursor-pointer transition-colors" onClick={onClick}>
      <div className="flex-shrink-0 w-10 h-10 rounded overflow-hidden bg-blue-50 flex items-center justify-center">
        {binding.thumbnailUrl
          ? <img src={binding.thumbnailUrl} alt="" className="w-full h-full object-cover" />
          : <svg className="w-5 h-5 text-blue-600" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" /></svg>}
      </div>
      <div className="flex-1 min-w-0">
        <p className="text-sm font-medium truncate">{title}</p>
        <p className="text-xs text-muted-foreground truncate">{binding.ownerEmail && `${binding.ownerEmail} · `}{binding.driveModified ? new Date(binding.driveModified).toLocaleDateString() : 'Unknown date'}</p>
      </div>
      <div className="flex items-center gap-2 flex-shrink-0">
        {hasError && <span className="text-xs px-2 py-0.5 rounded-full bg-red-100 text-red-700" title={binding.syncError}>Sync error</span>}
        {!hasError && binding.lastSyncedAt && <span className="text-xs px-2 py-0.5 rounded-full bg-green-100 text-green-700">Synced</span>}
        {onRefresh && <button className="p-1.5 rounded hover:bg-accent/10 text-muted-foreground" onClick={e => { e.stopPropagation(); onRefresh(binding.documentId) }} title="Refresh from Drive">
          <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" /></svg>
        </button>}
      </div>
    </div>
  )
}
