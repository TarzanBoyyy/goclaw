package github

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"

	"github.com/google/uuid"
	"github.com/nextlevelbuilder/goclaw/internal/crypto"
)

type PATStore interface {
	GetGitHubPAT(ctx context.Context, tenantID uuid.UUID) (ciphertext string, key string, err error)
}

type patStoreHolder struct{ store PATStore }

var patStore atomic.Pointer[patStoreHolder]

func SetPATStore(store PATStore) {
	if store == nil {
		patStore.Store(nil)
		return
	}
	patStore.Store(&patStoreHolder{store: store})
}

func GetPAT(ctx context.Context, tenantID uuid.UUID) (string, error) {
	holder := patStore.Load()
	if holder == nil || holder.store == nil {
		return "", fmt.Errorf("%w: PAT store not configured", ErrAuth)
	}
	ciphertext, key, err := holder.store.GetGitHubPAT(ctx, tenantID)
	if err != nil {
		return "", err
	}
	if ciphertext == "" {
		return "", ErrAuth
	}
	pat, err := crypto.Decrypt(ciphertext, key)
	if err != nil {
		return "", err
	}
	if pat == "" {
		return "", errors.New("github: PAT missing")
	}
	return pat, nil
}
