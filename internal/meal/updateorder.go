package meal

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
	validate.WithFormPath

	Items []validate.OrderItem `json:"items" validate:"min=2,max=500,unique=Order,unique=ID,dive"`
}

// UpdateOrder sets the sort order of the form's active meals; the request
// must list all of them.
func (s server) UpdateOrder(c fiber.Ctx) error {
	var body updateOrderRequest
	if err := c.Bind().All(&body); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	if err := s.updateOrder(ctx, s.Logger(c), body); err != nil {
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
	body updateOrderRequest,
) error {
	return api.WithTx(ctx, s, logger, func(q *database.Queries) error {
		active, err := q.ListMealsByForm(
			ctx,
			database.ListMealsByFormParams{
				FormID:   body.FormID[:],
				IsActive: true,
			},
		)
		if err != nil {
			return fmt.Errorf(
				"list active meals of form %s: %w",
				body.FormID,
				err,
			)
		}

		if len(active) != len(body.Items) {
			return ErrIncompleteOrder
		}

		for _, item := range body.Items {
			if err := api.CheckAffectedRows(
				q.SetMealOrder(ctx, database.SetMealOrderParams{
					SortOrder: item.Order,
					ID:        item.ID[:],
					FormID:    body.FormID[:],
				}),
			); err != nil {
				return fmt.Errorf(
					"set order of meal %s: %w",
					item.ID,
					err,
				)
			}
		}

		return nil
	})
}
