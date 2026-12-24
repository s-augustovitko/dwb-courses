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

type donationRequest struct {
	validate.IDPath

	DonationCents int64 `json:"donationCents" validate:"min=0,max=100000000"`
}

// AdminEditDonation replaces the order's donation; zero removes it.
func (s server) AdminEditDonation(c fiber.Ctx) error {
	var body donationRequest
	if err := c.Bind().All(&body); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	view, err := s.changeOrder(ctx, s.Logger(c), orderEdit{
		orderID: body.ID,
		guard:   s.requireEditable,
		change: func(ctx context.Context, tx *sql.Tx, order database.GetOrderByIdRow) error {
			return s.editDonation(
				ctx,
				database.New(tx),
				order,
				body.DonationCents,
			)
		},
	})
	if err != nil {
		return adminEditDonationError(err)
	}

	return api.Success(c, view)
}

func adminEditDonationError(err error) error {
	switch {
	case errors.Is(err, ErrNotEditable):
		return api.Error(api.ErrorTypeConflict, err)
	case errors.Is(err, ErrInvalidSelection):
		return api.Error(api.ErrorTypeBadRequest, err)
	default:
		return err
	}
}

func (s server) editDonation(
	ctx context.Context,
	q *database.Queries,
	order database.GetOrderByIdRow,
	cents int64,
) error {
	_, form, err := loadSubmissionAndForm(ctx, q, order)
	if err != nil {
		return err
	}

	if err := q.ClearOrderDonationItem(ctx, order.ID); err != nil {
		return fmt.Errorf("clear donation: %w", err)
	}

	if cents > 0 {
		err := s.addDonation(
			ctx,
			q,
			form,
			database.CreateOrderDonationItemParams{
				ID: nil, OrderID: order.ID, AmountCents: cents,
			},
		)
		if err != nil {
			return err
		}
	}

	_, err = refreshStatus(ctx, q, order.ID)

	return err
}
