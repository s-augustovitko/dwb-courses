package registration_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/payments"
	"dwb-courses/internal/registration"
)

const (
	webhookPath = "/api/v1/public/webhooks/culqi"
	chargeID    = "chr_hook"
	paidEvent   = `{"type":"charge.creation.succeeded","data":{"id":"chr_hook"}}`
)

// submittedOrder is a submitted registration of one session in soles; the
// gateway reports chargeID as a paid charge of its whole balance.
func submittedOrder(t *testing.T, app testApp) string {
	t.Helper()

	created := payableDraft(t, app)
	app.submitDraft(t, created.Token)

	app.gateway.details = payments.ChargeDetails{
		ID:           chargeID,
		Paid:         true,
		AmountCents:  sessionPEN,
		CurrencyCode: pen,
		OrderID:      created.Cart.OrderID,
	}

	return created.Cart.OrderID
}

func TestCulqiWebhookRecordsThePayment(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{"data as an object", paidEvent},
		{
			"data as a JSON string",
			`{"type":"charge.creation.succeeded","data":"{\"id\":\"chr_hook\"}"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			orderID := submittedOrder(t, app)

			res := app.post(t, webhookPath, tt.body)

			stored := app.queryInt(t, "SELECT COUNT(*) FROM payments "+
				"WHERE provider_reference = ?", chargeID)
			queued := app.jobs.confirmations()
			paidQueued := len(queued) == 2 &&
				queued[1].kind == registration.ConfirmationPaid

			if res.Status != http.StatusOK || res.Message != successMessage ||
				stored != 1 ||
				app.orderStatus(t, orderID) != statusPaid ||
				!paidQueued {
				t.Errorf("webhook %s = %d %s, %d payments, status %s, "+
					"queued %+v; want 200, 1 payment, PAID, a paid confirmation",
					tt.body, res.Status, res.Message, stored,
					app.orderStatus(t, orderID), queued)
			}
		})
	}
}

func TestCulqiWebhookIsIdempotent(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)
	submittedOrder(t, app)

	first := app.post(t, webhookPath, paidEvent)
	second := app.post(t, webhookPath, paidEvent)

	stored := app.queryInt(t, "SELECT COUNT(*) FROM payments")
	queued := len(app.jobs.confirmations())
	lookups := app.gateway.chargeLookups()

	if first.Status != http.StatusOK || first.Message != successMessage ||
		second.Status != http.StatusOK ||
		second.Message != successMessage ||
		stored != 1 ||
		queued != 2 ||
		lookups != 1 {
		t.Errorf("webhook twice = %d, %d; %d payments, %d queued, %d lookups; "+
			"want 200, 200; 1 payment, 2 queued (submit and paid), 1 lookup",
			first.Status, second.Status, stored, queued, lookups)
	}
}

func TestCulqiWebhookAcknowledgesChargesItCannotUse(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		body    string
		prepare func(app testApp)
	}{
		{
			"another event type",
			`{"type":"charge.creation.failed","data":{"id":"chr_hook"}}`,
			func(testApp) {},
		},
		{
			"the longest event type",
			`{"type":"` + strings.Repeat("a", 100) + `"}`,
			func(testApp) {},
		},
		{
			"another event with a body past 64 KiB",
			`{"type":"charge.creation.failed","data":{"id":"chr_hook","note":"` +
				strings.Repeat(
					"a",
					64*1024,
				) + `"}}`,
			func(testApp) {},
		},
		{
			"a charge the provider does not have",
			paidEvent,
			func(app testApp) { app.gateway.detailsErr = payments.ErrNotFound },
		},
		{
			"an unpaid charge",
			paidEvent,
			func(app testApp) { app.gateway.details.Paid = false },
		},
		{
			"a charge with another id",
			paidEvent,
			func(app testApp) { app.gateway.details.ID = "chr_other" },
		},
		{
			"a charge in a currency not taken online",
			paidEvent,
			func(app testApp) { app.gateway.details.CurrencyCode = "EUR" },
		},
		{
			"a charge in another currency than the order",
			paidEvent,
			func(app testApp) { app.gateway.details.CurrencyCode = usd },
		},
		{
			"an orphan charge",
			paidEvent,
			func(app testApp) { app.gateway.details.OrderID = uuid.NewString() },
		},
		{
			"a charge whose order id is not a UUID",
			paidEvent,
			func(app testApp) { app.gateway.details.OrderID = "not-a-uuid" },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			submittedOrder(t, app)
			tt.prepare(app)

			res := app.post(t, webhookPath, tt.body)

			stored := app.queryInt(t, "SELECT COUNT(*) FROM payments")
			if res.Status != http.StatusOK || res.Message != successMessage ||
				stored != 0 {
				t.Errorf("webhook = %d %s, %d payments; want 200, none",
					res.Status, res.Message, stored)
			}
		})
	}
}

func TestCulqiWebhookRecordsMoneyOnACancelledOrderWithoutEmail(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)
	orderID := submittedOrder(t, app)
	app.exec(t, "UPDATE orders SET status = 'CANCELLED'")

	res := app.post(t, webhookPath, paidEvent)

	stored := app.queryInt(t, "SELECT COUNT(*) FROM payments")
	queued := len(app.jobs.confirmations())

	if res.Status != http.StatusOK || res.Message != successMessage ||
		stored != 1 ||
		queued != 1 ||
		app.orderStatus(t, orderID) != "CANCELLED" {
		t.Errorf("webhook on cancelled = %d, %d payments, %d queued, %s; "+
			"want 200, 1 payment, only the submit email, CANCELLED",
			res.Status, stored, queued, app.orderStatus(t, orderID))
	}
}

func TestCulqiWebhookFailsSoCulqiRetries(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		prepare func(app testApp)
	}{
		{
			"the provider is down",
			func(app testApp) { app.gateway.detailsErr = errors.New("timeout") },
		},
		{
			"the email cannot be queued",
			func(app testApp) { app.jobs.fail(errors.New("queue down")) },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			submittedOrder(t, app)
			tt.prepare(app)

			res := app.post(t, webhookPath, paidEvent)

			stored := app.queryInt(t, "SELECT COUNT(*) FROM payments")
			if res.Status != http.StatusInternalServerError ||
				res.Message != string(api.ErrorTypeUnexpected) || stored != 0 {
				t.Errorf(
					"webhook = %d %s, %d payments; want 500 UNEXPECTED, none",
					res.Status,
					res.Message,
					stored,
				)
			}
		})
	}
}

func TestCulqiWebhookRejectsInvalidBodies(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{"an empty body", ""},
		{"invalid JSON", `{"type":`},
		{
			"an event type past the limit",
			`{"type":"` + strings.Repeat("a", 101) + `"}`,
		},
		{"no data", `{"type":"charge.creation.succeeded"}`},
		{
			"data without an id",
			`{"type":"charge.creation.succeeded","data":{}}`,
		},
		{
			"an invalid charge id",
			`{"type":"charge.creation.succeeded","data":{"id":"abc"}}`,
		},
		{
			"a data string that is not JSON",
			`{"type":"charge.creation.succeeded","data":"chr_hook"}`,
		},
		{
			"data that is a number",
			`{"type":"charge.creation.succeeded","data":1}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)

			res := app.post(t, webhookPath, tt.body)
			if res.Status != http.StatusBadRequest ||
				res.Message != string(api.ErrorTypeBadRequest) ||
				app.gateway.chargeLookups() != 0 {
				t.Errorf("webhook %.40q = %d %s, %d lookups; "+
					"want 400 BAD_REQUEST, none",
					tt.body, res.Status, res.Message,
					app.gateway.chargeLookups())
			}
		})
	}
}
