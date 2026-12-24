package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"dwb-courses/internal/database"
)

type withDB interface {
	DB() *sql.DB
}

func deferTxRollback(tx *sql.Tx, logger *slog.Logger) {
	err := tx.Rollback()
	if err != nil && !errors.Is(err, sql.ErrTxDone) {
		logger.Error("could not rollback transaction", slog.Any("error", err))
	}
}

// WithTx runs fn in a transaction, committed only when fn succeeds.
func WithTx(
	ctx context.Context,
	s withDB,
	logger *slog.Logger,
	fn func(q *database.Queries) error,
) error {
	return WithSQLTx(ctx, s, logger, func(tx *sql.Tx) error {
		return fn(database.New(tx))
	})
}

// WithSQLTx is WithTx for writes that also queue a job: fn gets the
// transaction itself, to insert the job in it.
func WithSQLTx(
	ctx context.Context,
	s withDB,
	logger *slog.Logger,
	fn func(tx *sql.Tx) error,
) error {
	tx, err := s.DB().BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer deferTxRollback(tx, logger)

	if err := fn(tx); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

const centsPerUnit = 100

// FormatCents formats cents as an amount in a currency ("12.50 PEN").
func FormatCents(cents int64, currencyCode string) string {
	return FormatAmount(cents) + " " + currencyCode
}

// FormatAmount formats cents as an amount with two decimals ("-12.50").
func FormatAmount(cents int64) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}

	return fmt.Sprintf(
		"%s%d.%02d",
		sign,
		cents/centsPerUnit,
		cents%centsPerUnit,
	)
}

// UUIDFromBytes reads a 16-byte database id.
func UUIDFromBytes(raw []byte) (uuid.UUID, error) {
	id, err := uuid.FromBytes(raw)
	if err != nil {
		return uuid.Nil, fmt.Errorf("parse uuid %x: %w", raw, err)
	}

	return id, nil
}

// UUIDString renders a 16-byte database id as a UUID string for responses
// and logs, or "" if invalid.
func UUIDString(raw []byte) string {
	id, err := uuid.FromBytes(raw)
	if err != nil {
		return ""
	}

	return id.String()
}

// CheckAffectedRows turns an :execrows result into an error: the SQL error, or
// sql.ErrNoRows when no row matched.
func CheckAffectedRows(rows int64, err error) error {
	if err != nil {
		return err
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}
