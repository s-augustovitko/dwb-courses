// Package pricing holds the per-currency price handling shared by sessions,
// meals and discounts.
package pricing

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"dwb-courses/internal/database"
	"dwb-courses/internal/validate"
)

// ErrPricesMismatch rejects prices that are not exactly one per currency the
// form offers.
var ErrPricesMismatch = errors.New("prices must match the form's currencies")

// Price is an amount in cents for one currency, as returned by the API.
type Price struct {
	CurrencyCode string `json:"currencyCode"`
	AmountCents  int64  `json:"amountCents"`
}

// ByItem holds prices keyed by item id.
type ByItem map[string][]Price

// SessionPrices indexes session price rows by session id.
func SessionPrices(rows []database.SessionPrice) ByItem {
	return groupByItem(rows, func(row database.SessionPrice) ([]byte, Price) {
		return row.SessionID, Price{
			CurrencyCode: row.CurrencyCode,
			AmountCents:  row.AmountCents,
		}
	})
}

// MealPrices indexes meal price rows by meal id.
func MealPrices(rows []database.MealPrice) ByItem {
	return groupByItem(rows, func(row database.MealPrice) ([]byte, Price) {
		return row.MealID, Price{
			CurrencyCode: row.CurrencyCode,
			AmountCents:  row.AmountCents,
		}
	})
}

// DiscountPrices indexes discount price rows by discount id.
func DiscountPrices(rows []database.DiscountPrice) ByItem {
	return groupByItem(rows, func(row database.DiscountPrice) ([]byte, Price) {
		return row.DiscountID, Price{
			CurrencyCode: row.CurrencyCode,
			AmountCents:  row.AmountCents,
		}
	})
}

func groupByItem[T any](rows []T, split func(T) ([]byte, Price)) ByItem {
	out := make(ByItem, len(rows))

	for _, row := range rows {
		id, price := split(row)
		out[string(id)] = append(out[string(id)], price)
	}

	return out
}

// PricesFor returns the item's prices, or an empty list.
func (b ByItem) PricesFor(itemID []byte) []Price {
	if prices, ok := b[string(itemID)]; ok {
		return prices
	}

	return []Price{}
}

// Replacement is the new prices of one item of a form: DeleteAll drops the
// current ones and InsertOne adds one.
type Replacement struct {
	FormID    []byte
	Prices    []validate.PriceField
	DeleteAll func() error
	InsertOne func(validate.PriceField) error
}

// ReplacePrices makes r.Prices the item's only prices. They must hold exactly
// one price per currency the form offers (the request tags make codes unique).
func ReplacePrices(
	ctx context.Context,
	q *database.Queries,
	r Replacement,
) error {
	formID, prices := r.FormID, r.Prices

	offered, err := q.ListFormCurrencies(ctx, formID)
	if err != nil {
		return fmt.Errorf("list form currencies: %w", err)
	}

	if !matchesOffered(prices, offered) {
		return fmt.Errorf("form %x: %w", formID, ErrPricesMismatch)
	}

	if err := r.DeleteAll(); err != nil {
		return fmt.Errorf("delete prices: %w", err)
	}

	for _, price := range prices {
		if err := r.InsertOne(price); err != nil {
			return fmt.Errorf("insert %s price: %w", price.CurrencyCode, err)
		}
	}

	return nil
}

func matchesOffered(
	prices []validate.PriceField,
	offered []database.ListFormCurrenciesRow,
) bool {
	for _, price := range prices {
		isOffered := slices.ContainsFunc(
			offered,
			func(row database.ListFormCurrenciesRow) bool {
				return row.CurrencyCode == price.CurrencyCode
			},
		)
		if !isOffered {
			return false
		}
	}

	return len(prices) == len(offered)
}
