package engineeringui

import (
	"io/fs"
	"net/http"
	"strings"
)

const mountPrefix = "/engineering"

// Handler returns an http.Handler mounted under /engineering/* that serves
// the embedded engineering SPA bundle. Returns nil when no assets were
// embedded (build without -tags embedengineeringui).
//
// Behavior:
//   - GET /engineering           → /engineering/ (added trailing slash)
//   - GET /engineering/          → index.html
//   - GET /engineering/<file>    → file from dist/, 404 if missing
//   - GET /engineering/<route>   → index.html (SPA client-side routing)
//
// /engineering/assets/* responses include long-lived Cache-Control because
// Vite hashes asset filenames.
func Handler() http.Handler {
	fsys := Assets()
	if fsys == nil {
		return nil
	}
	fileServer := http.FileServer(http.FS(fsys))
	return &spaHandler{fs: fsys, fileServer: fileServer}
}

type spaHandler struct {
	fs         fs.FS
	fileServer http.Handler
}

func (h *spaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.URL.Path, mountPrefix) {
		http.NotFound(w, r)
		return
	}

	// Force trailing slash on bare /engineering so relative asset URLs resolve.
	if r.URL.Path == mountPrefix {
		http.Redirect(w, r, mountPrefix+"/", http.StatusMovedPermanently)
		return
	}

	rel := strings.TrimPrefix(r.URL.Path, mountPrefix+"/")
	if rel == "" {
		rel = "index.html"
	}

	if _, err := fs.Stat(h.fs, rel); err == nil {
		if strings.HasPrefix(rel, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		// Strip the /engineering/ prefix so http.FileServer reads from dist root.
		r2 := r.Clone(r.Context())
		// For index.html, use "/" instead of "/index.html" to avoid
		// http.FileServer's clean-URL redirect ("/index.html" → "./"),
		// which causes a redirect loop when the browser resolves "./"
		// against the current path "/engineering/".
		if rel == "index.html" {
			r2.URL.Path = "/"
		} else {
			r2.URL.Path = "/" + rel
		}
		h.fileServer.ServeHTTP(w, r2)
		return
	}

	// SPA fallback: serve index.html for unknown client-side routes.
	r2 := r.Clone(r.Context())
	r2.URL.Path = "/"
	h.fileServer.ServeHTTP(w, r2)
}
