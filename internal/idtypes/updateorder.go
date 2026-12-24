package idtypes

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
	"dwb-courses/internal/validate"
)

type updateOrderRequest struct {
	Items []validate.OrderItem `json:"items" validate:"min=2,max=500,unique=Order,unique=ID,dive"`
}

// UpdateOrder sets the sort order of the active id types; the request must list
// all of them.
func (s server) UpdateOrder(c fiber.Ctx) error {
	var body updateOrderRequest
	if err := c.Bind().Body(&body); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	if err := s.updateOrder(ctx, s.Logger(c), body.Items); err != nil {
		return updateOrderError(err)
	}

	return api.Success(c, true)
}

func updateOrderError(err error) error {
	switch {
	case errors.Is(err, ErrIncompleteOrder):
		return api.Error(api.ErrorTypeBadRequest, err)
	default:
		return err
	}
}

func (s server) updateOrder(
	ctx context.Context,
	logger *slog.Logger,
	items []validate.OrderItem,
) error {
	return api.WithTx(ctx, s, logger, func(q *database.Queries) error {
		active, err := q.ListIdTypes(ctx, true)
		if err != nil {
			return fmt.Errorf("list active id types: %w", err)
		}

		if len(active) != len(items) {
			return ErrIncompleteOrder
		}

		for _, item := range items {
			if err := api.CheckAffectedRows(
				q.SetIdTypeOrder(ctx, database.SetIdTypeOrderParams{
					SortOrder: item.Order,
					ID:        item.ID[:],
				}),
			); err != nil {
				return fmt.Errorf("set order of id type %s: %w", item.ID, err)
			}
		}

		return nil
	})
}
