package forms

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
)

type createRequest struct {
	CommonFields

	IsEnabled bool `json:"isEnabled"`

	Currencies []string `json:"currencies" validate:"min=1,max=20,unique,dive,iso4217"`
}

// Create creates a form with its currencies.
func (s server) Create(c fiber.Ctx) error {
	var body createRequest
	if err := c.Bind().Body(&body); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	form, err := s.create(ctx, s.Logger(c), body)
	if err != nil {
		return createError(err)
	}

	return api.Success(c, form)
}

func createError(err error) error {
	switch {
	case errors.Is(err, ErrCurrencyInactive):
		return api.Error(api.ErrorTypeBadRequest, err)
	default:
		return err
	}
}

func (s server) create(
	ctx context.Context,
	logger *slog.Logger,
	body createRequest,
) (formResponse, error) {
	var out formResponse

	err := api.WithTx(ctx, s, logger, func(q *database.Queries) error {
		formID, err := uuid.NewV7()
		if err != nil {
			return fmt.Errorf("new form id: %w", err)
		}

		newForm, err := q.CreateForm(ctx, database.CreateFormParams{
			ID:                      formID[:],
			Title:                   body.Title,
			Description:             body.Description,
			IsEnabled:               body.IsEnabled,
			ShowArrivalAndDeparture: body.ShowArrivalAndDeparture,
			ShowInsurance:           body.ShowInsurance,
			ShowEmergencyContact:    body.ShowEmergencyContact,
			DisableSessionSelection: body.DisableSessionSelection,
			DisableMealSelection:    body.DisableMealSelection,
			DisableDonation:         body.DisableDonation,
		})
		if err != nil {
			return fmt.Errorf("create form: %w", err)
		}

		if err := addCurrencies(
			ctx,
			q,
			formID[:],
			body.Currencies,
		); err != nil {
			return err
		}

		currencies, err := q.ListFormCurrencies(ctx, formID[:])
		if err != nil {
			return fmt.Errorf("list form %s currencies: %w", formID, err)
		}

		out = formResFromDB(newForm, currencies)

		return nil
	})

	return out, err
}
