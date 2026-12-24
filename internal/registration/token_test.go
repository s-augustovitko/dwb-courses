package registration_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/database"
	"dwb-courses/internal/dbtest"
	"dwb-courses/internal/registration"
)

func TestDeriveTokenIsAStableURLSafeToken(t *testing.T) {
	t.Parallel()

	orderA := uuid.MustParse("0193f0c2-7d1e-7000-8000-000000000001")
	orderB := uuid.MustParse("0193f0c2-7d1e-7000-8000-000000000002")
	otherKey := bytes.Repeat([]byte{7}, 32)

	base := registration.DeriveToken(testTokenKey, orderA[:], 0)

	tests := []struct {
		name     string
		key      []byte
		orderID  uuid.UUID
		version  int64
		wantSame bool
	}{
		{"same inputs", testTokenKey, orderA, 0, true},
		{"next version", testTokenKey, orderA, 1, false},
		{"other order", testTokenKey, orderB, 0, false},
		{"other key", otherKey, orderA, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := registration.DeriveToken(tt.key, tt.orderID[:], tt.version)

			raw, err := base64.RawURLEncoding.DecodeString(got)
			if len(got) != 43 || err != nil || len(raw) != 32 {
				t.Errorf(
					"DeriveToken(%s, %d) = %q, want 43 base64url chars",
					tt.orderID,
					tt.version,
					got,
				)
			}

			if (got == base) != tt.wantSame {
				t.Errorf(
					"DeriveToken(%s, %d) = %q; same as base %q: %t, want %t",
					tt.orderID,
					tt.version,
					got,
					base,
					got == base,
					tt.wantSame,
				)
			}
		})
	}
}

type tokenFunc func(
	ctx context.Context,
	q *database.Queries,
	key, orderID []byte,
) (string, error)

func derivedHash(orderID []byte) sql.NullString {
	return sql.NullString{
		String: registration.HashToken(
			registration.DeriveToken(testTokenKey, orderID, 0),
		),
		Valid: true,
	}
}

// randomHash is a token hash from before derived tokens; unique per order
// because the hash column is.
func randomHash(orderID []byte) sql.NullString {
	return sql.NullString{
		String: registration.HashToken("random-" + string(orderID)),
		Valid:  true,
	}
}

func noHash([]byte) sql.NullString {
	return sql.NullString{String: "", Valid: false}
}

func TestOrderTokenReturnsTheStoredDerivedToken(t *testing.T) {
	t.Parallel()

	db := dbtest.Open(t)
	q := database.New(db)

	tests := []struct {
		name        string
		token       tokenFunc
		storedHash  func(orderID []byte) sql.NullString
		wantVersion int64
	}{
		{"current derived token", registration.CurrentToken, derivedHash, 0},
		{
			"current token replaces a random token",
			registration.CurrentToken,
			randomHash,
			1,
		},
		{"issued derived token", registration.IssueToken, derivedHash, 0},
		{
			"issued token replaces a random token",
			registration.IssueToken,
			randomHash,
			1,
		},
		{
			"issued token for an order without page",
			registration.IssueToken,
			noHash,
			1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			id := uuid.New()
			orderID := insertOrderWithID(t, db, id, tt.storedHash(id[:]))

			got, err := tt.token(t.Context(), q, testTokenKey, orderID)
			if err != nil {
				t.Fatalf("token error = %v", err)
			}

			row, err := q.GetOrderToken(t.Context(), orderID)
			if err != nil {
				t.Fatalf("GetOrderToken() error = %v", err)
			}

			want := registration.DeriveToken(
				testTokenKey,
				orderID,
				tt.wantVersion,
			)
			if got != want || row.TokenVersion != tt.wantVersion ||
				row.AccessTokenHash.String != registration.HashToken(want) {
				t.Errorf(
					"token = %q, version %d, hash %q; want %q, %d, its hash",
					got,
					row.TokenVersion,
					row.AccessTokenHash.String,
					want,
					tt.wantVersion,
				)
			}
		})
	}
}

func TestCurrentTokenLeavesAnOrderWithoutPublicPage(t *testing.T) {
	t.Parallel()

	db := dbtest.Open(t)
	q := database.New(db)
	id := uuid.New()
	orderID := insertOrderWithID(t, db, id, noHash(id[:]))

	got, err := registration.CurrentToken(t.Context(), q, testTokenKey, orderID)
	if err != nil {
		t.Fatalf("CurrentToken() error = %v", err)
	}

	row, err := q.GetOrderToken(t.Context(), orderID)
	if err != nil {
		t.Fatalf("GetOrderToken() error = %v", err)
	}

	if got != "" || row.AccessTokenHash.Valid || row.TokenVersion != 0 {
		t.Errorf(
			"CurrentToken() = %q, hash %v, version %d; want no token, no hash, 0",
			got,
			row.AccessTokenHash,
			row.TokenVersion,
		)
	}
}

func TestCurrentTokenRejectsAMissingOrder(t *testing.T) {
	t.Parallel()

	db := dbtest.Open(t)
	missing := uuid.New()

	_, err := registration.CurrentToken(
		t.Context(),
		database.New(db),
		testTokenKey,
		missing[:],
	)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("CurrentToken(missing) error = %v, want sql.ErrNoRows", err)
	}
}

func TestIssueTokenLeavesACancelledOrderWithoutPublicPage(t *testing.T) {
	t.Parallel()

	db := dbtest.Open(t)
	q := database.New(db)
	id := uuid.New()
	orderID := insertOrderWithID(t, db, id, noHash(id[:]))

	_, err := db.ExecContext(
		t.Context(),
		"UPDATE orders SET status = 'CANCELLED' WHERE id = ?",
		orderID,
	)
	if err != nil {
		t.Fatalf("cancel order: %v", err)
	}

	_, err = registration.IssueToken(t.Context(), q, testTokenKey, orderID)

	row, loadErr := q.GetOrderToken(t.Context(), orderID)
	if loadErr != nil {
		t.Fatalf("GetOrderToken() error = %v", loadErr)
	}

	if !errors.Is(err, registration.ErrOrderCancelled) ||
		row.AccessTokenHash.Valid {
		t.Errorf(
			"IssueToken(cancelled) error = %v, hash %v; "+
				"want ErrOrderCancelled, no hash",
			err,
			row.AccessTokenHash,
		)
	}
}

func TestSetOrderTokenVersionLeavesACancelledOrder(t *testing.T) {
	t.Parallel()

	db := dbtest.Open(t)
	q := database.New(db)
	id := uuid.New()
	orderID := insertOrderWithID(t, db, id, noHash(id[:]))

	_, err := db.ExecContext(
		t.Context(),
		"UPDATE orders SET status = 'CANCELLED' WHERE id = ?",
		orderID,
	)
	if err != nil {
		t.Fatalf("cancel order: %v", err)
	}

	updated, err := q.SetOrderTokenVersion(
		t.Context(),
		database.SetOrderTokenVersionParams{
			NewVersion:      1,
			AccessTokenHash: sql.NullString{String: "hash", Valid: true},
			ID:              orderID,
			OldVersion:      0,
		},
	)
	if err != nil || updated != 0 {
		t.Errorf(
			"SetOrderTokenVersion(cancelled) = %d, %v; want 0 rows, nil",
			updated,
			err,
		)
	}
}
