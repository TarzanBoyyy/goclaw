import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Loader2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { ConfirmDialog } from '@/components/shared/confirm-dialog';
import { useHttp } from '@/hooks/use-ws';
import { toast } from '@/stores/use-toast-store';
import { engineeringApi } from '@/api/engineering';
import type { EngineeringSubtask } from '@/types/engineering';

interface EngineeringGateButtonsProps {
  taskId: string;
  workflowStatus?: string;
  subtasks?: EngineeringSubtask[];
  onSuccess?: () => void;
}

// Maps workflowStatus → gate config
const GATE_CONFIG: Record<string, {
  label: string;
  description: string;
  targetSubtaskType: string;
  successKey: string;
  requiresConfirm?: boolean;
  confirmKey?: string;
}> = {
  WAITING_PM_ANALYSIS: { label: 'Approve PM Scope', description: 'Mark PM analysis complete and advance to architecture', targetSubtaskType: 'pm_analysis', successKey: 'gate.successPM' },
  PM_REVIEW:           { label: 'Approve PM Scope', description: 'Mark PM analysis complete and advance to architecture', targetSubtaskType: 'pm_analysis', successKey: 'gate.successPM' },
  ARCHITECTURE_PLANNING: { label: 'Approve Architecture', description: 'Mark architecture complete and advance to implementation', targetSubtaskType: 'architecture', successKey: 'gate.successArchitecture' },
  ARCHITECTURE_READY:  { label: 'Approve Architecture', description: 'Mark architecture complete and advance to implementation', targetSubtaskType: 'architecture', successKey: 'gate.successArchitecture' },
  IN_DEV:              { label: 'Move to Review', description: 'Mark implementation complete and move to code review', targetSubtaskType: 'implementation', successKey: 'gate.successReview' },
  IN_REVIEW:           { label: 'Approve Review', description: 'Approve the code review and advance to QA', targetSubtaskType: 'code_review', successKey: 'gate.successReview' },
  READY_TO_MERGE:      { label: 'Pass QA', description: 'Mark QA complete and advance to deployment', targetSubtaskType: 'qa_testing', successKey: 'gate.successQA', requiresConfirm: true, confirmKey: 'gate.confirmQA' },
  MERGED:              { label: 'Pass QA', description: 'Mark QA complete and advance to deployment', targetSubtaskType: 'qa_testing', successKey: 'gate.successQA', requiresConfirm: true, confirmKey: 'gate.confirmQA' },
  DEPLOYED:            { label: 'Mark Deploy Complete', description: 'Mark deployment complete and close the task', targetSubtaskType: 'deploy', successKey: 'gate.successDeploy', requiresConfirm: true, confirmKey: 'gate.confirmDeploy' },
};

export function EngineeringGateButtons({ taskId, workflowStatus, subtasks = [], onSuccess }: EngineeringGateButtonsProps) {
  const { t } = useTranslation('engineering');
  const http = useHttp();
  const [loading, setLoading] = useState(false);
  const [confirmOpen, setConfirmOpen] = useState(false);

  if (!workflowStatus) return null;
  const config = GATE_CONFIG[workflowStatus];
  if (!config) return null;

  // Resolve subtask ID by matching subtask_type
  const targetSubtask = subtasks.find(
    (s) => s.subtaskType === config.targetSubtaskType &&
           s.status !== 'COMPLETED' && s.status !== 'CANCELLED',
  );
  if (!targetSubtask) return null;

  const fireGate = async () => {
    setLoading(true);
    try {
      await engineeringApi.changeStatus(http, taskId, targetSubtask.id, 'COMPLETED');
      toast.success(t(config.successKey, { defaultValue: config.label + ' successful' }));
      onSuccess?.();
    } catch (e) {
      toast.error(
        t('page.loadError', { defaultValue: 'Gate action failed' }),
        e instanceof Error ? e.message : undefined,
      );
    } finally {
      setLoading(false);
      setConfirmOpen(false);
    }
  };

  const handleClick = () => {
    if (config.requiresConfirm) {
      setConfirmOpen(true);
    } else {
      void fireGate();
    }
  };

  return (
    <>
      <div className="flex flex-col gap-2">
        <div className="flex items-center gap-3">
          <Button
            onClick={handleClick}
            disabled={loading}
            size="sm"
            className="gap-1.5"
          >
            {loading && <Loader2 className="h-3.5 w-3.5 animate-spin" />}
            {config.label}
          </Button>
          <p className="text-xs text-muted-foreground">{config.description}</p>
        </div>
      </div>

      {config.requiresConfirm && (
        <ConfirmDialog
          open={confirmOpen}
          onOpenChange={setConfirmOpen}
          title={t('gate.confirmTitle', { defaultValue: 'Confirm gate action' })}
          description={t(config.confirmKey ?? 'gate.confirmTitle', { defaultValue: config.description })}
          confirmLabel={t('gate.confirmProceed', { defaultValue: 'Proceed' })}
          onConfirm={() => void fireGate()}
          loading={loading}
        />
      )}
    </>
  );
}
