//go:build !sqlite && !sqliteonly

package engineering

import "database/sql"

// NewStore creates the default engineering store for PostgreSQL builds.
func NewStore(db *sql.DB) Store { return NewPGStore(db) }
