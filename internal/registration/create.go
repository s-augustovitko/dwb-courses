package registration

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
)

type registrationCore struct {
	PersonFields
	SelectionFields

	FormID   uuid.UUID `json:"formId"   validate:"required"`
	Audience string    `json:"audience" validate:"required,oneof=LOCAL FOREIGNER"`
}

// key identifies the registration a person holds on a form: one per document.
func (p *PersonFields) key(formID []byte) database.GetRegistrationByKeyParams {
	return database.GetRegistrationByKeyParams{
		FormID:         formID,
		IDTypeID:       p.IDTypeID[:],
		DocumentNumber: p.DocumentNumber,
	}
}

func (core registrationCore) key() database.GetRegistrationByKeyParams {
	return core.PersonFields.key(core.FormID[:])
}

type createResponse struct {
	Token string       `json:"token"`
	Cart  cartResponse `json:"cart"`
}

// Create starts a registration draft. A draft for the same document is replaced
// only when the email matches, so a document number can't take it over.
func (s server) Create(c fiber.Ctx) error {
	var body registrationCore
	if err := c.Bind().Body(&body); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	form, held, err := s.prepareWithLock(c, &body)
	if err != nil {
		return createError(err)
	}
	defer held.release()

	// Created after the lock wait, so waiting behind a payment does not use up
	// this request's budget.
	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	var out createResponse

	err = api.WithTx(ctx, s, s.Logger(c), func(q *database.Queries) error {
		err := s.replaceDraft(ctx, q, held, sameEmail(body.Email))
		if err != nil {
			return err
		}

		out, err = s.insertDraft(ctx, q, form, body)

		return err
	})
	if err != nil {
		return createError(err)
	}

	return api.Success(c, out)
}

func createError(err error) error {
	switch {
	case errors.Is(err, ErrInvalidPerson), errors.Is(err, ErrInvalidSelection):
		return api.Error(api.ErrorTypeBadRequest, err)
	case errors.Is(err, ErrKeyTaken), errors.Is(err, ErrDraftOtherEmail):
		return api.Error(api.ErrorTypeConflict, err)
	default:
		return err
	}
}

func (s server) prepareWithLock(
	c fiber.Ctx, core *registrationCore,
) (database.Form, heldKey, error) {
	ctx, cancel := s.Cfg().SmCtx(c)
	defer cancel()

	q := database.New(s.DB())

	form, err := s.validateRegistration(ctx, q, core)
	if err != nil {
		return database.Form{}, heldKey{}, err
	}

	held, err := s.lockKeyHolder(ctx, q, core.key())

	return form, held, err
}

func (s server) validateRegistration(
	ctx context.Context,
	q *database.Queries,
	core *registrationCore,
) (database.Form, error) {
	form, err := q.GetVisibleFormById(ctx, core.FormID[:])
	if err != nil {
		return database.Form{}, fmt.Errorf("load form %s: %w", core.FormID, err)
	}

	formCurrencies, err := q.ListActiveFormCurrencies(ctx, form.ID)
	if err != nil {
		return database.Form{}, fmt.Errorf("list form currencies: %w", err)
	}

	idType, err := activeIDType(ctx, q, core.IDTypeID)
	if err != nil {
		return database.Form{}, err
	}

	err = core.applyRules(personRules{
		catalog: s.Catalog(),
		idType:  idType,
		now:     api.Now(),
		stored: travelDates{
			arrival:   nullInt(nil),
			departure: nullInt(nil),
		},
	})
	if err != nil {
		return database.Form{}, err
	}

	err = checkAudience(core.Audience, core.CurrencyCode, formCurrencies)
	if err != nil {
		return database.Form{}, err
	}

	return form, nil
}

func activeIDType(
	ctx context.Context,
	q *database.Queries,
	id uuid.UUID,
) (database.IDType, error) {
	idType, err := q.GetIdTypeById(ctx, id[:])
	if err != nil {
		return database.IDType{}, fmt.Errorf("load id type %s: %w", id, err)
	}

	if !idType.IsActive {
		return database.IDType{},
			errInactiveIDType
	}

	return idType, nil
}

func (s server) insertDraft(
	ctx context.Context,
	q *database.Queries,
	form database.Form,
	core registrationCore,
) (createResponse, error) {
	var token string

	sub, order, err := startRegistration(ctx, q, registrationStart{
		form: form,
		core: core,
		insertOrder: func(orderID, submissionID []byte) error {
			token = deriveToken(s.Cfg().Registration.TokenKey, orderID, 0)

			_, err := q.CreateDraftOrder(ctx, database.CreateDraftOrderParams{
				ID:           orderID,
				SubmissionID: submissionID,
				CurrencyCode: core.CurrencyCode,
				AccessTokenHash: sql.NullString{
					String: hashToken(token),
					Valid:  true,
				},
			})

			return err
		},
	})
	if err != nil {
		return createResponse{}, err
	}

	err = s.applySelection(ctx, q, registrationRef{
		form: form, sub: sub, order: order,
	}, core.SelectionFields)
	if err != nil {
		return createResponse{}, err
	}

	cart, err := loadCart(ctx, q, order.id, s.pendingWindow())
	if err != nil {
		return createResponse{}, err
	}

	return createResponse{Token: token, Cart: cart}, nil
}
