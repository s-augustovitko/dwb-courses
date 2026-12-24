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

type discountLinePath struct {
	validate.IDPath

	LineID uuid.UUID `uri:"lineId" validate:"required"`
}

// AdminRemoveDiscount removes a manual discount line; automatic ones follow the
// selection instead.
func (s server) AdminRemoveDiscount(c fiber.Ctx) error {
	var params discountLinePath
	if err := c.Bind().URI(&params); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	view, err := s.changeOrder(ctx, s.Logger(c), orderEdit{
		orderID: params.ID,
		guard:   s.requireEditable,
		change: func(ctx context.Context, tx *sql.Tx, order database.GetOrderByIdRow) error {
			q := database.New(tx)

			if err := removeManualDiscount(
				ctx,
				q,
				order.ID,
				params.LineID,
			); err != nil {
				return err
			}

			_, err := refreshStatus(ctx, q, order.ID)

			return err
		},
	})
	if err != nil {
		return adminRemoveDiscountError(err)
	}

	return api.Success(c, view)
}

func adminRemoveDiscountError(err error) error {
	switch {
	case errors.Is(err, ErrNotEditable), errors.Is(err, ErrDiscountAutomatic):
		return api.Error(api.ErrorTypeConflict, err)
	case errors.Is(err, ErrDiscountLineNotFound):
		return api.Error(api.ErrorTypeNotFound, err)
	default:
		return err
	}
}

func removeManualDiscount(
	ctx context.Context,
	q *database.Queries,
	orderID []byte,
	lineID uuid.UUID,
) error {
	lines, err := q.ListOrderDiscountLines(ctx, orderID)
	if err != nil {
		return fmt.Errorf("list order discount lines: %w", err)
	}

	for _, line := range lines {
		if !bytes.Equal(line.ID, lineID[:]) {
			continue
		}

		if isAutomatic(line.DiscountType) {
			return ErrDiscountAutomatic
		}

		if err := q.DeleteOrderDiscountItem(ctx, line.ID); err != nil {
			return fmt.Errorf("delete discount line %s: %w", lineID, err)
		}

		return nil
	}

	return ErrDiscountLineNotFound
}
