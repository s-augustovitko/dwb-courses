package forms_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/forms"
)

func TestAddCurrencyOffersTheCurrency(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		stored    []string
		code      string
		wantCodes []string
	}{
		{"a new currency", []string{pen}, usd, []string{pen, usd}},
		{
			"an offered currency again",
			[]string{pen, usd},
			usd,
			[]string{pen, usd},
		},
		{"to a form without currencies", nil, pen, []string{pen}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, forms.Router)
			cookie, _ := app.Login(t, auth.RoleAdmin)
			formID := insertForm(t, app, true, tt.stored...)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPut,
				Path:   formPath + "/" + formID.String() + "/currencies/" + tt.code,
				Body:   nil,
				Cookie: cookie,
			})
			if res.Status != http.StatusOK || res.Message != successMessage {
				t.Fatalf(
					"PUT currency %s = %d %s, want 200 Success",
					tt.code,
					res.Status,
					res.Message,
				)
			}

			got := currencyCodes(getForm(t, app, cookie, formID))
			if !slices.Equal(got, tt.wantCodes) {
				t.Errorf(
					"currencies after adding %s = %v, want %v",
					tt.code,
					got,
					tt.wantCodes,
				)
			}
		})
	}
}

func TestAddCurrencyRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		form        func(stored uuid.UUID) uuid.UUID
		code        string
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			unknownForm,
			missingForm,
			usd,
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"an inactive currency",
			storedForm,
			eur,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a currency not stored",
			storedForm,
			gbp,
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"an invalid code",
			storedForm,
			"usd",
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, forms.Router)
			cookie, _ := app.Login(t, auth.RoleAdmin)
			insertCurrency(t, app, eur, false)

			formID := tt.form(insertForm(t, app, true, pen))

			res := app.Do(t, apitest.Request{
				Method: http.MethodPut,
				Path:   formPath + "/" + formID.String() + "/currencies/" + tt.code,
				Body:   nil,
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"PUT currency %s (%s) = %d %s, want %d %s",
					tt.code,
					tt.name,
					res.Status,
					res.Message,
					tt.wantStatus,
					tt.wantMessage,
				)
			}
		})
	}
}
