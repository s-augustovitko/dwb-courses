package pricing_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/database"
	"dwb-courses/internal/dbtest"
	"dwb-courses/internal/pricing"
	"dwb-courses/internal/validate"
)

const (
	pen = "PEN"
	usd = "USD"
	eur = "EUR"

	deleteCall = "delete"
)

var (
	itemA = []byte("item-a")
	itemB = []byte("item-b")
)

func TestGroupingIndexesPricesByItem(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		sessions []database.SessionPrice
		meals    []database.MealPrice
		discount []database.DiscountPrice
		want     pricing.ByItem
	}{
		{"no rows", nil, nil, nil, pricing.ByItem{}},
		{
			"one item in two currencies keeps the row order",
			[]database.SessionPrice{
				{SessionID: itemA, CurrencyCode: usd, AmountCents: 2500},
				{SessionID: itemA, CurrencyCode: pen, AmountCents: 0},
			},
			[]database.MealPrice{
				{MealID: itemA, CurrencyCode: usd, AmountCents: 2500},
				{MealID: itemA, CurrencyCode: pen, AmountCents: 0},
			},
			[]database.DiscountPrice{
				{DiscountID: itemA, CurrencyCode: usd, AmountCents: 2500},
				{DiscountID: itemA, CurrencyCode: pen, AmountCents: 0},
			},
			pricing.ByItem{string(itemA): {
				{CurrencyCode: usd, AmountCents: 2500},
				{CurrencyCode: pen, AmountCents: 0},
			}},
		},
		{
			"two items at the maximum amount",
			[]database.SessionPrice{
				{SessionID: itemA, CurrencyCode: pen, AmountCents: 100000000},
				{SessionID: itemB, CurrencyCode: pen, AmountCents: 1},
			},
			[]database.MealPrice{
				{MealID: itemA, CurrencyCode: pen, AmountCents: 100000000},
				{MealID: itemB, CurrencyCode: pen, AmountCents: 1},
			},
			[]database.DiscountPrice{
				{DiscountID: itemA, CurrencyCode: pen, AmountCents: 100000000},
				{DiscountID: itemB, CurrencyCode: pen, AmountCents: 1},
			},
			pricing.ByItem{
				string(itemA): {{CurrencyCode: pen, AmountCents: 100000000}},
				string(itemB): {{CurrencyCode: pen, AmountCents: 1}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := pricing.SessionPrices(
				tt.sessions,
			); !reflect.DeepEqual(
				got,
				tt.want,
			) {
				t.Errorf(
					"SessionPrices(%+v) = %+v, want %+v",
					tt.sessions,
					got,
					tt.want,
				)
			}

			if got := pricing.MealPrices(
				tt.meals,
			); !reflect.DeepEqual(
				got,
				tt.want,
			) {
				t.Errorf(
					"MealPrices(%+v) = %+v, want %+v",
					tt.meals,
					got,
					tt.want,
				)
			}

			if got := pricing.DiscountPrices(
				tt.discount,
			); !reflect.DeepEqual(
				got,
				tt.want,
			) {
				t.Errorf(
					"DiscountPrices(%+v) = %+v, want %+v",
					tt.discount,
					got,
					tt.want,
				)
			}
		})
	}
}

func TestPricesForAnswersTheItemPrices(t *testing.T) {
	t.Parallel()

	prices := pricing.ByItem{
		string(itemA): {{CurrencyCode: pen, AmountCents: 500}},
	}

	tests := []struct {
		name   string
		itemID []byte
		want   []pricing.Price
	}{
		{
			"a priced item",
			itemA,
			[]pricing.Price{{CurrencyCode: pen, AmountCents: 500}},
		},
		{"an item without prices", itemB, []pricing.Price{}},
		{"a nil id", nil, []pricing.Price{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := prices.PricesFor(tt.itemID)
			if got == nil || !slices.Equal(got, tt.want) {
				t.Errorf(
					"PricesFor(%q) = %#v, want %#v",
					tt.itemID,
					got,
					tt.want,
				)
			}
		})
	}
}

func TestReplacePricesStoresOnePricePerOfferedCurrency(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		offered   []string
		prices    []validate.PriceField
		wantCalls []string
	}{
		{"no currencies and no prices", nil, nil, []string{deleteCall}},
		{
			"every offered currency in another order",
			[]string{pen, usd},
			[]validate.PriceField{
				{CurrencyCode: usd, AmountCents: 0},
				{CurrencyCode: pen, AmountCents: 100000000},
			},
			[]string{deleteCall, usd, pen},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			q, formID := newForm(t, tt.offered...)

			var calls []string

			err := pricing.ReplacePrices(t.Context(), q, pricing.Replacement{
				FormID: formID,
				Prices: tt.prices,
				DeleteAll: func() error {
					calls = append(calls, deleteCall)

					return nil
				},
				InsertOne: func(price validate.PriceField) error {
					calls = append(calls, price.CurrencyCode)

					return nil
				},
			})
			if err != nil {
				t.Fatalf("ReplacePrices(%+v) error = %v", tt.prices, err)
			}

			if !slices.Equal(calls, tt.wantCalls) {
				t.Errorf(
					"ReplacePrices(%+v) calls = %v, want %v",
					tt.prices,
					calls,
					tt.wantCalls,
				)
			}
		})
	}
}

func TestReplacePricesRejectsPricesNotMatchingTheForm(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		prices []validate.PriceField
	}{
		{"no prices", nil},
		{
			"a missing currency",
			[]validate.PriceField{{CurrencyCode: pen, AmountCents: 1}},
		},
		{
			"a currency not offered",
			[]validate.PriceField{
				{CurrencyCode: pen, AmountCents: 1},
				{CurrencyCode: eur, AmountCents: 1},
			},
		},
		{
			"an extra currency",
			[]validate.PriceField{
				{CurrencyCode: pen, AmountCents: 1},
				{CurrencyCode: usd, AmountCents: 1},
				{CurrencyCode: eur, AmountCents: 1},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			q, formID := newForm(t, pen, usd)
			written := false
			write := func() error {
				written = true

				return errors.New("unexpected write")
			}

			err := pricing.ReplacePrices(t.Context(), q, pricing.Replacement{
				FormID:    formID,
				Prices:    tt.prices,
				DeleteAll: write,
				InsertOne: func(validate.PriceField) error { return write() },
			})

			if !errors.Is(err, pricing.ErrPricesMismatch) {
				t.Errorf(
					"ReplacePrices(%+v) error = %v, want ErrPricesMismatch",
					tt.prices,
					err,
				)
			}

			if written {
				t.Errorf(
					"ReplacePrices(%+v) wrote prices, want no writes",
					tt.prices,
				)
			}
		})
	}
}

func TestReplacePricesReturnsWriteErrors(t *testing.T) {
	t.Parallel()

	errWrite := errors.New("disk full")

	tests := []struct {
		name      string
		deleteErr error
		insertErr error
	}{
		{"delete fails", errWrite, nil},
		{"insert fails", nil, errWrite},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			q, formID := newForm(t, pen)
			prices := []validate.PriceField{{CurrencyCode: pen, AmountCents: 1}}

			err := pricing.ReplacePrices(t.Context(), q, pricing.Replacement{
				FormID:    formID,
				Prices:    prices,
				DeleteAll: func() error { return tt.deleteErr },
				InsertOne: func(validate.PriceField) error { return tt.insertErr },
			})
			if !errors.Is(err, errWrite) {
				t.Errorf(
					"ReplacePrices with %s error = %v, want %v",
					tt.name,
					err,
					errWrite,
				)
			}
		})
	}
}

// newForm stores a form offering codes and returns its queries and id.
func newForm(t *testing.T, codes ...string) (*database.Queries, []byte) {
	t.Helper()

	db := dbtest.Open(t)
	formID := uuid.New()

	if _, err := db.ExecContext(
		t.Context(),
		"INSERT INTO forms (id, title) VALUES (?, 'Curso')",
		formID[:],
	); err != nil {
		t.Fatalf("insert form: %v", err)
	}

	for _, code := range codes {
		if _, err := db.ExecContext(
			t.Context(),
			"INSERT INTO form_currencies (form_id, currency_code) VALUES (?, ?)",
			formID[:],
			code,
		); err != nil {
			t.Fatalf("insert form currency %s: %v", code, err)
		}
	}

	return database.New(db), formID[:]
}
