interface IntegrationStatusBadgeProps { state: 'synced'|'stale'|'error'|'syncing'; errorMessage?: string; className?: string }
export function IntegrationStatusBadge({ state, errorMessage, className }: IntegrationStatusBadgeProps) {
  const v = { synced:'bg-green-100 text-green-700', stale:'bg-yellow-100 text-yellow-700', error:'bg-red-100 text-red-700', syncing:'bg-blue-100 text-blue-700' }
  const l = { synced:'Synced', stale:'Stale', error:'Error', syncing:'Syncing...' }
  return <span className={`inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-medium ${v[state]} ${className??''}`} title={errorMessage}>{l[state]}</span>
}
