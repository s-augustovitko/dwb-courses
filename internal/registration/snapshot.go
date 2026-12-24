package registration

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"dwb-courses/internal/database"
)

// snapshotItems copies the chosen sessions, meals, donation and automatic
// discounts into the order.
func (s server) snapshotItems(
	ctx context.Context,
	q *database.Queries,
	reg registrationRef,
	donationCents int64,
) error {
	if err := snapshotPricedItems(ctx, q, reg.sub.ID, reg.order); err != nil {
		return err
	}

	if donationCents > 0 {
		err := s.addDonation(
			ctx,
			q,
			reg.form,
			database.CreateOrderDonationItemParams{
				ID: nil, OrderID: reg.order.id, AmountCents: donationCents,
			},
		)
		if err != nil {
			return err
		}
	}

	if err := addEligibleDiscounts(ctx, q, reg, nil); err != nil {
		return err
	}

	return capAutomaticDiscounts(ctx, q, reg.order.id)
}

// snapshotPricedItems copies the selected sessions and meals; a missing price
// in the currency is a bad request.
func snapshotPricedItems(
	ctx context.Context,
	q *database.Queries,
	submissionID []byte,
	order orderRef,
) error {
	sessions, err := q.CreateOrderSessionItemsFromSubmission(
		ctx,
		database.CreateOrderSessionItemsFromSubmissionParams{
			OrderID:      order.id,
			CurrencyCode: order.currency,
			SubmissionID: submissionID,
		},
	)
	if err != nil {
		return fmt.Errorf("snapshot sessions: %w", err)
	}

	meals, err := q.CreateOrderMealItemsFromSubmission(
		ctx,
		database.CreateOrderMealItemsFromSubmissionParams{
			OrderID:      order.id,
			CurrencyCode: order.currency,
			SubmissionID: submissionID,
		},
	)
	if err != nil {
		return fmt.Errorf("snapshot meals: %w", err)
	}

	sessionCount, mealCount, err := submissionItemCounts(ctx, q, submissionID)
	if err != nil {
		return err
	}

	if int64(len(sessions)) != sessionCount || int64(len(meals)) != mealCount {
		return errItemNotPriced
	}

	return nil
}

// addDonation stores the donation line; its ID is generated here.
func (s server) addDonation(
	ctx context.Context,
	q *database.Queries,
	form database.Form,
	line database.CreateOrderDonationItemParams,
) error {
	if form.DisableDonation ||
		line.AmountCents > s.Cfg().Registration.MaxDonationCents {
		return errDonation
	}

	id, err := uuid.NewV7()
	if err != nil {
		return fmt.Errorf("new donation id: %w", err)
	}

	line.ID = id[:]

	_, err = q.CreateOrderDonationItem(ctx, line)
	if err != nil {
		return fmt.Errorf("create donation line: %w", err)
	}

	return nil
}
