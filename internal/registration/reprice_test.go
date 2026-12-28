package registration_test

import (
	"net/http"
	"testing"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
)

// cartTotal is the order total the public cart answers.
func (a testApp) cartTotal(t *testing.T, token string) int64 {
	t.Helper()

	var cart cartJSON
	decode(t, a.get(t, publicPath+"/"+token), &cart)

	return cart.TotalCents
}

// repriceCase is a draft with discounts that the change statement alters
// before it is paid or submitted.
type repriceCase struct {
	name        string
	discounts   []testDiscount
	audience    string
	currency    string
	change      string
	wantStatus  int
	wantMessage string
	wantTotal   int64
}

func (a testApp) repricedDraft(t *testing.T, tt repriceCase) createJSON {
	t.Helper()

	form := a.seedForm(t, formWith(1, 0))
	a.seedDiscounts(t, form.id, tt.discounts)

	body := a.validBody(t, form)
	body.Audience, body.CurrencyCode = tt.audience, tt.currency

	created := a.createDraft(t, body)
	a.exec(t, tt.change)

	return created
}

const (
	raisedPrice = "a raised price"
	raisePrices = "UPDATE session_prices SET amount_cents = amount_cents + 1000"

	unchangedCatalog      = "an unchanged catalog"
	noChange              = "SELECT 1"
	deactivatedSession    = "a deactivated session"
	deactivateAllSessions = "UPDATE sessions SET is_active = FALSE"

	cartChanged          = string(api.ErrorTypeCartChanged)
	selectionUnavailable = string(api.ErrorTypeSelectionUnavailable)
)

func TestPayRepricesTheDraft(t *testing.T) {
	t.Parallel()

	tests := []struct {
		repriceCase

		wantCharges int
	}{
		{
			repriceCase{
				unchangedCatalog, nil, local, pen, noChange,
				http.StatusOK, successMessage, sessionPEN,
			},
			1,
		},
		{
			repriceCase{
				deactivatedSession, nil, local, pen,
				deactivateAllSessions,
				http.StatusConflict, selectionUnavailable, sessionPEN,
			},
			0,
		},
		{
			repriceCase{
				"a deactivated currency", nil, foreigner, usd,
				"UPDATE currencies SET is_active = FALSE WHERE code = 'USD'",
				http.StatusConflict, selectionUnavailable, sessionUSD,
			},
			0,
		},
		{
			repriceCase{
				raisedPrice, nil, local, pen, raisePrices,
				http.StatusConflict, cartChanged, sessionPEN + 1000,
			},
			0,
		},
		{
			repriceCase{
				"an early bird past its cutoff",
				[]testDiscount{{earlyBird, 1000, "3600", false}},
				local, pen,
				"UPDATE discounts SET cutoff_date = unixepoch() - 1",
				http.StatusConflict, cartChanged, sessionPEN,
			},
			0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			app.gateway.result.AmountCents = tt.wantTotal
			created := app.repricedDraft(t, tt.repriceCase)

			res := app.post(t, payPath(created.Token), validPay)

			charges := app.gateway.chargeRequests()
			total := app.cartTotal(t, created.Token)

			if res.Status != tt.wantStatus || res.Message != tt.wantMessage ||
				len(charges) != tt.wantCharges || total != tt.wantTotal {
				t.Errorf("pay after %s = %d %q, %d charges, total %d; "+
					"want %d %q, %d charges, total %d",
					tt.name, res.Status, res.Message, len(charges), total,
					tt.wantStatus, tt.wantMessage, tt.wantCharges, tt.wantTotal)
			}
		})
	}
}

func TestPayChargesTheNewTotalOnceTheCartWasRefreshed(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)
	app.gateway.result.AmountCents = sessionPEN + 1000
	created := app.repricedDraft(t, repriceCase{
		raisedPrice, nil, local, pen,
		raisePrices,
		0, "", 0,
	})

	first := app.post(t, payPath(created.Token), validPay)
	second := app.post(
		t,
		payPath(created.Token),
		expectingPay(sessionPEN+1000),
	)

	charges := app.gateway.chargeRequests()
	if first.Status != http.StatusConflict || second.Status != http.StatusOK ||
		second.Message != successMessage ||
		len(charges) != 1 ||
		charges[0].AmountCents != sessionPEN+1000 {
		t.Errorf("pay twice after a price change = %d then %d, charges %+v; "+
			"want 409 then 200 and one charge of %d",
			first.Status, second.Status, charges, sessionPEN+1000)
	}
}

func TestSubmitRepricesTheDraft(t *testing.T) {
	t.Parallel()

	tests := []repriceCase{
		{
			unchangedCatalog, nil, local, pen, noChange,
			http.StatusOK, successMessage, sessionPEN,
		},
		{
			deactivatedSession, nil, local, pen,
			deactivateAllSessions,
			http.StatusConflict, selectionUnavailable, sessionPEN,
		},
		{
			raisedPrice, nil, local, pen, raisePrices,
			http.StatusConflict, cartChanged, sessionPEN + 1000,
		},
		{
			"an early bird past its cutoff",
			[]testDiscount{{earlyBird, 1000, "3600", false}},
			local, pen,
			"UPDATE discounts SET cutoff_date = unixepoch() - 1",
			http.StatusConflict, cartChanged, sessionPEN,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			created := app.repricedDraft(t, tt)

			res := app.post(t, publicPath+"/"+created.Token+"/submit", nil)

			total := app.cartTotal(t, created.Token)
			if res.Status != tt.wantStatus || res.Message != tt.wantMessage ||
				total != tt.wantTotal {
				t.Errorf(
					"submit after %s = %d %q, total %d; want %d %q, total %d",
					tt.name,
					res.Status,
					res.Message,
					total,
					tt.wantStatus,
					tt.wantMessage,
					tt.wantTotal,
				)
			}
		})
	}
}

func TestSubmitConfirmsTheNewTotalOnceTheCartWasRefreshed(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)
	created := app.repricedDraft(t, repriceCase{
		raisedPrice, nil, local, pen,
		raisePrices,
		0, "", 0,
	})

	path := publicPath + "/" + created.Token + "/submit"
	first := app.post(t, path, nil)
	queuedAfterFirst := len(app.jobs.confirmations())
	second := app.post(t, path, nil)

	total := app.cartTotal(t, created.Token)
	if first.Status != http.StatusConflict || first.Message != cartChanged ||
		queuedAfterFirst != 0 ||
		second.Status != http.StatusOK || second.Message != successMessage ||
		len(app.jobs.confirmations()) != 1 || total != sessionPEN+1000 {
		t.Errorf("submit twice after a price change = %d %q (%d queued) "+
			"then %d %q (%d queued), total %d; want 409 %q (0 queued) "+
			"then 200 (1 queued), total %d",
			first.Status, first.Message, queuedAfterFirst,
			second.Status, second.Message, len(app.jobs.confirmations()),
			total, cartChanged, sessionPEN+1000)
	}
}

// cleanupCase is a draft with both sessions, the meal and a donation of 1000
// that the change statement and the donation maximum alter.
type cleanupCase struct {
	name         string
	change       string
	maxDonation  int64
	wantStatus   int
	wantMessage  string
	wantSessions int
	wantMeals    int
	wantDietary  string
	wantDonation int64
	wantTotal    int64
}

const (
	cleanupDonation = 1000
	fullCleanupCart = 2*sessionPEN + mealPEN + cleanupDonation

	deactivateOneSession = "UPDATE sessions SET is_active = FALSE " +
		"WHERE id = (SELECT id FROM sessions ORDER BY id LIMIT 1)"

	selectionChanged = string(api.ErrorTypeSelectionChanged)
)

var cleanupCases = []cleanupCase{
	{
		unchangedCatalog, noChange, maxDonationCents,
		http.StatusOK, successMessage,
		2, 1, vegetarian, cleanupDonation, fullCleanupCart,
	},
	{
		deactivatedSession, deactivateOneSession, maxDonationCents,
		http.StatusConflict, selectionChanged,
		1, 1, vegetarian, cleanupDonation, fullCleanupCart - sessionPEN,
	},
	{
		"a deactivated meal",
		"UPDATE meals SET is_active = FALSE",
		maxDonationCents,
		http.StatusConflict, selectionChanged,
		2, 0, "", cleanupDonation, fullCleanupCart - mealPEN,
	},
	{
		"a donation above a lowered maximum", noChange, 500,
		http.StatusConflict, selectionChanged,
		2, 1, vegetarian, 500, fullCleanupCart - cleanupDonation + 500,
	},
	{
		"donations turned off",
		"UPDATE forms SET disable_donation = TRUE",
		maxDonationCents,
		http.StatusConflict, selectionChanged,
		2, 1, vegetarian, 0, fullCleanupCart - cleanupDonation,
	},
	{
		"a deactivated session and a raised price",
		deactivateOneSession + "; " + raisePrices, maxDonationCents,
		http.StatusConflict, selectionChanged,
		1, 1, vegetarian, cleanupDonation,
		fullCleanupCart - sessionPEN + 1000,
	},
	{
		"every session deactivated", deactivateAllSessions, maxDonationCents,
		http.StatusConflict, selectionUnavailable,
		2, 1, vegetarian, cleanupDonation, fullCleanupCart,
	},
}

func (a testApp) cleanupDraft(t *testing.T, tt cleanupCase) createJSON {
	t.Helper()

	form := a.seedForm(t, formWith(2, 1))
	body := a.validBody(t, form)
	body.MealIDs = form.meals
	body.DietaryPreference = vegetarian
	body.DonationCents = cleanupDonation

	created := a.createDraft(t, body)
	a.exec(t, tt.change)

	a.Server.Cfg().Registration.MaxDonationCents = tt.maxDonation

	return created
}

func (a testApp) checkCleanedCart(
	t *testing.T, token string, tt cleanupCase, res apitest.Response,
) {
	t.Helper()

	var cart cartJSON
	decode(t, a.get(t, publicPath+"/"+token), &cart)

	if res.Status != tt.wantStatus || res.Message != tt.wantMessage ||
		len(cart.Sessions) != tt.wantSessions ||
		len(cart.Meals) != tt.wantMeals ||
		cart.Dietary != tt.wantDietary ||
		cart.DonationCents != tt.wantDonation ||
		cart.TotalCents != tt.wantTotal {
		t.Errorf("after %s = %d %q, %d sessions, %d meals, diet %q, "+
			"donation %d, total %d; want %d %q, %d sessions, %d meals, "+
			"diet %q, donation %d, total %d",
			tt.name, res.Status, res.Message, len(cart.Sessions),
			len(cart.Meals), cart.Dietary, cart.DonationCents,
			cart.TotalCents, tt.wantStatus, tt.wantMessage, tt.wantSessions,
			tt.wantMeals, tt.wantDietary, tt.wantDonation, tt.wantTotal)
	}
}

func TestSubmitDropsWhatTheFormNoLongerOffers(t *testing.T) {
	t.Parallel()

	for _, tt := range cleanupCases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			created := app.cleanupDraft(t, tt)

			res := app.post(t, publicPath+"/"+created.Token+"/submit", nil)

			app.checkCleanedCart(t, created.Token, tt, res)
		})
	}
}

func TestPayDropsWhatTheFormNoLongerOffers(t *testing.T) {
	t.Parallel()

	for _, tt := range cleanupCases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			app.gateway.result.AmountCents = tt.wantTotal
			created := app.cleanupDraft(t, tt)

			res := app.post(
				t,
				payPath(created.Token),
				expectingPay(tt.wantTotal),
			)

			app.checkCleanedCart(t, created.Token, tt, res)
		})
	}
}

func TestSubmitConfirmsOnceTheSelectionWasCleaned(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)
	created := app.cleanupDraft(t, cleanupCases[1])

	path := publicPath + "/" + created.Token + "/submit"
	first := app.post(t, path, nil)
	queuedAfterFirst := len(app.jobs.confirmations())
	second := app.post(t, path, nil)

	if first.Status != http.StatusConflict ||
		first.Message != selectionChanged ||
		queuedAfterFirst != 0 ||
		second.Status != http.StatusOK ||
		len(app.jobs.confirmations()) != 1 {
		t.Errorf("submit twice after a deactivated session = %d %q "+
			"(%d queued) then %d (%d queued); want 409 %q (0 queued) "+
			"then 200 (1 queued)",
			first.Status, first.Message, queuedAfterFirst, second.Status,
			len(app.jobs.confirmations()), selectionChanged)
	}
}

// includedCase is a draft of a form that includes its session, and its meals
// if it has any, to which the change statement adds one more of kind.
type includedCase struct {
	name         string
	meals        int
	kind         string
	change       string
	wantStatus   int
	wantMessage  string
	wantSessions int
	wantMeals    int
	wantTotal    int64
}

var includedCases = []includedCase{
	{
		"a priced session", 1, sessionItem, noChange,
		http.StatusConflict, selectionChanged,
		2, 1, 2*sessionPEN + mealPEN,
	},
	{
		"a free session", 1, sessionItem,
		"UPDATE session_prices SET amount_cents = 0 WHERE session_id = " +
			"(SELECT id FROM sessions ORDER BY rowid DESC LIMIT 1)",
		http.StatusConflict, selectionChanged,
		2, 1, sessionPEN + mealPEN,
	},
	{
		"a session without a price", 1, sessionItem,
		"DELETE FROM session_prices WHERE session_id = " +
			"(SELECT id FROM sessions ORDER BY rowid DESC LIMIT 1)",
		http.StatusOK, successMessage,
		1, 1, sessionPEN + mealPEN,
	},
	{
		"a free meal", 1, mealItem,
		"UPDATE meal_prices SET amount_cents = 0 WHERE meal_id = " +
			"(SELECT id FROM meals ORDER BY rowid DESC LIMIT 1)",
		http.StatusConflict, selectionChanged,
		1, 2, sessionPEN + mealPEN,
	},
	{
		"a first meal, which needs a dietary preference", 0, mealItem, noChange,
		http.StatusConflict, selectionUnavailable,
		1, 0, sessionPEN,
	},
}

func (a testApp) draftBeforeAnAddedItem(
	t *testing.T, tt includedCase,
) createJSON {
	t.Helper()

	form := a.seedForm(t, formWith(1, tt.meals, flagAllSessions, flagAllMeals))
	body := a.validBody(t, form)
	body.DietaryPreference = vegetarian

	created := a.createDraft(t, body)
	a.seedItem(t, form.id, tt.kind)
	a.exec(t, tt.change)

	return created
}

func (a testApp) checkIncludedCart(
	t *testing.T, token string, tt includedCase, res apitest.Response,
) {
	t.Helper()

	var cart cartJSON
	decode(t, a.get(t, publicPath+"/"+token), &cart)

	if res.Status != tt.wantStatus || res.Message != tt.wantMessage ||
		len(cart.Sessions) != tt.wantSessions ||
		len(cart.Meals) != tt.wantMeals || cart.TotalCents != tt.wantTotal {
		t.Errorf("after adding %s = %d %q, %d sessions, %d meals, total %d; "+
			"want %d %q, %d sessions, %d meals, total %d",
			tt.name, res.Status, res.Message, len(cart.Sessions),
			len(cart.Meals), cart.TotalCents, tt.wantStatus, tt.wantMessage,
			tt.wantSessions, tt.wantMeals, tt.wantTotal)
	}
}

func TestSubmitAsksToReviewItemsIncludedLater(t *testing.T) {
	t.Parallel()

	for _, tt := range includedCases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			created := app.draftBeforeAnAddedItem(t, tt)

			res := app.post(t, publicPath+"/"+created.Token+"/submit", nil)

			app.checkIncludedCart(t, created.Token, tt, res)
		})
	}
}

func TestPayAsksToReviewItemsIncludedLater(t *testing.T) {
	t.Parallel()

	for _, tt := range includedCases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			app.gateway.result.AmountCents = tt.wantTotal
			created := app.draftBeforeAnAddedItem(t, tt)

			res := app.post(
				t,
				payPath(created.Token),
				expectingPay(tt.wantTotal),
			)

			app.checkIncludedCart(t, created.Token, tt, res)
		})
	}
}
