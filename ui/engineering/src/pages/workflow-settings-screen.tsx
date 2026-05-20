import type { CSSProperties } from "react";
import {
  WORKFLOW_STATUS_DISPLAY_ORDER,
  WORKFLOW_STATUS_PARENT_MAP,
  ParentStatus,
  WorkflowStatus,
  labelFor,
} from "../lib/workflow-status";

const PARENT_STATUS_TONE: Record<string, string> = {
  [ParentStatus.Pending]: "var(--eng-gray)",
  [ParentStatus.InProgress]: "var(--eng-accent-2)",
  [ParentStatus.InReview]: "var(--eng-accent)",
  [ParentStatus.Blocked]: "var(--eng-red)",
  [ParentStatus.Completed]: "var(--eng-green)",
};

const BLOCKED_VARIANTS: ReadonlyArray<string> = [
  WorkflowStatus.BlockedRequirement,
  WorkflowStatus.BlockedTechnical,
  WorkflowStatus.BlockedDependency,
  WorkflowStatus.BlockedReview,
];

interface MappingRow {
  substatus: string;
  parent: string;
  tone: string;
}

const MAPPING_ROWS: MappingRow[] = (() => {
  const rows: MappingRow[] = [];
  for (const status of WORKFLOW_STATUS_DISPLAY_ORDER) {
    if (status === "BLOCKED") {
      for (const v of BLOCKED_VARIANTS) {
        rows.push({
          substatus: v,
          parent: WORKFLOW_STATUS_PARENT_MAP[v]!,
          tone: PARENT_STATUS_TONE[WORKFLOW_STATUS_PARENT_MAP[v]!]!,
        });
      }
      continue;
    }
    const parent = WORKFLOW_STATUS_PARENT_MAP[status];
    if (!parent) continue;
    rows.push({ substatus: status, parent, tone: PARENT_STATUS_TONE[parent]! });
  }
  return rows;
})();

export function WorkflowSettingsScreen() {
  return (
    <div style={pageStyle}>
      <header style={headerStyle}>
        <div>
          <h1 style={pageTitleStyle}>Workflow Settings</h1>
          <p style={subtitleStyle}>
            Read-only reference for the engineering workflow constants. Editing comes online with tenant config writes in a later phase.
          </p>
        </div>
      </header>

      <section style={panelStyle}>
        <div style={panelHeadStyle}>
          <h2 style={panelTitleStyle}>Status Mapping</h2>
          <span style={hintStyle}>
            Source: <code style={codeStyle}>internal/store/workflow_status.go</code>
          </span>
        </div>
        <div style={tableWrapStyle}>
          <table style={tableStyle}>
            <thead>
              <tr>
                <th style={thStyle}>Engineering substatus</th>
                <th style={thStyle}>Parent task status</th>
                <th style={thStyle}>Display label</th>
              </tr>
            </thead>
            <tbody>
              {MAPPING_ROWS.map((row) => (
                <tr key={row.substatus}>
                  <td style={tdStyle}>
                    <code style={codeStyle}>{row.substatus}</code>
                  </td>
                  <td style={tdStyle}>
                    <span
                      style={{
                        ...badgeStyle,
                        background: `color-mix(in oklch, ${row.tone} 14%, transparent)`,
                        color: row.tone,
                        border: `1px solid color-mix(in oklch, ${row.tone} 35%, var(--eng-border))`,
                      }}
                    >
                      {row.parent}
                    </span>
                  </td>
                  <td style={{ ...tdStyle, color: "var(--eng-fg)" }}>{labelFor(row.substatus)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      <section style={panelStyle}>
        <div style={panelHeadStyle}>
          <h2 style={panelTitleStyle}>Editable settings</h2>
          <span style={phaseBadgeStyle}>Phase B</span>
        </div>
        <div style={panelBodyStyle}>
          <p style={bodyMutedStyle}>
            Stage selection, automation rules, and per-tenant overrides will land here once goclaw exposes a tenant config write path.
            For now the workflow stage list is fixed in code.
          </p>
        </div>
      </section>
    </div>
  );
}

const pageStyle: CSSProperties = {
  display: "grid",
  gap: 18,
  paddingBottom: 32,
};

const headerStyle: CSSProperties = {
  display: "flex",
  alignItems: "flex-start",
  justifyContent: "space-between",
  gap: 16,
  flexWrap: "wrap",
};

const pageTitleStyle: CSSProperties = {
  margin: 0,
  fontSize: 28,
  lineHeight: 1.1,
  color: "var(--eng-fg)",
};

const subtitleStyle: CSSProperties = {
  margin: "6px 0 0",
  fontSize: 13,
  color: "var(--eng-muted)",
  maxWidth: 640,
};

const panelStyle: CSSProperties = {
  border: "1px solid var(--eng-border)",
  borderRadius: 14,
  background: "color-mix(in oklch, var(--eng-surface) 62%, transparent)",
  overflow: "hidden",
};

const panelHeadStyle: CSSProperties = {
  display: "flex",
  alignItems: "center",
  justifyContent: "space-between",
  gap: 10,
  padding: "14px 14px 10px",
  borderBottom: "1px solid var(--eng-border)",
};

const panelTitleStyle: CSSProperties = {
  margin: 0,
  fontSize: 15,
  fontWeight: 700,
  color: "var(--eng-fg)",
};

const hintStyle: CSSProperties = {
  fontSize: 11,
  color: "var(--eng-muted)",
};

const codeStyle: CSSProperties = {
  fontFamily: "var(--font-mono, ui-monospace, SFMono-Regular, Menlo, monospace)",
  fontSize: 12,
  background: "var(--eng-surface-2)",
  border: "1px solid var(--eng-border)",
  borderRadius: 6,
  padding: "2px 6px",
  color: "var(--eng-fg)",
};

const tableWrapStyle: CSSProperties = {
  width: "100%",
  overflowX: "auto",
};

const tableStyle: CSSProperties = {
  width: "100%",
  borderCollapse: "collapse",
  minWidth: 560,
};

const thStyle: CSSProperties = {
  textAlign: "left",
  padding: "12px 14px",
  fontSize: 11,
  fontWeight: 700,
  color: "var(--eng-muted)",
  textTransform: "uppercase",
  letterSpacing: "0.04em",
  borderBottom: "1px solid var(--eng-border)",
  background: "color-mix(in oklch, var(--eng-surface-2) 60%, transparent)",
};

const tdStyle: CSSProperties = {
  padding: "12px 14px",
  borderBottom: "1px solid var(--eng-border)",
  fontSize: 13,
  color: "var(--eng-muted)",
  verticalAlign: "middle",
};

const badgeStyle: CSSProperties = {
  display: "inline-flex",
  alignItems: "center",
  borderRadius: 999,
  padding: "4px 10px",
  fontSize: 11,
  fontWeight: 700,
};

const phaseBadgeStyle: CSSProperties = {
  display: "inline-flex",
  alignItems: "center",
  borderRadius: 999,
  padding: "4px 10px",
  fontSize: 11,
  fontWeight: 700,
  background: "color-mix(in oklch, var(--eng-yellow) 14%, transparent)",
  color: "var(--eng-yellow)",
  border: "1px solid color-mix(in oklch, var(--eng-yellow) 35%, var(--eng-border))",
};

const panelBodyStyle: CSSProperties = {
  padding: 14,
};

const bodyMutedStyle: CSSProperties = {
  color: "var(--eng-muted)",
  fontSize: 13,
  lineHeight: 1.55,
  margin: 0,
};
