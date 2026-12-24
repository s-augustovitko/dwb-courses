package currency_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/currency"
)

func TestSetActiveMovesTheCurrencyBetweenLists(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		path         string
		active       bool
		wantActive   []string
		wantInactive []string
	}{
		{
			"deactivate",
			currencyPath + "/USD/active",
			false,
			[]string{pen},
			[]string{usd},
		},
		{
			"activate an active one",
			currencyPath + "/USD/active",
			true,
			[]string{pen, usd},
			nil,
		},
		{
			"activate the first active one",
			currencyPath + "/PEN/active",
			true,
			[]string{pen, usd},
			nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, currency.Router)
			cookie, _ := app.Login(t, auth.RoleAdmin)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPatch,
				Path:   tt.path,
				Body:   activeBody{Active: tt.active},
				Cookie: cookie,
			})
			if res.Status != http.StatusOK || res.Message != successMessage {
				t.Fatalf(
					"PATCH %s = %d %s, want 200 Success",
					tt.path,
					res.Status,
					res.Message,
				)
			}

			active := codes(listCurrencies(t, app, cookie, "?active=true"))
			inactive := codes(listCurrencies(t, app, cookie, "?active=false"))

			if !slices.Equal(active, tt.wantActive) ||
				!slices.Equal(inactive, tt.wantInactive) {
				t.Errorf(
					"after PATCH %s active=%v: active %v, inactive %v; want %v, %v",
					tt.path,
					tt.active,
					active,
					inactive,
					tt.wantActive,
					tt.wantInactive,
				)
			}
		})
	}
}

func TestSetActiveRemovesADeactivatedCurrencyFromForms(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, currency.Router)
	cookie, _ := app.Login(t, auth.RoleAdmin)
	db := app.Server.DB()

	formID := uuid.New()
	for _, query := range []string{
		"INSERT INTO forms (id, title) VALUES (?, 'Curso')",
		"INSERT INTO form_currencies (form_id, currency_code) VALUES (?, 'USD')",
	} {
		if _, err := db.ExecContext(t.Context(), query, formID[:]); err != nil {
			t.Fatalf("insert fixture: %v", err)
		}
	}

	res := app.Do(t, apitest.Request{
		Method: http.MethodPatch,
		Path:   currencyPath + "/USD/active",
		Body:   activeBody{Active: false},
		Cookie: cookie,
	})
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf(
			"deactivate USD = %d %s, want 200 Success",
			res.Status,
			res.Message,
		)
	}

	var count int
	if err := db.QueryRowContext(
		t.Context(),
		"SELECT COUNT(*) FROM form_currencies WHERE currency_code = 'USD'",
	).Scan(&count); err != nil {
		t.Fatalf("count form currencies: %v", err)
	}

	if count != 0 {
		t.Errorf("forms offering USD after deactivating it = %d, want 0", count)
	}
}

func TestSetActiveRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		path        string
		body        any
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"deactivating the default",
			currencyPath + "/PEN/active",
			activeBody{Active: false},
			http.StatusConflict,
			api.ErrorTypeConflict,
		},
		{
			"a currency not stored",
			currencyPath + "/EUR/active",
			activeBody{Active: true},
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"an invalid code",
			currencyPath + "/usd/active",
			activeBody{Active: true},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a malformed body",
			currencyPath + "/USD/active",
			`{"active":`,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, currency.Router)
			cookie, _ := app.Login(t, auth.RoleAdmin)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPatch,
				Path:   tt.path,
				Body:   tt.body,
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"PATCH %s %v = %d %s, want %d %s",
					tt.path, tt.body, res.Status, res.Message,
					tt.wantStatus, tt.wantMessage,
				)
			}
		})
	}
}

type activeBody struct {
	Active bool `json:"active"`
}

func codes(currencies []currencyJSON) []string {
	out := make([]string, 0, len(currencies))
	for _, c := range currencies {
		out = append(out, c.Code)
	}

	return out
}
