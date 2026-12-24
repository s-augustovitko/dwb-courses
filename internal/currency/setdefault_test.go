package currency_test

import (
	"net/http"
	"testing"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/currency"
)

func TestSetDefaultMovesTheDefault(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, currency.Router)
	cookie, _ := app.Login(t, auth.RoleAdmin)

	res := app.Do(t, apitest.Request{
		Method: http.MethodPatch,
		Path:   currencyPath + "/USD/default",
		Body:   nil,
		Cookie: cookie,
	})
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf(
			"set USD default = %d %s, want 200 Success",
			res.Status,
			res.Message,
		)
	}

	var defaults []string

	for _, c := range listCurrencies(t, app, cookie, "") {
		if c.IsDefault {
			defaults = append(defaults, c.Code)
		}
	}

	if len(defaults) != 1 || defaults[0] != usd {
		t.Errorf("default currencies = %v, want [USD]", defaults)
	}
}

func TestSetDefaultRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		path        string
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"an inactive currency",
			currencyPath + "/EUR/default",
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"a currency not stored",
			currencyPath + "/JPY/default",
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"an invalid code",
			currencyPath + "/EURO/default",
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, currency.Router)
			cookie, _ := app.Login(t, auth.RoleAdmin)

			if _, err := app.Server.DB().ExecContext(
				t.Context(),
				"INSERT INTO currencies (code, display_name, is_active) "+
					"VALUES ('EUR', 'Euros', FALSE)",
			); err != nil {
				t.Fatalf("insert inactive currency: %v", err)
			}

			res := app.Do(t, apitest.Request{
				Method: http.MethodPatch,
				Path:   tt.path,
				Body:   nil,
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"PATCH %s = %d %s, want %d %s",
					tt.path, res.Status, res.Message,
					tt.wantStatus, tt.wantMessage,
				)
			}
		})
	}
}
