package idtypes

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
	"dwb-courses/internal/validate"
)

type updateRequest struct {
	validate.IDPath
	CommonFields `validate:"validateFn=HoldsLetterDocuments"`
}

// Update updates an id type. Existing registrations are not re-checked against
// the new rules.
func (s server) Update(c fiber.Ctx) error {
	var body updateRequest
	if err := c.Bind().All(&body); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	if err := s.update(ctx, body); err != nil {
		return err
	}

	return api.Success(c, true)
}

func (s server) update(ctx context.Context, body updateRequest) error {
	if err := api.CheckAffectedRows(
		database.New(s.DB()).UpdateIdType(ctx, database.UpdateIdTypeParams{
			ID:           body.ID[:],
			Label:        body.Label,
			AllowLetters: body.AllowLetters,
			MaxLen:       body.MaxLen,
		}),
	); err != nil {
		return fmt.Errorf("update id type %s: %w", body.ID, err)
	}

	return nil
}
