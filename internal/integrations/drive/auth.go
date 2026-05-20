package drive

import (
	"context"
	"strings"
	"sync"

	"golang.org/x/oauth2"
)

var invalidGrantCounts sync.Map

// GetTokenSource is a placeholder until the oauth credential store wiring lands.
func GetTokenSource(ctx context.Context, userID string) (oauth2.TokenSource, error) {
	_ = ctx
	if userID == "" {
		return nil, ErrAuth
	}
	return nil, ErrAuth
}

func recordInvalidGrant(userID string, err error) error {
	if userID == "" || err == nil {
		return err
	}
	if !strings.Contains(strings.ToLower(err.Error()), "invalid_grant") {
		return err
	}
	countAny, _ := invalidGrantCounts.LoadOrStore(userID, 0)
	count := countAny.(int) + 1
	if count >= 3 {
		invalidGrantCounts.Delete(userID)
		return ErrAuth
	}
	invalidGrantCounts.Store(userID, count)
	return err
}
