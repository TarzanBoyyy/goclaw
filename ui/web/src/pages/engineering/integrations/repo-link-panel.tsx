import type { GitRepositorySummary } from "@/types/integrations";
import { RepoLinkCard } from "./repo-link-card";

export function RepoLinkPanel({ repositories }: { repositories: GitRepositorySummary[] }) {
  return (
    <div className="grid gap-4">
      {repositories.map((repository) => (
        <RepoLinkCard key={repository.id} repository={repository} />
      ))}
    </div>
  );
}
