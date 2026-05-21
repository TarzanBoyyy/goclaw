import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Plus, X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { RepoLinkCard } from "@/pages/engineering/repo-link-card";
import { engineeringApi } from "@/api/engineering";
import { useHttp } from "@/hooks/use-ws";
import type { EngineeringRepoLink } from "@/types/engineering";

interface RepoLinkPanelProps {
  taskId: string;
  repoLinks: EngineeringRepoLink[];
  onRefresh: () => void;
}

const GITHUB_URL_RE = /^https:\/\/github\.com\//;

export function RepoLinkPanel({ taskId, repoLinks, onRefresh }: RepoLinkPanelProps) {
  const { t } = useTranslation("engineering");
  const http = useHttp();
  const [showAdd, setShowAdd] = useState(false);
  const [url, setUrl] = useState("");
  const [urlError, setUrlError] = useState("");
  const [adding, setAdding] = useState(false);
  const [refreshingId, setRefreshingId] = useState<string | null>(null);

  const handleAdd = async () => {
    if (!GITHUB_URL_RE.test(url)) {
      setUrlError(t("repoLinks.invalidUrl", { defaultValue: "Must be a GitHub URL (https://github.com/...)" }));
      return;
    }
    setUrlError("");
    setAdding(true);
    try {
      const isPR = /\/pull\/\d+/.test(url);
      await engineeringApi.addRepoLink(http, taskId, {
        repoUrl: url,
        pullRequestUrl: isPR ? url : undefined,
        linkType: isPR ? "pr" : "repo",
      });
      setUrl("");
      setShowAdd(false);
      onRefresh();
    } catch {
      setUrlError(t("repoLinks.addError", { defaultValue: "Failed to add link" }));
    } finally {
      setAdding(false);
    }
  };

  const handleRefresh = async (id: string) => {
    setRefreshingId(id);
    try {
      await engineeringApi.refreshRepoLink(http, taskId, id);
      onRefresh();
    } finally {
      setRefreshingId(null);
    }
  };

  return (
    <div className="space-y-2">
      {repoLinks.length === 0 && !showAdd && (
        <p className="text-sm text-muted-foreground">{t("repoLinks.empty")}</p>
      )}
      {repoLinks.map((link) => (
        <RepoLinkCard
          key={link.id}
          link={link as any}
          onRefresh={refreshingId === link.id ? undefined : () => handleRefresh(link.id)}
        />
      ))}

      {showAdd ? (
        <div className="space-y-2 rounded-lg border bg-muted/30 p-3">
          <div className="flex items-center gap-2">
            <Input
              value={url}
              onChange={(e) => { setUrl(e.target.value); setUrlError(""); }}
              placeholder="https://github.com/org/repo/pull/123"
              className="text-base md:text-sm flex-1"
              onKeyDown={(e) => e.key === "Enter" && handleAdd()}
            />
            <Button size="sm" onClick={handleAdd} disabled={adding || !url}>
              {adding ? "…" : t("repoLinks.add", { defaultValue: "Add" })}
            </Button>
            <Button size="sm" variant="ghost" onClick={() => { setShowAdd(false); setUrl(""); setUrlError(""); }}>
              <X className="h-4 w-4" />
            </Button>
          </div>
          {urlError && <p className="text-xs text-destructive">{urlError}</p>}
        </div>
      ) : (
        <Button size="sm" variant="outline" className="gap-1.5" onClick={() => setShowAdd(true)}>
          <Plus className="h-3.5 w-3.5" />
          {t("repoLinks.addLink", { defaultValue: "Add link" })}
        </Button>
      )}
    </div>
  );
}
