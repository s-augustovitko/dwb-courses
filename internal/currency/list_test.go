package currency_test

import (
	"net/http"
	"slices"
	"testing"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/currency"
)

func TestListFiltersByActiveState(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		query     string
		wantCodes []string
	}{
		{"active by default", "", []string{pen, usd}},
		{"only active", "?active=true", []string{pen, usd}},
		{"inactive", "?active=false", []string{eur}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, currency.Router)
			cookie, _ := app.Login(t, auth.RoleReader)

			if _, err := app.Server.DB().ExecContext(
				t.Context(),
				"INSERT INTO currencies (code, display_name, is_active) "+
					"VALUES ('EUR', 'Euros', FALSE)",
			); err != nil {
				t.Fatalf("insert inactive currency: %v", err)
			}

			var codes []string
			for _, c := range listCurrencies(t, app, cookie, tt.query) {
				codes = append(codes, c.Code)
			}

			if !slices.Equal(codes, tt.wantCodes) {
				t.Errorf(
					"list%s codes = %v, want %v",
					tt.query,
					codes,
					tt.wantCodes,
				)
			}
		})
	}
}

func TestListAnswersTheCurrencyFields(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, currency.Router)
	cookie, _ := app.Login(t, auth.RoleReader)

	got := listCurrencies(t, app, cookie, "")
	want := []currencyJSON{
		{Code: pen, DisplayName: "Soles", SortOrder: 0, IsDefault: true},
		{Code: usd, DisplayName: "Dólares", SortOrder: 1, IsDefault: false},
	}

	if !slices.Equal(got, want) {
		t.Errorf("list = %+v, want %+v", got, want)
	}
}

func TestListRejectsAnInvalidActiveFilter(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, currency.Router)
	cookie, _ := app.Login(t, auth.RoleReader)

	res := app.Do(t, apitest.Request{
		Method: http.MethodGet,
		Path:   currencyPath + "?active=maybe",
		Body:   nil,
		Cookie: cookie,
	})
	if res.Status != http.StatusBadRequest ||
		res.Message != string(api.ErrorTypeBadRequest) {
		t.Errorf(
			"list?active=maybe = %d %s, want 400 BAD_REQUEST",
			res.Status,
			res.Message,
		)
	}
}
