package registration

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"dwb-courses/internal/database"
)

const (
	audienceLocal     = "LOCAL"
	audienceForeigner = "FOREIGNER"
)

// SelectionFields is the order's currency, items, donation and dietary
// preference.
type SelectionFields struct {
	CurrencyCode      string      `json:"currencyCode"      validate:"required,iso4217"`
	SessionIDs        []uuid.UUID `json:"sessionIds"        validate:"unique,max=100,dive,required"`
	MealIDs           []uuid.UUID `json:"mealIds"           validate:"unique,max=100,dive,required"`
	DonationCents     int64       `json:"donationCents"     validate:"min=0,max=100000000"`
	DietaryPreference string      `json:"dietaryPreference" validate:"omitempty,oneof=REGULAR VEGETARIAN"`
}

type orderRef struct {
	id       []byte
	currency string
}

// registrationRef is the form, submission and order of one registration.
type registrationRef struct {
	form  database.Form
	sub   database.Submission
	order orderRef
}

// checkAudience enforces LOCAL = default currency, FOREIGNER = another currency
// of the form.
func checkAudience(
	audience, currencyCode string,
	formCurrencies []database.ListActiveFormCurrenciesRow,
) error {
	for _, option := range formCurrencies {
		if option.Code == currencyCode &&
			option.IsDefault == (audience == audienceLocal) {
			return nil
		}
	}

	return errAudience
}

// applySelection replaces the submission's sessions, meals and the order's
// items with the validated selection.
func (s server) applySelection(
	ctx context.Context,
	q *database.Queries,
	reg registrationRef,
	sel SelectionFields,
) error {
	form, sub, order := reg.form, reg.sub, reg.order

	if err := clearSelection(ctx, q, sub.ID, order.id); err != nil {
		return err
	}

	sessions := sessionKind(q, form, sub, order)
	if err := linkSelection(ctx, sessions, sel.SessionIDs); err != nil {
		return err
	}

	meals := mealKind(q, form, sub, order)
	if err := linkSelection(ctx, meals, sel.MealIDs); err != nil {
		return err
	}

	if err := storeDietary(ctx, q, sub.ID, sel.DietaryPreference); err != nil {
		return err
	}

	if err := requireSession(ctx, q, sub.ID); err != nil {
		return err
	}

	return s.snapshotItems(ctx, q, reg, sel.DonationCents)
}

func clearSelection(
	ctx context.Context,
	q *database.Queries,
	submissionID, orderID []byte,
) error {
	if err := errors.Join(
		q.ClearSubmissionSessions(ctx, submissionID),
		q.ClearSubmissionMeals(ctx, submissionID),
		q.ClearOrderSessionItems(ctx, orderID),
		q.ClearOrderMealItems(ctx, orderID),
		q.ClearOrderDiscountItems(ctx, orderID),
		q.ClearOrderDonationItem(ctx, orderID),
	); err != nil {
		return fmt.Errorf("clear selection: %w", err)
	}

	return nil
}

// linkSelection links the requested active items of the form to the
// submission, or every active item with a price when the registrant can't
// choose.
func linkSelection(
	ctx context.Context, kind itemKind, ids []uuid.UUID,
) error {
	if kind.selectAll {
		if err := kind.linkAll(ctx); err != nil {
			return fmt.Errorf("link every active item: %w", err)
		}

		return nil
	}

	active, err := kind.active(ctx)
	if err != nil {
		return err
	}

	for _, id := range ids {
		if !active[id] {
			return errItemNotOffered
		}

		if err := kind.link(ctx, id); err != nil {
			return fmt.Errorf("link item %s: %w", id, err)
		}
	}

	return nil
}

func submissionItemCounts(
	ctx context.Context,
	q *database.Queries,
	submissionID []byte,
) (int64, int64, error) {
	sessions, err := q.CountSubmissionSessions(ctx, submissionID)
	if err != nil {
		return 0, 0, fmt.Errorf("count submission sessions: %w", err)
	}

	meals, err := q.CountSubmissionMeals(ctx, submissionID)
	if err != nil {
		return 0, 0, fmt.Errorf("count submission meals: %w", err)
	}

	return sessions, meals, nil
}

// requireSession rejects a draft without sessions, also when the form links
// them all but has none active with a price.
func requireSession(
	ctx context.Context,
	q *database.Queries,
	submissionID []byte,
) error {
	sessions, _, err := submissionItemCounts(ctx, q, submissionID)
	if err != nil {
		return err
	}

	if sessions == 0 {
		return errNoSession
	}

	return nil
}

// requireItems rejects an order without items; one with only meals is valid
// because staff can take the sessions out.
func requireItems(
	ctx context.Context,
	q *database.Queries,
	submissionID []byte,
) error {
	sessions, meals, err := submissionItemCounts(ctx, q, submissionID)
	if err != nil {
		return err
	}

	if sessions+meals == 0 {
		return errNoItems
	}

	return nil
}

// storeDietary requires a preference while meals are selected and clears it
// otherwise.
func storeDietary(
	ctx context.Context,
	q *database.Queries,
	submissionID []byte,
	preference string,
) error {
	_, meals, err := submissionItemCounts(ctx, q, submissionID)
	if err != nil {
		return err
	}

	if meals > 0 && preference == "" {
		return errDietaryRequired
	}

	err = q.SetSubmissionDietaryPreference(
		ctx,
		database.SetSubmissionDietaryPreferenceParams{
			DietaryPreference: sql.NullString{
				String: preference,
				Valid:  meals > 0,
			},
			ID: submissionID,
		},
	)
	if err != nil {
		return fmt.Errorf("store dietary preference: %w", err)
	}

	return nil
}
