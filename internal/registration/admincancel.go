package registration

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
	"dwb-courses/internal/validate"
)

type cancelRequest struct {
	validate.IDPath

	ConfirmReceivedMoney bool `json:"confirmReceivedMoney"`
}

// AdminCancel cancels a registration and frees its document; money received
// needs explicit confirmation and can still be refunded afterwards.
func (s server) AdminCancel(c fiber.Ctx) error {
	var body cancelRequest
	if err := c.Bind().All(&body); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	view, err := s.changeOrder(ctx, s.Logger(c), orderEdit{
		orderID: body.ID,
		guard:   s.requireEditable,
		change: func(ctx context.Context, tx *sql.Tx, order database.GetOrderByIdRow) error {
			return cancelOrder(
				ctx,
				database.New(tx),
				order,
				body.ConfirmReceivedMoney,
			)
		},
	})
	if err != nil {
		return adminCancelError(err)
	}

	return api.Success(c, view)
}

func adminCancelError(err error) error {
	switch {
	case errors.Is(err, ErrNotEditable), errors.Is(err, ErrMoneyNotConfirmed):
		return api.Error(api.ErrorTypeConflict, err)
	default:
		return err
	}
}

func cancelOrder(
	ctx context.Context,
	q *database.Queries,
	order database.GetOrderByIdRow,
	confirmReceivedMoney bool,
) error {
	if order.AmountPaidCents > 0 && !confirmReceivedMoney {
		return ErrMoneyNotConfirmed
	}

	return markCancelled(ctx, q, order)
}

// markCancelled sets the terminal status, drops the public link and frees the
// document key.
func markCancelled(
	ctx context.Context,
	q *database.Queries,
	order database.GetOrderByIdRow,
) error {
	orderID := api.UUIDString(order.ID)

	err := q.SetOrderStatus(
		ctx,
		database.SetOrderStatusParams{Status: statusCancelled, ID: order.ID},
	)
	if err != nil {
		return fmt.Errorf("cancel order %s: %w", orderID, err)
	}

	if err := q.ClearOrderTokenHash(ctx, order.ID); err != nil {
		return fmt.Errorf("clear token of order %s: %w", orderID, err)
	}

	if err := q.CancelSubmission(ctx, order.SubmissionID); err != nil {
		return fmt.Errorf("cancel submission of order %s: %w", orderID, err)
	}

	return nil
}
