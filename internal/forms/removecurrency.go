package forms

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
	"dwb-courses/internal/validate"
)

type removeCurrencyRequest struct {
	validate.IDPath
	validate.CurrencyCodeField
}

// RemoveCurrency stops offering a currency on a form, which keeps at least one.
func (s server) RemoveCurrency(c fiber.Ctx) error {
	var params removeCurrencyRequest
	if err := c.Bind().URI(&params); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	if err := s.removeCurrency(ctx, s.Logger(c), params); err != nil {
		return removeCurrencyError(err)
	}

	return api.Success(c, true)
}

func removeCurrencyError(err error) error {
	switch {
	case errors.Is(err, ErrCurrencyNotOffered):
		return api.Error(api.ErrorTypeNotFound, err)
	case errors.Is(err, ErrLastCurrency):
		return api.Error(api.ErrorTypeConflict, err)
	default:
		return err
	}
}

func (s server) removeCurrency(
	ctx context.Context,
	logger *slog.Logger,
	params removeCurrencyRequest,
) error {
	return api.WithTx(ctx, s, logger, func(q *database.Queries) error {
		offered, err := q.ListFormCurrencies(ctx, params.ID[:])
		if err != nil {
			return fmt.Errorf("list form %s currencies: %w", params.ID, err)
		}

		isOffered := slices.ContainsFunc(
			offered,
			func(row database.ListFormCurrenciesRow) bool {
				return row.CurrencyCode == params.Code
			},
		)
		if !isOffered {
			return fmt.Errorf("form %s: %w", params.ID, ErrCurrencyNotOffered)
		}

		if len(offered) == 1 {
			return fmt.Errorf("form %s: %w", params.ID, ErrLastCurrency)
		}

		if err := q.RemoveFormCurrency(ctx, database.RemoveFormCurrencyParams{
			FormID:       params.ID[:],
			CurrencyCode: params.Code,
		}); err != nil {
			return fmt.Errorf(
				"remove currency %s from form %s: %w",
				params.Code,
				params.ID,
				err,
			)
		}

		return nil
	})
}
