package drive

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"time"
)

// MintPickerToken returns a placeholder short-lived token until JWT wiring lands.
func MintPickerToken(ctx context.Context, userID string) (token string, expiresAt time.Time, err error) {
	_ = ctx
	if userID == "" {
		return "", time.Time{}, ErrAuth
	}
	var b [24]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", time.Time{}, err
	}
	expiresAt = time.Now().UTC().Add(1 * time.Hour)
	return base64.RawURLEncoding.EncodeToString(b[:]), expiresAt, nil
}
