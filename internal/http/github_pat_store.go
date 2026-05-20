package http

import (
	"context"

	"github.com/google/uuid"
	gh "github.com/nextlevelbuilder/goclaw/internal/integrations/github"
	"github.com/nextlevelbuilder/goclaw/internal/store"
)

type configSecretsPATStore struct {
	store store.ConfigSecretsStore
}

func newConfigSecretsPATStore(store store.ConfigSecretsStore) gh.PATStore {
	if store == nil {
		return nil
	}
	return configSecretsPATStore{store: store}
}

func (s configSecretsPATStore) GetGitHubPAT(ctx context.Context, tenantID uuid.UUID) (ciphertext string, key string, err error) {
	if s.store == nil {
		return "", "", nil
	}
	ctx = store.WithTenantID(ctx, tenantID)
	pat, err := s.store.Get(ctx, githubPATKey)
	if err != nil {
		return "", "", err
	}
	return pat, "", nil
}
