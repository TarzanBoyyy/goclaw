import { Navigate, Outlet, Route, Routes } from "react-router";
import { AuthGuard } from "./pages/auth-guard";
import { LoginScreen } from "./pages/login-screen";
import {
  EngineeringBoardRoute,
  ProjectDashboardRoute,
  TaskDetailEngineeringRoute,
  TaskDetailOverviewRoute,
  WorkflowSettingsRoute,
} from "./pages/engineering-routes";

function GuardedRoutes() {
  return (
    <AuthGuard>
      <Outlet />
    </AuthGuard>
  );
}

export function App() {
  return (
    <Routes>
      <Route path="/login" element={<LoginScreen />} />
      <Route element={<GuardedRoutes />}>
        <Route path="/" element={<Navigate to="/board" replace />} />
        <Route path="/board" element={<EngineeringBoardRoute />} />
        <Route path="/project" element={<ProjectDashboardRoute />} />
        <Route path="/task/:taskId/overview" element={<TaskDetailOverviewRoute />} />
        <Route path="/task/:taskId/engineering-tab" element={<TaskDetailEngineeringRoute />} />
        <Route path="/settings" element={<WorkflowSettingsRoute />} />
      </Route>
      <Route path="*" element={<Navigate to="/board" replace />} />
    </Routes>
  );
}
