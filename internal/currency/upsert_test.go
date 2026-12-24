package currency_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/currency"
)

type upsertBody struct {
	Code        string `json:"code"`
	DisplayName string `json:"displayName"`
}

const euros = "Euros"

func TestUpsertCreatesOrRenamesTheCurrency(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body upsertBody
		want currencyJSON
	}{
		{
			"new currency goes last",
			upsertBody{Code: eur, DisplayName: euros},
			currencyJSON{
				Code:        eur,
				DisplayName: euros,
				SortOrder:   2,
				IsDefault:   false,
			},
		},
		{
			"existing currency keeps its order",
			upsertBody{Code: usd, DisplayName: "Dólar americano"},
			currencyJSON{
				Code:        usd,
				DisplayName: "Dólar americano",
				SortOrder:   1,
				IsDefault:   false,
			},
		},
		{
			"display name at the 100 character limit",
			upsertBody{
				Code:        eur,
				DisplayName: strings.Repeat("é", 100),
			},
			currencyJSON{
				Code:        eur,
				DisplayName: strings.Repeat("é", 100),
				SortOrder:   2,
				IsDefault:   false,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, currency.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPost,
				Path:   currencyPath,
				Body:   tt.body,
				Cookie: cookie,
			})
			if res.Status != http.StatusOK || res.Message != successMessage {
				t.Fatalf(
					"upsert %v = %d %s, want 200 Success",
					tt.body,
					res.Status,
					res.Message,
				)
			}

			var got currencyJSON
			if err := json.Unmarshal(res.Data, &got); err != nil {
				t.Fatalf("decode currency %s: %v", res.Data, err)
			}

			if got != tt.want {
				t.Errorf("upsert %v = %+v, want %+v", tt.body, got, tt.want)
			}
		})
	}
}

func TestUpsertRejectsAnInvalidBody(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body any
	}{
		{"malformed JSON", `{"code":`},
		{"empty body", upsertBody{Code: "", DisplayName: ""}},
		{
			"lowercase code",
			upsertBody{Code: "eur", DisplayName: euros},
		},
		{"code with a digit", upsertBody{Code: "EU1", DisplayName: euros}},
		{"code with an accent", upsertBody{Code: "EÚR", DisplayName: euros}},
		{"code of four letters", upsertBody{Code: "EURO", DisplayName: euros}},
		{"code outside ISO 4217", upsertBody{Code: "ABC", DisplayName: "Abc"}},
		{
			"missing display name",
			upsertBody{Code: eur, DisplayName: ""},
		},
		{
			"display name with a trailing space",
			upsertBody{Code: eur, DisplayName: "Euros "},
		},
		{
			"display name with a tab",
			upsertBody{Code: eur, DisplayName: "Eu\tros"},
		},
		{
			"display name one past the limit",
			upsertBody{
				Code:        eur,
				DisplayName: strings.Repeat("é", 101),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, currency.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPost,
				Path:   currencyPath,
				Body:   tt.body,
				Cookie: cookie,
			})
			if res.Status != http.StatusBadRequest ||
				res.Message != string(api.ErrorTypeBadRequest) {
				t.Errorf(
					"upsert %v = %d %s, want 400 BAD_REQUEST",
					tt.body,
					res.Status,
					res.Message,
				)
			}
		})
	}
}
