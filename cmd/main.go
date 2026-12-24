package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"log/slog"
	"os"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/storage/ristretto/v2"

	"dwb-courses/internal/api"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/config"
	"dwb-courses/internal/countries"
	"dwb-courses/internal/jobs"
	"dwb-courses/internal/migrate"
)

const (
	// Ristretto sizing for sessions, rate limits and dashboards. Every entry
	// counts as a session's upper size, so MaxCost only approximates the
	// memory.
	cacheNumCounters   = 5e5
	cacheEntryCostByte = 512
	cacheBufferItems   = 64
)

// bootstrapServiceName names the service in the logs written before the
// config loads.
const bootstrapServiceName = "dwb-courses"

// version is set at build time from the VERSION file (-ldflags -X).
var version string

var errMissingVersion = errors.New(
	`no version: build with -ldflags "-X main.version=$(cat VERSION)"`,
)

func main() {
	var configPath, migratePath string
	flag.StringVar(&configPath, "config", "", "config file path")
	flag.StringVar(
		&migratePath,
		"migrate",
		"",
		"apply the migrations to this SQLite file and exit",
	)
	flag.Parse()

	// Until the config loads, and in -migrate, which reads none, the service
	// group has no env.
	logger := newLogger(bootstrapServiceName, "")

	if err := requireVersion(version); err != nil {
		logger.Error("could not start", slog.Any("error", err))
		os.Exit(1)
	}

	run := func() error { return serveApp(configPath, logger) }
	if migratePath != "" {
		run = func() error { return runMigrations(migratePath, logger) }
	}

	if err := run(); err != nil {
		os.Exit(1)
	}
}

// requireVersion stops a binary built without its version from starting.
func requireVersion(v string) error {
	if v == "" {
		return errMissingVersion
	}

	return nil
}

// serveApp returns its error instead of exiting, so every defer below runs.
func serveApp(configPath string, bootLogger *slog.Logger) error {
	time.Local = time.UTC //nolint:gosmopolitan // forces UTC on purpose

	cfg, err := config.Load(configPath)
	if err != nil {
		bootLogger.Error("could not parse config", slog.Any("error", err))

		return err
	}

	logger := newLogger(cfg.Service.Name, cfg.Service.Env)

	db, err := config.InitDB(cfg)
	if err != nil {
		logger.Error("could not init db", slog.Any("error", err))

		return err
	}
	defer logDeferredError(logger, db.Close, "db shutdown error")

	storage := newStorage(cfg)
	defer logDeferredError(logger, storage.Close, "storage shutdown error")

	srv, err := newServer(cfg, db, storage, logger)
	if err != nil {
		return err
	}

	jobsClient, err := startJobs(srv)
	if err != nil {
		return err
	}
	// Runs after the server shut down and before the database closes.
	defer logDeferredError(
		logger,
		func() error { return stopJobs(cfg, jobsClient) },
		"jobs shutdown error",
	)

	srv.jobs = jobsClient

	app := newApp(srv)

	shutdown := func() error { return app.ShutdownWithTimeout(cfg.Timeout.Lg) }
	defer logDeferredError(logger, shutdown, "server shutdown error")

	return serve(app, srv)
}

// newServer builds the route dependencies and creates the first admin if none
// exists yet; the jobs come later, from the server itself.
func newServer(
	cfg *config.Config,
	db *sql.DB,
	storage fiber.Storage,
	logger *slog.Logger,
) (server, error) {
	srv := server{
		db:      db,
		storage: storage,
		cfg:     cfg,
		mailer:  nil,
		locks:   api.NewKeyedLock(),
		logger:  logger,
		catalog: nil,
		gateway: newGateway(cfg),
		hasher:  nil,
		jobs:    nil,
	}

	var err error

	if srv.mailer, err = newMailer(cfg); err != nil {
		logger.Error(
			"could not create the email sender",
			slog.Any("error", err),
		)

		return srv, err
	}

	if srv.catalog, err = countries.Load(); err != nil {
		logger.Error("could not load countries", slog.Any("error", err))

		return srv, err
	}

	if srv.hasher, err = auth.NewHasher(
		cfg.Auth.MaxConcurrentHashes,
	); err != nil {
		logger.Error(
			"could not create the password hasher",
			slog.Any("error", err),
		)

		return srv, err
	}

	if err := auth.CreateInitialAdmin(srv, logger); err != nil {
		logger.Error("could not create initial user", slog.Any("error", err))

		return srv, err
	}

	return srv, nil
}

func startJobs(srv server) (*jobs.Client, error) {
	jobsClient, err := jobs.New(srv)
	if err != nil {
		srv.logger.Error(
			"could not create the jobs client",
			slog.Any("error", err),
		)

		return nil, err
	}

	if err := jobsClient.Start(context.Background()); err != nil {
		srv.logger.Error(
			"could not start the jobs client",
			slog.Any("error", err),
		)

		return nil, err
	}

	return jobsClient, nil
}

func stopJobs(cfg *config.Config, jobsClient *jobs.Client) error {
	ctx, cancel := cfg.LgCtx(context.Background())
	defer cancel()

	return jobsClient.Stop(ctx)
}

// runMigrations applies the migrations to the SQLite file at path; it needs no
// config, so the migrate container gets no secrets.
func runMigrations(path string, logger *slog.Logger) error {
	applied, err := migrate.Up(context.Background(), path)
	if err != nil {
		logger.Error("could not apply the migrations", slog.Any("error", err))

		return err
	}

	logger.Info("database migrated", slog.Any("applied", applied))

	return nil
}

// newLogger writes JSON lines to stdout, each with the service group. River
// logs its warnings and errors through it too.
func newLogger(name, env string) *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, nil)).With(slog.Group(
		"service",
		slog.String("name", name),
		slog.String("env", env),
		slog.String("version", version),
	))
}

func newStorage(cfg *config.Config) *ristretto.Storage {
	return ristretto.New(ristretto.Config{
		NumCounters:      cacheNumCounters,
		MaxCost:          cfg.Service.CacheMaxBytes,
		BufferItems:      cacheBufferItems,
		DefaultCost:      cacheEntryCostByte,
		SkipWaitForWrite: false,
	})
}

func logDeferredError(logger *slog.Logger, fnErr func() error, msg string) {
	if err := fnErr(); err != nil {
		logger.Error(msg, slog.Any("error", err))
	}
}
