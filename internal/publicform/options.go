package publicform

import (
	"context"
	"fmt"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
	"dwb-courses/internal/pricing"
)

type itemRow struct {
	id       []byte
	name     string
	hint     string
	unixDate int64
}

func loadSessions(
	ctx context.Context,
	q *database.Queries,
	formID []byte,
	offered map[string]bool,
) ([]pricedOption, error) {
	sessions, err := q.ListSessionsByForm(
		ctx,
		database.ListSessionsByFormParams{FormID: formID, IsActive: true},
	)
	if err != nil {
		return nil, fmt.Errorf("list active sessions: %w", err)
	}

	prices, err := q.ListSessionPricesByForm(
		ctx,
		database.ListSessionPricesByFormParams{
			FormID:   formID,
			IsActive: true,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("list session prices: %w", err)
	}

	items := make([]itemRow, len(sessions))
	for i, session := range sessions {
		items[i] = itemRow{
			session.ID,
			session.Name,
			session.HintText,
			session.SessionDate,
		}
	}

	return buildOptions(items, pricing.SessionPrices(prices), offered), nil
}

func loadMeals(
	ctx context.Context,
	q *database.Queries,
	formID []byte,
	offered map[string]bool,
) ([]pricedOption, error) {
	meals, err := q.ListMealsByForm(
		ctx,
		database.ListMealsByFormParams{FormID: formID, IsActive: true},
	)
	if err != nil {
		return nil, fmt.Errorf("list active meals: %w", err)
	}

	prices, err := q.ListMealPricesByForm(
		ctx,
		database.ListMealPricesByFormParams{
			FormID:   formID,
			IsActive: true,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("list meal prices: %w", err)
	}

	items := make([]itemRow, len(meals))
	for i, meal := range meals {
		items[i] = itemRow{meal.ID, meal.Name, meal.HintText, meal.MealDate}
	}

	return buildOptions(items, pricing.MealPrices(prices), offered), nil
}

func buildOptions(
	items []itemRow,
	prices pricing.ByItem,
	offered map[string]bool,
) []pricedOption {
	out := make([]pricedOption, 0, len(items))

	for _, item := range items {
		out = append(out, pricedOption{
			ID: api.UUIDString(item.id), Name: item.name, HintText: item.hint,
			Date:   api.FromUnix(item.unixDate),
			Prices: offeredPrices(prices.PricesFor(item.id), offered),
		})
	}

	return out
}

// offeredPrices keeps the prices in a currency the form offers.
func offeredPrices(
	prices []pricing.Price,
	offered map[string]bool,
) []pricing.Price {
	out := []pricing.Price{}

	for _, price := range prices {
		if offered[price.CurrencyCode] {
			out = append(out, price)
		}
	}

	return out
}
