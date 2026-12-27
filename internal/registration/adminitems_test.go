package registration_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
)

type staffItemsBody struct {
	SessionIDs        []uuid.UUID     `json:"sessionIds"`
	MealIDs           []uuid.UUID     `json:"mealIds"`
	DietaryPreference string          `json:"dietaryPreference"`
	Overrides         []staffOverride `json:"overrides"`
}

type staffOverride struct {
	ItemID     uuid.UUID `json:"itemId"`
	PriceCents *int64    `json:"priceCents"`
}

func TestAdminEditItemsReplacesTheSelection(t *testing.T) {
	t.Parallel()

	free := int64(0)

	tests := []struct {
		name         string
		body         func(staffForm) staffItemsBody
		wantSessions int
		wantMeals    int
		wantTotal    int64
	}{
		{
			"add a meal",
			func(f staffForm) staffItemsBody {
				return staffItems(
					[]uuid.UUID{f.Session},
					[]uuid.UUID{f.Meal},
					vegetarian,
					nil,
				)
			},
			1, 1, staffSessionPEN + staffMealPEN,
		},
		{
			"swap the session",
			func(f staffForm) staffItemsBody {
				return staffItems([]uuid.UUID{f.Session2}, nil, "", nil)
			},
			1, 0, staffSession2PEN,
		},
		{
			"keep the session",
			func(f staffForm) staffItemsBody {
				return staffItems([]uuid.UUID{f.Session}, nil, "", nil)
			},
			1, 0, staffSessionPEN,
		},
		{
			"a free added meal",
			func(f staffForm) staffItemsBody {
				return staffItems(
					[]uuid.UUID{f.Session},
					[]uuid.UUID{f.Meal},
					"REGULAR",
					[]staffOverride{{ItemID: f.Meal, PriceCents: &free}},
				)
			},
			1, 1, staffSessionPEN,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, cookie, form := staffAdmin(t)
			orderID := seedStaffOrder(
				t,
				app.Server.DB(),
				form,
				staffPendingOrder(),
			)

			view := staffDecode(
				t,
				app.Do(
					t,
					apitest.Request{
						Method: http.MethodPut,
						Path:   staffOrderPath(orderID, "/items"),
						Body:   tt.body(form),
						Cookie: cookie,
					},
				),
			)

			if len(view.Sessions) != tt.wantSessions ||
				len(view.Meals) != tt.wantMeals ||
				view.TotalCents != tt.wantTotal {
				t.Errorf("%s = %d sessions %d meals total %d, "+
					"want %d, %d, %d", tt.name, len(view.Sessions),
					len(view.Meals), view.TotalCents, tt.wantSessions,
					tt.wantMeals, tt.wantTotal)
			}
		})
	}
}

func TestAdminEditItemsKeepsADeactivatedItemOnTheOrder(t *testing.T) {
	t.Parallel()

	app, cookie, form := staffAdmin(t)
	db := app.Server.DB()
	orderID := seedStaffOrder(t, db, form, staffPendingOrder())
	staffExec(t, db, "UPDATE sessions SET is_active = FALSE WHERE id = ?",
		form.Session[:])

	view := staffDecode(
		t,
		app.Do(
			t,
			apitest.Request{
				Method: http.MethodPut,
				Path:   staffOrderPath(orderID, "/items"),
				Body:   staffItems([]uuid.UUID{form.Session}, nil, "", nil),
				Cookie: cookie,
			},
		),
	)

	if len(view.Sessions) != 1 ||
		view.Sessions[0].AmountCents != staffSessionPEN {
		t.Errorf("keep a deactivated session = %+v, want it at %d",
			view.Sessions, staffSessionPEN)
	}
}

// staffEditItems saves the order's items and returns the answer.
func staffEditItems(
	t *testing.T, app *apitest.App, cookie *http.Cookie,
	orderID uuid.UUID, body staffItemsBody,
) apitest.Response {
	t.Helper()

	return app.Do(t, apitest.Request{
		Method: http.MethodPut,
		Path:   staffOrderPath(orderID, "/items"),
		Body:   body,
		Cookie: cookie,
	})
}

func TestAdminEditItemsKeepsTheDiscountWhenASessionIsAddedLater(t *testing.T) {
	t.Parallel()

	app, cookie, form := staffAdmin(t)
	db := app.Server.DB()
	orderID := seedStaffOrder(t, db, form, staffPendingOrder())
	both := []uuid.UUID{form.Session, form.Session2}

	addNewSession := func() {
		id := uuid.New()
		staffExec(t, db, "INSERT INTO sessions (id, form_id, name, "+
			"session_date) VALUES (?, ?, 'Nueva', unixepoch())",
			id[:], form.ID[:])
	}

	// The edits build on each other, so they run in order.
	steps := []struct {
		name          string
		before        func()
		body          staffItemsBody
		wantDiscounts int
		wantTotal     int64
	}{
		{
			"every session selected", func() {},
			staffItems(both, nil, "", nil),
			1, staffSessionPEN + staffSession2PEN - staffOtherPEN,
		},
		{
			"a session added to the form later", addNewSession,
			staffItems(both, []uuid.UUID{form.Meal}, vegetarian, nil),
			1, staffSessionPEN + staffSession2PEN + staffMealPEN -
				staffOtherPEN,
		},
		{
			"a session taken out", func() {},
			staffItems(both[:1], nil, "", nil),
			0, staffSessionPEN,
		},
	}
	for _, step := range steps {
		step.before()

		view := staffDecode(
			t, staffEditItems(t, app, cookie, orderID, step.body),
		)
		if len(view.Discounts) != step.wantDiscounts ||
			view.TotalCents != step.wantTotal {
			t.Fatalf("%s = %d discounts, total %d; want %d, %d",
				step.name, len(view.Discounts), view.TotalCents,
				step.wantDiscounts, step.wantTotal)
		}
	}
}

func TestAdminEditItemsDropsTheDiscountWithTheLastSession(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		deactivate string
	}{
		{"sessions the form still offers", "SELECT 1"},
		{"deactivated sessions", "UPDATE sessions SET is_active = FALSE"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, cookie, form := staffAdmin(t)
			db := app.Server.DB()
			staffExec(
				t,
				db,
				"UPDATE forms SET disable_session_selection = TRUE",
			)

			orderID := seedStaffOrder(t, db, form, staffPendingOrder())
			meals := []uuid.UUID{form.Meal}

			before := staffDecode(t, staffEditItems(t, app, cookie, orderID,
				staffItems([]uuid.UUID{form.Session, form.Session2}, meals,
					vegetarian, nil)))

			staffExec(t, db, tt.deactivate)

			after := staffDecode(t, staffEditItems(t, app, cookie, orderID,
				staffItems(nil, meals, vegetarian, nil)))

			if len(before.Discounts) != 1 || len(after.Discounts) != 0 ||
				after.TotalCents != staffMealPEN {
				t.Errorf("take out %s = %d then %d discounts, total %d; "+
					"want 1 then 0, %d",
					tt.name, len(before.Discounts), len(after.Discounts),
					after.TotalCents, staffMealPEN)
			}
		})
	}
}

func TestAdminEditItemsNeedsASessionOnlyWhenTheFormOffersAChoice(t *testing.T) {
	t.Parallel()

	const badRequest = string(api.ErrorTypeBadRequest)

	tests := []struct {
		name           string
		hidesSelection bool
		mealsOnly      bool
		keepsMeal      bool
		wantStatus     int
		wantMessage    string
	}{
		{
			"the last session of a form with selection", false, false, true,
			http.StatusBadRequest, badRequest,
		},
		{
			"the last session of a form without selection", true, false, true,
			http.StatusOK, successMessage,
		},
		{
			"the last item of a form without selection", true, false, false,
			http.StatusBadRequest, badRequest,
		},
		{
			"a meals-only order of a form with selection", false, true, true,
			http.StatusOK, successMessage,
		},
		{
			"a meals-only order of a form without selection", true, true, true,
			http.StatusOK, successMessage,
		},
		{
			"the last meal of a meals-only order", true, true, false,
			http.StatusBadRequest, badRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, cookie, form := staffAdmin(t)
			db := app.Server.DB()
			orderID := seedStaffOrder(t, db, form, staffPendingOrder())
			staffExec(t, db, "UPDATE forms SET disable_session_selection = ?",
				tt.hidesSelection)

			if tt.mealsOnly {
				staffExec(t, db, "DELETE FROM submission_sessions")
				staffExec(t, db, "DELETE FROM order_session_items")
			}

			var meals []uuid.UUID
			if tt.keepsMeal {
				meals = []uuid.UUID{form.Meal}
			}

			res := staffEditItems(t, app, cookie, orderID,
				staffItems(nil, meals, vegetarian, nil))
			if res.Status != tt.wantStatus || res.Message != tt.wantMessage {
				t.Errorf("leave no session on %s = %d %s, want %d %s",
					tt.name, res.Status, res.Message,
					tt.wantStatus, tt.wantMessage)
			}
		})
	}
}

func TestAdminEditItemsAnswersNotFoundForAnItemWithoutAPrice(t *testing.T) {
	t.Parallel()

	app, cookie, form := staffAdmin(t)
	db := app.Server.DB()
	orderID := seedStaffOrder(t, db, form, staffPendingOrder())
	staffExec(t, db, "DELETE FROM meal_prices WHERE meal_id = ?", form.Meal[:])

	res := app.Do(t, apitest.Request{
		Method: http.MethodPut,
		Path:   staffOrderPath(orderID, "/items"),
		Body: staffItems(
			[]uuid.UUID{form.Session}, []uuid.UUID{form.Meal}, vegetarian, nil,
		),
		Cookie: cookie,
	})
	if res.Status != http.StatusNotFound ||
		res.Message != string(api.ErrorTypeNotFound) {
		t.Errorf("add a meal without a price = %d %s, want 404 NOT_FOUND",
			res.Status, res.Message)
	}
}

func TestAdminEditItemsRejects(t *testing.T) {
	t.Parallel()

	price := int64(100)
	cancelled := staffOrder{
		Status:    staffCancelled,
		Document:  testDocument,
		PaidCents: 0,
		Pending:   false,
	}

	tests := []struct {
		name        string
		order       staffOrder
		body        func(staffForm) any
		wantStatus  int
		wantMessage api.ErrorType
		target      func(seeded uuid.UUID) uuid.UUID
	}{
		{
			"a meal without dietary preference", staffPendingOrder(),
			func(f staffForm) any {
				return staffItems(
					[]uuid.UUID{f.Session},
					[]uuid.UUID{f.Meal},
					"",
					nil,
				)
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			staffCaseNoSession, staffPendingOrder(),
			func(staffForm) any { return staffItems(nil, nil, "", nil) },
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			"an item of no form", staffPendingOrder(),
			func(f staffForm) any {
				return staffItems(
					[]uuid.UUID{f.Session, uuid.New()},
					nil,
					"",
					nil,
				)
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			"an override of an item kept", staffPendingOrder(),
			func(f staffForm) any {
				return staffItems([]uuid.UUID{f.Session}, nil, "",
					[]staffOverride{{ItemID: f.Session, PriceCents: &price}})
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			"a duplicated session", staffPendingOrder(),
			func(f staffForm) any {
				return staffItems(
					[]uuid.UUID{f.Session, f.Session},
					nil,
					"",
					nil,
				)
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			"an unknown dietary preference", staffPendingOrder(),
			func(f staffForm) any {
				return staffItems(
					[]uuid.UUID{f.Session},
					[]uuid.UUID{f.Meal},
					"VEGAN",
					nil,
				)
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			staffCaseMalformed, staffPendingOrder(),
			func(staffForm) any { return `{"sessionIds":` },
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			staffCaseCancelled, cancelled,
			func(f staffForm) any {
				return staffItems([]uuid.UUID{f.Session}, nil, "", nil)
			},
			http.StatusConflict, api.ErrorTypeConflict,
			seededOrder,
		},
		{
			staffCaseUnknownOrder,
			staffPendingOrder(),
			func(f staffForm) any {
				return staffItems([]uuid.UUID{f.Session}, nil, "", nil)
			},
			http.StatusNotFound,
			api.ErrorTypeNotFound,
			unknownOrder,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, cookie, form := staffAdmin(t)
			orderID := seedStaffOrder(t, app.Server.DB(), form, tt.order)

			res := app.Do(
				t,
				apitest.Request{
					Method: http.MethodPut,
					Path:   staffOrderPath(tt.target(orderID), "/items"),
					Body:   tt.body(form),
					Cookie: cookie,
				},
			)
			staffWantError(
				t,
				res,
				staffWant{tt.name, tt.wantStatus, tt.wantMessage},
			)
		})
	}
}

func staffItems(
	sessions, meals []uuid.UUID,
	dietary string,
	overrides []staffOverride,
) staffItemsBody {
	return staffItemsBody{
		SessionIDs:        sessions,
		MealIDs:           meals,
		DietaryPreference: dietary,
		Overrides:         overrides,
	}
}
