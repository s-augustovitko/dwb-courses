package api

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"dwb-courses/internal/config"
	"dwb-courses/internal/countries"
	"dwb-courses/internal/mail"
	"dwb-courses/internal/payments"
)

// AdminPath is where the SPA serves the staff app.
const AdminPath = "/admin"

// Server exposes the shared dependencies used by route handlers.
type Server interface {
	DB() *sql.DB
	Storage() fiber.Storage
	Cfg() *config.Config
	Mailer() *mail.Mailer
	SessionLocks() *KeyedLock
	Catalog() *countries.Catalog
	Gateway() payments.Gateway
	Jobs() Jobs
	Hasher() PasswordHasher

	Logger(c fiber.Ctx) *slog.Logger
}

// MailDeps exposes the dependencies for emails.
type MailDeps interface {
	Cfg() *config.Config
	Mailer() *mail.Mailer
}

// ConfirmationKind says which confirmation email a registrant gets.
type ConfirmationKind string

// Jobs queues background work in the transaction of the write that caused
// it; internal/jobs implements it.
type Jobs interface {
	InsertConfirmationTx(
		ctx context.Context,
		tx *sql.Tx,
		orderID uuid.UUID,
		kind ConfirmationKind,
	) error
}

// PasswordHasher hashes and checks passwords; auth.Hasher implements it.
type PasswordHasher interface {
	Hash(ctx context.Context, password string) (string, error)
	Compare(ctx context.Context, hash, pass string) (bool, error)
	// CompareDummy takes as long and fails as Compare, for unknown users.
	CompareDummy(ctx context.Context, pass string) error
}
