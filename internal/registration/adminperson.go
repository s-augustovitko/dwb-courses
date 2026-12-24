package registration

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
	"dwb-courses/internal/validate"
)

type updatePersonRequest struct {
	validate.IDPath
	PersonFields
}

// AdminUpdatePerson corrects the registrant's personal data.
func (s server) AdminUpdatePerson(c fiber.Ctx) error {
	var body updatePersonRequest
	if err := c.Bind().All(&body); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	view, err := s.changeOrder(ctx, s.Logger(c), orderEdit{
		orderID: body.ID,
		guard:   s.requireEditable,
		change: func(ctx context.Context, tx *sql.Tx, order database.GetOrderByIdRow) error {
			return s.updatePerson(ctx, tx, order, &body.PersonFields)
		},
	})
	if err != nil {
		return adminUpdatePersonError(err)
	}

	return api.Success(c, view)
}

func adminUpdatePersonError(err error) error {
	switch {
	case errors.Is(err, ErrNotEditable), errors.Is(err, ErrKeyTaken):
		return api.Error(api.ErrorTypeConflict, err)
	case errors.Is(err, ErrInvalidPerson):
		return api.Error(api.ErrorTypeBadRequest, err)
	default:
		return err
	}
}

func (s server) updatePerson(
	ctx context.Context,
	tx *sql.Tx,
	order database.GetOrderByIdRow,
	person *PersonFields,
) error {
	q := database.New(tx)

	sub, form, err := loadSubmissionAndForm(ctx, q, order)
	if err != nil {
		return err
	}

	idType, err := staffIDType(ctx, q, person.IDTypeID, sub.IDTypeID)
	if err != nil {
		return err
	}

	err = person.applyRules(personRules{
		catalog: s.Catalog(),
		idType:  idType,
		now:     api.Now(),
		stored: travelDates{
			arrival:   sub.ArrivalDate,
			departure: sub.DepartureDate,
		},
	})
	if err != nil {
		return err
	}

	if err := requireFreeKey(
		ctx,
		q,
		person.key(form.ID),
		order.ID,
	); err != nil {
		return err
	}

	params := updateSubmissionParams(sub.ID, person)
	keepHiddenSections(&params, sub, form)

	if err := q.UpdateSubmission(ctx, params); err != nil {
		return fmt.Errorf(
			"update submission of order %s: %w",
			api.UUIDString(order.ID),
			err,
		)
	}

	if person.Email == sub.Email {
		return nil
	}

	return s.replaceLink(ctx, tx, order)
}

// replaceLink stops the order's current link, which went to the old email, and
// queues the confirmation that carries the new one.
func (s server) replaceLink(
	ctx context.Context,
	tx *sql.Tx,
	order database.GetOrderByIdRow,
) error {
	ref := tokenRef{key: s.Cfg().Registration.TokenKey, orderID: order.ID}

	_, err := nextToken(ctx, database.New(tx), ref, order.TokenVersion)
	if err != nil {
		return err
	}

	orderID, err := api.UUIDFromBytes(order.ID)
	if err != nil {
		return err
	}

	err = s.Jobs().InsertConfirmationTx(
		ctx,
		tx,
		orderID,
		ConfirmationRegistered,
	)
	if err != nil {
		return fmt.Errorf("queue confirmation of order %s: %w", orderID, err)
	}

	return nil
}

// keepHiddenSections keeps what the submission holds in the sections the form
// no longer shows, since staff can't see them in the edit form.
func keepHiddenSections(
	params *database.UpdateSubmissionParams,
	sub database.Submission,
	form database.Form,
) {
	if !form.ShowArrivalAndDeparture {
		params.ArrivalDate = sub.ArrivalDate
		params.DepartureDate = sub.DepartureDate
	}

	if !form.ShowInsurance {
		params.InsuranceProvider = sub.InsuranceProvider
		params.InsurancePolicyNumber = sub.InsurancePolicyNumber
	}

	if !form.ShowEmergencyContact {
		params.EmergencyContactName = sub.EmergencyContactName
		params.EmergencyContactPhone = sub.EmergencyContactPhone
		params.EmergencyContactCountryCode = sub.EmergencyContactCountryCode
		params.EmergencyContactEmail = sub.EmergencyContactEmail
	}
}

func updateSubmissionParams(
	submissionID []byte,
	person *PersonFields,
) database.UpdateSubmissionParams {
	return database.UpdateSubmissionParams{
		FirstName:             person.FirstName,
		LastName:              person.LastName,
		DocumentNumber:        person.DocumentNumber,
		IDTypeID:              person.IDTypeID[:],
		CountryCode:           person.CountryCode,
		PhoneNumber:           person.PhoneNumber,
		Email:                 person.Email,
		ArrivalDate:           nullInt(person.ArrivalDate),
		DepartureDate:         nullInt(person.DepartureDate),
		InsuranceProvider:     nullString(person.InsuranceProvider),
		InsurancePolicyNumber: nullString(person.InsurancePolicyNumber),
		EmergencyContactName:  nullString(person.EmergencyContactName),
		EmergencyContactPhone: nullString(person.EmergencyContactPhone),
		EmergencyContactCountryCode: nullString(
			person.EmergencyContactCountryCode,
		),
		EmergencyContactEmail: nullString(person.EmergencyContactEmail),
		SearchText: SearchText(
			person.FirstName,
			person.LastName,
			person.DocumentNumber,
			person.Email,
		),
		ID: submissionID,
	}
}

// staffIDType is activeIDType, except that the stored id type stays usable
// after it was deactivated.
func staffIDType(
	ctx context.Context, q *database.Queries, id uuid.UUID, stored []byte,
) (database.IDType, error) {
	if !bytes.Equal(id[:], stored) {
		return activeIDType(ctx, q, id)
	}

	idType, err := q.GetIdTypeById(ctx, stored)
	if err != nil {
		return database.IDType{}, fmt.Errorf("load stored id type: %w", err)
	}

	return idType, nil
}

func requireFreeKey(
	ctx context.Context,
	q *database.Queries,
	key database.GetRegistrationByKeyParams,
	orderID []byte,
) error {
	holder, found, err := findRegistration(ctx, q, key)
	if err != nil || !found {
		return err
	}

	if !bytes.Equal(holder.OrderID, orderID) {
		return ErrKeyTaken
	}

	return nil
}
