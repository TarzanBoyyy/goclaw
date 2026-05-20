//go:build !embedengineeringui

// Package engineeringui provides optional embedded serving of the engineering
// app (a separate Vite SPA at /engineering/). When built without the
// embedengineeringui tag, no assets are available and Handler returns nil.
package engineeringui

import "io/fs"

// Assets returns nil when built without the embedengineeringui tag.
func Assets() fs.FS { return nil }

// HasAssets reports whether the engineering UI was embedded at build time.
func HasAssets() bool { return false }
