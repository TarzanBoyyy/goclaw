import { useState, useEffect } from "react";
import { useTranslation } from "react-i18next";
import { useHttp } from "@/hooks/use-ws";
import { useAuthStore } from "@/stores/use-auth-store";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

interface GithubStatus {
  configured: boolean;
  scope?: string;
  tokenLastUsed?: string;
}

interface GoogleStatus {
  connected: boolean;
  email?: string;
}

export function OAuthSetupSection() {
  const { t } = useTranslation("engineering");
  const http = useHttp();
  const isAdmin = useAuthStore((s) => s.role === "admin");

  const [githubStatus, setGithubStatus] = useState<GithubStatus | null>(null);
  const [googleStatus, setGoogleStatus] = useState<GoogleStatus | null>(null);
  const [pat, setPat] = useState("");
  const [savingPat, setSavingPat] = useState(false);
  const [revokingGithub, setRevokingGithub] = useState(false);
  const [revokingGoogle, setRevokingGoogle] = useState(false);

  useEffect(() => {
    void http.get<GithubStatus>("/v1/integrations/oauth/github/status")
      .then(setGithubStatus)
      .catch(() => setGithubStatus({ configured: false }));
    void http.get<GoogleStatus>("/v1/integrations/oauth/google/status")
      .then(setGoogleStatus)
      .catch(() => setGoogleStatus({ connected: false }));
  }, [http]);

  const handleSavePAT = async () => {
    if (!pat.trim()) return;
    setSavingPat(true);
    try {
      await http.post("/v1/integrations/oauth/github/token", { token: pat });
      setPat("");
      setGithubStatus({ configured: true });
    } finally {
      setSavingPat(false);
    }
  };

  const handleRevokeGithub = async () => {
    setRevokingGithub(true);
    try {
      await http.delete("/v1/integrations/oauth/github/token");
      setGithubStatus({ configured: false });
    } finally {
      setRevokingGithub(false);
    }
  };

  const handleRevokeGoogle = async () => {
    setRevokingGoogle(true);
    try {
      await http.delete("/v1/integrations/oauth/google/token");
      setGoogleStatus({ connected: false });
    } finally {
      setRevokingGoogle(false);
    }
  };

  return (
    <div className="space-y-6">
      {/* GitHub PAT — admin only */}
      {isAdmin && (
        <div className="space-y-3">
          <div>
            <h3 className="text-sm font-medium">{t("oauth.githubTitle", { defaultValue: "GitHub Integration" })}</h3>
            <p className="text-xs text-muted-foreground mt-0.5">
              {t("oauth.githubDesc", { defaultValue: "Personal Access Token for enriching PR data. Requires repo:read scope." })}
            </p>
          </div>
          {githubStatus?.configured ? (
            <div className="flex items-center gap-3">
              <span className="text-sm text-emerald-600 dark:text-emerald-400">
                {t("oauth.connected", { defaultValue: "Connected" })}
                {githubStatus.tokenLastUsed && ` · ${t("oauth.lastUsed", { defaultValue: "last used" })} ${new Date(githubStatus.tokenLastUsed).toLocaleDateString()}`}
              </span>
              <Button size="sm" variant="outline" onClick={handleRevokeGithub} disabled={revokingGithub}>
                {t("oauth.revoke", { defaultValue: "Revoke" })}
              </Button>
            </div>
          ) : (
            <div className="flex items-center gap-2">
              <Input
                type="password"
                value={pat}
                onChange={(e) => setPat(e.target.value)}
                placeholder="ghp_..."
                className="text-base md:text-sm max-w-xs"
              />
              <Button size="sm" onClick={handleSavePAT} disabled={savingPat || !pat.trim()}>
                {t("oauth.save", { defaultValue: "Save" })}
              </Button>
            </div>
          )}
        </div>
      )}

      {/* Google Drive OAuth — per user */}
      <div className="space-y-3">
        <div>
          <h3 className="text-sm font-medium">{t("oauth.googleTitle", { defaultValue: "Google Drive Integration" })}</h3>
          <p className="text-xs text-muted-foreground mt-0.5">
            {t("oauth.googleDesc", { defaultValue: "Connect your Google account to attach Drive documents to engineering tasks." })}
          </p>
        </div>
        {googleStatus?.connected ? (
          <div className="flex items-center gap-3">
            <span className="text-sm text-emerald-600 dark:text-emerald-400">
              {t("oauth.connectedAs", { defaultValue: "Connected as {{email}}", email: googleStatus.email ?? "" })}
            </span>
            <Button size="sm" variant="outline" onClick={handleRevokeGoogle} disabled={revokingGoogle}>
              {t("oauth.disconnect", { defaultValue: "Disconnect" })}
            </Button>
          </div>
        ) : (
          <Button
            size="sm"
            variant="outline"
            onClick={() => { window.location.href = "/v1/integrations/oauth/google/start"; }}
          >
            {t("oauth.connectGoogle", { defaultValue: "Connect Google Drive" })}
          </Button>
        )}
      </div>
    </div>
  );
}
