import { listActivity } from "./mock-data";
import { EngineeringActivityTimeline } from "./components/engineering-activity-timeline";

export function EngineeringActivityPage() {
  return (
    <div className="p-6">
      <div className="mb-6">
        <h1 className="text-3xl font-semibold text-[var(--eng-text)]">Global Activity</h1>
        <p className="mt-2 text-sm text-[var(--eng-muted)]">Full audit feed for engineering workflow activity across users, agents, documents, and integrations.</p>
      </div>
      <EngineeringActivityTimeline items={listActivity().activity} />
    </div>
  );
}
