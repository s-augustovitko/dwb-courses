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

type orderBody struct {
	Items []orderItem `json:"items"`
}

type orderItem struct {
	Code  string `json:"code"`
	Order int64  `json:"order"`
}

func TestUpdateOrderReordersTheActiveCurrencies(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, currency.Router)
	cookie, _ := app.Login(t, auth.RoleWriter)

	res := app.Do(t, apitest.Request{
		Method: http.MethodPatch,
		Path:   currencyPath + "/order",
		Body: orderBody{Items: []orderItem{
			{Code: usd, Order: 1},
			{Code: pen, Order: 2},
		}},
		Cookie: cookie,
	})
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf(
			"update order = %d %s, want 200 Success",
			res.Status,
			res.Message,
		)
	}

	got := codes(listCurrencies(t, app, cookie, ""))
	if want := []string{usd, pen}; !slices.Equal(got, want) {
		t.Errorf("order after update = %v, want %v", got, want)
	}
}

func TestUpdateOrderRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		items       []orderItem
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"a list missing an active currency",
			[]orderItem{{pen, 1}, {usd, 2}},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"an inactive currency",
			[]orderItem{{pen, 1}, {usd, 2}, {gbp, 3}},
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"a single item",
			[]orderItem{{pen, 1}},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"no items",
			[]orderItem{},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"duplicate orders",
			[]orderItem{{pen, 1}, {usd, 1}, {eur, 2}},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"duplicate codes",
			[]orderItem{{pen, 1}, {pen, 2}, {eur, 3}},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"order zero",
			[]orderItem{{pen, 0}, {usd, 1}, {eur, 2}},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"order one past the limit",
			[]orderItem{{pen, 1}, {usd, 2}, {eur, 1000001}},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, currency.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)

			// Three active currencies: PEN, USD and EUR; GBP is inactive.
			if _, err := app.Server.DB().ExecContext(
				t.Context(),
				"INSERT INTO currencies (code, display_name, is_active) "+
					"VALUES ('EUR', 'Euros', TRUE), ('GBP', 'Libras', FALSE)",
			); err != nil {
				t.Fatalf("insert currencies: %v", err)
			}

			res := app.Do(t, apitest.Request{
				Method: http.MethodPatch,
				Path:   currencyPath + "/order",
				Body:   orderBody{Items: tt.items},
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"update order %v = %d %s, want %d %s",
					tt.items, res.Status, res.Message,
					tt.wantStatus, tt.wantMessage,
				)
			}
		})
	}
}

func TestUpdateOrderAcceptsTheLimitOrder(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, currency.Router)
	cookie, _ := app.Login(t, auth.RoleWriter)

	res := app.Do(t, apitest.Request{
		Method: http.MethodPatch,
		Path:   currencyPath + "/order",
		Body: orderBody{Items: []orderItem{
			{Code: pen, Order: 1},
			{Code: usd, Order: 1000000},
		}},
		Cookie: cookie,
	})
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Errorf(
			"update order with 1000000 = %d %s, want 200 Success",
			res.Status,
			res.Message,
		)
	}
}
