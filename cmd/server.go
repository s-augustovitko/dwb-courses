package main

import (
	"database/sql"
	"log/slog"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/config"
	"dwb-courses/internal/countries"
	"dwb-courses/internal/mail"
	"dwb-courses/internal/payments"
)

// server implements api.Server and jobs.Deps; startJobs sets jobs once the
// River client, which needs the server itself, exists.
type server struct {
	db      *sql.DB
	storage fiber.Storage
	cfg     *config.Config
	mailer  *mail.Mailer
	locks   *api.KeyedLock
	logger  *slog.Logger
	catalog *countries.Catalog
	gateway payments.Gateway
	hasher  api.PasswordHasher
	jobs    api.Jobs
}

func (s server) DB() *sql.DB {
	return s.db
}

func (s server) Storage() fiber.Storage {
	return s.storage
}

func (s server) Cfg() *config.Config {
	return s.cfg
}

func (s server) Mailer() *mail.Mailer {
	return s.mailer
}

func (s server) SessionLocks() *api.KeyedLock {
	return s.locks
}

func (s server) Catalog() *countries.Catalog {
	return s.catalog
}

func (s server) Gateway() payments.Gateway {
	return s.gateway
}

func (s server) Hasher() api.PasswordHasher {
	return s.hasher
}

func (s server) Jobs() api.Jobs {
	return s.jobs
}

func (s server) Logger(c fiber.Ctx) *slog.Logger {
	return api.Logger(c, s.logger)
}

func (s server) BaseLogger() *slog.Logger {
	return s.logger
}

// Ready reports whether the database is reachable.
func (s server) Ready(c fiber.Ctx) bool {
	ctx, cancel := s.Cfg().SmCtx(c)
	defer cancel()

	return s.db.PingContext(ctx) == nil
}
