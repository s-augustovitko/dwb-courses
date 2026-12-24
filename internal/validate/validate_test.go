package validate_test

import (
	"errors"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"dwb-courses/internal/config"
	"dwb-courses/internal/validate"
)

const usd = "USD"

func TestSharedFieldsValidate(t *testing.T) {
	t.Parallel()

	validID := uuid.New()

	tests := []struct {
		name    string
		in      any
		wantErr bool
	}{
		{"id", validate.IDPath{ID: validID}, false},
		{"nil id", validate.IDPath{ID: uuid.Nil}, true},
		{"order at the minimum", validate.OrderField{Order: 1}, false},
		{"order zero", validate.OrderField{Order: 0}, true},
		{"order at the maximum", validate.OrderField{Order: 1000000}, false},
		{
			"order one past the maximum",
			validate.OrderField{Order: 1000001},
			true,
		},
		{
			"order item",
			validate.OrderItem{
				Order: 1,
				ID:    validID,
			},
			false,
		},
		{
			"order item without id",
			validate.OrderItem{
				Order: 1,
				ID:    uuid.Nil,
			},
			true,
		},
		{
			"form item",
			validate.FormItemPath{
				ID:     validID,
				FormID: validID,
			},
			false,
		},
		{
			"form item without form",
			validate.FormItemPath{
				ID:     validID,
				FormID: uuid.Nil,
			},
			true,
		},
		{"currency code", validate.CurrencyCodeField{Code: "PEN"}, false},
		{
			"lowercase currency code",
			validate.CurrencyCodeField{Code: "pen"},
			true,
		},
		{
			"currency code not in ISO 4217",
			validate.CurrencyCodeField{Code: "ABC"},
			true,
		},
		{
			"currency code with a digit",
			validate.CurrencyCodeField{Code: "P3N"},
			true,
		},
		{
			"currency code with an accent",
			validate.CurrencyCodeField{Code: "PÉN"},
			true,
		},
		{
			"two-letter currency code",
			validate.CurrencyCodeField{Code: "PE"},
			true,
		},
		{
			"four-letter currency code",
			validate.CurrencyCodeField{Code: "PENN"},
			true,
		},
		{
			"mixed-case currency code",
			validate.CurrencyCodeField{Code: "Pen"},
			true,
		},
		{
			"price with a currency not in ISO 4217",
			validate.PriceField{CurrencyCode: "XYZ", AmountCents: 1},
			true,
		},
		{
			"price with a lowercase currency",
			validate.PriceField{CurrencyCode: "usd", AmountCents: 1},
			true,
		},
		{"empty currency code", validate.CurrencyCodeField{Code: ""}, true},
		{
			"free price",
			validate.PriceField{CurrencyCode: usd, AmountCents: 0},
			false,
		},
		{
			"price at the maximum",
			validate.PriceField{CurrencyCode: usd, AmountCents: 100000000},
			false,
		},
		{
			"price one past the maximum",
			validate.PriceField{CurrencyCode: usd, AmountCents: 100000001},
			true,
		},
		{
			"negative price",
			validate.PriceField{CurrencyCode: usd, AmountCents: -1},
			true,
		},
		{
			"price without currency",
			validate.PriceField{CurrencyCode: "", AmountCents: 100},
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var cfg config.Config

			v := validate.StructValidator{Validator: validate.New(&cfg)}

			err := v.Validate(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf(
					"Validate(%+v) error = %v, want error %v",
					tt.in,
					err,
					tt.wantErr,
				)
			}

			if _, ok := errors.AsType[validator.ValidationErrors](
				err,
			); tt.wantErr &&
				!ok {
				t.Errorf(
					"Validate(%+v) error = %T, want validator.ValidationErrors",
					tt.in,
					err,
				)
			}
		})
	}
}
