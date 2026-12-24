package registration

import (
	"context"
	"fmt"

	"dwb-courses/internal/database"
)

func mealSnapshotsTotal(
	ctx context.Context,
	q *database.Queries,
	orderID []byte,
) (int64, error) {
	meals, err := q.ListOrderMealItems(ctx, orderID)
	if err != nil {
		return 0, fmt.Errorf("list order meals: %w", err)
	}

	var total int64
	for _, meal := range meals {
		total += meal.UnitPriceCents
	}

	return total, nil
}

func itemsSubtotal(
	ctx context.Context,
	q *database.Queries,
	orderID []byte,
) (int64, error) {
	sessions, err := q.ListOrderSessionItems(ctx, orderID)
	if err != nil {
		return 0, fmt.Errorf("list order sessions: %w", err)
	}

	total, err := mealSnapshotsTotal(ctx, q, orderID)
	if err != nil {
		return 0, err
	}

	for _, session := range sessions {
		total += session.UnitPriceCents
	}

	return total, nil
}

// capAutomaticDiscounts lowers automatic lines in order so all discounts stay
// within sessions+meals (never the donation); a capped line stays capped.
func capAutomaticDiscounts(
	ctx context.Context,
	q *database.Queries,
	orderID []byte,
) error {
	remaining, err := itemsSubtotal(ctx, q, orderID)
	if err != nil {
		return err
	}

	lines, err := q.ListOrderDiscountLines(ctx, orderID)
	if err != nil {
		return fmt.Errorf("list discount lines: %w", err)
	}

	for _, line := range lines {
		if !isAutomatic(line.DiscountType) {
			remaining -= line.AmountCents
		}
	}

	remaining = max(remaining, 0)

	for _, line := range lines {
		if !isAutomatic(line.DiscountType) {
			continue
		}

		amount := min(line.AmountCents, remaining)
		remaining -= amount

		if err := setDiscountAmount(ctx, q, line, amount); err != nil {
			return err
		}
	}

	return nil
}

// requireDiscountsWithinItems rejects manual discounts that would reach into
// the donation or below zero.
func requireDiscountsWithinItems(
	ctx context.Context,
	q *database.Queries,
	orderID []byte,
) error {
	subtotal, err := itemsSubtotal(ctx, q, orderID)
	if err != nil {
		return err
	}

	lines, err := q.ListOrderDiscountLines(ctx, orderID)
	if err != nil {
		return fmt.Errorf("list discount lines: %w", err)
	}

	var discounts int64
	for _, line := range lines {
		discounts += line.AmountCents
	}

	if discounts > subtotal {
		return errDiscountsExceedItems
	}

	return nil
}
