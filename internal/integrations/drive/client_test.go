package drive

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientGetMetadataAndExport(t *testing.T) {
	var got []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.URL.Path+"?"+r.URL.RawQuery)
		switch r.URL.Path {
		case "/drive/v3/files/file-123":
			io.WriteString(w, `{"id":"file-123","name":"Doc","mimeType":"text/markdown","modifiedTime":"2026-05-20T00:00:00Z","owners":[{"emailAddress":"owner@example.com"}],"thumbnailLink":"https://thumb","exportLinks":{"text/markdown":"x"},"webViewLink":"https://view","embedLink":"https://embed"}`)
		case "/drive/v3/files/file-123/export":
			io.WriteString(w, "# hello")
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	c := NewClient(ts.Client())
	c.baseURL = ts.URL + "/drive/v3"
	meta, err := c.GetMetadata(context.Background(), "file-123", "name", "mimeType")
	if err != nil {
		t.Fatalf("GetMetadata error: %v", err)
	}
	if meta.ID != "file-123" || meta.Name != "Doc" || meta.MimeType != "text/markdown" {
		t.Fatalf("unexpected metadata: %+v", meta)
	}
	md, err := c.ExportAsMarkdown(context.Background(), "file-123")
	if err != nil {
		t.Fatalf("ExportAsMarkdown error: %v", err)
	}
	if md != "# hello" {
		t.Fatalf("unexpected markdown: %q", md)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(got))
	}
}

func TestClientErrorMapping(t *testing.T) {
	tests := []struct {
		name string
		code int
		body string
		want error
	}{
		{"auth", 401, "", ErrAuth},
		{"quota", 403, "quota exceeded", ErrQuota},
		{"not found", 404, "", ErrNotFound},
		{"transient", 503, "", ErrTransient},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.code)
				io.WriteString(w, tt.body)
			}))
			defer ts.Close()
			c := NewClient(ts.Client())
			c.baseURL = ts.URL + "/drive/v3"
			_, err := c.GetMetadata(context.Background(), "file-123")
			if !errors.Is(err, tt.want) {
				t.Fatalf("got error %v, want %v", err, tt.want)
			}
		})
	}
}
