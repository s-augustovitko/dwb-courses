package registration

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strconv"

	"dwb-courses/internal/database"
)

// deriveToken returns an order's public bearer token at a version; only the
// version is stored, so jobs can rebuild the token for their links.
func deriveToken(key, orderID []byte, version int64) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("registration-token:"))
	mac.Write(orderID)
	mac.Write([]byte(":" + strconv.FormatInt(version, 10)))

	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}

// CurrentToken returns the order's public token, or "" without a public page;
// a legacy random token is replaced by a derived one.
func CurrentToken(
	ctx context.Context,
	q *database.Queries,
	key, orderID []byte,
) (string, error) {
	return orderToken(ctx, q, tokenRef{key: key, orderID: orderID}, false)
}

// IssueToken is CurrentToken, but gives an order without a public page one,
// unless it is cancelled (ErrOrderCancelled).
func IssueToken(
	ctx context.Context,
	q *database.Queries,
	key, orderID []byte,
) (string, error) {
	return orderToken(ctx, q, tokenRef{key: key, orderID: orderID}, true)
}

// tokenRef is an order and the key its tokens are derived with.
type tokenRef struct {
	key     []byte
	orderID []byte
}

func orderToken(
	ctx context.Context,
	q *database.Queries,
	ref tokenRef,
	issue bool,
) (string, error) {
	key, orderID := ref.key, ref.orderID

	row, err := q.GetOrderToken(ctx, orderID)
	if err != nil {
		return "", fmt.Errorf("load order token: %w", err)
	}

	if !row.AccessTokenHash.Valid && !issue {
		return "", nil
	}

	if !row.AccessTokenHash.Valid && row.Status == statusCancelled {
		return "", ErrOrderCancelled
	}

	token := deriveToken(key, orderID, row.TokenVersion)
	if row.AccessTokenHash.String == hashToken(token) {
		return token, nil
	}

	return nextToken(ctx, q, ref, row.TokenVersion)
}

// nextToken moves the order to the token of the next version; a cleared or
// random token never comes back.
func nextToken(
	ctx context.Context,
	q *database.Queries,
	ref tokenRef,
	version int64,
) (string, error) {
	key, orderID := ref.key, ref.orderID

	token := deriveToken(key, orderID, version+1)

	updated, err := q.SetOrderTokenVersion(
		ctx,
		database.SetOrderTokenVersionParams{
			NewVersion: version + 1,
			AccessTokenHash: sql.NullString{
				String: hashToken(token),
				Valid:  true,
			},
			ID:         orderID,
			OldVersion: version,
		},
	)
	if err != nil {
		return "", fmt.Errorf("store order token: %w", err)
	}

	if updated == 0 {
		return "", errTokenMoved
	}

	return token, nil
}
