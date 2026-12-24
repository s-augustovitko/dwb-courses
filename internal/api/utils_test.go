package api_test

import (
	"database/sql"
	"errors"
	"log/slog"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
	"dwb-courses/internal/dbtest"
)

type testDB struct {
	db *sql.DB
}

func (d testDB) DB() *sql.DB { return d.db }

var errRollback = errors.New("roll back")

const pen = "PEN"

func TestWithSQLTxCommitsOnlyWhenFnSucceeds(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		fnErr     error
		wantCount int
	}{
		{"fn succeeds", nil, 1},
		{"fn fails", errRollback, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := dbtest.Open(t)
			logger := slog.New(slog.DiscardHandler)

			err := api.WithSQLTx(
				t.Context(),
				testDB{db: db},
				logger,
				func(tx *sql.Tx) error {
					if _, err := tx.ExecContext(
						t.Context(),
						"INSERT INTO currencies (code, display_name) "+
							"VALUES ('EUR', 'Euros')",
					); err != nil {
						return err
					}

					return tt.fnErr
				},
			)
			if !errors.Is(err, tt.fnErr) {
				t.Fatalf("WithSQLTx() error = %v, want %v", err, tt.fnErr)
			}

			var count int
			if err := db.QueryRowContext(
				t.Context(),
				"SELECT COUNT(*) FROM currencies WHERE code = 'EUR'",
			).Scan(&count); err != nil {
				t.Fatalf("count currencies: %v", err)
			}

			if count != tt.wantCount {
				t.Errorf("EUR rows = %d, want %d", count, tt.wantCount)
			}
		})
	}
}

func TestWithTxRollsBackEveryQueryWhenFnFails(t *testing.T) {
	t.Parallel()

	db := dbtest.Open(t)
	logger := slog.New(slog.DiscardHandler)

	err := api.WithTx(
		t.Context(),
		testDB{db: db},
		logger,
		func(q *database.Queries) error {
			if err := q.ClearDefaultCurrency(t.Context()); err != nil {
				return err
			}

			return errRollback
		},
	)
	if !errors.Is(err, errRollback) {
		t.Fatalf("WithTx() error = %v, want %v", err, errRollback)
	}

	if _, err := database.New(db).
		GetCurrencyByCode(t.Context(), pen); err != nil {
		t.Fatalf("GetCurrencyByCode(PEN) error = %v", err)
	}

	var defaults int
	if err := db.QueryRowContext(
		t.Context(),
		"SELECT COUNT(*) FROM currencies WHERE is_default",
	).Scan(&defaults); err != nil {
		t.Fatalf("count defaults: %v", err)
	}

	if defaults != 1 {
		t.Errorf("default currencies after rollback = %d, want 1", defaults)
	}
}

func TestFormatCents(t *testing.T) {
	t.Parallel()

	tests := []struct {
		cents int64
		code  string
		want  string
	}{
		{0, pen, "0.00 PEN"},
		{5, pen, "0.05 PEN"},
		{100, "USD", "1.00 USD"},
		{123456, pen, "1234.56 PEN"},
		{-5050, pen, "-50.50 PEN"},
		{-1, "USD", "-0.01 USD"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()

			if got := api.FormatCents(tt.cents, tt.code); got != tt.want {
				t.Errorf(
					"FormatCents(%d, %q) = %q, want %q",
					tt.cents,
					tt.code,
					got,
					tt.want,
				)
			}
		})
	}
}

func TestFormatAmount(t *testing.T) {
	t.Parallel()

	tests := []struct {
		cents int64
		want  string
	}{
		{0, "0.00"},
		{5, "0.05"},
		{123456, "1234.56"},
		{-5050, "-50.50"},
		{-1, "-0.01"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()

			if got := api.FormatAmount(tt.cents); got != tt.want {
				t.Errorf(
					"FormatAmount(%d) = %q, want %q",
					tt.cents,
					got,
					tt.want,
				)
			}
		})
	}
}

func TestUUIDFromBytes(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())

	tests := []struct {
		name    string
		raw     []byte
		wantID  uuid.UUID
		wantErr bool
	}{
		{"valid id", id[:], id, false},
		{"too short", id[:15], uuid.Nil, true},
		{"too long", append(id[:], 0), uuid.Nil, true},
		{"no bytes", nil, uuid.Nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := api.UUIDFromBytes(tt.raw)
			if got != tt.wantID || (err != nil) != tt.wantErr {
				t.Errorf(
					"UUIDFromBytes(%x) = %s, %v; want %s, error %t",
					tt.raw,
					got,
					err,
					tt.wantID,
					tt.wantErr,
				)
			}
		})
	}
}

func TestUUIDString(t *testing.T) {
	t.Parallel()

	id := uuid.Must(uuid.NewV7())

	tests := []struct {
		name string
		raw  []byte
		want string
	}{
		{"valid id", id[:], id.String()},
		{"too short", id[:15], ""},
		{"no bytes", nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := api.UUIDString(tt.raw); got != tt.want {
				t.Errorf("UUIDString(%x) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestCheckAffectedRows(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		rows int64
		err  error
		want error
	}{
		{"one row", 1, nil, nil},
		{"several rows", 3, nil, nil},
		{"no row", 0, nil, sql.ErrNoRows},
		{"query error", 0, errRollback, errRollback},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := api.CheckAffectedRows(
				tt.rows,
				tt.err,
			); !errors.Is(
				got,
				tt.want,
			) {
				t.Errorf(
					"CheckAffectedRows(%d, %v) = %v, want %v",
					tt.rows,
					tt.err,
					got,
					tt.want,
				)
			}
		})
	}
}
