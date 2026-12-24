package registration_test

import (
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/registration"
)

const subjectRegistered = "Tu inscripción fue registrada"

func TestSendConfirmationEmailsTheRegistrant(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		kind        api.ConfirmationKind
		priceCents  int64
		wantSubject string
		wantText    string
	}{
		{
			"registered",
			registration.ConfirmationRegistered,
			sessionPEN,
			subjectRegistered, "al pagar en persona",
		},
		{
			"paid",
			registration.ConfirmationPaid,
			sessionPEN,
			"Recibimos tu pago", "Recibimos tu pago",
		},
		{
			"registered with nothing to pay",
			registration.ConfirmationRegistered,
			0,
			subjectRegistered, "para validar tu inscripci",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			created := submittedRegistration(t, app, tt.priceCents)

			orderID := uuid.MustParse(created.Cart.OrderID)

			err := registration.SendConfirmation(
				t.Context(), app.Server, orderID, tt.kind,
			)
			if err != nil {
				t.Fatalf("SendConfirmation(%s) error = %v", tt.kind, err)
			}

			sent := app.Mail.Messages()
			if len(sent) != 1 {
				t.Fatalf("sent %d emails, want 1", len(sent))
			}

			link := "/registrations/" + created.Token + "/qr"
			got := sent[0]

			if got.To != testEmail || got.Subject != tt.wantSubject ||
				!strings.Contains(got.HTML, tt.wantText) ||
				!strings.Contains(got.HTML, link) ||
				len(got.InlineImages) != 1 {
				t.Errorf("email to %s %q, text %q found %t, link found %t, "+
					"%d images; want %s %q, text found, link found, 1 image",
					got.To, got.Subject, tt.wantText,
					strings.Contains(got.HTML, tt.wantText),
					strings.Contains(got.HTML, link), len(got.InlineImages),
					testEmail, tt.wantSubject)
			}
		})
	}
}

// submittedRegistration submits a draft of one session at priceCents soles.
func submittedRegistration(
	t *testing.T,
	app testApp,
	priceCents int64,
) createJSON {
	t.Helper()

	form := app.seedForm(t, formWith(1, 0))
	app.exec(t, updateSessionPrices, priceCents)

	created := app.createDraft(t, app.validBody(t, form))
	app.submitDraft(t, created.Token)

	return created
}

func TestSendConfirmationFails(t *testing.T) {
	t.Parallel()

	sendErr := errors.New("smtp down")

	tests := []struct {
		name    string
		order   func(created uuid.UUID) uuid.UUID
		mailErr error
		want    error
	}{
		{"for a missing order", unknownOrder, nil, sql.ErrNoRows},
		{"when the email cannot be sent", seededOrder, sendErr, sendErr},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			form := app.seedForm(t, formWith(1, 0))
			created := app.createDraft(t, app.validBody(t, form))
			orderID := uuid.MustParse(created.Cart.OrderID)

			app.Mail.Fail(tt.mailErr)

			err := registration.SendConfirmation(
				t.Context(), app.Server, tt.order(orderID),
				registration.ConfirmationRegistered,
			)
			if !errors.Is(err, tt.want) || len(app.Mail.Messages()) != 0 {
				t.Errorf(
					"SendConfirmation() error = %v, %d sent; want %v, none",
					err,
					len(app.Mail.Messages()),
					tt.want,
				)
			}
		})
	}
}
