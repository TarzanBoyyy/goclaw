import { useEffect } from 'react'
import { DriveDocBinding } from './drive-doc-card'

interface DriveDocViewerProps { binding: DriveDocBinding; title: string; onClose: () => void }

export function DriveDocViewer({ binding, title, onClose }: DriveDocViewerProps) {
  useEffect(() => {
    const h = (e: KeyboardEvent) => { if (e.key === 'Escape') onClose() }
    window.addEventListener('keydown', h)
    return () => window.removeEventListener('keydown', h)
  }, [onClose])

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-0 sm:p-4">
      <div className="absolute inset-0 bg-black/60" onClick={onClose} />
      <div className="relative z-10 flex flex-col sm:flex-row w-full h-full sm:h-[90vh] sm:max-w-6xl sm:rounded-xl overflow-hidden bg-background shadow-2xl">
        <div className="flex-1 flex flex-col min-h-0">
          <div className="flex items-center justify-between px-4 py-3 border-b bg-muted/30">
            <h2 className="text-sm font-semibold truncate pr-4">{title}</h2>
            <button onClick={onClose} className="flex-shrink-0 p-1.5 rounded hover:bg-accent/10 text-muted-foreground">
              <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor"><path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" /></svg>
            </button>
          </div>
          <div className="flex-1 min-h-0">
            {binding.embedUrl
              ? <iframe src={binding.embedUrl} sandbox="allow-scripts allow-same-origin allow-popups allow-forms" referrerPolicy="no-referrer-when-downgrade" loading="lazy" className="w-full h-full border-0" title={title} />
              : <div className="flex items-center justify-center h-full text-muted-foreground text-sm">No embed URL.{binding.driveUrl && <a href={binding.driveUrl} target="_blank" rel="noopener noreferrer" className="ml-1 text-blue-600 underline">Open in Drive</a>}</div>}
          </div>
        </div>
        <div className="hidden sm:flex flex-col w-64 border-l bg-muted/20 p-4 overflow-y-auto gap-3">
          <h3 className="text-sm font-semibold">Document Info</h3>
          <dl className="space-y-3 text-xs">
            {binding.ownerEmail && <div><dt className="text-muted-foreground mb-0.5">Owner</dt><dd className="truncate">{binding.ownerEmail}</dd></div>}
            {binding.driveModified && <div><dt className="text-muted-foreground mb-0.5">Modified</dt><dd>{new Date(binding.driveModified).toLocaleString()}</dd></div>}
            {binding.driveFileId && <div><dt className="text-muted-foreground mb-0.5">File ID</dt><dd className="font-mono text-[10px] break-all">{binding.driveFileId}</dd></div>}
            {binding.syncError && <div><dt className="text-muted-foreground mb-0.5 text-red-500">Sync Error</dt><dd className="text-red-600 text-[10px]">{binding.syncError}</dd></div>}
          </dl>
          {binding.driveUrl && <a href={binding.driveUrl} target="_blank" rel="noopener noreferrer" className="mt-auto text-xs text-blue-600 hover:underline">Open in Drive ↗</a>}
        </div>
      </div>
    </div>
  )
}
