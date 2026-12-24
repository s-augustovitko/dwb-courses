package registration_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/registration"
)

type staffCreateBody struct {
	FormID            uuid.UUID       `json:"formId"`
	Audience          string          `json:"audience"`
	IDTypeID          uuid.UUID       `json:"idTypeId"`
	DocumentNumber    string          `json:"documentNumber"`
	FirstName         string          `json:"firstName"`
	LastName          string          `json:"lastName"`
	CountryCode       string          `json:"countryCode"`
	PhoneNumber       string          `json:"phoneNumber"`
	Email             string          `json:"email"`
	CurrencyCode      string          `json:"currencyCode"`
	SessionIDs        []uuid.UUID     `json:"sessionIds"`
	MealIDs           []uuid.UUID     `json:"mealIds"`
	DonationCents     int64           `json:"donationCents"`
	DietaryPreference string          `json:"dietaryPreference"`
	Overrides         []staffOverride `json:"overrides"`
}

func TestAdminCreateRegistersAndQueuesTheConfirmation(t *testing.T) {
	t.Parallel()

	free := int64(0)

	tests := []struct {
		name         string
		change       func(*staffCreateBody, staffForm)
		wantStatus   string
		wantCurrency string
		wantTotal    int64
	}{
		{
			"a local registrant",
			func(*staffCreateBody, staffForm) {},
			staffPending, pen, staffSessionPEN,
		},
		{
			"a foreign registrant",
			func(b *staffCreateBody, f staffForm) {
				b.Audience, b.CurrencyCode = foreigner, usd
				b.IDTypeID, b.DocumentNumber = f.Passport, "AB12345"
			},
			staffPending, usd, staffSessionUSD,
		},
		{
			"a free registration",
			func(b *staffCreateBody, f staffForm) {
				b.Overrides = []staffOverride{
					{ItemID: f.Session, PriceCents: &free},
				}
			},
			staffPaid, pen, 0,
		},
		{
			"a meal at an overridden price",
			func(b *staffCreateBody, f staffForm) {
				price := int64(500)
				b.MealIDs, b.DietaryPreference = []uuid.UUID{
					f.Meal,
				}, vegetarian
				b.Overrides = []staffOverride{
					{ItemID: f.Meal, PriceCents: &price},
				}
			},
			staffPending, pen, staffSessionPEN + 500,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			jobs := newStaffJobs()
			app := newStaffApp(t, jobs)
			cookie, _ := app.Login(t, auth.RoleWriter)
			form := seedStaffForm(t, app.Server.DB())
			body := staffCreate(form)
			tt.change(&body, form)

			view := staffDecode(
				t,
				app.Do(
					t,
					apitest.Request{
						Method: http.MethodPost,
						Path:   staffPath,
						Body:   body,
						Cookie: cookie,
					},
				),
			)

			if view.Status != tt.wantStatus ||
				view.CurrencyCode != tt.wantCurrency ||
				view.TotalCents != tt.wantTotal ||
				view.PaidCents != 0 {
				t.Errorf(
					"create %s = %s %s total %d paid %d, want %s %s total %d paid 0",
					tt.name,
					view.Status,
					view.CurrencyCode,
					view.TotalCents,
					view.PaidCents,
					tt.wantStatus,
					tt.wantCurrency,
					tt.wantTotal,
				)
			}

			want := []staffQueued{{
				OrderID: uuid.MustParse(view.OrderID),
				Kind:    registration.ConfirmationRegistered,
			}}
			if got := jobs.Queued(); len(got) != 1 || got[0] != want[0] {
				t.Errorf("queued confirmations = %+v, want %+v", got, want)
			}
		})
	}
}

func TestAdminCreateCapsAutomaticDiscountsAtTheOverriddenPrices(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		catalog   int64
		override  int64
		wantTotal int64
	}{
		{"free catalog price raised", 0, 5000, 5000 - staffOtherPEN},
		{"price lowered below the discount", staffSessionPEN, 1000, 0},
		{
			"price kept",
			staffSessionPEN,
			staffSessionPEN,
			staffSessionPEN - staffOtherPEN,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newStaffApp(t, newStaffJobs())
			cookie, _ := app.Login(t, auth.RoleWriter)
			form := seedStaffForm(t, app.Server.DB())
			staffExec(t, app.Server.DB(), "UPDATE session_prices SET "+
				"amount_cents = ? WHERE session_id = ? AND currency_code = 'PEN'",
				tt.catalog, form.Session[:])
			staffExec(t, app.Server.DB(), "UPDATE session_prices SET "+
				"amount_cents = 0 WHERE session_id = ?", form.Session2[:])

			body := staffCreate(form)
			body.SessionIDs = []uuid.UUID{form.Session, form.Session2}
			body.Overrides = []staffOverride{
				{ItemID: form.Session, PriceCents: &tt.override},
			}

			view := staffDecode(
				t,
				app.Do(
					t,
					apitest.Request{
						Method: http.MethodPost,
						Path:   staffPath,
						Body:   body,
						Cookie: cookie,
					},
				),
			)

			if view.TotalCents != tt.wantTotal {
				t.Errorf(
					"create with catalog %d overridden to %d: total = %d, want %d",
					tt.catalog,
					tt.override,
					view.TotalCents,
					tt.wantTotal,
				)
			}
		})
	}
}

func TestAdminCreateReplacesADraftHoldingTheDocument(t *testing.T) {
	t.Parallel()

	app, cookie, form := staffAdmin(t)
	db := app.Server.DB()
	draftID := seedStaffOrder(t, db, form, staffOrder{
		Status:    staffDraft,
		Document:  testDocument,
		PaidCents: 0,
		Pending:   false,
	})
	body := staffCreate(form)
	body.Email = "otra@example.com"

	view := staffDecode(
		t,
		app.Do(
			t,
			apitest.Request{
				Method: http.MethodPost,
				Path:   staffPath,
				Body:   body,
				Cookie: cookie,
			},
		),
	)

	if view.Email != "otra@example.com" || view.Status != staffPending {
		t.Errorf("create over a draft = %s %s, want otra@example.com PENDING",
			view.Email, view.Status)
	}

	res := app.Do(
		t,
		apitest.Request{
			Method: http.MethodGet,
			Path:   staffOrderPath(draftID, ""),
			Body:   nil,
			Cookie: cookie,
		},
	)
	staffWantError(
		t,
		res,
		staffWant{
			"the replaced draft",
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
	)
}

func TestAdminCreateRollsBackWhenTheJobFails(t *testing.T) {
	t.Parallel()

	jobs := newStaffJobs()
	jobs.err = errors.New("queue unavailable")
	app := newStaffApp(t, jobs)
	cookie, _ := app.Login(t, auth.RoleAdmin)
	form := seedStaffForm(t, app.Server.DB())

	res := app.Do(
		t,
		apitest.Request{
			Method: http.MethodPost,
			Path:   staffPath,
			Body:   staffCreate(form),
			Cookie: cookie,
		},
	)
	staffWantError(
		t,
		res,
		staffWant{
			"create with a failing queue",
			http.StatusInternalServerError,
			api.ErrorTypeUnexpected,
		},
	)

	var orders int
	if err := app.Server.DB().QueryRowContext(t.Context(),
		"SELECT COUNT(*) FROM orders").Scan(&orders); err != nil {
		t.Fatalf("count orders: %v", err)
	}

	if orders != 0 {
		t.Errorf("orders after a failed queue = %d, want 0", orders)
	}
}

func TestAdminCreateRejects(t *testing.T) {
	t.Parallel()

	price := int64(100)

	tests := []struct {
		name        string
		change      func(*staffCreateBody, staffForm)
		wantStatus  int
		wantMessage api.ErrorType
		send        func(body any) any
	}{
		{
			"a document a registration holds",
			func(b *staffCreateBody, _ staffForm) { b.DocumentNumber = "11111111" },
			http.StatusConflict,
			api.ErrorTypeConflict,
			sendBody,
		},
		{
			"a DNI with letters",
			func(b *staffCreateBody, _ staffForm) { b.DocumentNumber = "12A45678" },
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			staffCaseUnknownIDType,
			func(b *staffCreateBody, _ staffForm) { b.IDTypeID = uuid.New() },
			http.StatusNotFound,
			api.ErrorTypeNotFound,
			sendBody,
		},
		{
			staffCaseNoSession,
			func(b *staffCreateBody, _ staffForm) { b.SessionIDs = nil },
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an item of no form",
			func(b *staffCreateBody, _ staffForm) { b.SessionIDs = []uuid.UUID{uuid.New()} },
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an override of an item not added",
			func(b *staffCreateBody, f staffForm) {
				b.Overrides = []staffOverride{
					{ItemID: f.Meal, PriceCents: &price},
				}
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"the same item overridden twice",
			func(b *staffCreateBody, f staffForm) {
				b.Overrides = []staffOverride{
					{ItemID: f.Session, PriceCents: &price},
					{ItemID: f.Session, PriceCents: &price},
				}
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an override without price", func(b *staffCreateBody, f staffForm) {
				b.Overrides = []staffOverride{
					{ItemID: f.Session, PriceCents: nil},
				}
			}, http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"a local registrant paying in USD",
			func(b *staffCreateBody, _ staffForm) { b.CurrencyCode = usd },
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"a donation above the maximum",
			func(b *staffCreateBody, _ staffForm) { b.DonationCents = 1 },
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an unknown form",
			func(b *staffCreateBody, _ staffForm) { b.FormID = uuid.New() },
			http.StatusNotFound,
			api.ErrorTypeNotFound,
			sendBody,
		},
		{
			staffCaseMalformed,
			func(*staffCreateBody, staffForm) {},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			sendMalformed,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			jobs := newStaffJobs()
			app := newStaffApp(t, jobs)
			cookie, _ := app.Login(t, auth.RoleAdmin)
			db := app.Server.DB()
			form := seedStaffForm(t, db)
			seedStaffOrder(t, db, form, staffOrder{
				Status:    staffPending,
				Document:  "11111111",
				PaidCents: 0,
				Pending:   false,
			})
			body := staffCreate(form)
			tt.change(&body, form)

			res := app.Do(
				t,
				apitest.Request{
					Method: http.MethodPost,
					Path:   staffPath,
					Body:   tt.send(body),
					Cookie: cookie,
				},
			)
			staffWantError(
				t,
				res,
				staffWant{tt.name, tt.wantStatus, tt.wantMessage},
			)

			if got := jobs.Queued(); len(got) != 0 {
				t.Errorf("%s queued %+v, want nothing", tt.name, got)
			}
		})
	}
}

func staffCreate(form staffForm) staffCreateBody {
	return staffCreateBody{
		FormID:            form.ID,
		Audience:          local,
		IDTypeID:          form.DNI,
		DocumentNumber:    testDocument,
		FirstName:         staffFirstName,
		LastName:          staffLastName,
		CountryCode:       "+51",
		PhoneNumber:       "999999999",
		Email:             testEmail,
		CurrencyCode:      pen,
		SessionIDs:        []uuid.UUID{form.Session},
		MealIDs:           nil,
		DonationCents:     0,
		DietaryPreference: "",
		Overrides:         nil,
	}
}
