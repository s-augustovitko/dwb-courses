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

type upsertRequest struct {
	validate.CurrencyCodeField

	DisplayName string `json:"displayName" validate:"required,max=100,trimmed,singleline"`
}

// Upsert creates a currency, or renames it if it already exists.
func (s server) Upsert(c fiber.Ctx) error {
	var body upsertRequest
	if err := c.Bind().Body(&body); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	currency, err := s.upsert(ctx, s.Logger(c), body)
	if err != nil {
		return err
	}

	return api.Success(c, currencyResFromDB(currency))
}

// upsert adds a new currency at the end of the active list.
func (s server) upsert(
	ctx context.Context,
	logger *slog.Logger,
	body upsertRequest,
) (database.Currency, error) {
	var currency database.Currency

	err := api.WithTx(ctx, s, logger, func(q *database.Queries) error {
		nextOrder, err := q.GetNextCurrencySortOrder(ctx, true)
		if err != nil {
			return fmt.Errorf("next currency sort order: %w", err)
		}

		currency, err = q.UpsertCurrency(ctx, database.UpsertCurrencyParams{
			Code:        body.Code,
			DisplayName: body.DisplayName,
			SortOrder:   nextOrder,
		})
		if err != nil {
			return fmt.Errorf("upsert currency %s: %w", body.Code, err)
		}

		return nil
	})

	return currency, err
}
