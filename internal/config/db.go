package config

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	// registers the sqlite3 database/sql driver.
	_ "github.com/mattn/go-sqlite3"
)

var errInvalidDBPath = errors.New(
	"database path must be a file path without parameters",
)

// InitDB opens and configures the SQLite connection pool.
func InitDB(cfg *Config) (*sql.DB, error) {
	return OpenDB(context.Background(), cfg.Database)
}

// OpenDB opens the SQLite file at db.Host in WAL mode with a busy timeout, so
// concurrent readers and writers wait instead of failing.
func OpenDB(ctx context.Context, settings Database) (*sql.DB, error) {
	path := settings.Host
	if path == "" || strings.ContainsAny(path, "?#") {
		return nil, errInvalidDBPath
	}

	dsn := path + "?" +
		"_journal=WAL" +
		"&_synchronous=NORMAL" +
		"&_busy_timeout=" +
		strconv.FormatInt(settings.BusyTimeout.Milliseconds(), 10) +
		"&_txlock=immediate" +
		"&_foreign_keys=true" +
		"&_vacuum=incremental"

	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(settings.MaxConnections)
	db.SetMaxIdleConns(settings.MaxConnections)
	db.SetConnMaxLifetime(settings.ConnMaxLifetime)
	db.SetConnMaxIdleTime(settings.ConnMaxIdleTime)

	pingCtx, cancel := context.WithTimeout(ctx, settings.PingTimeout)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()

		return nil, fmt.Errorf("ping database: %w", err)
	}

	return db, nil
}
