// Package migrate applies the schema: River's migrations, then the app's
// goose migrations.
package migrate

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/pressly/goose/v3"
	"github.com/riverqueue/river/riverdriver/riversqlite"
	"github.com/riverqueue/river/rivermigrate"

	"dwb-courses/infra/migrations"
	"dwb-courses/internal/config"
)

// River's schema version; raise it in the change that upgrades River.
const riverSchemaVersion = 8

// Up migrates the SQLite file at dbPath, creating it if needed, and returns
// the app migrations it applied.
func Up(ctx context.Context, dbPath string) ([]string, error) {
	settings := config.DefaultDatabase()
	settings.Host = dbPath
	settings.MaxConnections = 1

	db, err := config.OpenDB(ctx, settings)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	defer func() { _ = db.Close() }()

	if err := migrateRiver(ctx, db); err != nil {
		return nil, err
	}

	return migrateGoose(ctx, db)
}

func migrateRiver(ctx context.Context, db *sql.DB) error {
	migrator, err := rivermigrate.New(riversqlite.New(db), nil)
	if err != nil {
		return fmt.Errorf("create river migrator: %w", err)
	}

	if _, err := migrator.Migrate(
		ctx,
		rivermigrate.DirectionUp,
		&rivermigrate.MigrateOpts{
			DryRun:        false,
			MaxSteps:      0,
			TargetVersion: riverSchemaVersion,
		},
	); err != nil {
		return fmt.Errorf("run river migrations: %w", err)
	}

	return nil
}

func migrateGoose(ctx context.Context, db *sql.DB) ([]string, error) {
	provider, err := newGooseProvider(db)
	if err != nil {
		return nil, err
	}

	results, err := provider.Up(ctx)
	if err != nil {
		return nil, fmt.Errorf("run goose migrations: %w", err)
	}

	applied := make([]string, 0, len(results))
	for _, result := range results {
		applied = append(applied, result.Source.Path)
	}

	return applied, nil
}

// newGooseProvider runs the embedded SQL migrations and the Go ones, in
// version order.
func newGooseProvider(db *sql.DB) (*goose.Provider, error) {
	provider, err := goose.NewProvider(
		goose.DialectSQLite3,
		db,
		migrations.FS,
		goose.WithGoMigrations(searchTextMigration()),
	)
	if err != nil {
		return nil, fmt.Errorf("create goose provider: %w", err)
	}

	return provider, nil
}
