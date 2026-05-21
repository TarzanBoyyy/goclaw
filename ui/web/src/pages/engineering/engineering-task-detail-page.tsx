import { useState } from "react";
import { useParams } from "react-router";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { getTaskWorkspace } from "./mock-data";
import { EngineeringStatusBadge } from "./components/engineering-status-badge";
import { EngineeringDocumentsPanel } from "./components/engineering-documents-panel";
import { EngineeringCommentsPanel } from "./components/engineering-comments-panel";
import { EngineeringRepoLinksPanel } from "./components/engineering-repo-links-panel";
import { EngineeringActivityTimeline } from "./components/engineering-activity-timeline";
import { HumanGatesPanel } from "./components/human-gates-panel";
import { HumanApprovalGateDialog } from "./dialogs/human-approval-gate-dialog";
import { EngineeringMarkdownModal } from "./engineering-markdown-modal";
import { EngineeringSubtaskDialog } from "./dialogs/engineering-subtask-dialog";
import { RequestClarificationDialog } from "./dialogs/request-clarification-dialog";
import { AddRepoLinkDialog } from "./dialogs/add-repo-link-dialog";

export function EngineeringTaskDetailPage() {
  const { taskId = "task-wf-108" } = useParams();
  const workspace = getTaskWorkspace(taskId);
  const [activeDocType, setActiveDocType] = useState<string | undefined>();
  const [gateOpen, setGateOpen] = useState(false);
  const [gateId, setGateId] = useState(workspace.gates[0] ?? null);
  const [subtaskOpen, setSubtaskOpen] = useState(false);
  const [clarifyOpen, setClarifyOpen] = useState(false);
  const [repoOpen, setRepoOpen] = useState(false);

  return (
    <div className="p-6">
      <div className="rounded-[30px] border border-white/8 bg-[linear-gradient(180deg,rgba(15,21,34,0.9),rgba(10,14,22,0.98))] p-6">
        <div className="flex flex-wrap items-start justify-between gap-4">
          <div>
            <div className="text-[11px] uppercase tracking-[0.18em] text-[var(--eng-muted)]">{workspace.parentTask.identifier}</div>
            <h1 className="mt-2 text-3xl font-semibold text-[var(--eng-text)]">{workspace.parentTask.subject}</h1>
            <div className="mt-3 flex flex-wrap items-center gap-3 text-sm text-[var(--eng-muted)]">
              <EngineeringStatusBadge status="IN_PROGRESS" />
              <span>Priority: {workspace.parentTask.priority}</span>
              <span>Parent Task: {workspace.parentTask.identifier}</span>
              <span>Project: {workspace.parentTask.projectName}</span>
              <span>Owner: {workspace.parentTask.ownerDisplayName}</span>
            </div>
          </div>
        </div>

        <Tabs defaultValue="summary" className="mt-6">
          <TabsList variant="line" className="gap-5 border-b border-white/8 pb-2">
            <TabsTrigger value="summary">Summary</TabsTrigger>
            <TabsTrigger value="subtasks">Subtasks</TabsTrigger>
            <TabsTrigger value="documents">Documents</TabsTrigger>
            <TabsTrigger value="comments">Comments</TabsTrigger>
            <TabsTrigger value="repositories">Repositories</TabsTrigger>
            <TabsTrigger value="activity">Activity</TabsTrigger>
            <TabsTrigger value="gates">Gates</TabsTrigger>
          </TabsList>

          <TabsContent value="summary" className="pt-6">
            <div className="grid gap-6 xl:grid-cols-[1.3fr_0.7fr]">
              <section className="rounded-[24px] border border-white/8 bg-black/10 p-5">
                <div className="text-[11px] uppercase tracking-[0.18em] text-[var(--eng-muted)]">Parent Task Description</div>
                <p className="mt-3 text-sm leading-7 text-[var(--eng-text)]">{workspace.parentTask.description}</p>
                <div className="mt-6 text-[11px] uppercase tracking-[0.18em] text-[var(--eng-muted)]">Acceptance Criteria</div>
                <div className="mt-3 space-y-2">
                  {workspace.parentTask.acceptanceCriteria.map((item) => (
                    <div key={item} className="rounded-2xl border border-white/6 bg-white/4 px-3 py-2 text-sm text-[var(--eng-text)]">{item}</div>
                  ))}
                </div>
              </section>
              <section className="space-y-4">
                <div className="rounded-[24px] border border-white/8 bg-black/10 p-5">
                  <div className="text-[11px] uppercase tracking-[0.18em] text-[var(--eng-muted)]">Current Workflow Stage</div>
                  <div className="mt-3 text-2xl font-semibold text-[var(--eng-text)]">{workspace.parentTask.currentWorkflowStage}</div>
                  <div className="mt-2 text-sm text-[var(--eng-muted)]">Aggregated progress {workspace.parentTask.progressPercent}%</div>
                </div>
                <div className="rounded-[24px] border border-white/8 bg-black/10 p-5">
                  <div className="text-[11px] uppercase tracking-[0.18em] text-[var(--eng-muted)]">Blocked Dependencies</div>
                  <div className="mt-3 space-y-2">
                    {workspace.parentTask.blockedDependencies.map((item) => (
                      <div key={item} className="rounded-xl border border-red-400/10 bg-red-400/5 px-3 py-2 text-sm text-red-100">{item}</div>
                    ))}
                  </div>
                </div>
              </section>
            </div>
          </TabsContent>

          <TabsContent value="subtasks" className="pt-6">
            <div className="mb-4 flex justify-end gap-2">
              <button type="button" onClick={() => setClarifyOpen(true)} className="rounded-xl border border-white/8 bg-white/5 px-3 py-2 text-sm text-[var(--eng-text)]">Request clarification</button>
              <button type="button" onClick={() => setSubtaskOpen(true)} className="rounded-xl bg-cyan-300 px-3 py-2 text-sm font-medium text-slate-950">Create/Edit subtask</button>
            </div>
            <div className="overflow-hidden rounded-[24px] border border-white/8 bg-black/10">
              <div className="grid grid-cols-[110px_1.6fr_140px_140px_120px_120px] border-b border-white/8 px-4 py-3 text-[11px] uppercase tracking-[0.18em] text-[var(--eng-muted)]">
                <div>ID</div><div>Title</div><div>Status</div><div>Owner</div><div>Priority</div><div>Updated</div>
              </div>
              {workspace.subtasks.map((subtask) => (
                <div key={subtask.id} className="grid grid-cols-[110px_1.6fr_140px_140px_120px_120px] items-center gap-3 border-b border-white/6 px-4 py-3 text-sm text-[var(--eng-text)]">
                  <div>{subtask.id}</div>
                  <div>{subtask.title}</div>
                  <div><EngineeringStatusBadge status={subtask.status} /></div>
                  <div>{subtask.ownerDisplayName}</div>
                  <div>{subtask.priority}</div>
                  <div>{new Date(subtask.updatedAt).toLocaleDateString()}</div>
                </div>
              ))}
            </div>
          </TabsContent>

          <TabsContent value="documents" className="pt-6">
            <EngineeringDocumentsPanel documents={workspace.documents} onOpen={setActiveDocType} />
          </TabsContent>

          <TabsContent value="comments" className="pt-6">
            <EngineeringCommentsPanel comments={workspace.comments} />
          </TabsContent>

          <TabsContent value="repositories" className="pt-6">
            <div className="mb-4 flex justify-end">
              <button type="button" onClick={() => setRepoOpen(true)} className="rounded-xl bg-cyan-300 px-3 py-2 text-sm font-medium text-slate-950">Add Repo / PR dialog</button>
            </div>
            <EngineeringRepoLinksPanel repoLinks={workspace.repoLinks} />
          </TabsContent>

          <TabsContent value="activity" className="pt-6">
            <EngineeringActivityTimeline items={workspace.activity} />
          </TabsContent>

          <TabsContent value="gates" className="pt-6">
            <HumanGatesPanel
              gates={workspace.gates}
              onOpen={(gate) => {
                setGateId(gate);
                setGateOpen(true);
              }}
            />
          </TabsContent>
        </Tabs>
      </div>

      <EngineeringMarkdownModal
        open={Boolean(activeDocType)}
        onClose={() => setActiveDocType(undefined)}
        taskId={workspace.parentTask.id}
        documents={workspace.documents}
        initialDocType={activeDocType}
      />
      <HumanApprovalGateDialog open={gateOpen} onOpenChange={setGateOpen} gate={gateId} />
      <EngineeringSubtaskDialog open={subtaskOpen} onOpenChange={setSubtaskOpen} />
      <RequestClarificationDialog open={clarifyOpen} onOpenChange={setClarifyOpen} />
      <AddRepoLinkDialog open={repoOpen} onOpenChange={setRepoOpen} />
    </div>
  );
}
