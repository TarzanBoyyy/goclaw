import type { EngineeringGate } from "@/types/engineering";

export function HumanGatesPanel({
  gates,
  onOpen,
}: {
  gates: EngineeringGate[];
  onOpen: (gate: EngineeringGate) => void;
}) {
  return (
    <div className="space-y-3">
      {gates.map((gate) => (
        <button
          key={gate.id}
          type="button"
          onClick={() => onOpen(gate)}
          className="flex w-full items-start justify-between rounded-2xl border border-white/8 bg-black/10 p-4 text-left transition-colors hover:bg-white/6"
        >
          <div>
            <div className="text-sm font-medium text-[var(--eng-text)]">{gate.label}</div>
            <div className="mt-1 text-sm text-[var(--eng-muted)]">{gate.description}</div>
            <div className="mt-2 text-xs text-[var(--eng-muted)]">
              {gate.currentStatus} {"->"} {gate.nextStatus}
            </div>
          </div>
          <div className="text-xs text-cyan-200">{gate.nextSubtaskLabel}</div>
        </button>
      ))}
    </div>
  );
}
