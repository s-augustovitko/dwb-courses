// Package dbtest opens the migrated SQLite database that DB-backed tests use.
package dbtest

import (
	"database/sql"
	"path/filepath"
	"testing"

	"dwb-courses/internal/config"
	"dwb-courses/internal/migrate"
)

const maxConnections = 4

// Open migrates a new SQLite file in the test's temporary directory, so every
// test has a database of its own, and closes it when the test ends.
func Open(t *testing.T) *sql.DB {
	t.Helper()

	path := filepath.Join(t.TempDir(), "main.db")
	if _, err := migrate.Up(t.Context(), path); err != nil {
		t.Fatalf("migrate.Up() error = %v", err)
	}

	settings := config.DefaultDatabase()
	settings.Host = path
	settings.MaxConnections = maxConnections

	db, err := config.OpenDB(t.Context(), settings)
	if err != nil {
		t.Fatalf("config.OpenDB() error = %v", err)
	}

	t.Cleanup(func() { _ = db.Close() })

	return db
}
