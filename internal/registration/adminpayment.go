package registration

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/database"
	"dwb-courses/internal/validate"
)

type paymentRequest struct {
	validate.IDPath

	Method            string  `json:"method"            validate:"required,oneof=CASH BANK_TRANSFER YAPE PLIN OTHER"`
	AmountCents       int64   `json:"amountCents"       validate:"required,min=1,max=100000000"`
	Note              *string `json:"note"              validate:"omitempty,max=500,trimmed,multiline"`
	ProviderReference *string `json:"providerReference" validate:"omitempty,max=100,trimmed,singleline"`
	// ExpectedPaidCents is the paid amount the staff saw; another value means
	// the request is stale or repeated.
	ExpectedPaidCents *int64 `json:"expectedPaidCents" validate:"required,min=0"`
}

type paymentRow struct {
	method      string
	amountCents int64
	note        *string
	reference   *string
	userID      uuid.UUID
}

// AdminAddPayment records a payment made outside the website; it cannot exceed
// the balance.
func (s server) AdminAddPayment(c fiber.Ctx) error {
	var body paymentRequest
	if err := c.Bind().All(&body); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	session, ok := auth.GetSessionLocals(c)
	if !ok {
		return api.Error(api.ErrorTypeUnauthorized, nil)
	}

	build := func(order database.GetOrderByIdRow) (paymentRow, error) {
		if *body.ExpectedPaidCents != order.AmountPaidCents {
			return paymentRow{}, ErrPaidChanged
		}

		if body.AmountCents > order.TotalAmountCents-order.AmountPaidCents {
			return paymentRow{}, ErrAboveBalance
		}

		return paymentRow{
			method:      body.Method,
			amountCents: body.AmountCents,
			note:        body.Note,
			reference:   body.ProviderReference,
			userID:      session.UserID,
		}, nil
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	view, err := s.changeOrder(ctx, s.Logger(c), orderEdit{
		orderID: body.ID,
		guard:   s.requireEditable,
		change:  recordPayment(build),
	})
	if err != nil {
		return adminAddPaymentError(err)
	}

	return api.Success(c, view)
}

func adminAddPaymentError(err error) error {
	switch {
	case errors.Is(err, ErrNotEditable), errors.Is(err, ErrPaidChanged):
		return api.Error(api.ErrorTypeConflict, err)
	case errors.Is(err, ErrAboveBalance):
		return api.Error(api.ErrorTypeBadRequest, err)
	default:
		return err
	}
}

// recordPayment is the change that stores the ledger row build returns and
// refreshes the order status.
func recordPayment(
	build func(order database.GetOrderByIdRow) (paymentRow, error),
) orderChange {
	return func(ctx context.Context, tx *sql.Tx, order database.GetOrderByIdRow) error {
		q := database.New(tx)

		row, err := build(order)
		if err != nil {
			return err
		}

		if err := insertPayment(ctx, q, order.ID, row); err != nil {
			return err
		}

		_, err = refreshStatus(ctx, q, order.ID)

		return err
	}
}

func insertPayment(
	ctx context.Context,
	q *database.Queries,
	orderID []byte,
	row paymentRow,
) error {
	id, err := uuid.NewV7()
	if err != nil {
		return fmt.Errorf("new payment id: %w", err)
	}

	_, err = q.CreateManualPayment(ctx, database.CreateManualPaymentParams{
		ID:                id[:],
		OrderID:           orderID,
		AmountCents:       row.amountCents,
		Method:            row.method,
		ProviderReference: nullString(row.reference),
		RecordedBy:        row.userID[:],
		Note:              nullString(row.note),
	})
	if err != nil {
		return fmt.Errorf("insert %s payment: %w", row.method, err)
	}

	return nil
}
