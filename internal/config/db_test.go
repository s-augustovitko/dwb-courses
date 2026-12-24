package config_test

import (
	"path/filepath"
	"testing"

	"dwb-courses/internal/config"
)

func TestOpenDBSetsThePragmas(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		pragma string
		want   string
	}{
		{"write-ahead log", "journal_mode", "wal"},
		{"normal sync", "synchronous", "1"},
		{"foreign keys enforced", "foreign_keys", "1"},
		{"incremental vacuum", "auto_vacuum", "2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			settings := config.DefaultDatabase()
			settings.Host = filepath.Join(t.TempDir(), "main.db")
			settings.MaxConnections = 1

			db, err := config.OpenDB(t.Context(), settings)
			if err != nil {
				t.Fatalf("OpenDB() error = %v", err)
			}

			t.Cleanup(func() { _ = db.Close() })

			var got string
			if err := db.QueryRowContext(
				t.Context(),
				"PRAGMA "+tt.pragma,
			).Scan(&got); err != nil {
				t.Fatalf("PRAGMA %s error = %v", tt.pragma, err)
			}

			if got != tt.want {
				t.Errorf("PRAGMA %s = %q, want %q", tt.pragma, got, tt.want)
			}
		})
	}
}
