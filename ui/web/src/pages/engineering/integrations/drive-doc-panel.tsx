import { useState } from "react";
import type { DriveDocumentSummary } from "@/types/integrations";
import { DriveDocCard } from "./drive-doc-card";
import { DriveDocViewer } from "./drive-doc-viewer";

export function DriveDocPanel({ documents }: { documents: DriveDocumentSummary[] }) {
  const [activeId, setActiveId] = useState<string | null>(null);
  const active = documents.find((document) => document.id === activeId) ?? null;

  return (
    <>
      <div className="grid gap-4 lg:grid-cols-2">
        {documents.map((document) => (
          <DriveDocCard key={document.id} document={document} onOpen={() => setActiveId(document.id)} />
        ))}
      </div>
      <DriveDocViewer document={active} open={Boolean(active)} onOpenChange={(next) => !next && setActiveId(null)} />
    </>
  );
}
