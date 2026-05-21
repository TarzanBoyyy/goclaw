import { Outlet } from "react-router";
import { EngineeringSidebar } from "./components/engineering-sidebar";
import { EngineeringTopbar } from "./components/engineering-topbar";

export function EngineeringLayout() {
  return (
    <div className="engineering-theme flex h-dvh overflow-hidden">
      <EngineeringSidebar />
      <div className="flex min-w-0 flex-1 flex-col overflow-hidden">
        <EngineeringTopbar />
        <main className="min-h-0 flex-1 overflow-auto">
          <Outlet />
        </main>
      </div>
    </div>
  );
}
