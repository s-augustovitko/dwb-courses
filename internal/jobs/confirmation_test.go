package jobs_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/jobs"
	"dwb-courses/internal/registration"
)

func TestConfirmationEmailsTheSummaryAndQR(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		kind        api.ConfirmationKind
		publicPage  bool
		wantSubject string
	}{
		{
			"registered with a public page",
			registration.ConfirmationRegistered,
			true,
			"Tu inscripción fue registrada",
		},
		{
			"paid with a public page",
			registration.ConfirmationPaid,
			true,
			"Recibimos tu pago",
		},
		{
			"registered by staff gets a public page",
			registration.ConfirmationRegistered,
			false,
			"Tu inscripción fue registrada",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			deps, sender := newDeps(t, nil)
			orderID, _ := insertOrder(t, deps, order{
				status:        statusPending,
				publicPage:    tt.publicPage,
				idle:          0,
				draftEmailed:  never,
				lastReminder:  never,
				emailFailures: 0,
				donationCents: 5050,
			})

			err := jobs.WorkConfirmation(
				t.Context(),
				deps,
				jobs.ConfirmationArgs{OrderID: orderID, Confirmation: tt.kind},
			)
			if err != nil {
				t.Fatalf("WorkConfirmation() error = %v", err)
			}

			sent := sender.Messages()
			if len(sent) != 1 || sent[0].To != testEmail ||
				sent[0].Subject != tt.wantSubject ||
				len(sent[0].InlineImages) != 1 ||
				!strings.Contains(sent[0].HTML, "50.50 PEN") {
				t.Fatalf(
					"sent = %+v, want one %q email with the QR and total",
					sent,
					tt.wantSubject,
				)
			}

			got := loadOrder(t, deps, orderID)
			assertLinkOpensOrder(t, sent[0].HTML, got.AccessTokenHash.String)
		})
	}
}

// storedOrder and deletedOrder pick the order of the job: the stored one or one
// that is no longer there.
func storedOrder(id uuid.UUID) uuid.UUID { return id }

func deletedOrder(uuid.UUID) uuid.UUID { return uuid.Must(uuid.NewV7()) }

func TestConfirmationSkipsAnOrderThatNoLongerNeedsIt(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		order func(stored uuid.UUID) uuid.UUID
	}{
		{"a deleted order", deletedOrder},
		{"a cancelled order", storedOrder},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			deps, sender := newDeps(t, nil)
			orderID, _ := insertOrder(t, deps, order{
				status:        statusCancelled,
				publicPage:    false,
				idle:          0,
				draftEmailed:  never,
				lastReminder:  never,
				emailFailures: 0,
				donationCents: 5050,
			})

			err := jobs.WorkConfirmation(
				t.Context(),
				deps,
				jobs.ConfirmationArgs{
					OrderID:      tt.order(orderID),
					Confirmation: registration.ConfirmationRegistered,
				},
			)
			if err != nil || len(sender.Messages()) != 0 {
				t.Errorf("WorkConfirmation(%s) = %v, sent %d; want nil, none",
					tt.name, err, len(sender.Messages()))
			}
		})
	}
}

func TestConfirmationReturnsAFailedSend(t *testing.T) {
	t.Parallel()

	deps, _ := newDeps(t, errProvider)
	orderID, _ := insertOrder(t, deps, order{
		status:        statusPending,
		publicPage:    true,
		idle:          0,
		draftEmailed:  never,
		lastReminder:  never,
		emailFailures: 0,
		donationCents: 5050,
	})

	err := jobs.WorkConfirmation(t.Context(), deps, jobs.ConfirmationArgs{
		OrderID:      orderID,
		Confirmation: registration.ConfirmationPaid,
	})
	if !errors.Is(err, errProvider) ||
		strings.Contains(err.Error(), testEmail) {
		t.Errorf(
			"WorkConfirmation() error = %v, want %v without the email",
			err,
			errProvider,
		)
	}
}
