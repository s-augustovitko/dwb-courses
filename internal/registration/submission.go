package registration

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"

	"dwb-courses/internal/database"
)

// registrationStart is a new registration of a form; insertOrder inserts its
// order.
type registrationStart struct {
	form        database.Form
	core        registrationCore
	insertOrder func(orderID, submissionID []byte) error
}

// startRegistration inserts the submission and its order; the selection is
// applied by the caller.
func startRegistration(
	ctx context.Context,
	q *database.Queries,
	start registrationStart,
) (database.Submission, orderRef, error) {
	core := start.core

	sub, err := createSubmission(ctx, q, start.form.ID, core)
	if err != nil {
		return database.Submission{}, orderRef{}, err
	}

	orderID, err := uuid.NewV7()
	if err != nil {
		return database.Submission{}, orderRef{}, fmt.Errorf(
			"new order id: %w", err)
	}

	if err := start.insertOrder(orderID[:], sub.ID); err != nil {
		return database.Submission{}, orderRef{}, fmt.Errorf(
			"create order: %w", err)
	}

	return sub, orderRef{id: orderID[:], currency: core.CurrencyCode}, nil
}

func createSubmission(
	ctx context.Context,
	q *database.Queries,
	formID []byte,
	core registrationCore,
) (database.Submission, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return database.Submission{}, fmt.Errorf("new submission id: %w", err)
	}

	sub, err := q.CreateSubmission(
		ctx, newSubmissionParams(id, formID, core))
	if err != nil {
		return database.Submission{}, fmt.Errorf("create submission: %w", err)
	}

	return sub, nil
}

func deleteRegistration(
	ctx context.Context, q *database.Queries, orderID, submissionID []byte,
) error {
	if err := q.DeleteOrder(ctx, orderID); err != nil {
		return fmt.Errorf("delete order: %w", err)
	}

	if err := q.DeleteSubmission(ctx, submissionID); err != nil {
		return fmt.Errorf("delete submission: %w", err)
	}

	return nil
}

func newSubmissionParams(
	id uuid.UUID,
	formID []byte,
	body registrationCore,
) database.CreateSubmissionParams {
	return database.CreateSubmissionParams{
		ID:                    id[:],
		FormID:                formID,
		FirstName:             body.FirstName,
		LastName:              body.LastName,
		DocumentNumber:        body.DocumentNumber,
		IDTypeID:              body.IDTypeID[:],
		CountryCode:           body.CountryCode,
		PhoneNumber:           body.PhoneNumber,
		Email:                 body.Email,
		ArrivalDate:           nullInt(body.ArrivalDate),
		DepartureDate:         nullInt(body.DepartureDate),
		InsuranceProvider:     nullString(body.InsuranceProvider),
		InsurancePolicyNumber: nullString(body.InsurancePolicyNumber),
		EmergencyContactName:  nullString(body.EmergencyContactName),
		EmergencyContactPhone: nullString(body.EmergencyContactPhone),
		EmergencyContactCountryCode: nullString(
			body.EmergencyContactCountryCode,
		),
		EmergencyContactEmail: nullString(body.EmergencyContactEmail),
		Audience:              body.Audience,
		DietaryPreference:     sql.NullString{String: "", Valid: false},
		SearchText: SearchText(
			body.FirstName, body.LastName, body.DocumentNumber, body.Email,
		),
	}
}
