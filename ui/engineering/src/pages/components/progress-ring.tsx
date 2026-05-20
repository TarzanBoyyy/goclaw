interface ProgressRingProps {
  percent: number;
  label?: string;
  sublabel?: string;
  size?: number;
}

export function ProgressRing({
  percent,
  label,
  sublabel,
  size = 118,
}: ProgressRingProps) {
  const clampedPercent = Math.max(0, Math.min(100, percent));
  const innerSize = Math.max(size - 26, 0);

  return (
    <div
      style={{
        width: size,
        height: size,
        borderRadius: "999px",
        background: `conic-gradient(var(--eng-accent) calc(${clampedPercent} * 1%), color-mix(in oklch, var(--eng-fg) 10%, transparent) 0)`,
        display: "grid",
        placeItems: "center",
        position: "relative",
        boxShadow: "inset 0 0 0 1px color-mix(in oklch, var(--eng-border) 92%, transparent)",
      }}
      aria-label={label ?? `${clampedPercent}%`}
      role="img"
    >
      <div
        style={{
          width: innerSize,
          height: innerSize,
          borderRadius: "999px",
          background: "var(--eng-surface)",
          display: "grid",
          placeItems: "center",
          textAlign: "center",
          boxShadow: "inset 0 0 0 1px color-mix(in oklch, var(--eng-border) 85%, transparent)",
          padding: 8,
        }}
      >
        <div>
          <div style={{ color: "var(--eng-fg)", fontSize: 28, fontWeight: 700, lineHeight: 1 }}>
            {label ?? `${Math.round(clampedPercent)}%`}
          </div>
          {sublabel ? (
            <div style={{ color: "var(--eng-muted)", fontSize: 11, marginTop: 6, lineHeight: 1.2 }}>
              {sublabel}
            </div>
          ) : null}
        </div>
      </div>
    </div>
  );
}
