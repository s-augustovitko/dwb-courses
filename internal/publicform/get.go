package publicform

import (
	"context"
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
	"dwb-courses/internal/validate"
)

// Get returns an enabled form with everything the public page needs to render.
func (s server) Get(c fiber.Ctx) error {
	var params validate.IDPath
	if err := c.Bind().URI(&params); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	detail, err := s.get(ctx, params.ID)
	if err != nil {
		return getError(err)
	}

	return api.Success(c, detail)
}

func getError(err error) error {
	switch {
	case errors.Is(err, ErrNoActiveCurrency):
		return api.Error(api.ErrorTypeNotFound, err)
	default:
		return err
	}
}

// get loads the form with the sessions, meals and discounts priced in the
// currencies it offers.
func (s server) get(ctx context.Context, id uuid.UUID) (formDetail, error) {
	q := database.New(s.DB())

	form, err := q.GetVisibleFormById(ctx, id[:])
	if err != nil {
		return formDetail{}, fmt.Errorf("load visible form %s: %w", id, err)
	}

	currencies, err := loadCurrencies(ctx, q, form.ID)
	if err != nil {
		return formDetail{}, err
	}

	idTypes, err := loadIDTypes(ctx, q)
	if err != nil {
		return formDetail{}, err
	}

	offered := offeredCurrencies(currencies)

	sessions, err := loadSessions(ctx, q, form.ID, offered)
	if err != nil {
		return formDetail{}, err
	}

	meals, err := loadMeals(ctx, q, form.ID, offered)
	if err != nil {
		return formDetail{}, err
	}

	discounts, err := loadDiscounts(ctx, q, form.ID, offered)
	if err != nil {
		return formDetail{}, err
	}

	return formDetail{
		ID:                      id.String(),
		Title:                   form.Title,
		Description:             form.Description,
		ShowArrivalAndDeparture: form.ShowArrivalAndDeparture,
		ShowInsurance:           form.ShowInsurance,
		ShowEmergencyContact:    form.ShowEmergencyContact,
		DisableSessionSelection: form.DisableSessionSelection,
		DisableMealSelection:    form.DisableMealSelection,
		DisableDonation:         form.DisableDonation,
		MaxDonationCents:        s.Cfg().Registration.MaxDonationCents,
		Currencies:              currencies,
		IDTypes:                 idTypes,
		Sessions:                sessions,
		Meals:                   meals,
		Discounts:               discounts,
	}, nil
}

func loadCurrencies(
	ctx context.Context,
	q *database.Queries,
	formID []byte,
) ([]currencyOption, error) {
	rows, err := q.ListActiveFormCurrencies(ctx, formID)
	if err != nil {
		return nil, fmt.Errorf("list active form currencies: %w", err)
	}

	if len(rows) == 0 {
		return nil, ErrNoActiveCurrency
	}

	out := make([]currencyOption, 0, len(rows))
	for _, row := range rows {
		out = append(
			out,
			currencyOption{
				Code:        row.Code,
				DisplayName: row.DisplayName,
				IsDefault:   row.IsDefault,
			},
		)
	}

	return out, nil
}

func loadIDTypes(
	ctx context.Context,
	q *database.Queries,
) ([]idTypeOption, error) {
	rows, err := q.ListIdTypes(ctx, true)
	if err != nil {
		return nil, fmt.Errorf("list active id types: %w", err)
	}

	out := make([]idTypeOption, 0, len(rows))

	for _, row := range rows {
		out = append(out, idTypeOption{
			ID:           api.UUIDString(row.ID),
			Label:        row.Label,
			AllowLetters: row.AllowLetters,
			MaxLen:       row.MaxLen,
		})
	}

	return out, nil
}

func offeredCurrencies(currencies []currencyOption) map[string]bool {
	offered := make(map[string]bool, len(currencies))
	for _, currency := range currencies {
		offered[currency.Code] = true
	}

	return offered
}
