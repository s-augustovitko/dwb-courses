package registration_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
)

// updateBody is the PUT /public/registration/:token body.
type updateBody struct {
	CurrencyCode      string      `json:"currencyCode"`
	SessionIDs        []uuid.UUID `json:"sessionIds"`
	MealIDs           []uuid.UUID `json:"mealIds"`
	DonationCents     int64       `json:"donationCents"`
	DietaryPreference string      `json:"dietaryPreference"`
}

func (a testApp) put(t *testing.T, token string, body any) apitest.Response {
	t.Helper()

	return a.Do(t, apitest.Request{
		Method: http.MethodPut,
		Path:   publicPath + "/" + token,
		Body:   body,
		Cookie: nil,
	})
}

func TestUpdateReplacesTheSelection(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)
	form := app.seedForm(t, formWith(2, 1))
	created := app.createDraft(t, app.validBody(t, form))

	res := app.put(t, created.Token, updateBody{
		CurrencyCode:      pen,
		SessionIDs:        form.sessions[:1],
		MealIDs:           form.meals,
		DonationCents:     100,
		DietaryPreference: vegetarian,
	})
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf("PUT cart = %d %s, want 200", res.Status, res.Message)
	}

	var got cartJSON
	decode(t, res, &got)

	want := int64(sessionPEN + mealPEN + 100)
	if got.TotalCents != want || len(got.Sessions) != 1 ||
		len(got.Meals) != 1 || got.Dietary != vegetarian {
		t.Errorf("PUT cart = %+v, want total %d, 1 session, 1 meal, %s",
			got, want, vegetarian)
	}
}

func TestUpdateRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		prepare     func(t *testing.T, app testApp, token string)
		body        func(form testForm) any
		wantStatus  int
		wantMessage api.ErrorType
		token       func(created string) string
	}{
		{
			"a submitted registration",
			func(t *testing.T, app testApp, token string) {
				t.Helper()
				app.submitDraft(t, token)
			},
			validUpdate,
			http.StatusConflict, api.ErrorTypeConflict,
			createdToken,
		},
		{
			"a draft with a payment pending",
			func(t *testing.T, app testApp, _ string) {
				t.Helper()
				app.exec(
					t,
					"UPDATE orders SET payment_pending_at = unixepoch()",
				)
			},
			validUpdate,
			http.StatusConflict, api.ErrorTypeConflict,
			createdToken,
		},
		{
			"a form disabled meanwhile",
			func(t *testing.T, app testApp, _ string) {
				t.Helper()
				app.exec(t, "UPDATE forms SET is_enabled = FALSE")
			},
			validUpdate,
			http.StatusNotFound, api.ErrorTypeNotFound,
			createdToken,
		},
		{
			"no session",
			noPreparation,
			func(testForm) any {
				return updateBody{
					CurrencyCode: pen, SessionIDs: nil, MealIDs: nil,
					DonationCents: 0, DietaryPreference: "",
				}
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			createdToken,
		},
		{
			"another audience's currency",
			noPreparation,
			func(form testForm) any {
				return updateBody{
					CurrencyCode: usd, SessionIDs: form.sessions, MealIDs: nil,
					DonationCents: 0, DietaryPreference: "",
				}
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			createdToken,
		},
		{
			staffCaseMalformed,
			noPreparation,
			func(testForm) any { return `{"currencyCode":` },
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			createdToken,
		},
		{
			caseUnknownToken,
			noPreparation,
			validUpdate,
			http.StatusNotFound, api.ErrorTypeNotFound,
			unknownToken,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			form := app.seedForm(t, formWith(1, 0))
			created := app.createDraft(t, app.validBody(t, form))
			tt.prepare(t, app, created.Token)

			res := app.put(t, tt.token(created.Token), tt.body(form))
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf("PUT cart = %d %s, want %d %s",
					res.Status, res.Message, tt.wantStatus, tt.wantMessage)
			}
		})
	}
}

func validUpdate(form testForm) any {
	return updateBody{
		CurrencyCode:      pen,
		SessionIDs:        form.sessions,
		MealIDs:           nil,
		DonationCents:     0,
		DietaryPreference: "",
	}
}

func noPreparation(*testing.T, testApp, string) {}
