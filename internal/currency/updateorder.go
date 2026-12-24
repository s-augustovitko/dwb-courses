package currency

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

type updateOrderRequestItem struct {
	validate.CurrencyCodeField
	validate.OrderField
}

type updateOrderRequest struct {
	Items []updateOrderRequestItem `json:"items" validate:"min=2,max=500,unique=Order,unique=Code,dive"`
}

// UpdateOrder sets the sort order of the active currencies; the request must
// list all of them.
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
	items []updateOrderRequestItem,
) error {
	return api.WithTx(ctx, s, logger, func(q *database.Queries) error {
		active, err := q.ListCurrencies(ctx, true)
		if err != nil {
			return fmt.Errorf("list active currencies: %w", err)
		}

		if len(active) != len(items) {
			return ErrIncompleteOrder
		}

		for _, item := range items {
			if err := api.CheckAffectedRows(
				q.SetCurrencyOrder(ctx, database.SetCurrencyOrderParams{
					SortOrder: item.Order,
					Code:      item.Code,
				}),
			); err != nil {
				return fmt.Errorf(
					"set order of currency %s: %w",
					item.Code,
					err,
				)
			}
		}

		return nil
	})
}
