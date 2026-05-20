package http

import (
	"context"

	"github.com/google/uuid"
	ggithub "github.com/nextlevelbuilder/goclaw/internal/integrations/github"
)

type engineeringGitHubIntegrationHandler struct {
	client *ggithub.Client
}

func newEngineeringGitHubIntegrationHandler(client *ggithub.Client) *engineeringGitHubIntegrationHandler {
	return &engineeringGitHubIntegrationHandler{client: client}
}

func (h *engineeringGitHubIntegrationHandler) enrichRepoLink(ctx context.Context, repoLinkID uuid.UUID, prURL string) (*ggithub.GithubEnrichment, error) {
	return ggithub.EnrichRepoLink(ctx, h.client, repoLinkID, prURL)
}
