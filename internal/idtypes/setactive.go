package idtypes

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
	"dwb-courses/internal/validate"
)

type setActiveRequest struct {
	validate.IDPath

	Active bool `json:"active"`
}

// SetActive activates or deactivates an id type, moving it to the group's end.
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

// setActive leaves an id type already in the requested state where it is.
func (s server) setActive(
	ctx context.Context,
	logger *slog.Logger,
	body setActiveRequest,
) error {
	return api.WithTx(ctx, s, logger, func(q *database.Queries) error {
		current, err := q.GetIdTypeById(ctx, body.ID[:])
		if err != nil {
			return fmt.Errorf("load id type %s: %w", body.ID, err)
		}

		if current.IsActive == body.Active {
			return nil
		}

		nextOrder, err := q.GetNextIdTypeSortOrder(ctx, body.Active)
		if err != nil {
			return fmt.Errorf("next id type sort order: %w", err)
		}

		if err := q.SetIdTypeActive(ctx, database.SetIdTypeActiveParams{
			IsActive:  body.Active,
			SortOrder: nextOrder,
			ID:        body.ID[:],
		}); err != nil {
			return fmt.Errorf("set id type %s active: %w", body.ID, err)
		}

		return nil
	})
}
