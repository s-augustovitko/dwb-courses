package registration

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
)

// heldKey is the lock on the registration holding a document key; orderID is
// nil when nothing holds it.
type heldKey struct {
	key     database.GetRegistrationByKeyParams
	orderID []byte
	unlock  func()
}

func (h heldKey) release() {
	if h.unlock != nil {
		h.unlock()
	}
}

// lockKeyHolder locks the order holding the key while this request replaces
// it; outside the transaction, so waiting never holds the DB write lock.
func (s server) lockKeyHolder(
	ctx context.Context,
	q *database.Queries,
	key database.GetRegistrationByKeyParams,
) (heldKey, error) {
	holder, found, err := findRegistration(ctx, q, key)
	if err != nil {
		return heldKey{}, err
	}

	if !found {
		return heldKey{key: key, orderID: nil, unlock: nil}, nil
	}

	return heldKey{
		key:     key,
		orderID: holder.OrderID,
		unlock:  s.locks.Lock(api.UUIDString(holder.OrderID)),
	}, nil
}

// draftHoldingKey rechecks under the lock that the key holder is still the
// locked order and a replaceable draft; otherwise the key is taken.
func (s server) draftHoldingKey(
	ctx context.Context,
	q *database.Queries,
	held heldKey,
) (database.GetRegistrationByKeyRow, bool, error) {
	holder, found, err := findRegistration(ctx, q, held.key)
	if err != nil || !found {
		return holder, false, err
	}

	isLockedOrder := bytes.Equal(holder.OrderID, held.orderID)
	isDraft := s.requireDraft(holder.Status, holder.PaymentPendingAt) == nil

	if !isLockedOrder || !isDraft {
		return holder, false, ErrKeyTaken
	}

	return holder, true, nil
}

type replacementCheck func(draft database.GetRegistrationByKeyRow) error

// sameEmail lets only the email that created a draft replace it.
func sameEmail(email string) replacementCheck {
	return func(draft database.GetRegistrationByKeyRow) error {
		if draft.Email != email {
			return ErrDraftOtherEmail
		}

		return nil
	}
}

func anyEmail(database.GetRegistrationByKeyRow) error {
	return nil
}

// replaceDraft deletes the draft holding the key, if there is one and the check
// allows it, so a new registration can take its place.
func (s server) replaceDraft(
	ctx context.Context,
	q *database.Queries,
	held heldKey,
	mayReplace replacementCheck,
) error {
	draft, found, err := s.draftHoldingKey(ctx, q, held)
	if err != nil || !found {
		return err
	}

	if err := mayReplace(draft); err != nil {
		return err
	}

	return deleteRegistration(ctx, q, draft.OrderID, draft.SubmissionID)
}

func findRegistration(
	ctx context.Context,
	q *database.Queries,
	key database.GetRegistrationByKeyParams,
) (database.GetRegistrationByKeyRow, bool, error) {
	var none database.GetRegistrationByKeyRow

	holder, err := q.GetRegistrationByKey(ctx, key)
	if errors.Is(err, sql.ErrNoRows) {
		return none, false, nil
	}

	if err != nil {
		return none, false, fmt.Errorf("find registration by key: %w", err)
	}

	return holder, true, nil
}
