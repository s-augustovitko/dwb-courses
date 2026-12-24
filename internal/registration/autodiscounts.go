package registration

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"dwb-courses/internal/database"
	"dwb-courses/internal/discount"
)

func isAutomatic(discountType string) bool {
	return discount.Type(discountType) != discount.TypeOther
}

func isMealsIncluded(discountType string) bool {
	return discount.Type(discountType) == discount.TypeMealsIncluded
}

type qualification struct {
	allSessions bool
	hasMeals    bool
}

func (q qualification) allowsDiscountType(discountType string) bool {
	return q.allSessions &&
		(!isMealsIncluded(discountType) || q.hasMeals)
}

// syncAutomaticDiscounts keeps automatic lines while every session stays
// selected (an early bird survives edits) and adds newly eligible ones.
func syncAutomaticDiscounts(
	ctx context.Context,
	q *database.Queries,
	reg registrationRef,
) error {
	form, sub, order := reg.form, reg.sub, reg.order

	lines, err := q.ListOrderDiscountLines(ctx, order.id)
	if err != nil {
		return fmt.Errorf("list discount lines: %w", err)
	}

	qualifies, err := selectionQualifies(ctx, q, form, sub.ID)
	if err != nil {
		return err
	}

	// Keyed by the raw discount id.
	kept := make(map[string]bool, len(lines))

	for _, line := range lines {
		if !isAutomatic(line.DiscountType) {
			continue
		}

		if !qualifies.allowsDiscountType(line.DiscountType) {
			if err := q.DeleteOrderDiscountItem(ctx, line.ID); err != nil {
				return fmt.Errorf("delete discount line: %w", err)
			}

			continue
		}

		kept[string(line.DiscountID)] = true

		if err := refreshMealsIncluded(ctx, q, order.id, line); err != nil {
			return err
		}
	}

	if err := addEligibleDiscounts(ctx, q, reg, kept); err != nil {
		return err
	}

	if err := capAutomaticDiscounts(ctx, q, order.id); err != nil {
		return err
	}

	return requireDiscountsWithinItems(ctx, q, order.id)
}

// refreshMealsIncluded sets a kept MEALS_INCLUDED line to the meals' total.
func refreshMealsIncluded(
	ctx context.Context,
	q *database.Queries,
	orderID []byte,
	line database.ListOrderDiscountLinesRow,
) error {
	if !isMealsIncluded(line.DiscountType) {
		return nil
	}

	mealsTotal, err := mealSnapshotsTotal(ctx, q, orderID)
	if err != nil {
		return err
	}

	return setDiscountAmount(ctx, q, line, mealsTotal)
}

func setDiscountAmount(
	ctx context.Context,
	q *database.Queries,
	line database.ListOrderDiscountLinesRow,
	amount int64,
) error {
	if amount == line.AmountCents {
		return nil
	}

	_, err := q.UpdateOrderDiscountItem(
		ctx,
		database.UpdateOrderDiscountItemParams{
			NameSnapshot: line.NameSnapshot, AmountCents: amount, ID: line.ID,
		},
	)
	if err != nil {
		return fmt.Errorf("update discount line: %w", err)
	}

	return nil
}

func selectionQualifies(
	ctx context.Context,
	q *database.Queries,
	form database.Form,
	submissionID []byte,
) (qualification, error) {
	selected, meals, err := submissionItemCounts(ctx, q, submissionID)
	if err != nil {
		return qualification{}, err
	}

	unselected, err := q.CountUnselectedActiveSessions(
		ctx,
		database.CountUnselectedActiveSessionsParams{
			FormID: form.ID, SubmissionID: submissionID,
		},
	)
	if err != nil {
		return qualification{}, fmt.Errorf("count unselected sessions: %w", err)
	}

	// Sessions deactivated after the registration still count as selected.
	return qualification{
		allSessions: selected > 0 && unselected == 0,
		hasMeals:    meals > 0,
	}, nil
}

func addEligibleDiscounts(
	ctx context.Context,
	q *database.Queries,
	reg registrationRef,
	kept map[string]bool,
) error {
	form, sub, order := reg.form, reg.sub, reg.order

	eligible, err := q.ListEligibleDiscountsForSubmission(
		ctx,
		database.ListEligibleDiscountsForSubmissionParams{
			FormID:       form.ID,
			SubmissionID: sub.ID,
			CurrencyCode: order.currency,
		},
	)
	if err != nil {
		return fmt.Errorf("list eligible discounts: %w", err)
	}

	for _, offered := range eligible {
		if kept[string(offered.ID)] || !isAutomatic(offered.DiscountType) {
			continue
		}

		amount := offered.AmountCents
		if isMealsIncluded(offered.DiscountType) {
			if amount, err = mealSnapshotsTotal(ctx, q, order.id); err != nil {
				return err
			}
		}

		err = addDiscountLine(ctx, q, database.CreateOrderDiscountItemParams{
			ID:           nil,
			OrderID:      order.id,
			DiscountID:   offered.ID,
			NameSnapshot: offered.Name,
			AmountCents:  amount,
		})
		if err != nil {
			return err
		}
	}

	return nil
}

// addDiscountLine stores the discount line; its ID is generated here.
func addDiscountLine(
	ctx context.Context,
	q *database.Queries,
	line database.CreateOrderDiscountItemParams,
) error {
	id, err := uuid.NewV7()
	if err != nil {
		return fmt.Errorf("new discount line id: %w", err)
	}

	line.ID = id[:]

	_, err = q.CreateOrderDiscountItem(ctx, line)
	if err != nil {
		return fmt.Errorf("create discount line: %w", err)
	}

	return nil
}
