package forms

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

type addCurrencyRequest struct {
	validate.IDPath
	validate.CurrencyCodeField
}

// AddCurrency offers an active currency on a form; adding an offered one again
// is a no-op.
func (s server) AddCurrency(c fiber.Ctx) error {
	var params addCurrencyRequest
	if err := c.Bind().URI(&params); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	if err := s.addCurrency(ctx, s.Logger(c), params); err != nil {
		return addCurrencyError(err)
	}

	return api.Success(c, true)
}

func addCurrencyError(err error) error {
	switch {
	case errors.Is(err, ErrCurrencyInactive):
		return api.Error(api.ErrorTypeBadRequest, err)
	default:
		return err
	}
}

func (s server) addCurrency(
	ctx context.Context,
	logger *slog.Logger,
	params addCurrencyRequest,
) error {
	return api.WithTx(ctx, s, logger, func(q *database.Queries) error {
		if _, err := q.GetFormById(ctx, params.ID[:]); err != nil {
			return fmt.Errorf("load form %s: %w", params.ID, err)
		}

		return addCurrencies(ctx, q, params.ID[:], []string{params.Code})
	})
}

// addCurrencies offers each active currency in codes on the form.
func addCurrencies(
	ctx context.Context,
	q *database.Queries,
	formID []byte,
	codes []string,
) error {
	for _, code := range codes {
		currency, err := q.GetCurrencyByCode(ctx, code)
		if err != nil {
			return fmt.Errorf("load currency %s: %w", code, err)
		}

		if !currency.IsActive {
			return fmt.Errorf("currency %s: %w", code, ErrCurrencyInactive)
		}

		if err := q.AddFormCurrency(ctx, database.AddFormCurrencyParams{
			FormID:       formID,
			CurrencyCode: code,
		}); err != nil {
			return fmt.Errorf("add currency %s to form: %w", code, err)
		}
	}

	return nil
}
