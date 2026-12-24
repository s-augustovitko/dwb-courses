package forms

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
	"dwb-courses/internal/validate"
)

// GetByID returns a form with its currencies.
func (s server) GetByID(c fiber.Ctx) error {
	var params validate.IDPath
	if err := c.Bind().URI(&params); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().SmCtx(c)
	defer cancel()

	form, err := s.getByID(ctx, params.ID)
	if err != nil {
		return err
	}

	return api.Success(c, form)
}

func (s server) getByID(
	ctx context.Context,
	id uuid.UUID,
) (formResponse, error) {
	q := database.New(s.DB())

	form, err := q.GetFormById(ctx, id[:])
	if err != nil {
		return formResponse{}, fmt.Errorf("load form %s: %w", id, err)
	}

	currencies, err := q.ListFormCurrencies(ctx, id[:])
	if err != nil {
		return formResponse{}, fmt.Errorf(
			"list form %s currencies: %w",
			id,
			err,
		)
	}

	return formResFromDB(form, currencies), nil
}
