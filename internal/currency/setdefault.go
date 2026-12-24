package currency

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
	"dwb-courses/internal/validate"
)

// SetDefault makes an active currency the default. Forms that do not offer it
// become foreigner-only: LOCAL registrants pay in the default currency.
func (s server) SetDefault(c fiber.Ctx) error {
	var params validate.CurrencyCodeField
	if err := c.Bind().URI(&params); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	if err := s.setDefault(ctx, s.Logger(c), params.Code); err != nil {
		return err
	}

	return api.Success(c, true)
}

func (s server) setDefault(
	ctx context.Context,
	logger *slog.Logger,
	code string,
) error {
	return api.WithTx(ctx, s, logger, func(q *database.Queries) error {
		if _, err := q.GetActiveCurrencyByCode(ctx, code); err != nil {
			return fmt.Errorf("load active currency %s: %w", code, err)
		}

		if err := q.ClearDefaultCurrency(ctx); err != nil {
			return fmt.Errorf("clear default currency: %w", err)
		}

		if err := q.SetDefaultCurrency(ctx, code); err != nil {
			return fmt.Errorf("set default currency %s: %w", code, err)
		}

		return nil
	})
}
