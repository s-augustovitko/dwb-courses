package registration

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
	"dwb-courses/internal/qr"
)

const (
	// ConfirmationRegistered confirms a submitted registration.
	ConfirmationRegistered api.ConfirmationKind = "registered"
	// ConfirmationPaid confirms an online payment.
	ConfirmationPaid api.ConfirmationKind = "paid"
)

// ConfirmationDeps are the dependencies SendConfirmation uses.
type ConfirmationDeps interface {
	DB() *sql.DB
	api.MailDeps
}

// SendConfirmation emails the order summary, QR code and public page link,
// creating the page unless the order is cancelled (ErrOrderCancelled).
func SendConfirmation(
	ctx context.Context,
	deps ConfirmationDeps,
	orderID uuid.UUID,
	kind api.ConfirmationKind,
) error {
	q := database.New(deps.DB())

	order, err := q.GetOrderById(ctx, orderID[:])
	if err != nil {
		return fmt.Errorf("load order: %w", err)
	}

	sub, err := loadSubmission(ctx, q, order)
	if err != nil {
		return err
	}

	token, err := IssueToken(
		ctx,
		q,
		deps.Cfg().Registration.TokenKey,
		orderID[:],
	)
	if err != nil {
		return err
	}

	cart, err := loadCart(
		ctx, q, orderID[:], deps.Cfg().Registration.PaymentPendingWindow,
	)
	if err != nil {
		return err
	}

	image, err := qr.Render(staffRegistrationURL(deps.Cfg(), orderID.String()))
	if err != nil {
		return fmt.Errorf("render qr: %w", err)
	}

	return sendRegistrationConfirmedEmail(
		ctx,
		deps,
		emailDataRegistrationConfirmation{
			To:           sub.Email,
			FirstName:    sub.FirstName,
			Link:         registrantQRPageURL(deps.Cfg(), token),
			CurrencyCode: cart.CurrencyCode,
			Lines:        summaryLines(cart),
			TotalCents:   cart.TotalCents,
			QRPNG:        image,
			Paid:         kind == ConfirmationPaid,
			Free: kind == ConfirmationRegistered &&
				cart.Status == statusPaid,
		},
	)
}

func summaryLines(cart cartResponse) []summaryLine {
	lines := make(
		[]summaryLine,
		0,
		len(cart.Sessions)+len(cart.Meals)+len(cart.Discounts)+1,
	)

	for _, line := range cart.Sessions {
		lines = append(
			lines,
			summaryLine{
				Name:        line.Name,
				AmountCents: line.AmountCents,
				Discount:    false,
			},
		)
	}

	for _, line := range cart.Meals {
		lines = append(
			lines,
			summaryLine{
				Name:        line.Name,
				AmountCents: line.AmountCents,
				Discount:    false,
			},
		)
	}

	if cart.DonationCents > 0 {
		lines = append(
			lines,
			summaryLine{
				Name:        "Donación",
				AmountCents: cart.DonationCents,
				Discount:    false,
			},
		)
	}

	for _, line := range cart.Discounts {
		lines = append(
			lines,
			summaryLine{
				Name:        line.Name,
				AmountCents: line.AmountCents,
				Discount:    true,
			},
		)
	}

	return lines
}
