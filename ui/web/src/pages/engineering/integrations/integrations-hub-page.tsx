import { useEffect, useState } from "react";
import { integrationsApi } from "@/api/integrations";
import { useHttp } from "@/hooks/use-ws";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import type { IntegrationOverview, OAuthConnectionState } from "@/types/integrations";
import { IntegrationStatusBadge } from "../integration-status-badge";
import { RepoLinkPanel } from "./repo-link-panel";
import { DriveDocPanel } from "./drive-doc-panel";
import { OAuthSetupSection } from "./oauth-setup-section";

export function IntegrationsHubPage() {
  const http = useHttp();
  const [overview, setOverview] = useState<IntegrationOverview | null>(null);
  const [connections, setConnections] = useState<OAuthConnectionState[]>([]);

  useEffect(() => {
    integrationsApi.getOverview(http).then(setOverview);
    integrationsApi.getOAuthStatus(http).then(setConnections);
  }, [http]);

  if (!overview) return null;

  return (
    <div className="p-6">
      <div className="mb-6">
        <h1 className="text-3xl font-semibold text-[var(--eng-text)]">Integrations Hub</h1>
        <p className="mt-2 text-sm text-[var(--eng-muted)]">Git repositories, pull request enrichment, Drive documents, sync health, and integration settings for the engineering workspace.</p>
      </div>

      <Tabs defaultValue="overview">
        <TabsList variant="line" className="gap-5 border-b border-white/8 pb-2">
          <TabsTrigger value="overview">Overview</TabsTrigger>
          <TabsTrigger value="repositories">Git Repositories</TabsTrigger>
          <TabsTrigger value="pull-requests">Pull Requests</TabsTrigger>
          <TabsTrigger value="documents">Cloud Documents</TabsTrigger>
          <TabsTrigger value="settings">Settings</TabsTrigger>
        </TabsList>

        <TabsContent value="overview" className="pt-6">
          <div className="grid gap-4 lg:grid-cols-4">
            {overview.analytics.map((metric) => (
              <div key={metric.label} className="rounded-[24px] border border-white/8 bg-black/10 p-4">
                <div className="text-[11px] uppercase tracking-[0.16em] text-[var(--eng-muted)]">{metric.label}</div>
                <div className="mt-2 text-2xl font-semibold text-[var(--eng-text)]">{metric.value}</div>
              </div>
            ))}
          </div>
          <div className="mt-6 grid gap-6 xl:grid-cols-[1fr_360px]">
            <RepoLinkPanel repositories={overview.repositories} />
            <aside className="space-y-4">
              <div className="rounded-[24px] border border-white/8 bg-black/10 p-4">
                <div className="text-[11px] uppercase tracking-[0.16em] text-[var(--eng-muted)]">System Health</div>
                <div className="mt-3 flex items-center gap-2"><IntegrationStatusBadge status={overview.systemHealth} /><IntegrationStatusBadge status={overview.githubStatus} /><IntegrationStatusBadge status={overview.driveStatus} /></div>
              </div>
              <div className="rounded-[24px] border border-white/8 bg-black/10 p-4">
                <div className="text-[11px] uppercase tracking-[0.16em] text-[var(--eng-muted)]">Recent Sync Activity</div>
                <div className="mt-3 space-y-2 text-sm text-[var(--eng-text)]">
                  {overview.recentSyncActivity.map((item) => <div key={item}>{item}</div>)}
                </div>
              </div>
            </aside>
          </div>
        </TabsContent>

        <TabsContent value="repositories" className="pt-6">
          <RepoLinkPanel repositories={overview.repositories} />
        </TabsContent>

        <TabsContent value="pull-requests" className="pt-6">
          <div className="space-y-3">
            {overview.pullRequests.map((pr) => (
              <div key={pr.id} className="rounded-[24px] border border-white/8 bg-black/10 p-4">
                <div className="flex items-start justify-between gap-3">
                  <div>
                    <div className="text-base font-medium text-[var(--eng-text)]">PR #{pr.number} · {pr.title}</div>
                    <div className="mt-1 text-sm text-[var(--eng-muted)]">{pr.repository} · {pr.author} · {pr.reviewers.join(", ")}</div>
                  </div>
                  <IntegrationStatusBadge status={pr.ciState === "passing" ? "healthy" : pr.ciState === "pending" ? "warning" : "error"} />
                </div>
              </div>
            ))}
          </div>
        </TabsContent>

        <TabsContent value="documents" className="pt-6">
          <DriveDocPanel documents={overview.driveDocuments} />
        </TabsContent>

        <TabsContent value="settings" className="pt-6">
          <OAuthSetupSection connections={connections} />
        </TabsContent>
      </Tabs>
    </div>
  );
}
