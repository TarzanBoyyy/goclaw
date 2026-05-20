import { useState } from "react";
import { Navigate, useNavigate, useParams } from "react-router";
import { useActiveTeamId } from "../data/active-team";
import {
  EngineeringBoardScreen,
  EngineeringLayout,
  ProjectDashboardScreen,
  TaskDetailEngineeringScreen,
  TaskDetailOverviewScreen,
  WorkflowSettingsScreen,
} from "./index";

export function EngineeringBoardRoute() {
  const [searchQuery, setSearchQuery] = useState("");
  return (
    <EngineeringLayout searchQuery={searchQuery} onSearchChange={setSearchQuery}>
      <EngineeringBoardScreen searchQuery={searchQuery} />
    </EngineeringLayout>
  );
}

export function ProjectDashboardRoute() {
  return (
    <EngineeringLayout>
      <ProjectDashboardScreen />
    </EngineeringLayout>
  );
}

export function TaskDetailOverviewRoute() {
  const navigate = useNavigate();
  const { taskId } = useParams<{ taskId?: string }>();
  const [activeTeamId] = useActiveTeamId();
  if (!taskId) return <Navigate to="/board" replace />;

  return (
    <EngineeringLayout>
      <TaskDetailOverviewScreen
        teamId={activeTeamId}
        taskId={taskId}
        onOpenEngineeringTab={() => navigate(`/task/${taskId}/engineering-tab`)}
        onBack={() => navigate("/board")}
      />
    </EngineeringLayout>
  );
}

export function TaskDetailEngineeringRoute() {
  const navigate = useNavigate();
  const { taskId } = useParams<{ taskId?: string }>();
  const [activeTeamId] = useActiveTeamId();
  if (!taskId) return <Navigate to="/board" replace />;

  return (
    <EngineeringLayout>
      <TaskDetailEngineeringScreen
        teamId={activeTeamId}
        taskId={taskId}
        onOpenOverviewTab={() => navigate(`/task/${taskId}/overview`)}
        onBack={() => navigate("/board")}
      />
    </EngineeringLayout>
  );
}

export function WorkflowSettingsRoute() {
  return (
    <EngineeringLayout>
      <WorkflowSettingsScreen />
    </EngineeringLayout>
  );
}
