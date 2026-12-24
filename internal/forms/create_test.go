package forms_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/forms"
)

type createBody struct {
	Title       string `json:"title"`
	Description string `json:"description"`

	ShowArrivalAndDeparture bool `json:"showArrivalAndDeparture"`
	ShowInsurance           bool `json:"showInsurance"`
	ShowEmergencyContact    bool `json:"showEmergencyContact"`

	DisableSessionSelection bool `json:"disableSessionSelection"`
	DisableMealSelection    bool `json:"disableMealSelection"`
	DisableDonation         bool `json:"disableDonation"`

	IsEnabled bool `json:"isEnabled"`

	Currencies []string `json:"currencies"`
}

func newCreateBody(title string, currencies ...string) createBody {
	return createBody{
		Title:                   title,
		Description:             "Descripción",
		ShowArrivalAndDeparture: true,
		ShowInsurance:           false,
		ShowEmergencyContact:    true,
		DisableSessionSelection: false,
		DisableMealSelection:    true,
		DisableDonation:         false,
		IsEnabled:               true,
		Currencies:              currencies,
	}
}

func withDescription(body createBody, description string) createBody {
	body.Description = description

	return body
}

func TestCreateStoresTheFormWithItsCurrencies(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, forms.Router)
	cookie, _ := app.Login(t, auth.RoleWriter)

	body := newCreateBody("Retiro de verano ☀", usd, pen)

	res := app.Do(t, apitest.Request{
		Method: http.MethodPost,
		Path:   formPath,
		Body:   body,
		Cookie: cookie,
	})
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf(
			"POST %s = %d %s, want 200 Success",
			formPath,
			res.Status,
			res.Message,
		)
	}

	var created formJSON
	if err := json.Unmarshal(res.Data, &created); err != nil {
		t.Fatalf("decode form %s: %v", res.Data, err)
	}

	id, err := uuid.Parse(created.ID)
	if err != nil || id.Version() != 7 {
		t.Fatalf(
			"created id %q: version %d, error %v; want a UUIDv7",
			created.ID,
			id.Version(),
			err,
		)
	}

	want := formJSON{
		ID:                      created.ID,
		Title:                   body.Title,
		Description:             body.Description,
		ShowArrivalAndDeparture: true,
		ShowInsurance:           false,
		ShowEmergencyContact:    true,
		DisableSessionSelection: false,
		DisableMealSelection:    true,
		DisableDonation:         false,
		IsEnabled:               true,
		Currencies: []currencyRefJSON{
			{Code: pen, DisplayName: soles},
			{Code: usd, DisplayName: "Dólares"},
		},
	}
	if !reflect.DeepEqual(created, want) {
		t.Errorf("created form = %+v, want %+v", created, want)
	}

	if stored := getForm(t, app, cookie, id); !reflect.DeepEqual(stored, want) {
		t.Errorf("stored form = %+v, want %+v", stored, want)
	}
}

func TestCreateAcceptsItsLimits(t *testing.T) {
	t.Parallel()

	extra := []string{
		"EUR", gbp, "JPY", "CHF", "CAD", "AUD", "BRL", "CLP", "COP",
		"MXN", "ARS", "BOB", "CNY", "INR", "KRW", "SEK", "NOK", "DKK",
	}

	tests := []struct {
		name       string
		body       createBody
		wantCodes  int
		extraCodes []string
	}{
		{
			"title of 200 Unicode characters",
			newCreateBody(strings.Repeat("ñ", 200), pen),
			1,
			nil,
		},
		{
			"a description over several lines",
			withDescription(
				newCreateBody("Curso", pen),
				"Línea 1\r\n\tLínea 2",
			),
			1,
			nil,
		},
		{
			"20 currencies",
			newCreateBody("Curso", append([]string{pen, usd}, extra...)...),
			20,
			extra,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, forms.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)

			for _, code := range tt.extraCodes {
				insertCurrency(t, app, code, true)
			}

			res := app.Do(t, apitest.Request{
				Method: http.MethodPost,
				Path:   formPath,
				Body:   tt.body,
				Cookie: cookie,
			})
			if res.Status != http.StatusOK || res.Message != successMessage {
				t.Fatalf(
					"POST %s = %d %s, want 200 Success",
					formPath,
					res.Status,
					res.Message,
				)
			}

			var created formJSON
			if err := json.Unmarshal(res.Data, &created); err != nil {
				t.Fatalf("decode form %s: %v", res.Data, err)
			}

			if created.Title != tt.body.Title ||
				len(created.Currencies) != tt.wantCodes {
				t.Errorf(
					"created title %q with %d currencies, want %q with %d",
					created.Title, len(created.Currencies),
					tt.body.Title, tt.wantCodes,
				)
			}
		})
	}
}

func TestCreateRejects(t *testing.T) {
	t.Parallel()

	twentyOne := []string{
		pen, usd, "EUR", gbp, "JPY", "CHF", "CAD", "AUD", "BRL", "CLP", "COP",
		"MXN", "ARS", "BOB", "CNY", "INR", "KRW", "SEK", "NOK", "DKK", "NZD",
	}

	tests := []struct {
		name        string
		body        any
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"an empty title",
			newCreateBody("", pen),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a title one past 200 characters",
			newCreateBody(strings.Repeat("ñ", 201), pen),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a title with a leading space",
			newCreateBody(" Curso", pen),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a title with a line break",
			newCreateBody("Curso\nde verano", pen),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a description with a control character",
			withDescription(newCreateBody("Curso", pen), "Hola\x00"),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a description with a trailing line break",
			withDescription(newCreateBody("Curso", pen), "Hola\n"),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"no currencies",
			newCreateBody("Curso"),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"21 currencies",
			newCreateBody("Curso", twentyOne...),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a repeated currency",
			newCreateBody("Curso", pen, pen),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"an invalid currency code",
			newCreateBody("Curso", "pen"),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"an inactive currency",
			newCreateBody("Curso", pen, eur),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a currency not stored",
			newCreateBody("Curso", gbp),
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			malformedBody,
			`{"title":`,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, forms.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)
			insertCurrency(t, app, eur, false)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPost,
				Path:   formPath,
				Body:   tt.body,
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"POST %s = %d %s, want %d %s",
					tt.name,
					res.Status,
					res.Message,
					tt.wantStatus,
					tt.wantMessage,
				)
			}

			var count int
			if err := app.Server.DB().QueryRowContext(
				t.Context(), "SELECT COUNT(*) FROM forms",
			).Scan(&count); err != nil {
				t.Fatalf("count forms: %v", err)
			}

			if count != 0 {
				t.Errorf(
					"forms stored after a rejected create = %d, want 0",
					count,
				)
			}
		})
	}
}
