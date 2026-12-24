package registration

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
)

type updateRequest struct {
	TokenPath
	SelectionFields
}

// Update replaces the selection, currency, donation and dietary preference of a
// draft.
func (s server) Update(c fiber.Ctx) error {
	var body updateRequest
	if err := c.Bind().All(&body); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	release, err := s.lockByToken(c, body.Token)
	if err != nil {
		return err
	}
	defer release()

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	cart, err := s.update(ctx, s.Logger(c), body)
	if err != nil {
		return updateError(err)
	}

	return api.Success(c, cart)
}

func updateError(err error) error {
	switch {
	case errors.Is(err, ErrNotDraft):
		return api.Error(api.ErrorTypeConflict, err)
	case errors.Is(err, ErrInvalidSelection):
		return api.Error(api.ErrorTypeBadRequest, err)
	default:
		return err
	}
}

func (s server) update(
	ctx context.Context,
	logger *slog.Logger,
	body updateRequest,
) (cartResponse, error) {
	var cart cartResponse

	err := api.WithTx(ctx, s, logger, func(q *database.Queries) error {
		row, err := orderByToken(ctx, q, body.Token)
		if err != nil {
			return err
		}

		if err := s.requireDraft(row.Status, row.PaymentPendingAt); err != nil {
			return err
		}

		cart, err = s.rebuildDraft(ctx, q, row, body.SelectionFields)

		return err
	})

	return cart, err
}

func (s server) rebuildDraft(
	ctx context.Context,
	q *database.Queries,
	row database.GetOrderByIdRow,
	body SelectionFields,
) (cartResponse, error) {
	sub, form, err := loadSubmissionAndVisibleForm(ctx, q, row)
	if err != nil {
		return cartResponse{}, err
	}

	formCurrencies, err := q.ListActiveFormCurrencies(ctx, form.ID)
	if err != nil {
		return cartResponse{}, fmt.Errorf("list form currencies: %w", err)
	}

	if err := checkAudience(
		sub.Audience,
		body.CurrencyCode,
		formCurrencies,
	); err != nil {
		return cartResponse{}, err
	}

	err = q.UpdateDraftOrderCurrency(
		ctx,
		database.UpdateDraftOrderCurrencyParams{
			CurrencyCode: body.CurrencyCode, ID: row.ID,
		},
	)
	if err != nil {
		return cartResponse{}, fmt.Errorf("update order currency: %w", err)
	}

	order := orderRef{id: row.ID, currency: body.CurrencyCode}

	reg := registrationRef{form: form, sub: sub, order: order}
	if err := s.applySelection(ctx, q, reg, body); err != nil {
		return cartResponse{}, err
	}

	return loadCart(ctx, q, row.ID, s.pendingWindow())
}
