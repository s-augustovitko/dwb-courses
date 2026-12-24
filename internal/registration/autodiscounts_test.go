package registration_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/google/uuid"
)

const (
	allSessions   = "ALL_SESSIONS"
	earlyBird     = "EARLY_BIRD"
	mealsIncluded = "MEALS_INCLUDED"
)

// testDiscount is an automatic discount offered in soles.
type testDiscount struct {
	kind     string
	cents    int64
	cutoff   string
	inactive bool
}

func (a testApp) seedDiscounts(
	t *testing.T,
	formID uuid.UUID,
	discounts []testDiscount,
) {
	t.Helper()

	for order, discount := range discounts {
		id := uuid.New()
		a.exec(t,
			"INSERT INTO discounts (id, form_id, discount_type, name, "+
				"sort_order, cutoff_date, is_active) "+
				"VALUES (?, ?, ?, ?, ?, unixepoch() + ?, ?)",
			id[:], formID[:], discount.kind, discount.kind, order,
			discount.cutoff, !discount.inactive)
		a.exec(t,
			"INSERT INTO discount_prices (discount_id, currency_code, "+
				"amount_cents) VALUES (?, 'PEN', ?)",
			id[:], discount.cents)
	}
}

// everySession, oneSession and withTheMeal are what a registrant chooses: a
// valid body has every session and no meals.
func everySession(*createBody, testForm) {}

func oneSession(body *createBody, form testForm) {
	body.SessionIDs = form.sessions[:1]
}

func withTheMeal(body *createBody, form testForm) {
	body.MealIDs, body.DietaryPreference = form.meals, vegetarian
}

func TestCreateAppliesAutomaticDiscounts(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		discounts     []testDiscount
		choose        func(body *createBody, form testForm)
		donation      int64
		wantDiscounts []int64
		wantTotal     int64
	}{
		{
			"every session selected",
			[]testDiscount{{allSessions, 2000, "0", false}},
			everySession, 0,
			[]int64{2000},
			2*sessionPEN - 2000,
		},
		{
			"a session left out",
			[]testDiscount{{allSessions, 2000, "0", false}},
			oneSession, 0,
			nil, sessionPEN,
		},
		{
			"an inactive discount",
			[]testDiscount{{allSessions, 2000, "0", true}},
			everySession, 0,
			nil, 2 * sessionPEN,
		},
		{
			"early bird before the cutoff",
			[]testDiscount{{earlyBird, 1000, "3600", false}},
			everySession, 0,
			[]int64{1000},
			2*sessionPEN - 1000,
		},
		{
			"early bird after the cutoff",
			[]testDiscount{{earlyBird, 1000, "-3600", false}},
			everySession, 0,
			nil, 2 * sessionPEN,
		},
		{
			"meals included is worth the meals",
			[]testDiscount{{mealsIncluded, 1, "0", false}},
			withTheMeal, 0,
			[]int64{mealPEN},
			2 * sessionPEN,
		},
		{
			"meals included without meals",
			[]testDiscount{{mealsIncluded, 1, "0", false}},
			everySession, 0,
			nil, 2 * sessionPEN,
		},
		{
			"discounts capped at the items, never the donation",
			[]testDiscount{
				{allSessions, 15000, "0", false},
				{earlyBird, 15000, "3600", false},
			},
			everySession, 500,
			[]int64{15000, 5000},
			500,
		},
		{
			"a discount capped to zero is hidden",
			[]testDiscount{
				{allSessions, 2 * sessionPEN, "0", false},
				{earlyBird, 1000, "3600", false},
			},
			everySession, 0,
			[]int64{2 * sessionPEN},
			0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			form := app.seedForm(t, formWith(2, 1))
			app.seedDiscounts(t, form.id, tt.discounts)

			body := app.validBody(t, form)
			body.DonationCents = tt.donation
			tt.choose(&body, form)

			cart := app.createDraft(t, body).Cart

			got := discountAmounts(cart)
			if !slices.Equal(got, tt.wantDiscounts) ||
				cart.TotalCents != tt.wantTotal {
				t.Errorf("cart discounts %v, total %d; want %v, %d",
					got, cart.TotalCents, tt.wantDiscounts, tt.wantTotal)
			}
		})
	}
}

func TestUpdateDropsADiscountTheSelectionLost(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)
	form := app.seedForm(t, formWith(2, 0))
	app.seedDiscounts(
		t,
		form.id,
		[]testDiscount{{allSessions, 2000, "0", false}},
	)
	created := app.createDraft(t, app.validBody(t, form))

	res := app.put(t, created.Token, updateBody{
		CurrencyCode:      pen,
		SessionIDs:        form.sessions[:1],
		MealIDs:           nil,
		DonationCents:     0,
		DietaryPreference: "",
	})
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf("PUT cart = %d %s, want 200", res.Status, res.Message)
	}

	var cart cartJSON
	decode(t, res, &cart)

	if len(created.Cart.Discounts) != 1 || len(cart.Discounts) != 0 ||
		cart.TotalCents != sessionPEN {
		t.Errorf("discounts before %d, after %d, total %d; want 1, 0, %d",
			len(created.Cart.Discounts), len(cart.Discounts),
			cart.TotalCents, sessionPEN)
	}
}

func discountAmounts(cart cartJSON) []int64 {
	amounts := make([]int64, 0, len(cart.Discounts))
	for _, line := range cart.Discounts {
		amounts = append(amounts, line.AmountCents)
	}

	return amounts
}
