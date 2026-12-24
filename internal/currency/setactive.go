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

type setActiveRequest struct {
	validate.CurrencyCodeField

	Active bool `json:"active"`
}

// SetActive activates or deactivates a currency; the default stays active.
func (s server) SetActive(c fiber.Ctx) error {
	var body setActiveRequest
	if err := c.Bind().All(&body); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	if err := s.setActive(ctx, s.Logger(c), body); err != nil {
		return setActiveError(err)
	}

	return api.Success(c, true)
}

func setActiveError(err error) error {
	switch {
	case errors.Is(err, ErrDefaultInactive):
		return api.Error(api.ErrorTypeConflict, err)
	default:
		return err
	}
}

// setActive moves the currency to the end of its new list, leaving one already
// in that state in place; deactivating it removes it from every form.
func (s server) setActive(
	ctx context.Context,
	logger *slog.Logger,
	body setActiveRequest,
) error {
	return api.WithTx(ctx, s, logger, func(q *database.Queries) error {
		current, err := q.GetCurrencyByCode(ctx, body.Code)
		if err != nil {
			return fmt.Errorf("load currency %s: %w", body.Code, err)
		}

		if current.IsDefault && !body.Active {
			return ErrDefaultInactive
		}

		if current.IsActive == body.Active {
			return nil
		}

		nextOrder, err := q.GetNextCurrencySortOrder(ctx, body.Active)
		if err != nil {
			return fmt.Errorf("next currency sort order: %w", err)
		}

		if !body.Active {
			err := q.RemoveFormCurrenciesByCurrencyCode(ctx, body.Code)
			if err != nil {
				return fmt.Errorf(
					"remove currency %s from forms: %w",
					body.Code,
					err,
				)
			}
		}

		if err := q.SetCurrencyActive(ctx, database.SetCurrencyActiveParams{
			IsActive:  body.Active,
			SortOrder: nextOrder,
			Code:      body.Code,
		}); err != nil {
			return fmt.Errorf("set currency %s active: %w", body.Code, err)
		}

		return nil
	})
}
