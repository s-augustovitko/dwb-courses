package registration_test

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"dwb-courses/internal/api"
	"dwb-courses/internal/payments"
	"dwb-courses/internal/registration"
)

const (
	cardToken = "tkn_test"
	deviceID  = "6f1c2b9e-3c4d-4e5f-8a9b-0c1d2e3f4a5b"

	statusPaid       = "PAID"
	statusFailed     = "FAILED"
	statusProcessing = "PROCESSING"
	messageFailed    = "No se pudo procesar el pago. Intenta de nuevo o paga en persona."
)

// payBody is the POST /public/registration/:token/pay body.
type payBody struct {
	TokenID             string `json:"tokenId"`
	DeviceID            string `json:"deviceId"`
	ExpectedAmountCents int64  `json:"expectedAmountCents"`
}

type payJSON struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

var validPay = expectingPay(sessionPEN)

func expectingPay(amountCents int64) payBody {
	return payBody{
		TokenID:             cardToken,
		DeviceID:            deviceID,
		ExpectedAmountCents: amountCents,
	}
}

// payableDraft is a draft of one session in soles, ready to pay online.
func payableDraft(t *testing.T, app testApp) createJSON {
	t.Helper()

	form := app.seedForm(t, formWith(1, 0))

	return app.createDraft(t, app.validBody(t, form))
}

func payPath(token string) string { return publicPath + "/" + token + "/pay" }

func TestPayAnswersTheChargeOutcome(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		gateway      func(g *fakeGateway)
		jobsErr      error
		want         payJSON
		wantPayments int64
		wantQueued   int
		wantPending  bool
	}{
		{
			"a successful charge",
			func(*fakeGateway) {},
			nil,
			payJSON{Status: statusPaid, Message: "Pago recibido."},
			1, 1, false,
		},
		{
			"a card that needs 3DS",
			func(g *fakeGateway) {
				g.result.Status = payments.ChargeRequiresAuthentication
			},
			nil,
			payJSON{
				Status:  "REQUIRES_AUTHENTICATION",
				Message: "El banco necesita confirmar tu identidad.",
			},
			0, 0, false,
		},
		{
			"a declined card",
			func(g *fakeGateway) {
				g.result.Status = payments.ChargeDeclined
				g.result.UserMessage = "Fondos insuficientes."
			},
			nil,
			payJSON{Status: statusFailed, Message: "Fondos insuficientes."},
			0, 0, false,
		},
		{
			"a rejected request",
			func(g *fakeGateway) { g.chargeErr = payments.ErrRejected },
			nil,
			payJSON{Status: statusFailed, Message: messageFailed},
			0, 0, false,
		},
		{
			"an unreadable card token",
			func(g *fakeGateway) { g.tokenEmailErr = errors.New("timeout") },
			nil,
			payJSON{Status: statusFailed, Message: messageFailed},
			0, 0, false,
		},
		{
			"an unknown outcome",
			func(g *fakeGateway) {
				g.chargeErr = fmt.Errorf("read: %w", payments.ErrOutcomeUnknown)
			},
			nil,
			payJSON{
				Status:  statusProcessing,
				Message: "Estamos confirmando tu pago. Te enviaremos un correo.",
			},
			0,
			0,
			true,
		},
		{
			"a charge that cannot be recorded",
			func(*fakeGateway) {},
			errors.New("queue down"),
			payJSON{
				Status:  statusProcessing,
				Message: "Estamos confirmando tu pago. Te enviaremos un correo.",
			},
			0,
			0,
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			created := payableDraft(t, app)
			app.gateway.result.AmountCents = sessionPEN
			tt.gateway(app.gateway)
			app.jobs.fail(tt.jobsErr)

			res := app.post(t, payPath(created.Token), validPay)
			if res.Status != http.StatusOK || res.Message != successMessage {
				t.Fatalf("pay = %d %s, want 200", res.Status, res.Message)
			}

			var got payJSON
			decode(t, res, &got)

			stored := app.queryInt(t, "SELECT COUNT(*) FROM payments")
			pending := app.queryInt(t, "SELECT COUNT(*) FROM orders "+
				"WHERE payment_pending_at IS NOT NULL") == 1
			queued := app.jobs.confirmations()

			if got != tt.want || stored != tt.wantPayments ||
				len(queued) != tt.wantQueued || pending != tt.wantPending {
				t.Errorf("pay = %+v, %d payments, queued %+v, pending %t; "+
					"want %+v, %d, %d queued, %t",
					got, stored, queued, pending, tt.want,
					tt.wantPayments, tt.wantQueued, tt.wantPending)
			}
		})
	}
}

func TestPayChargesTheBalanceAndSettlesTheOrder(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)
	created := payableDraft(t, app)
	app.gateway.result.AmountCents = sessionPEN
	orderID := created.Cart.OrderID

	res := app.post(t, payPath(created.Token), validPay)
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf("pay = %d %s, want 200", res.Status, res.Message)
	}

	charges := app.gateway.chargeRequests()
	queued := app.jobs.confirmations()

	want := payments.ChargeRequest{
		AmountCents:  sessionPEN,
		CurrencyCode: pen,
		Email:        "payer@example.com",
		TokenID:      cardToken,
		Description:  "Inscripción Curso",
		OrderID:      orderID,
		Customer: payments.Customer{
			FirstName:   "Ana",
			LastName:    "Pérez",
			PhoneNumber: "999999999",
			DeviceID:    deviceID,
		},
		Authentication: nil,
	}
	if len(charges) != 1 || charges[0] != want {
		t.Errorf("charges = %+v, want only %+v", charges, want)
	}

	if app.orderStatus(t, orderID) != statusPaid || len(queued) != 1 ||
		queued[0].kind != registration.ConfirmationPaid {
		t.Errorf("after pay: status %s, queued %+v; want PAID, one paid "+
			"confirmation", app.orderStatus(t, orderID), queued)
	}
}

func TestPayChargesAMealsOnlyRegistration(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)
	app.gateway.result.AmountCents = mealPEN
	form := app.seedForm(t, formWith(1, 1))
	body := app.validBody(t, form)
	withTheMeal(&body, form)

	created := app.createDraft(t, body)
	app.submitDraft(t, created.Token)
	// As staff can leave it.
	app.exec(t, "DELETE FROM submission_sessions")
	app.exec(t, "DELETE FROM order_session_items")

	res := app.post(t, payPath(created.Token), expectingPay(mealPEN))
	if res.Status != http.StatusOK || res.Message != successMessage ||
		len(app.gateway.chargeRequests()) != 1 {
		t.Errorf("pay a meals-only registration = %d %s, %d charges; "+
			"want 200 Success, 1 charge",
			res.Status, res.Message, len(app.gateway.chargeRequests()))
	}
}

func TestPayNeverChargesTwice(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)
	created := payableDraft(t, app)
	app.gateway.result.AmountCents = sessionPEN

	first := app.post(t, payPath(created.Token), validPay)
	second := app.post(t, payPath(created.Token), validPay)

	charges := len(app.gateway.chargeRequests())
	if first.Status != http.StatusOK || first.Message != successMessage ||
		second.Status != http.StatusConflict ||
		second.Message != string(api.ErrorTypeConflict) || charges != 1 {
		t.Errorf("pay twice = %d then %d %s, %d charges; "+
			"want 200 then 409 CONFLICT, 1 charge",
			first.Status, second.Status, second.Message, charges)
	}
}

func TestPayRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		prepare     func(t *testing.T, app testApp)
		body        any
		wantStatus  int
		wantMessage api.ErrorType
		token       func(created string) string
	}{
		{
			"an invalid card token",
			noPayPreparation,
			payBody{
				TokenID: "abc", DeviceID: deviceID,
				ExpectedAmountCents: sessionPEN,
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			createdToken,
		},
		{
			"a card token past 64 characters",
			noPayPreparation,
			payBody{
				TokenID: strings.Repeat("a", 65), DeviceID: deviceID,
				ExpectedAmountCents: sessionPEN,
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			createdToken,
		},
		{
			"a card token with a line break",
			noPayPreparation,
			payBody{
				TokenID: cardToken + "\n", DeviceID: deviceID,
				ExpectedAmountCents: sessionPEN,
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			createdToken,
		},
		{
			"an empty card token",
			noPayPreparation,
			payBody{
				TokenID: "", DeviceID: deviceID,
				ExpectedAmountCents: sessionPEN,
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			createdToken,
		},
		{
			"a device id that is not a UUID",
			noPayPreparation,
			payBody{
				TokenID: cardToken, DeviceID: "device",
				ExpectedAmountCents: sessionPEN,
			},
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			createdToken,
		},
		{
			"no expected amount",
			noPayPreparation,
			expectingPay(0),
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			createdToken,
		},
		{
			"an expected amount below the balance",
			noPayPreparation,
			expectingPay(sessionPEN - 1),
			http.StatusConflict, api.ErrorTypeCartChanged,
			createdToken,
		},
		{
			"an expected amount above the balance",
			noPayPreparation,
			expectingPay(sessionPEN + 1),
			http.StatusConflict, api.ErrorTypeCartChanged,
			createdToken,
		},
		{
			staffCaseMalformed,
			noPayPreparation,
			`{"tokenId":`,
			http.StatusBadRequest, api.ErrorTypeBadRequest,
			createdToken,
		},
		{
			"a payment pending",
			func(t *testing.T, app testApp) {
				t.Helper()
				app.exec(
					t,
					"UPDATE orders SET payment_pending_at = unixepoch()",
				)
			},
			validPay,
			http.StatusConflict, api.ErrorTypeConflict,
			createdToken,
		},
		{
			"a balance below the minimum charge",
			func(t *testing.T, app testApp) {
				t.Helper()
				app.exec(t, "UPDATE session_prices SET amount_cents = 299")
				app.exec(
					t,
					"UPDATE order_session_items SET unit_price_cents = 299",
				)
			},
			validPay,
			http.StatusConflict, api.ErrorTypeConflict,
			createdToken,
		},
		{
			"a cancelled registration",
			func(t *testing.T, app testApp) {
				t.Helper()
				app.exec(t, "UPDATE orders SET status = 'CANCELLED'")
			},
			validPay,
			http.StatusConflict, api.ErrorTypeConflict,
			createdToken,
		},
		{
			"a draft on a disabled form",
			func(t *testing.T, app testApp) {
				t.Helper()
				app.exec(t, "UPDATE forms SET is_enabled = FALSE")
			},
			validPay,
			http.StatusNotFound, api.ErrorTypeNotFound,
			createdToken,
		},
		{
			"a draft without items",
			func(t *testing.T, app testApp) {
				t.Helper()
				app.exec(t, "DELETE FROM submission_sessions")
			},
			validPay,
			http.StatusConflict, api.ErrorTypeSelectionUnavailable,
			createdToken,
		},
		{
			caseUnknownToken,
			noPayPreparation,
			validPay,
			http.StatusNotFound, api.ErrorTypeNotFound,
			unknownToken,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			created := payableDraft(t, app)
			tt.prepare(t, app)

			res := app.post(t, payPath(tt.token(created.Token)), tt.body)

			charges := len(app.gateway.chargeRequests())
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) || charges != 0 {
				t.Errorf("pay %v = %d %s, %d charges; want %d %s, none",
					tt.body, res.Status, res.Message, charges,
					tt.wantStatus, tt.wantMessage)
			}
		})
	}
}

func TestPayLimitsAttemptsPerOrder(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)
	created := payableDraft(t, app)
	app.gateway.result.Status = payments.ChargeDeclined

	for attempt := range 5 {
		res := app.post(t, payPath(created.Token), validPay)
		if res.Status != http.StatusOK || res.Message != successMessage {
			t.Fatalf("attempt %d = %d %s, want 200",
				attempt+1, res.Status, res.Message)
		}
	}

	res := app.post(t, payPath(created.Token), validPay)

	charges := len(app.gateway.chargeRequests())
	if res.Status != http.StatusTooManyRequests ||
		res.Message != string(api.ErrorTypeRateLimit) || charges != 5 {
		t.Errorf("sixth attempt = %d %s, %d charges; "+
			"want 429 RATE_LIMIT, 5 charges", res.Status, res.Message, charges)
	}
}

func TestPayFollowsThePaymentPendingWindow(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		pendingAgo  int64
		wantStatus  int
		wantMessage string
	}{
		{"pending past the window", 601, http.StatusOK, successMessage},
		{
			"pending within the window",
			599,
			http.StatusConflict,
			string(api.ErrorTypeConflict),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			app.Server.Cfg().Registration.PaymentPendingWindow = 10 * time.Minute
			created := payableDraft(t, app)
			app.gateway.result.AmountCents = sessionPEN
			app.exec(
				t,
				"UPDATE orders SET payment_pending_at = unixepoch() - ?",
				tt.pendingAgo,
			)

			res := app.post(t, payPath(created.Token), validPay)
			if res.Status != tt.wantStatus || res.Message != tt.wantMessage {
				t.Errorf("pay %d seconds after a pending payment = %d %q, "+
					"want %d %q", tt.pendingAgo, res.Status, res.Message,
					tt.wantStatus, tt.wantMessage)
			}
		})
	}
}

func noPayPreparation(*testing.T, testApp) {}

func TestPayAttemptResetsTheDraftIdleTimer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		prepare    func(t *testing.T, app testApp, token string)
		wantStatus int
	}{
		{
			"a declined card",
			func(_ *testing.T, app testApp, _ string) {
				app.gateway.result.Status = payments.ChargeDeclined
			},
			http.StatusOK,
		},
		{
			"an unreadable card token",
			func(_ *testing.T, app testApp, _ string) {
				app.gateway.tokenEmailErr = errors.New("timeout")
			},
			http.StatusOK,
		},
		{
			"an attempt over the per-order limit",
			func(t *testing.T, app testApp, token string) {
				t.Helper()

				app.gateway.result.Status = payments.ChargeDeclined
				for range 5 {
					app.post(t, payPath(token), validPay)
				}
			},
			http.StatusTooManyRequests,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			created := payableDraft(t, app)
			tt.prepare(t, app, created.Token)
			app.exec(t, "UPDATE orders SET updated_at = unixepoch() - 3600")

			start := api.Now().Unix()
			res := app.post(t, payPath(created.Token), validPay)
			updated := app.queryInt(t, "SELECT updated_at FROM orders")

			if res.Status != tt.wantStatus || updated < start {
				t.Errorf("pay = %d %s, updated_at %d; want %d, at least %d",
					res.Status, res.Message, updated, tt.wantStatus, start)
			}
		})
	}
}
