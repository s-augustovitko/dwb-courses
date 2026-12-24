package migrate_test

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/riverqueue/river/riverdriver/riversqlite"
	"github.com/riverqueue/river/rivermigrate"

	"dwb-courses/internal/config"
	"dwb-courses/internal/migrate"
)

func TestRiverSchemaVersionIsTheLatestRiverMigration(t *testing.T) {
	t.Parallel()

	// The migrator only lists its embedded migrations; it never uses the pool.
	migrator, err := rivermigrate.New(riversqlite.New(nil), nil)
	if err != nil {
		t.Fatalf("rivermigrate.New() error = %v", err)
	}

	latest := 0
	for _, m := range migrator.AllVersions() {
		latest = max(latest, m.Version)
	}

	if migrate.RiverSchemaVersion != latest {
		t.Errorf(
			"riverSchemaVersion = %d, want River's latest %d; raise the pin",
			migrate.RiverSchemaVersion,
			latest,
		)
	}
}

func TestUpRejectsAnInvalidDatabasePath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		path string
	}{
		{"empty path", ""},
		{"path with parameters", "main.db?mode=ro"},
		{"missing directory", filepath.Join(t.TempDir(), "missing", "main.db")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if _, err := migrate.Up(t.Context(), tt.path); err == nil {
				t.Errorf("Up(%q) = nil, want an error", tt.path)
			}
		})
	}
}

func TestUpIsIdempotent(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "main.db")

	tests := []struct {
		name        string
		wantApplied int
	}{
		{"first run applies every migration", 13},
		{"second run applies nothing", 0},
	}
	// The runs share one database, so they run in order.
	for _, tt := range tests {
		applied, err := migrate.Up(t.Context(), path)
		if err != nil || len(applied) != tt.wantApplied {
			t.Fatalf(
				"%s: Up() = %v, %v; want %d applied",
				tt.name,
				applied,
				err,
				tt.wantApplied,
			)
		}
	}
}

func TestUpCreatesTheAppAndRiverTables(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "main.db")
	if _, err := migrate.Up(t.Context(), path); err != nil {
		t.Fatalf("Up() error = %v", err)
	}

	settings := config.DefaultDatabase()
	settings.Host = path
	settings.MaxConnections = 1

	db, err := config.OpenDB(t.Context(), settings)
	if err != nil {
		t.Fatalf("OpenDB() error = %v", err)
	}

	t.Cleanup(func() { _ = db.Close() })

	tests := []struct {
		name  string
		table string
	}{
		{"app table", "orders"},
		{"river job table", "river_job"},
		{"goose version table", "goose_db_version"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var count int
			if err := db.QueryRowContext(
				t.Context(),
				"SELECT COUNT(*) FROM sqlite_master "+
					"WHERE type = 'table' AND name = ?",
				tt.table,
			).Scan(&count); err != nil {
				t.Fatalf("query %s: %v", tt.table, err)
			}

			if count != 1 {
				t.Errorf("table %s count = %d, want 1", tt.table, count)
			}
		})
	}
}

func TestSearchTextMigrationFillsExistingSubmissions(t *testing.T) {
	t.Parallel()

	db := submissionsBeforeSearchText(t)

	tests := []struct {
		name     string
		document string
		want     string
	}{
		{"the first row", "DOC0", "nandu perez\ndoc0\nana@example.com"},
		{
			"a row of the second batch",
			fmt.Sprintf("DOC%d", migrate.BackfillBatchSize),
			fmt.Sprintf(
				"nandu perez\ndoc%d\nana@example.com",
				migrate.BackfillBatchSize,
			),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var got string
			if err := db.QueryRowContext(
				t.Context(),
				"SELECT search_text FROM submissions WHERE document_number = ?",
				tt.document,
			).Scan(&got); err != nil {
				t.Fatalf("query %s: %v", tt.document, err)
			}

			if got != tt.want {
				t.Errorf(
					"search_text of %s = %q, want %q",
					tt.document,
					got,
					tt.want,
				)
			}
		})
	}

	var empty int
	if err := db.QueryRowContext(
		t.Context(),
		"SELECT COUNT(*) FROM submissions WHERE search_text = ''",
	).Scan(&empty); err != nil {
		t.Fatalf("count empty search_text: %v", err)
	}

	if empty != 0 {
		t.Errorf("submissions without search_text = %d, want 0", empty)
	}
}

// submissionsBeforeSearchText stores one more submission than a backfill
// batch in a database migrated up to 0012, then runs the rest.
func submissionsBeforeSearchText(t *testing.T) *sql.DB {
	t.Helper()

	db := openDB(t)

	provider, err := migrate.NewGooseProvider(db)
	if err != nil {
		t.Fatalf("NewGooseProvider() error = %v", err)
	}

	if _, err := provider.UpTo(t.Context(), 12); err != nil {
		t.Fatalf("UpTo(12) error = %v", err)
	}

	formID := uuid.Must(uuid.NewV7())
	mustExec(t, db, "INSERT INTO forms (id, title) VALUES (?, 'Curso')",
		formID[:])

	for i := range migrate.BackfillBatchSize + 1 {
		submissionID := uuid.Must(uuid.NewV7())
		mustExec(t, db, "INSERT INTO submissions (id, form_id, audience, "+
			"id_type_id, document_number, first_name, last_name, country_code, "+
			"phone_number, email) VALUES (?, ?, 'LOCAL', "+
			"(SELECT id FROM id_types LIMIT 1), ?, 'Ñandú', 'PÉREZ', '+51', "+
			"'999999999', 'ana@example.com')",
			submissionID[:], formID[:], fmt.Sprintf("DOC%d", i))
	}

	if _, err := provider.Up(t.Context()); err != nil {
		t.Fatalf("Up() error = %v", err)
	}

	return db
}

func openDB(t *testing.T) *sql.DB {
	t.Helper()

	settings := config.DefaultDatabase()
	settings.Host = filepath.Join(t.TempDir(), "main.db")
	settings.MaxConnections = 1

	db, err := config.OpenDB(t.Context(), settings)
	if err != nil {
		t.Fatalf("OpenDB() error = %v", err)
	}

	t.Cleanup(func() { _ = db.Close() })

	return db
}

func mustExec(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()

	if _, err := db.ExecContext(t.Context(), query, args...); err != nil {
		t.Fatalf("exec %q: %v", query, err)
	}
}
