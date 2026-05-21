import { Navigate, Route, Routes } from "react-router";
import { EngineeringLayout } from "./engineering-layout";
import { EngineeringDashboardPage } from "./engineering-dashboard-page";
import { EngineeringKanbanPage } from "./engineering-kanban-page";
import { EngineeringTaskDetailPage } from "./engineering-task-detail-page";
import { EngineeringSubtasksPage } from "./engineering-subtasks-page";
import { EngineeringActivityPage } from "./engineering-activity-page";
import { EngineeringAgentWorkbenchPage } from "./engineering-agent-workbench-page";
import { EngineeringWorkflowSettingsPage } from "./engineering-workflow-settings-page";
import { IntegrationsHubPage } from "./integrations/integrations-hub-page";

export function EngineeringRouter() {
  return (
    <Routes>
      <Route element={<EngineeringLayout />}>
        <Route index element={<EngineeringDashboardPage />} />
        <Route path="board" element={<EngineeringKanbanPage />} />
        <Route path="tasks" element={<Navigate to="/engineering/tasks/task-wf-108" replace />} />
        <Route path="tasks/:taskId" element={<EngineeringTaskDetailPage />} />
        <Route path="subtasks" element={<EngineeringSubtasksPage />} />
        <Route path="activity" element={<EngineeringActivityPage />} />
        <Route path="integrations" element={<IntegrationsHubPage />} />
        <Route path="settings" element={<EngineeringWorkflowSettingsPage />} />
        <Route path="agent-workbench" element={<EngineeringAgentWorkbenchPage />} />
      </Route>
    </Routes>
  );
}
