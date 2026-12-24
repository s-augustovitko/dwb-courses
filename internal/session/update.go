package session

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
	"dwb-courses/internal/pricing"
	"dwb-courses/internal/validate"
)

type updateRequest struct {
	validate.FormItemPath
	CommonFields
}

// Update updates a session and replaces its prices.
func (s server) Update(c fiber.Ctx) error {
	var body updateRequest
	if err := c.Bind().All(&body); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	if err := s.update(ctx, s.Logger(c), body); err != nil {
		return updateError(err)
	}

	return api.Success(c, true)
}

func updateError(err error) error {
	switch {
	case errors.Is(err, validate.ErrDateOutOfRange),
		errors.Is(err, pricing.ErrPricesMismatch):
		return api.Error(api.ErrorTypeBadRequest, err)
	default:
		return err
	}
}

func (s server) update(
	ctx context.Context,
	logger *slog.Logger,
	body updateRequest,
) error {
	return api.WithTx(ctx, s, logger, func(q *database.Queries) error {
		stored, err := q.GetSessionById(ctx, body.ID[:])
		if err != nil {
			return fmt.Errorf("load session %s: %w", body.ID, err)
		}

		if err := validate.CheckDate(
			body.SessionDate,
			sql.NullInt64{Int64: stored.SessionDate, Valid: true},
		); err != nil {
			return err
		}

		if err := api.CheckAffectedRows(
			q.UpdateSession(ctx, database.UpdateSessionParams{
				Name:        body.Name,
				HintText:    body.HintText,
				SessionDate: body.SessionDate.UTC().Unix(),
				ID:          body.ID[:],
				FormID:      body.FormID[:],
			}),
		); err != nil {
			return fmt.Errorf(
				"update session %s of form %s: %w",
				body.ID,
				body.FormID,
				err,
			)
		}

		return replacePrices(ctx, q, body.FormItemPath, body.Prices)
	})
}
