import { Badge } from "@/components/ui/badge";
import { cn } from "@/lib/utils";
import type { IntegrationHealth } from "@/types/integrations";

const STYLES: Record<IntegrationHealth, string> = {
  healthy: "border-emerald-400/20 bg-emerald-400/10 text-emerald-200",
  degraded: "border-amber-400/20 bg-amber-400/10 text-amber-200",
  warning: "border-yellow-400/20 bg-yellow-400/10 text-yellow-200",
  error: "border-red-400/20 bg-red-400/10 text-red-200",
  disconnected: "border-slate-500/20 bg-slate-500/10 text-slate-300",
};

export function IntegrationStatusBadge({ status }: { status: IntegrationHealth }) {
  return (
    <Badge variant="outline" className={cn("rounded-full px-2.5 py-0.5 text-[10px] uppercase tracking-[0.12em]", STYLES[status])}>
      {status}
    </Badge>
  );
}
