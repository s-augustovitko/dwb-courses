package registration

import (
	"errors"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/database"
	"dwb-courses/internal/validate"
)

type refundRequest struct {
	validate.IDPath

	AmountCents int64  `json:"amountCents" validate:"required,min=1,max=100000000"`
	Note        string `json:"note"        validate:"required,min=3,max=500,trimmed,multiline"`
	// ExpectedPaidCents is the paid amount the admin saw; another value means
	// the request is stale or repeated.
	ExpectedPaidCents *int64 `json:"expectedPaidCents" validate:"required,min=0"`
}

// AdminAddRefund records a refund up to the net received, also on a cancelled
// order. No money moves through any gateway.
func (s server) AdminAddRefund(c fiber.Ctx) error {
	var body refundRequest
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

		if body.AmountCents > order.AmountPaidCents {
			return paymentRow{}, ErrAboveNetPaid
		}

		return paymentRow{
			method: methodRefund, amountCents: body.AmountCents,
			note: &body.Note, reference: nil, userID: session.UserID,
		}, nil
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	view, err := s.changeOrder(ctx, s.Logger(c), orderEdit{
		orderID: body.ID,
		guard:   s.requireRefundable,
		change:  recordPayment(build),
	})
	if err != nil {
		return adminAddRefundError(err)
	}

	return api.Success(c, view)
}

func adminAddRefundError(err error) error {
	switch {
	case errors.Is(err, ErrNotEditable), errors.Is(err, ErrPaidChanged):
		return api.Error(api.ErrorTypeConflict, err)
	case errors.Is(err, ErrAboveNetPaid):
		return api.Error(api.ErrorTypeBadRequest, err)
	default:
		return err
	}
}
