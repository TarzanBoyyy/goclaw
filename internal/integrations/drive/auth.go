package drive

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"

	"github.com/nextlevelbuilder/goclaw/internal/crypto"
	"github.com/nextlevelbuilder/goclaw/internal/store"
)

var invalidGrantCounts sync.Map

var googleSecretStore store.ConfigSecretsStore


const (
	googleCredentialKeyPrefix = "oauth.google.credentials"
	googleClientIDKey         = "google_client_id"
	googleClientSecretKey     = "google_client_secret"
	googleOAuthTokenURL       = "https://oauth2.googleapis.com/token"
)

// OAuthCredentials stores the Google OAuth payload for a single user.
type OAuthCredentials struct {
	AccessToken  string     `json:"access_token,omitempty"`
	RefreshToken string     `json:"refresh_token,omitempty"`
	TokenType    string     `json:"token_type,omitempty"`
	Expiry       *time.Time `json:"expiry,omitempty"`
	LastUsedAt   *time.Time `json:"last_used_at,omitempty"`
	Scopes       []string   `json:"scopes,omitempty"`
}

// SetSecretStore wires the config-secret store used by the Google OAuth helpers.
func SetSecretStore(s store.ConfigSecretsStore) {
	googleSecretStore = s
}

func credentialKey(userID string) string {
	return fmt.Sprintf("%s:%s", googleCredentialKeyPrefix, userID)
}

// LoadOAuthCredentials reads the stored Google OAuth credentials for a user.
func LoadOAuthCredentials(ctx context.Context, userID, encKey string) (*OAuthCredentials, error) {
	if googleSecretStore == nil || userID == "" {
		return nil, ErrAuth
	}
	raw, err := googleSecretStore.Get(ctx, credentialKey(userID))
	if err != nil {
		return nil, ErrAuth
	}
	if raw == "" {
		return nil, ErrAuth
	}
	var creds OAuthCredentials
	if err := json.Unmarshal([]byte(raw), &creds); err != nil {
		return nil, ErrAuth
	}
	if encKey != "" && creds.RefreshToken != "" {
		decrypted, err := crypto.Decrypt(creds.RefreshToken, encKey)
		if err != nil {
			return nil, ErrAuth
		}
		creds.RefreshToken = decrypted
	}
	if creds.AccessToken == "" && creds.RefreshToken == "" {
		return nil, ErrAuth
	}
	return &creds, nil
}

// StoreOAuthCredentials persists the Google OAuth credentials for a user.
func StoreOAuthCredentials(ctx context.Context, userID, encKey string, creds *OAuthCredentials) error {
	if googleSecretStore == nil || userID == "" || creds == nil {
		return ErrAuth
	}
	copyCreds := *creds
	if encKey != "" && copyCreds.RefreshToken != "" {
		encrypted, err := crypto.Encrypt(copyCreds.RefreshToken, encKey)
		if err != nil {
			return err
		}
		copyCreds.RefreshToken = encrypted
	}
	raw, err := json.Marshal(&copyCreds)
	if err != nil {
		return err
	}
	return googleSecretStore.Set(ctx, credentialKey(userID), string(raw))
}

// DeleteOAuthCredentials removes the Google OAuth credentials for a user.
func DeleteOAuthCredentials(ctx context.Context, userID string) error {
	if googleSecretStore == nil || userID == "" {
		return ErrAuth
	}
	return googleSecretStore.Delete(ctx, credentialKey(userID))
}

// GoogleOAuthConfigured reports whether Google OAuth is configured for the user.
func GoogleOAuthConfigured(ctx context.Context, userID string) (bool, *time.Time, []string, error) {
	_, clientSecret, err := GoogleClientCredentials(ctx)
	if err != nil {
		return false, nil, nil, err
	}
	creds, err := LoadOAuthCredentials(ctx, userID, clientSecret)
	if err != nil {
		return false, nil, nil, err
	}
	return true, creds.LastUsedAt, append([]string(nil), creds.Scopes...), nil
}

// GoogleClientCredentials loads the OAuth client ID/secret configured by admins.
func GoogleClientCredentials(ctx context.Context) (clientID, clientSecret string, err error) {
	if googleSecretStore == nil {
		return "", "", ErrAuth
	}
	clientID, err = googleSecretStore.Get(ctx, googleClientIDKey)
	if err != nil || strings.TrimSpace(clientID) == "" {
		return "", "", ErrAuth
	}
	clientSecret, err = googleSecretStore.Get(ctx, googleClientSecretKey)
	if err != nil || strings.TrimSpace(clientSecret) == "" {
		return "", "", ErrAuth
	}
	return strings.TrimSpace(clientID), strings.TrimSpace(clientSecret), nil
}

// GetTokenSource is a placeholder until the oauth credential store wiring lands.
func GetTokenSource(ctx context.Context, userID string) (oauth2.TokenSource, error) {
	if userID == "" {
		return nil, ErrAuth
	}
	clientID, clientSecret, err := GoogleClientCredentials(ctx)
	if err != nil {
		return nil, err
	}
	creds, err := LoadOAuthCredentials(ctx, userID, "")
	if err != nil {
		return nil, err
	}
	token := &oauth2.Token{AccessToken: creds.AccessToken, RefreshToken: creds.RefreshToken, TokenType: creds.TokenType}
	if creds.Expiry != nil {
		token.Expiry = *creds.Expiry
	}
	if token.AccessToken == "" && token.RefreshToken == "" {
		return nil, ErrAuth
	}
	config := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Endpoint:     oauth2.Endpoint{TokenURL: googleOAuthTokenURL},
		Scopes:       creds.Scopes,
	}
	return config.TokenSource(ctx, token), nil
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

// ExchangeCode exchanges an OAuth authorization code for tokens.
func ExchangeCode(ctx context.Context, code, redirectURI string) (*OAuthCredentials, error) {
	clientID, clientSecret, err := GoogleClientCredentials(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: client credentials not configured", ErrAuth)
	}
	data := url.Values{
		"code":          {code},
		"client_id":     {clientID},
		"client_secret": {clientSecret},
		"redirect_uri":  {redirectURI},
		"grant_type":    {"authorization_code"},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, googleOAuthTokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: token exchange failed: %v", ErrTransient, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("%w: reading token response: %v", ErrTransient, err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: token exchange returned %d: %s", ErrAuth, resp.StatusCode, string(body))
	}

	var tokenResp struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		TokenType    string `json:"token_type"`
		ExpiresIn    int    `json:"expires_in"`
		Scope        string `json:"scope"`
	}
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, fmt.Errorf("%w: parsing token response: %v", ErrAuth, err)
	}

	now := time.Now().UTC()
	expiry := now.Add(time.Duration(tokenResp.ExpiresIn) * time.Second)
	scopes := strings.Split(tokenResp.Scope, " ")

	return &OAuthCredentials{
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
		TokenType:    tokenResp.TokenType,
		Expiry:       &expiry,
		LastUsedAt:   &now,
		Scopes:       scopes,
	}, nil
}

// RevokeToken calls Google's token revocation endpoint.
func RevokeToken(ctx context.Context, token string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://oauth2.googleapis.com/revoke?token="+url.QueryEscape(token), nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w: revoke request failed: %v", ErrTransient, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: revoke returned %d", ErrAuth, resp.StatusCode)
	}
	return nil
}

// BuildOAuthURL constructs the Google consent screen URL.
func BuildOAuthURL(ctx context.Context, redirectURI, state string) (string, error) {
	clientID, _, err := GoogleClientCredentials(ctx)
	if err != nil {
		return "", fmt.Errorf("%w: client credentials not configured", ErrAuth)
	}
	v := url.Values{
		"client_id":     {clientID},
		"redirect_uri":  {redirectURI},
		"response_type": {"code"},
		"scope":         {"openid email https://www.googleapis.com/auth/drive.readonly https://www.googleapis.com/auth/drive.file"},
		"access_type":   {"offline"},
		"prompt":        {"consent"},
		"state":         {state},
	}
	return "https://accounts.google.com/o/oauth2/v2/auth?" + v.Encode(), nil
}
