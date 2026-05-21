interface CIDotProps { state?: string; url?: string; className?: string }
export function CIDot({ state, url, className }: CIDotProps) {
  const colors: Record<string, string> = {
    success: 'bg-green-500', failure: 'bg-red-500',
    pending: 'bg-yellow-500 animate-pulse', unknown: 'bg-gray-400',
  }
  const color = colors[state ?? 'unknown'] ?? colors.unknown
  const dot = <span className={`inline-block w-2.5 h-2.5 rounded-full ${color} ${className ?? ''}`} title={`CI: ${state ?? 'unknown'}`} />
  if (url) return <a href={url} target="_blank" rel="noopener noreferrer">{dot}</a>
  return dot
}
