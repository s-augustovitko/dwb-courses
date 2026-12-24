package currency_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/currency"
)

const (
	successMessage = "Success"
	currencyPath   = "/api/v1/currency"

	pen = "PEN"
	usd = "USD"
	eur = "EUR"
	gbp = "GBP"
)

// currencyJSON is a currency as the API answers it.
type currencyJSON struct {
	Code        string `json:"code"`
	DisplayName string `json:"displayName"`
	SortOrder   int64  `json:"sortOrder"`
	IsDefault   bool   `json:"isDefault"`
}

func TestRoutesRequireTheirPermission(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		method      string
		path        string
		role        auth.Role
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"list without session",
			http.MethodGet,
			currencyPath,
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"upsert without session",
			http.MethodPost,
			currencyPath,
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"upsert as reader",
			http.MethodPost,
			currencyPath,
			auth.RoleReader,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
		{
			"order without session",
			http.MethodPatch,
			currencyPath + "/order",
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"order as reader",
			http.MethodPatch,
			currencyPath + "/order",
			auth.RoleReader,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
		{
			"active without session",
			http.MethodPatch,
			currencyPath + "/USD/active",
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"active as writer",
			http.MethodPatch,
			currencyPath + "/USD/active",
			auth.RoleWriter,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
		{
			"default without session",
			http.MethodPatch,
			currencyPath + "/USD/default",
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"default as writer",
			http.MethodPatch,
			currencyPath + "/USD/default",
			auth.RoleWriter,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, currency.Router)

			res := app.Do(t, apitest.Request{
				Method: tt.method,
				Path:   tt.path,
				Body:   nil,
				Cookie: app.LoginAs(t, tt.role),
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"%s %s as %q = %d %s, want %d %s",
					tt.method, tt.path, tt.role,
					res.Status, res.Message,
					tt.wantStatus, tt.wantMessage,
				)
			}
		})
	}
}

// listCurrencies returns the currencies GET /currency answers for query.
func listCurrencies(
	t *testing.T,
	app *apitest.App,
	cookie *http.Cookie,
	query string,
) []currencyJSON {
	t.Helper()

	res := app.Do(t, apitest.Request{
		Method: http.MethodGet,
		Path:   currencyPath + query,
		Body:   nil,
		Cookie: cookie,
	})
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf(
			"GET /currency%s = %d %s, want 200",
			query,
			res.Status,
			res.Message,
		)
	}

	var currencies []currencyJSON
	if err := json.Unmarshal(res.Data, &currencies); err != nil {
		t.Fatalf("decode currencies %s: %v", res.Data, err)
	}

	return currencies
}
