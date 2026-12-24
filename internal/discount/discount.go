package discount

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/database"
	"dwb-courses/internal/pricing"
	"dwb-courses/internal/validate"
)

// Errors returned by the discount logic.
var (
	ErrCutoffPast = errors.New(
		"an early bird cutoff must be in the future unless it is the stored one",
	)
	ErrIncompleteOrder = errors.New(
		"the order must list every active discount of the form",
	)
)

// Router registers discount routes.
func Router(router fiber.Router, srv api.Server) {
	s := server{srv}
	r := router.Group("/form/:formId/discount")

	r.Get("", auth.Guard(s, auth.PermissionRead, s.List))

	r.Post("", auth.Guard(s, auth.PermissionWrite, s.Create))
	r.Put("/:id", auth.Guard(s, auth.PermissionWrite, s.Update))
	r.Patch("/order", auth.Guard(s, auth.PermissionWrite, s.UpdateOrder))
	r.Patch("/:id/active", auth.Guard(s, auth.PermissionWrite, s.SetActive))
}

type server struct {
	api.Server
}

// Type is a discount type, as stored in discounts.discount_type; only OTHER is
// applied by staff, the others follow the selection.
type Type string

// The discount types used in code.
const (
	TypeOther         Type = "OTHER"
	TypeMealsIncluded Type = "MEALS_INCLUDED"
)

type discountResponse struct {
	ID           string          `json:"id"`
	DiscountType Type            `json:"discountType"`
	Name         string          `json:"name"`
	HintText     string          `json:"hintText"`
	SortOrder    int64           `json:"sortOrder"`
	CutoffDate   *time.Time      `json:"cutoffDate,omitempty"`
	IsActive     bool            `json:"isActive"`
	Prices       []pricing.Price `json:"prices"`
}

func discountResFromDB(
	discount database.Discount,
	prices pricing.ByItem,
) discountResponse {
	return discountResponse{
		ID:           api.UUIDString(discount.ID),
		DiscountType: Type(discount.DiscountType),
		Name:         discount.Name,
		HintText:     discount.HintText,
		SortOrder:    discount.SortOrder,
		CutoffDate:   api.FromNullUnix(discount.CutoffDate),
		IsActive:     discount.IsActive,
		Prices:       prices.PricesFor(discount.ID),
	}
}

// CommonFields holds the discount fields shared by create and update; requests
// embed it with validate:"validateFn=HasAmounts".
type CommonFields struct {
	DiscountType Type `json:"discountType" validate:"required,oneof=OTHER ALL_SESSIONS EARLY_BIRD MEALS_INCLUDED"`

	Name     string                `json:"name"     validate:"required,max=100,trimmed,singleline"`
	HintText string                `json:"hintText" validate:"max=64,trimmed,singleline"`
	Prices   []validate.PriceField `json:"prices"   validate:"required,max=20,unique=CurrencyCode,dive"`

	//nolint:lll // struct tags cannot be wrapped
	CutoffDate *time.Time `json:"cutoffDate,omitempty" validate:"required_if=DiscountType EARLY_BIRD,excluded_unless=DiscountType EARLY_BIRD"`
}

// HasAmounts reports whether every price is at least one cent; a
// MEALS_INCLUDED discount needs none, its value is the selected meals' total.
func (f CommonFields) HasAmounts() bool {
	if f.DiscountType == TypeMealsIncluded {
		return true
	}

	for _, price := range f.Prices {
		if price.AmountCents < 1 {
			return false
		}
	}

	return true
}

// storedPrices are the prices to store: MEALS_INCLUDED amounts are zero.
func storedPrices(fields CommonFields) []validate.PriceField {
	if fields.DiscountType != TypeMealsIncluded {
		return fields.Prices
	}

	prices := make([]validate.PriceField, 0, len(fields.Prices))
	for _, price := range fields.Prices {
		prices = append(prices, validate.PriceField{
			CurrencyCode: price.CurrencyCode,
			AmountCents:  0,
		})
	}

	return prices
}

// checkCutoff rejects a cutoff that is not in the future or is outside the
// allowed range, unless it is the stored one.
func checkCutoff(cutoff *time.Time, stored sql.NullInt64) error {
	if cutoff == nil || cutoffToDB(cutoff) == stored {
		return nil
	}

	if !cutoff.After(api.Now()) {
		return ErrCutoffPast
	}

	return validate.CheckDate(*cutoff, stored)
}

func cutoffToDB(cutoff *time.Time) sql.NullInt64 {
	if cutoff == nil {
		return sql.NullInt64{Int64: 0, Valid: false}
	}

	return sql.NullInt64{Int64: cutoff.UTC().Unix(), Valid: true}
}

func replacePrices(
	ctx context.Context,
	q *database.Queries,
	item validate.FormItemPath,
	prices []validate.PriceField,
) error {
	discountID := item.ID[:]

	err := pricing.ReplacePrices(ctx, q, pricing.Replacement{
		FormID:    item.FormID[:],
		Prices:    prices,
		DeleteAll: func() error { return q.DeleteDiscountPrices(ctx, discountID) },
		InsertOne: func(price validate.PriceField) error {
			return q.InsertDiscountPrice(
				ctx,
				database.InsertDiscountPriceParams{
					DiscountID:   discountID,
					CurrencyCode: price.CurrencyCode,
					AmountCents:  price.AmountCents,
				},
			)
		},
	})
	if err != nil {
		return fmt.Errorf(
			"replace prices of discount %s: %w",
			api.UUIDString(discountID),
			err,
		)
	}

	return nil
}
