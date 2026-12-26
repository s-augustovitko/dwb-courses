package registration_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
)

func TestCreateStartsADraft(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		opts         formOptions
		change       func(body *createBody, form testForm)
		wantTotal    int64
		wantSessions int
		wantMeals    int
		wantDietary  string
	}{
		{
			"every session in soles",
			formWith(2, 0),
			func(*createBody, testForm) {},
			2 * sessionPEN, 2, 0, "",
		},
		{
			"foreigner pays in dollars",
			formWith(1, 0),
			func(body *createBody, _ testForm) {
				body.Audience, body.CurrencyCode = foreigner, usd
			},
			sessionUSD, 1, 0, "",
		},
		{
			"meals with a dietary preference",
			formWith(1, 2),
			func(body *createBody, form testForm) {
				body.MealIDs, body.DietaryPreference = form.meals, vegetarian
			},
			sessionPEN + 2*mealPEN, 1, 2, vegetarian,
		},
		{
			"only meals on a form linking every session",
			formWith(2, 1, flagAllSessions),
			func(body *createBody, form testForm) {
				body.SessionIDs = nil
				body.MealIDs, body.DietaryPreference = form.meals, vegetarian
			},
			2*sessionPEN + mealPEN, 2, 1, vegetarian,
		},
		{
			"a donation at the maximum",
			formWith(1, 0),
			func(body *createBody, _ testForm) {
				body.DonationCents = maxDonationCents
			},
			sessionPEN + maxDonationCents, 1, 0, "",
		},
		{
			"unicode names",
			formWith(1, 0),
			func(body *createBody, _ testForm) {
				body.FirstName, body.LastName = "José María", "Ñúñez-O'Brien"
			},
			sessionPEN, 1, 0, "",
		},
		{
			"names at 100 characters",
			formWith(1, 0),
			func(body *createBody, _ testForm) {
				body.FirstName = strings.Repeat("a", 100)
			},
			sessionPEN, 1, 0, "",
		},
		{
			"an emergency contact at the limits",
			formWith(1, 0, flagEmergency),
			func(body *createBody, _ testForm) {
				body.EmergencyContactName = new(strings.Repeat("ñ", 100))
				body.EmergencyContactPhone = new(strings.Repeat("9", 15))
				body.EmergencyContactCountryCode = new("+51")
				body.EmergencyContactEmail = new("contacto@example.com")
			},
			sessionPEN, 1, 0, "",
		},
		{
			"every session and meal when the form hides both",
			formWith(2, 2, flagAllSessions, flagAllMeals),
			func(body *createBody, _ testForm) {
				body.SessionIDs = nil
				body.DietaryPreference = vegetarian
			},
			2*sessionPEN + 2*mealPEN, 2, 2, vegetarian,
		},
		{
			"every session when the form hides both and has no meals",
			formWith(1, 0, flagAllSessions, flagAllMeals),
			func(body *createBody, _ testForm) { body.SessionIDs = nil },
			sessionPEN, 1, 0, "",
		},
		{
			"the shortest emergency phone",
			formWith(1, 0, flagEmergency),
			func(body *createBody, _ testForm) {
				body.EmergencyContactPhone = new("999999")
				body.EmergencyContactCountryCode = new("+51")
			},
			sessionPEN, 1, 0, "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			form := app.seedForm(t, tt.opts)
			body := app.validBody(t, form)
			tt.change(&body, form)

			got := app.createDraft(t, body)

			if len(got.Token) != 43 || got.Cart.Status != "DRAFT" ||
				got.Cart.TotalCents != tt.wantTotal ||
				len(got.Cart.Sessions) != tt.wantSessions ||
				len(got.Cart.Meals) != tt.wantMeals ||
				got.Cart.Dietary != tt.wantDietary {
				t.Errorf(
					"create %+v = token %q, cart %+v; want 43 chars, DRAFT, "+
						"total %d, %d sessions, %d meals, dietary %q",
					body, got.Token, got.Cart, tt.wantTotal,
					tt.wantSessions, tt.wantMeals, tt.wantDietary,
				)
			}
		})
	}
}

func TestCreateMasksTheRegistrant(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)
	form := app.seedForm(t, formWith(1, 0))
	body := app.validBody(t, form)
	body.FirstName = "Ana Lucía"

	got := app.createDraft(t, body).Cart

	if got.MaskedDocument != "*****678" ||
		got.MaskedEmail != maskedEmail ||
		got.FirstName != "Ana Lucía" {
		t.Errorf(
			"cart document %q, email %q, name %q; want *****678, "+
				"a***@example.com, Ana Lucía",
			got.MaskedDocument, got.MaskedEmail, got.FirstName,
		)
	}
}

func TestCreateRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		opts        formOptions
		change      func(t *testing.T, app testApp, body *createBody, form testForm)
		wantStatus  int
		wantMessage api.ErrorType
		send        func(body any) any
	}{
		{
			"an unknown form",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.FormID = uuid.New()
			},
			http.StatusNotFound, api.ErrorTypeNotFound,
			sendBody,
		},
		{
			"a disabled form",
			formWith(1, 0, flagDisabled),
			func(*testing.T, testApp, *createBody, testForm) {},
			http.StatusNotFound, api.ErrorTypeNotFound,
			sendBody,
		},
		{
			"a local paying in dollars",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.CurrencyCode = usd
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"no session",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.SessionIDs = nil
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"only meals on a form that includes every session but has none",
			formWith(0, 1, flagAllSessions),
			func(_ *testing.T, _ testApp, body *createBody, form testForm) {
				body.MealIDs = form.meals
				body.DietaryPreference = vegetarian
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an included session, but none has a price in the currency",
			formWith(1, 1, flagAllSessions, flagAllMeals),
			func(t *testing.T, app testApp, body *createBody, _ testForm) {
				t.Helper()
				app.exec(t, "DELETE FROM session_prices")

				body.DietaryPreference = vegetarian
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"a session of another form",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.SessionIDs = []uuid.UUID{uuid.New()}
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"a repeated session",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, form testForm) {
				body.SessionIDs = []uuid.UUID{
					form.sessions[0],
					form.sessions[0],
				}
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"meals without a dietary preference",
			formWith(1, 1),
			func(_ *testing.T, _ testApp, body *createBody, form testForm) {
				body.MealIDs = form.meals
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"a session without a price in the currency",
			formWith(1, 0),
			func(t *testing.T, app testApp, _ *createBody, form testForm) {
				t.Helper()
				app.exec(t, "DELETE FROM session_prices WHERE session_id = ?",
					form.sessions[0][:])
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"a donation one past the maximum",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.DonationCents = maxDonationCents + 1
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"a donation on a form without donations",
			formWith(1, 0, flagNoDonation),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.DonationCents = 100
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"a departure before the arrival",
			formWith(1, 0, flagTravel),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.ArrivalDate = new(api.Now().Unix())
				body.DepartureDate = new(api.Now().Unix() - 86400)
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			staffCaseMalformed,
			formWith(1, 0),
			func(*testing.T, testApp, *createBody, testForm) {},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendMalformed,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			form := app.seedForm(t, tt.opts)
			body := app.validBody(t, form)
			tt.change(t, app, &body, form)

			res := app.post(t, publicPath, tt.send(body))
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"create %+v = %d %s, want %d %s",
					body, res.Status, res.Message,
					tt.wantStatus, tt.wantMessage,
				)
			}
		})
	}
}

func TestCreateRejectsInvalidPersonData(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		opts        formOptions
		change      func(t *testing.T, app testApp, body *createBody, form testForm)
		wantStatus  int
		wantMessage api.ErrorType
		send        func(body any) any
	}{
		{
			"a missing email",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) { body.Email = "" },
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"a name past 100 characters",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.FirstName = strings.Repeat("a", 101)
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"a name with digits",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.FirstName = "Ana2"
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an unknown dial code",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.CountryCode = "+999"
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"a DNI one digit short",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.DocumentNumber = "1234567"
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an unknown id type",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.IDTypeID = uuid.New()
			},
			http.StatusNotFound, api.ErrorTypeNotFound,
			sendBody,
		},
		{
			"an inactive id type",
			formWith(1, 0),
			func(t *testing.T, app testApp, _ *createBody, _ testForm) {
				t.Helper()
				app.exec(t, "UPDATE id_types SET is_active = FALSE "+
					"WHERE label = 'DNI'")
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an untrimmed name",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.FirstName = " Ana"
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"a name with two spaces",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.FirstName = "Ana  Lucía"
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an empty last name",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.LastName = ""
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an uppercase email",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.Email = "Ana@example.com"
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an untrimmed email",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.Email = " ana@example.com"
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an email past 254 characters",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.Email = strings.Repeat("a", 243) + "@example.com"
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an untrimmed document",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.DocumentNumber = "12345678 "
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"a lowercase document",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.DocumentNumber = "ab123456"
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"a document with an accent",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.DocumentNumber = "ÁB123456"
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"a phone one digit short",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.PhoneNumber = "99999"
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"a phone one digit long",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.PhoneNumber = strings.Repeat("9", 16)
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			form := app.seedForm(t, tt.opts)
			body := app.validBody(t, form)
			tt.change(t, app, &body, form)

			res := app.post(t, publicPath, tt.send(body))
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"create %+v = %d %s, want %d %s",
					body, res.Status, res.Message,
					tt.wantStatus, tt.wantMessage,
				)
			}
		})
	}
}

func TestCreateRejectsInvalidOptionalPersonData(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		opts        formOptions
		change      func(t *testing.T, app testApp, body *createBody, form testForm)
		wantStatus  int
		wantMessage api.ErrorType
		send        func(body any) any
	}{
		{
			"an emergency phone without a dial code",
			formWith(1, 0, flagEmergency),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.EmergencyContactPhone = new("999999999")
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an untrimmed insurance provider",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.InsuranceProvider = new("Seguro ")
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an emergency name with digits",
			formWith(1, 0, flagEmergency),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.EmergencyContactName = new("Ana2")
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an emergency name past 100 characters",
			formWith(1, 0, flagEmergency),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.EmergencyContactName = new(strings.Repeat("a", 101))
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an emergency phone one digit short",
			formWith(1, 0, flagEmergency),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.EmergencyContactPhone, body.EmergencyContactCountryCode = new(
					"99999",
				), new(
					"+51",
				)
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an emergency phone one digit long",
			formWith(1, 0, flagEmergency),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.EmergencyContactPhone = new(strings.Repeat("9", 16))
				body.EmergencyContactCountryCode = new("+51")
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an emergency phone with spaces",
			formWith(1, 0, flagEmergency),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.EmergencyContactPhone, body.EmergencyContactCountryCode = new(
					"999 999",
				), new(
					"+51",
				)
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an emergency dial code without a phone",
			formWith(1, 0, flagEmergency),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.EmergencyContactCountryCode = new("+51")
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an unknown emergency dial code",
			formWith(1, 0, flagEmergency),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.EmergencyContactPhone, body.EmergencyContactCountryCode = new(
					"999999",
				), new(
					"+999",
				)
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an invalid emergency email",
			formWith(1, 0, flagEmergency),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.EmergencyContactEmail = new("ana")
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an uppercase emergency email",
			formWith(1, 0, flagEmergency),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.EmergencyContactEmail = new("Ana@example.com")
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an unknown emergency dial code on a form that hides the contact",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.EmergencyContactPhone = new("999999")
				body.EmergencyContactCountryCode = new("+999")
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"a departure before the arrival on a form that hides travel",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.ArrivalDate = new(api.Now().Unix())
				body.DepartureDate = new(api.Now().AddDate(0, 0, -1).Unix())
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an arrival two years ahead on a form that hides travel",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.ArrivalDate = new(api.Now().AddDate(2, 0, 0).Unix())
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
		{
			"an insurance provider with a line break",
			formWith(1, 0),
			func(_ *testing.T, _ testApp, body *createBody, _ testForm) {
				body.InsuranceProvider = new("Seguro\nSA")
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			sendBody,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			form := app.seedForm(t, tt.opts)
			body := app.validBody(t, form)
			tt.change(t, app, &body, form)

			res := app.post(t, publicPath, tt.send(body))
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"create %+v = %d %s, want %d %s",
					body, res.Status, res.Message,
					tt.wantStatus, tt.wantMessage,
				)
			}
		})
	}
}

func TestCreateStoresHiddenSectionDataAsSent(t *testing.T) {
	t.Parallel()

	arrival := api.Now().Unix()

	tests := []struct {
		name   string
		change func(body *createBody)
		query  string
		arg    any
	}{
		{
			"insurance",
			func(body *createBody) {
				body.InsuranceProvider = new("Seguro")
				body.InsurancePolicyNumber = new("P-1")
			},
			"SELECT COUNT(*) FROM submissions WHERE insurance_provider = 'Seguro' " +
				"AND insurance_policy_number = ?",
			"P-1",
		},
		{
			"travel dates",
			func(body *createBody) {
				body.ArrivalDate, body.DepartureDate = new(
					arrival,
				), new(
					arrival,
				)
			},
			"SELECT COUNT(*) FROM submissions WHERE arrival_date = ?1 " +
				"AND departure_date = ?1",
			arrival,
		},
		{
			"an emergency contact",
			func(body *createBody) {
				body.EmergencyContactName = new("Luis")
				body.EmergencyContactPhone = new("999999")
				body.EmergencyContactCountryCode = new("+51")
				body.EmergencyContactEmail = new("luis@example.com")
			},
			"SELECT COUNT(*) FROM submissions WHERE emergency_contact_name = " +
				"'Luis' AND emergency_contact_phone = '999999' AND " +
				"emergency_contact_country_code = '+51' AND " +
				"emergency_contact_email = ?",
			"luis@example.com",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			form := app.seedForm(t, formWith(1, 0))
			body := app.validBody(t, form)
			tt.change(&body)

			app.createDraft(t, body)

			if got := app.queryInt(t, tt.query, tt.arg); got != 1 {
				t.Errorf("create %+v stored %d matching submissions, want 1",
					body, got)
			}
		})
	}
}

func TestCreateWithAHeldDocument(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		prepare       func(t *testing.T, app testApp, token string)
		email         string
		wantStatus    int
		wantMessage   string
		wantOldStatus int
	}{
		{
			"same email replaces the draft",
			func(*testing.T, testApp, string) {},
			testEmail,
			http.StatusOK,
			successMessage,
			http.StatusNotFound,
		},
		{
			"other email keeps the draft",
			func(*testing.T, testApp, string) {},
			"eva@example.com",
			http.StatusConflict,
			string(api.ErrorTypeConflict),
			http.StatusOK,
		},
		{
			"a submitted registration keeps the document",
			func(t *testing.T, app testApp, token string) {
				t.Helper()
				app.submitDraft(t, token)
			},
			testEmail,
			http.StatusConflict,
			string(api.ErrorTypeConflict),
			http.StatusOK,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			form := app.seedForm(t, formWith(1, 0))
			first := app.createDraft(t, app.validBody(t, form))
			tt.prepare(t, app, first.Token)

			body := app.validBody(t, form)
			body.Email = tt.email

			res := app.post(t, publicPath, body)
			if res.Status != tt.wantStatus || res.Message != tt.wantMessage {
				t.Fatalf("second create = %d %s, want %d %q",
					res.Status, res.Message, tt.wantStatus, tt.wantMessage)
			}

			orders := app.queryInt(t, "SELECT COUNT(*) FROM orders")
			oldToken := app.get(t, publicPath+"/"+first.Token).Status

			if orders != 1 || oldToken != tt.wantOldStatus {
				t.Errorf("after second create: %d orders, first token %d; "+
					"want 1 order, %d", orders, oldToken, tt.wantOldStatus)
			}
		})
	}
}
