package discount_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/discount"
)

const maxAmount = 100000000

func TestCreateStoresTheDiscountLast(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body fieldsBody
		want discountJSON
	}{
		{
			"other discount",
			fieldsBody{
				DiscountType: typeOther,
				Name:         beca,
				HintText:     "Para estudiantes",
				Prices:       prices(5000, 1500),
				CutoffDate:   "",
			},
			discountJSON{
				ID:           "",
				DiscountType: typeOther,
				Name:         beca,
				HintText:     "Para estudiantes",
				SortOrder:    2,
				CutoffDate:   "",
				IsActive:     true,
				Prices:       prices(5000, 1500),
			},
		},
		{
			"early bird cutoff is answered in UTC",
			fieldsBody{
				DiscountType: typeEarlyBird,
				Name:         "Preventa",
				HintText:     "",
				Prices:       prices(1, 1),
				CutoffDate:   cutoffLima,
			},
			discountJSON{
				ID:           "",
				DiscountType: typeEarlyBird,
				Name:         "Preventa",
				HintText:     "",
				SortOrder:    2,
				CutoffDate:   cutoff,
				IsActive:     true,
				Prices:       prices(1, 1),
			},
		},
		{
			"meals included stores zero amounts",
			fieldsBody{
				DiscountType: typeMealsIncluded,
				Name:         comidas,
				HintText:     "",
				Prices:       prices(0, 700),
				CutoffDate:   "",
			},
			discountJSON{
				ID:           "",
				DiscountType: typeMealsIncluded,
				Name:         comidas,
				HintText:     "",
				SortOrder:    2,
				CutoffDate:   "",
				IsActive:     true,
				Prices:       prices(0, 0),
			},
		},
		{
			"unicode texts and amounts at their limits",
			fieldsBody{
				DiscountType: typeAllSessions,
				Name:         strings.Repeat("é", 100),
				HintText:     strings.Repeat("ñ", 64),
				Prices:       prices(maxAmount, maxAmount),
				CutoffDate:   "",
			},
			discountJSON{
				ID:           "",
				DiscountType: typeAllSessions,
				Name:         strings.Repeat("é", 100),
				HintText:     strings.Repeat("ñ", 64),
				SortOrder:    2,
				CutoffDate:   "",
				IsActive:     true,
				Prices:       prices(maxAmount, maxAmount),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, discount.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)
			formID := newForm(t, app)
			newDiscount(t, app, formID, discountRow{
				name:      existing,
				sortOrder: 1,
				active:    true,
			})

			res := app.Do(t, apitest.Request{
				Method: http.MethodPost,
				Path:   discountPath(formID),
				Body:   tt.body,
				Cookie: cookie,
			})
			if res.Status != http.StatusOK || res.Message != successMessage {
				t.Fatalf(
					"create %+v = %d %s, want 200 Success",
					tt.body,
					res.Status,
					res.Message,
				)
			}

			var got discountJSON
			if err := json.Unmarshal(res.Data, &got); err != nil {
				t.Fatalf("decode discount %s: %v", res.Data, err)
			}

			if _, err := uuid.Parse(got.ID); err != nil {
				t.Errorf("create id = %q, want a UUID", got.ID)
			}

			got.ID = ""
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("create %+v = %+v, want %+v", tt.body, got, tt.want)
			}
		})
	}
}

func TestCreateRejects(t *testing.T) {
	t.Parallel()

	valid := func(change func(*fieldsBody)) fieldsBody {
		body := fieldsBody{
			DiscountType: typeOther,
			Name:         beca,
			HintText:     "",
			Prices:       prices(100, 100),
			CutoffDate:   "",
		}
		change(&body)

		return body
	}

	tests := []struct {
		name string
		body any
	}{
		{"malformed JSON", `{"name":`},
		{
			"unknown type",
			valid(func(b *fieldsBody) { b.DiscountType = "PERCENT" }),
		},
		{
			"lowercase type",
			valid(func(b *fieldsBody) { b.DiscountType = "other" }),
		},
		{"missing name", valid(func(b *fieldsBody) { b.Name = "" })},
		{
			"name one past the limit",
			valid(func(b *fieldsBody) { b.Name = strings.Repeat("é", 101) }),
		},
		{
			"hint one past the limit",
			valid(func(b *fieldsBody) { b.HintText = strings.Repeat("ñ", 65) }),
		},
		{
			"early bird without cutoff",
			valid(func(b *fieldsBody) { b.DiscountType = typeEarlyBird }),
		},
		{
			"early bird cutoff in the past",
			valid(func(b *fieldsBody) {
				b.DiscountType = typeEarlyBird
				b.CutoffDate = yesterday.Format(time.RFC3339)
			}),
		},
		{
			"early bird cutoff past the window",
			valid(func(b *fieldsBody) {
				b.DiscountType, b.CutoffDate = typeEarlyBird, tooLate
			}),
		},
		{
			"name with a leading space",
			valid(func(b *fieldsBody) { b.Name = " Beca" }),
		},
		{
			"hint with a bidi override",
			valid(func(b *fieldsBody) { b.HintText = "a\u202eb" }),
		},
		{
			"cutoff on another type",
			valid(
				func(b *fieldsBody) { b.CutoffDate = cutoff },
			),
		},
		{
			"zero amount",
			valid(func(b *fieldsBody) { b.Prices = prices(0, 100) }),
		},
		{
			"negative amount",
			valid(func(b *fieldsBody) {
				b.DiscountType = typeMealsIncluded
				b.Prices = prices(-1, 0)
			}),
		},
		{
			"amount one past the limit",
			valid(func(b *fieldsBody) { b.Prices = prices(maxAmount+1, 1) }),
		},
		{"no prices", valid(func(b *fieldsBody) { b.Prices = nil })},
		{
			"a currency the form does not offer",
			valid(func(b *fieldsBody) {
				b.Prices = []priceJSON{
					{CurrencyCode: pen, AmountCents: 1},
					{CurrencyCode: eur, AmountCents: 1},
				}
			}),
		},
		{
			"a missing form currency",
			valid(func(b *fieldsBody) { b.Prices = prices(1, 1)[:1] }),
		},
		{
			"duplicate currencies",
			valid(func(b *fieldsBody) {
				b.Prices = []priceJSON{
					{CurrencyCode: pen, AmountCents: 1},
					{CurrencyCode: pen, AmountCents: 2},
				}
			}),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, discount.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)
			formID := newForm(t, app)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPost,
				Path:   discountPath(formID),
				Body:   tt.body,
				Cookie: cookie,
			})
			if res.Status != http.StatusBadRequest ||
				res.Message != string(api.ErrorTypeBadRequest) {
				t.Errorf(
					"create %+v = %d %s, want 400 BAD_REQUEST",
					tt.body,
					res.Status,
					res.Message,
				)
			}

			if got := listDiscounts(t, app, cookie, discountPath(formID)); len(
				got,
			) != 0 {
				t.Errorf(
					"discounts after a rejected create = %+v, want none",
					got,
				)
			}
		})
	}
}

func TestCreateRejectsAnUnknownForm(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		path        string
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"a form not stored",
			discountPath(uuid.New()),
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"an invalid form id",
			"/api/v1/form/not-a-uuid/discount",
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, discount.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPost,
				Path:   tt.path,
				Body: fieldsBody{
					DiscountType: typeOther,
					Name:         beca,
					HintText:     "",
					Prices:       prices(1, 1),
					CutoffDate:   "",
				},
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"POST %s = %d %s, want %d %s",
					tt.path,
					res.Status,
					res.Message,
					tt.wantStatus,
					tt.wantMessage,
				)
			}
		})
	}
}
