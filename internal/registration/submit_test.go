package registration_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/registration"
)

const staffURL = "https://app.example.test/admin/registrations/"

// submitJSON is the submit and QR answer.
type submitJSON struct {
	OrderID string `json:"orderId"`
	QRURL   string `json:"qrUrl"`
}

func TestSubmitConfirmsTheDraft(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		priceCents int64
		wantStatus string
	}{
		{"pay in person", sessionPEN, "PENDING"},
		{"nothing to pay", 0, statusPaid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			form := app.seedForm(t, formWith(1, 0))
			app.exec(t, updateSessionPrices, tt.priceCents)

			created := app.createDraft(t, app.validBody(t, form))

			res := app.post(t, publicPath+"/"+created.Token+"/submit", nil)
			if res.Status != http.StatusOK || res.Message != successMessage {
				t.Fatalf("submit = %d %s, want 200", res.Status, res.Message)
			}

			var got submitJSON
			decode(t, res, &got)

			orderID := created.Cart.OrderID
			queued := app.jobs.confirmations()
			wantQueued := queuedConfirmation{
				orderID: uuid.MustParse(orderID),
				kind:    registration.ConfirmationRegistered,
			}

			if got.OrderID != orderID || got.QRURL != staffURL+orderID ||
				app.orderStatus(t, orderID) != tt.wantStatus ||
				len(queued) != 1 || queued[0] != wantQueued {
				t.Errorf("submit = %+v, status %s, queued %+v; want order %s, "+
					"its staff URL, %s, one registered confirmation",
					got, app.orderStatus(t, orderID), queued, orderID,
					tt.wantStatus)
			}
		})
	}
}

func TestSubmitRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		prepare     func(t *testing.T, app testApp, token string)
		wantStatus  int
		wantMessage api.ErrorType
		token       func(created string) string
	}{
		{
			"a submitted registration",
			func(t *testing.T, app testApp, token string) {
				t.Helper()
				app.submitDraft(t, token)
			},
			http.StatusConflict, api.ErrorTypeConflict,
			createdToken,
		},
		{
			"a draft with a payment pending",
			func(t *testing.T, app testApp, _ string) {
				t.Helper()
				app.exec(
					t,
					"UPDATE orders SET payment_pending_at = unixepoch()",
				)
			},
			http.StatusConflict, api.ErrorTypeConflict,
			createdToken,
		},
		{
			"a draft whose sessions were removed",
			func(t *testing.T, app testApp, _ string) {
				t.Helper()
				app.exec(t, "DELETE FROM submission_sessions")
			},
			http.StatusConflict, api.ErrorTypeSelectionUnavailable,
			createdToken,
		},
		{
			"a form disabled meanwhile",
			func(t *testing.T, app testApp, _ string) {
				t.Helper()
				app.exec(t, "UPDATE forms SET is_enabled = FALSE")
			},
			http.StatusNotFound, api.ErrorTypeNotFound,
			createdToken,
		},
		{
			caseUnknownToken,
			func(*testing.T, testApp, string) {},
			http.StatusNotFound, api.ErrorTypeNotFound,
			unknownToken,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			form := app.seedForm(t, formWith(1, 0))
			created := app.createDraft(t, app.validBody(t, form))
			tt.prepare(t, app, created.Token)
			queuedBefore := len(app.jobs.confirmations())

			res := app.post(
				t,
				publicPath+"/"+tt.token(created.Token)+"/submit",
				nil,
			)
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) ||
				len(app.jobs.confirmations()) != queuedBefore {
				t.Errorf("submit = %d %s, queued %d; want %d %s, none new",
					res.Status, res.Message, len(app.jobs.confirmations()),
					tt.wantStatus, tt.wantMessage)
			}
		})
	}
}

func TestSubmitRollsBackWhenTheEmailCannotBeQueued(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)
	form := app.seedForm(t, formWith(1, 0))
	created := app.createDraft(t, app.validBody(t, form))
	app.jobs.fail(errors.New("queue down"))

	res := app.post(t, publicPath+"/"+created.Token+"/submit", nil)

	status := app.orderStatus(t, created.Cart.OrderID)
	if res.Status != http.StatusInternalServerError ||
		res.Message != string(api.ErrorTypeUnexpected) || status != "DRAFT" {
		t.Errorf("submit with jobs down = %d %s, status %s; "+
			"want 500 UNEXPECTED, DRAFT", res.Status, res.Message, status)
	}
}
