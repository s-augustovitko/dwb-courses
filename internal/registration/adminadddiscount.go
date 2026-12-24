package registration

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
	"dwb-courses/internal/validate"
)

type addDiscountRequest struct {
	validate.IDPath

	DiscountID  uuid.UUID `json:"discountId"  validate:"required"`
	AmountCents *int64    `json:"amountCents" validate:"omitempty,min=1,max=100000000"`
}

// AdminAddDiscount adds an OTHER discount of the form to the registration,
// optionally overriding its amount.
func (s server) AdminAddDiscount(c fiber.Ctx) error {
	var body addDiscountRequest
	if err := c.Bind().All(&body); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	view, err := s.changeOrder(ctx, s.Logger(c), orderEdit{
		orderID: body.ID,
		guard:   s.requireEditable,
		change: func(ctx context.Context, tx *sql.Tx, order database.GetOrderByIdRow) error {
			return addManualDiscount(ctx, database.New(tx), order, body)
		},
	})
	if err != nil {
		return adminAddDiscountError(err)
	}

	return api.Success(c, view)
}

func adminAddDiscountError(err error) error {
	switch {
	case errors.Is(err, ErrNotEditable):
		return api.Error(api.ErrorTypeConflict, err)
	case errors.Is(err, ErrDiscountNotManual),
		errors.Is(err, ErrInvalidSelection):
		return api.Error(api.ErrorTypeBadRequest, err)
	default:
		return err
	}
}

func addManualDiscount(
	ctx context.Context,
	q *database.Queries,
	order database.GetOrderByIdRow,
	body addDiscountRequest,
) error {
	sub, err := loadSubmission(ctx, q, order)
	if err != nil {
		return err
	}

	manual, err := q.GetDiscountById(ctx, body.DiscountID[:])
	if err != nil {
		return fmt.Errorf("load discount %s: %w", body.DiscountID, err)
	}

	if !bytes.Equal(manual.FormID, sub.FormID) || !manual.IsActive ||
		isAutomatic(manual.DiscountType) {
		return ErrDiscountNotManual
	}

	amount, err := discountAmount(ctx, q, database.GetDiscountPriceParams{
		DiscountID: manual.ID, CurrencyCode: order.CurrencyCode,
	}, body.AmountCents)
	if err != nil {
		return err
	}

	if err := addDiscountLine(ctx, q, database.CreateOrderDiscountItemParams{
		ID:           nil,
		OrderID:      order.ID,
		DiscountID:   manual.ID,
		NameSnapshot: manual.Name,
		AmountCents:  amount,
	}); err != nil {
		return err
	}

	if err := requireDiscountsWithinItems(ctx, q, order.ID); err != nil {
		return err
	}

	_, err = refreshStatus(ctx, q, order.ID)

	return err
}

func discountAmount(
	ctx context.Context,
	q *database.Queries,
	catalog database.GetDiscountPriceParams,
	override *int64,
) (int64, error) {
	if override != nil {
		return *override, nil
	}

	price, err := q.GetDiscountPrice(ctx, catalog)
	if err != nil {
		return 0, fmt.Errorf("load discount price: %w", err)
	}

	return price.AmountCents, nil
}
