//go:build embedengineeringui

package engineeringui

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var assets embed.FS

// Assets returns the embedded engineering UI filesystem rooted at "dist/".
// Returns nil when the bundle dir is empty (caller treats it as "not present").
func Assets() fs.FS {
	sub, err := fs.Sub(assets, "dist")
	if err != nil {
		return nil
	}
	return sub
}

// HasAssets reports whether the engineering UI was embedded at build time.
func HasAssets() bool { return true }
