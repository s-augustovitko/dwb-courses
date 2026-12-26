package registration

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
)

// repriceBeforeConfirm commits what cleanDraft changed and returns it; without
// changes it rolls back, so the draft isn't kept alive.
func (s server) repriceBeforeConfirm(
	ctx context.Context,
	logger *slog.Logger,
	token string,
) error {
	var outcome error

	err := api.WithTx(ctx, s, logger, func(q *database.Queries) error {
		err := s.cleanDraft(ctx, q, token)
		if errors.Is(err, ErrSelectionChanged) ||
			errors.Is(err, ErrCartChanged) {
			outcome = err

			return nil
		}

		return err
	})
	if err != nil && !errors.Is(err, errRepriceUnchanged) {
		return err
	}

	return outcome
}

// cleanDraft saves the draft rebuilt from what the form still offers at
// today's prices and returns what changed, or errRepriceUnchanged.
func (s server) cleanDraft(
	ctx context.Context,
	q *database.Queries,
	token string,
) error {
	row, err := orderByToken(ctx, q, token)
	if err != nil {
		return err
	}

	if s.requireDraft(row.Status, row.PaymentPendingAt) != nil {
		return errRepriceUnchanged
	}

	stored, err := storedSelection(ctx, q, row)
	if err != nil {
		return err
	}

	offered, err := s.offeredSelection(ctx, q, row, stored)
	if err != nil {
		return err
	}

	cart, err := s.rebuildDraft(ctx, q, row, offered)
	if err != nil {
		return err
	}

	// Read back: the form may have included items the draft didn't hold.
	rebuilt, err := storedSelection(ctx, q, row)
	if err != nil {
		return err
	}

	switch {
	case !sameSelection(stored, rebuilt):
		return ErrSelectionChanged
	case cart.TotalCents != row.TotalAmountCents:
		return ErrCartChanged
	default:
		return errRepriceUnchanged
	}
}

// offeredSelection is sel without the sessions and meals the form no longer
// offers, and its donation lowered to what the form allows.
func (s server) offeredSelection(
	ctx context.Context,
	q *database.Queries,
	row database.GetOrderByIdRow,
	sel SelectionFields,
) (SelectionFields, error) {
	sub, form, err := loadSubmissionAndVisibleForm(ctx, q, row)
	if err != nil {
		return SelectionFields{}, err
	}

	order := orderRef{id: row.ID, currency: row.CurrencyCode}

	sessions, err := keepActive(
		ctx,
		sessionKind(q, form, sub, order),
		sel.SessionIDs,
	)
	if err != nil {
		return SelectionFields{}, err
	}

	meals, err := keepActive(ctx, mealKind(q, form, sub, order), sel.MealIDs)
	if err != nil {
		return SelectionFields{}, err
	}

	sel.SessionIDs, sel.MealIDs = sessions, meals

	sel.DonationCents = min(
		sel.DonationCents,
		s.Cfg().Registration.MaxDonationCents,
	)
	if form.DisableDonation {
		sel.DonationCents = 0
	}

	return sel, nil
}

func keepActive(
	ctx context.Context, kind itemKind, ids []uuid.UUID,
) ([]uuid.UUID, error) {
	active, err := kind.active(ctx)
	if err != nil {
		return nil, err
	}

	kept := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if active[id] {
			kept = append(kept, id)
		}
	}

	return kept, nil
}

func sameSelection(a, b SelectionFields) bool {
	return slices.Equal(a.SessionIDs, b.SessionIDs) &&
		slices.Equal(a.MealIDs, b.MealIDs) &&
		a.DonationCents == b.DonationCents
}

// storedSelection is the selection the draft holds: its items, currency,
// donation and dietary preference.
func storedSelection(
	ctx context.Context,
	q *database.Queries,
	row database.GetOrderByIdRow,
) (SelectionFields, error) {
	sub, err := loadSubmission(ctx, q, row)
	if err != nil {
		return SelectionFields{}, err
	}

	sessions, err := q.ListSubmissionSessionIds(ctx, sub.ID)
	if err != nil {
		return SelectionFields{}, fmt.Errorf(
			"list submission sessions: %w",
			err,
		)
	}

	meals, err := q.ListSubmissionMealIds(ctx, sub.ID)
	if err != nil {
		return SelectionFields{}, fmt.Errorf("list submission meals: %w", err)
	}

	donation, err := q.GetOrderDonationItem(ctx, row.ID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return SelectionFields{}, fmt.Errorf("load order donation: %w", err)
	}

	sel := SelectionFields{
		CurrencyCode:      row.CurrencyCode,
		SessionIDs:        make([]uuid.UUID, 0, len(sessions)),
		MealIDs:           make([]uuid.UUID, 0, len(meals)),
		DonationCents:     donation.AmountCents,
		DietaryPreference: sub.DietaryPreference.String,
	}

	for _, raw := range sessions {
		id, err := api.UUIDFromBytes(raw)
		if err != nil {
			return SelectionFields{}, fmt.Errorf("read session id: %w", err)
		}

		sel.SessionIDs = append(sel.SessionIDs, id)
	}

	for _, raw := range meals {
		id, err := api.UUIDFromBytes(raw)
		if err != nil {
			return SelectionFields{}, fmt.Errorf("read meal id: %w", err)
		}

		sel.MealIDs = append(sel.MealIDs, id)
	}

	return sel, nil
}
