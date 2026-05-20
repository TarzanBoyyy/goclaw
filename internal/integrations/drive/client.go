package drive

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

const defaultAPIBase = "https://www.googleapis.com/drive/v3"

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}
	return &Client{baseURL: defaultAPIBase, httpClient: httpClient}
}

// NewAuthedClient creates a Drive client that injects Bearer tokens from a token source.
func NewAuthedClient(tokenSource oauth2.TokenSource) *Client {
	if tokenSource == nil {
		return NewClient(nil)
	}
	return NewClient(&http.Client{
		Timeout: 20 * time.Second,
		Transport: &oauth2.Transport{
			Source: tokenSource,
			Base:   http.DefaultTransport,
		},
	})
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, out any) error {
	endpoint := c.baseURL + path
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrTransient, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if out == nil {
			return nil
		}
		return json.Unmarshal(body, out)
	}
	switch resp.StatusCode {
	case http.StatusUnauthorized:
		return ErrAuth
	case http.StatusForbidden:
		if strings.Contains(strings.ToLower(string(body)), "quota") {
			return ErrQuota
		}
		return ErrAuth
	case http.StatusNotFound:
		return ErrNotFound
	case http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return ErrTransient
	default:
		if resp.StatusCode >= 500 {
			return ErrTransient
		}
		return fmt.Errorf("drive api status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
}

func (c *Client) GetMetadata(ctx context.Context, fileID string, fields ...string) (*DriveFile, error) {
	q := url.Values{}
	selected := []string{"id"}
	selected = append(selected, fields...)
	q.Set("fields", strings.Join(selected, ","))
	var out struct {
		ID            string `json:"id"`
		Name          string `json:"name"`
		MimeType      string `json:"mimeType"`
		ModifiedTime   string `json:"modifiedTime"`
		Owners        []struct{ EmailAddress string `json:"emailAddress"` } `json:"owners"`
		ThumbnailLink  string            `json:"thumbnailLink"`
		ExportLinks   map[string]string `json:"exportLinks"`
		WebViewLink   string            `json:"webViewLink"`
		EmbedLink     string            `json:"embedLink"`
	}
	if err := c.do(ctx, http.MethodGet, "/files/"+url.PathEscape(fileID), q, &out); err != nil {
		return nil, err
	}
	var modified *time.Time
	if out.ModifiedTime != "" {
		if t, err := time.Parse(time.RFC3339, out.ModifiedTime); err == nil {
			modified = &t
		}
	}
	owners := make([]DriveFileOwner, 0, len(out.Owners))
	for _, owner := range out.Owners {
		if owner.EmailAddress != "" {
			owners = append(owners, DriveFileOwner{EmailAddress: owner.EmailAddress})
		}
	}
	return &DriveFile{
		ID:            out.ID,
		Name:          out.Name,
		MimeType:      out.MimeType,
		ModifiedTime:  modified,
		Owners:       owners,
		ThumbnailLink: out.ThumbnailLink,
		ExportLinks:   out.ExportLinks,
		WebViewLink:   out.WebViewLink,
		EmbedLink:     out.EmbedLink,
	}, nil
}

func (c *Client) ExportAsMarkdown(ctx context.Context, fileID string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/files/"+url.PathEscape(fileID)+"/export?mimeType=text%2Fmarkdown", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "text/markdown")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrTransient, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return string(body), nil
	}
	switch resp.StatusCode {
	case http.StatusUnauthorized:
		return "", ErrAuth
	case http.StatusForbidden:
		if strings.Contains(strings.ToLower(string(body)), "quota") {
			return "", ErrQuota
		}
		return "", ErrAuth
	case http.StatusNotFound:
		return "", ErrNotFound
	case http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return "", ErrTransient
	default:
		if resp.StatusCode >= 500 {
			return "", ErrTransient
		}
		return "", fmt.Errorf("drive export status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
}
