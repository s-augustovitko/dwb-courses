package discount

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
	"dwb-courses/internal/validate"
)

type setActiveRequest struct {
	validate.FormItemPath

	Active bool `json:"active"`
}

// SetActive activates or deactivates a discount, moving it to the group's end.
func (s server) SetActive(c fiber.Ctx) error {
	var body setActiveRequest
	if err := c.Bind().All(&body); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	if err := s.setActive(ctx, s.Logger(c), body); err != nil {
		return err
	}

	return api.Success(c, true)
}

// setActive leaves a discount already in the requested state where it is.
func (s server) setActive(
	ctx context.Context,
	logger *slog.Logger,
	body setActiveRequest,
) error {
	return api.WithTx(ctx, s, logger, func(q *database.Queries) error {
		current, err := q.GetDiscountById(ctx, body.ID[:])
		if err != nil {
			return fmt.Errorf("load discount %s: %w", body.ID, err)
		}

		if !bytes.Equal(current.FormID, body.FormID[:]) {
			return fmt.Errorf(
				"discount %s in form %s: %w",
				body.ID,
				body.FormID,
				sql.ErrNoRows,
			)
		}

		if current.IsActive == body.Active {
			return nil
		}

		nextOrder, err := q.GetNextDiscountSortOrder(
			ctx,
			database.GetNextDiscountSortOrderParams{
				FormID:   body.FormID[:],
				IsActive: body.Active,
			},
		)
		if err != nil {
			return fmt.Errorf("next discount sort order: %w", err)
		}

		if err := api.CheckAffectedRows(
			q.SetDiscountActive(ctx, database.SetDiscountActiveParams{
				IsActive:  body.Active,
				SortOrder: nextOrder,
				ID:        body.ID[:],
				FormID:    body.FormID[:],
			}),
		); err != nil {
			return fmt.Errorf("set discount %s active: %w", body.ID, err)
		}

		return nil
	})
}
