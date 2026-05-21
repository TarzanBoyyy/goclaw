import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Plus } from "lucide-react";
import { Button } from "@/components/ui/button";
import { DriveDocCard } from "@/pages/engineering/drive-doc-card";
import { engineeringApi } from "@/api/engineering";
import { useHttp } from "@/hooks/use-ws";
import type { EngineeringDocument } from "@/types/engineering";

interface DriveDocPanelProps {
  taskId: string;
  documents: EngineeringDocument[];
  onRefresh: () => void;
  onViewDoc?: (doc: EngineeringDocument) => void;
}

export function DriveDocPanel({ taskId, documents, onRefresh, onViewDoc }: DriveDocPanelProps) {
  const { t } = useTranslation("engineering");
  const http = useHttp();
  const [picking, setPicking] = useState(false);

  const driveDocs = documents.filter((d) => d.docType === "drive");

  const handlePickFromDrive = async () => {
    setPicking(true);
    try {
      // Get picker token — if 401, redirect to OAuth
      const res = await fetch("/v1/integrations/drive/picker-token", {
        headers: { Authorization: `Bearer ${localStorage.getItem("token") ?? ""}` },
      });
      if (res.status === 401) {
        window.location.href = "/v1/integrations/oauth/google/start";
        return;
      }
      const { token, developerKey } = await res.json() as { token: string; developerKey: string };

      // Load Google Picker JS lazily
      await loadPickerScript();

      // Open picker
      const picker = new (window as any).google.picker.PickerBuilder()
        .addView((window as any).google.picker.ViewId.DOCS)
        .setOAuthToken(token)
        .setDeveloperKey(developerKey)
        .setCallback(async (data: any) => {
          if (data.action === "picked" && data.docs?.length) {
            const file = data.docs[0];
            await engineeringApi.addDocument(http, taskId, {
              docType: "drive",
              title: file.name,
              driveFileId: file.id,
            } as any);
            onRefresh();
          }
        })
        .build();
      picker.setVisible(true);
    } catch {
      // silently fail — user can retry
    } finally {
      setPicking(false);
    }
  };

  const handleRefresh = async (documentId: string) => {
    try {
      await engineeringApi.refreshDriveDoc(http, taskId, documentId);
      onRefresh();
    } catch { /* ignore */ }
  };

  return (
    <div className="space-y-2">
      {driveDocs.length === 0 && (
        <p className="text-sm text-muted-foreground">{t("documents.driveEmpty", { defaultValue: "No Drive documents attached" })}</p>
      )}
      {driveDocs.map((doc) => (
        <DriveDocCard
          key={doc.id}
          binding={doc.drive as any}
          title={doc.title}
          onRefresh={() => handleRefresh(doc.id)}
          onClick={() => onViewDoc?.(doc)}
        />
      ))}
      <Button size="sm" variant="outline" className="gap-1.5" onClick={handlePickFromDrive} disabled={picking}>
        <Plus className="h-3.5 w-3.5" />
        {picking ? t("documents.picking", { defaultValue: "Opening…" }) : t("documents.pickFromDrive", { defaultValue: "Pick from Drive" })}
      </Button>
    </div>
  );
}

function loadPickerScript(): Promise<void> {
  return new Promise((resolve, reject) => {
    if ((window as any).google?.picker) { resolve(); return; }
    const existing = document.querySelector('script[src*="apis.google.com/js/api.js"]');
    if (existing) { existing.addEventListener("load", () => resolve()); return; }
    const script = document.createElement("script");
    script.src = "https://apis.google.com/js/api.js";
    script.onload = () => {
      (window as any).gapi.load("picker", () => resolve());
    };
    script.onerror = reject;
    document.head.appendChild(script);
  });
}
