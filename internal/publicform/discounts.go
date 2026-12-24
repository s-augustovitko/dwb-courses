package publicform

import (
	"context"
	"fmt"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
	"dwb-courses/internal/pricing"
)

// loadDiscounts returns the discounts a registrant can pick that are priced in
// an offered currency.
func loadDiscounts(
	ctx context.Context,
	q *database.Queries,
	formID []byte,
	offered map[string]bool,
) ([]publicDiscount, error) {
	discounts, err := q.ListOfferedDiscountsByForm(ctx, formID)
	if err != nil {
		return nil, fmt.Errorf("list offered discounts: %w", err)
	}

	rows, err := q.ListDiscountPricesByForm(
		ctx,
		database.ListDiscountPricesByFormParams{FormID: formID, IsActive: true},
	)
	if err != nil {
		return nil, fmt.Errorf("list discount prices: %w", err)
	}

	prices := pricing.DiscountPrices(rows)
	out := make([]publicDiscount, 0, len(discounts))

	for _, discount := range discounts {
		offeredPrices := offeredPrices(prices.PricesFor(discount.ID), offered)
		if len(offeredPrices) == 0 {
			continue
		}

		out = append(out, publicDiscount{
			ID:           api.UUIDString(discount.ID),
			DiscountType: discount.DiscountType,
			Name:         discount.Name,
			HintText:     discount.HintText,
			CutoffDate:   api.FromNullUnix(discount.CutoffDate),
			Prices:       offeredPrices,
		})
	}

	return out, nil
}
