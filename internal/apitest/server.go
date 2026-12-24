package apitest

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

// Server is the api.Server handlers get in tests.
type Server struct {
	db      *sql.DB
	storage fiber.Storage
	cfg     *config.Config
	mailer  *mail.Mailer
	locks   *api.KeyedLock
	catalog *countries.Catalog
	gateway payments.Gateway
	jobs    api.Jobs
	hasher  api.PasswordHasher
}

// DB returns the test database.
func (s Server) DB() *sql.DB { return s.db }

// Storage returns the in-memory session storage.
func (s Server) Storage() fiber.Storage { return s.storage }

// Cfg returns the test config; change it before the first request.
func (s Server) Cfg() *config.Config { return s.cfg }

// Mailer returns the mailer that sends through the fake sender.
func (s Server) Mailer() *mail.Mailer { return s.mailer }

// SessionLocks returns the per-session-token lock.
func (s Server) SessionLocks() *api.KeyedLock { return s.locks }

// Catalog returns the embedded country catalog.
func (s Server) Catalog() *countries.Catalog { return s.catalog }

// Gateway returns the gateway given to WithGateway, or nil.
func (s Server) Gateway() payments.Gateway { return s.gateway }

// Jobs returns the jobs given to WithJobs, or nil.
func (s Server) Jobs() api.Jobs { return s.jobs }

// Hasher returns the hasher given to WithHasher, or nil.
func (s Server) Hasher() api.PasswordHasher { return s.hasher }

// Logger returns a logger that discards everything.
func (s Server) Logger(_ fiber.Ctx) *slog.Logger { return s.BaseLogger() }

// BaseLogger returns a logger that discards everything.
func (s Server) BaseLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

// Option changes the Server before New mounts the routes.
type Option func(*Server)

// WithConfig changes the test config before the routes read it.
func WithConfig(configure func(*config.Config)) Option {
	return func(s *Server) { configure(s.cfg) }
}

// WithGateway sets the payment gateway, usually a fake.
func WithGateway(gateway payments.Gateway) Option {
	return func(s *Server) { s.gateway = gateway }
}

// WithJobs sets the jobs queue, usually a fake.
func WithJobs(jobs api.Jobs) Option {
	return func(s *Server) { s.jobs = jobs }
}

// WithStorage replaces the session storage with wrap(storage), usually a fake
// that fails on demand.
func WithStorage(wrap func(fiber.Storage) fiber.Storage) Option {
	return func(s *Server) { s.storage = wrap(s.storage) }
}

// WithHasher sets the password hasher.
func WithHasher(hasher api.PasswordHasher) Option {
	return func(s *Server) { s.hasher = hasher }
}
