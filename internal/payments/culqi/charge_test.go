package culqi_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"dwb-courses/internal/api"
	"dwb-courses/internal/payments"
	"dwb-courses/internal/payments/culqi"
)

const (
	succeededBody = `{"id":"chr_live_0123456789ab","capture":true,` +
		`"outcome":{"type":"venta_exitosa"},"amount":15000,` +
		`"currency_code":"PEN"}`
	saleSucceeded   = "venta_exitosa"
	genericDeclined = "No se pudo procesar el pago con esta tarjeta. " +
		"Intenta con otra o paga en persona."
)

func chargeRequest() payments.ChargeRequest {
	return payments.ChargeRequest{
		AmountCents:  15000,
		CurrencyCode: pen,
		Email:        testEmail,
		TokenID:      testTokenID,
		Description:  "Curso de verano",
		OrderID:      "0190a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b",
		Customer: payments.Customer{
			FirstName:   "Ana",
			LastName:    "Pérez",
			PhoneNumber: "999888777",
			DeviceID:    "device-1",
		},
		Authentication: nil,
	}
}

// noResult is the result of a charge that failed.
var noResult payments.ChargeResult

// chargeBodyJSON is the charge body as Culqi reads it.
type chargeBodyJSON struct {
	Amount           int64  `json:"amount"`
	CurrencyCode     string `json:"currency_code"`
	Email            string `json:"email"`
	SourceID         string `json:"source_id"`
	Capture          bool   `json:"capture"`
	Description      string `json:"description"`
	AntifraudDetails struct {
		FirstName         string `json:"first_name"`
		LastName          string `json:"last_name"`
		PhoneNumber       string `json:"phone_number"`
		DeviceFingerprint string `json:"device_finger_print_id"`
	} `json:"antifraud_details"`
	Authentication3DS map[string]string `json:"authentication_3DS"`
	Metadata          map[string]string `json:"metadata"`
}

func TestChargeSendsTheRequestCulqiExpects(t *testing.T) {
	t.Parallel()

	client, fake := newFakeCulqi(t, http.StatusCreated, succeededBody)

	request := chargeRequest()
	request.Description = strings.Repeat("ñ", 81)
	request.Customer.FirstName = strings.Repeat("á", 51)
	request.Customer.LastName = strings.Repeat("ü", 50)

	if _, err := client.Charge(t.Context(), request); err != nil {
		t.Fatalf("Charge() error = %v", err)
	}

	requests := fake.recorded()
	if len(requests) != 1 {
		t.Fatalf("Culqi got %d requests, want 1", len(requests))
	}

	got := requests[0]
	if got.method != http.MethodPost || got.path != "/charges" ||
		got.authorization != "Bearer "+testKey ||
		got.contentType != "application/json" {
		t.Errorf(
			"request = %s %s auth %q type %q, want POST /charges with the key",
			got.method, got.path, got.authorization, got.contentType,
		)
	}

	var body chargeBodyJSON
	if err := json.Unmarshal([]byte(got.body), &body); err != nil {
		t.Fatalf("decode charge body %s: %v", got.body, err)
	}

	tests := []struct {
		name string
		got  any
		want any
	}{
		{"amount", body.Amount, int64(15000)},
		{"currency_code", body.CurrencyCode, pen},
		{"email", body.Email, testEmail},
		{"source_id", body.SourceID, testTokenID},
		{"capture", body.Capture, true},
		{
			"description capped at 80 runes",
			body.Description,
			strings.Repeat("ñ", 80),
		},
		{
			"first_name capped at 50 runes",
			body.AntifraudDetails.FirstName,
			strings.Repeat("á", 50),
		},
		{
			"last_name at the 50 rune limit",
			body.AntifraudDetails.LastName,
			strings.Repeat("ü", 50),
		},
		{"phone_number", body.AntifraudDetails.PhoneNumber, "999888777"},
		{
			"device_finger_print_id",
			body.AntifraudDetails.DeviceFingerprint,
			"device-1",
		},
		{
			"no 3DS without authentication",
			body.Authentication3DS,
			map[string]string(nil),
		},
		{
			"metadata",
			body.Metadata,
			map[string]string{"order_id": request.OrderID},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if !reflect.DeepEqual(tt.got, tt.want) {
				t.Errorf(
					"charge body %s = %v, want %v",
					tt.name, tt.got, tt.want,
				)
			}
		})
	}
}

func TestChargeSendsThe3DSResult(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		auth payments.Authentication3DS
		want map[string]string
	}{
		{
			"3DS 1 with xid",
			payments.Authentication3DS{
				ECI:                          "05",
				XID:                          "xid-1",
				CAVV:                         "cavv-1",
				ProtocolVersion:              "1.0.2",
				DirectoryServerTransactionID: "",
			},
			map[string]string{
				"eci": "05", "xid": "xid-1", "cavv": "cavv-1",
				"protocolVersion": "1.0.2",
			},
		},
		{
			"3DS 2 with a transaction id",
			payments.Authentication3DS{
				ECI:                          "05",
				XID:                          "",
				CAVV:                         "cavv-2",
				ProtocolVersion:              "2.1.0",
				DirectoryServerTransactionID: "ds-1",
			},
			map[string]string{
				"eci": "05", "cavv": "cavv-2", "protocolVersion": "2.1.0",
				"directoryServerTransactionId": "ds-1",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client, fake := newFakeCulqi(t, http.StatusCreated, succeededBody)
			request := chargeRequest()
			request.Authentication = &tt.auth

			if _, err := client.Charge(t.Context(), request); err != nil {
				t.Fatalf("Charge() error = %v", err)
			}

			var body chargeBodyJSON
			if err := json.Unmarshal(
				[]byte(fake.recorded()[0].body),
				&body,
			); err != nil {
				t.Fatalf("decode charge body: %v", err)
			}

			if !reflect.DeepEqual(body.Authentication3DS, tt.want) {
				t.Errorf(
					"authentication_3DS = %v, want %v",
					body.Authentication3DS,
					tt.want,
				)
			}
		})
	}
}

// createdCharge is a charge Culqi answers with 201.
type createdCharge struct {
	id       string
	capture  bool
	outcome  string
	amount   int64
	currency string
}

func (c createdCharge) body() string {
	return fmt.Sprintf(
		`{"id":%q,"capture":%t,"outcome":{"type":%q},"amount":%d,`+
			`"currency_code":%q}`,
		c.id, c.capture, c.outcome, c.amount, c.currency,
	)
}

func TestChargeClassifiesTheAnswer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		status  int
		body    string
		amount  int64
		want    payments.ChargeResult
		wantErr error
	}{
		{
			"a successful sale",
			http.StatusCreated, succeededBody, 15000,
			payments.ChargeResult{
				Status: payments.ChargeSucceeded, ChargeID: testChargeID,
				AmountCents: 15000, UserMessage: "",
			},
			nil,
		},
		{
			"a sale reporting only currency",
			http.StatusCreated,
			`{"id":"chr_live_0123456789ab","capture":true,` +
				`"outcome":{"type":"venta_exitosa"},"amount":15000,"currency":"PEN"}`,
			15000,
			payments.ChargeResult{
				Status: payments.ChargeSucceeded, ChargeID: testChargeID,
				AmountCents: 15000, UserMessage: "",
			},
			nil,
		},
		{
			"a different amount",
			http.StatusCreated,
			createdCharge{testChargeID, true, saleSucceeded, 14999, pen}.body(),
			15000,
			noResult,
			payments.ErrOutcomeUnknown,
		},
		{
			"a different currency",
			http.StatusCreated,
			createdCharge{
				testChargeID,
				true,
				saleSucceeded,
				15000,
				"USD",
			}.body(),
			15000,
			noResult,
			payments.ErrOutcomeUnknown,
		},
		{
			"an uncaptured charge",
			http.StatusCreated,
			createdCharge{
				testChargeID,
				false,
				saleSucceeded,
				15000,
				pen,
			}.body(),
			15000,
			noResult,
			payments.ErrOutcomeUnknown,
		},
		{
			"another outcome",
			http.StatusCreated,
			createdCharge{
				testChargeID,
				true,
				"venta_pendiente",
				15000,
				pen,
			}.body(),
			15000,
			noResult,
			payments.ErrOutcomeUnknown,
		},
		{
			"an invalid charge id",
			http.StatusCreated,
			createdCharge{
				"chr_test_0123456789ab", true, saleSucceeded, 15000, pen,
			}.body(),
			15000,
			noResult,
			payments.ErrOutcomeUnknown,
		},
		{
			"a zero amount request",
			http.StatusCreated,
			createdCharge{testChargeID, true, saleSucceeded, 0, pen}.body(),
			0,
			noResult,
			payments.ErrOutcomeUnknown,
		},
		{
			"a malformed 201",
			http.StatusCreated, `{"id":`, 15000,
			noResult,
			payments.ErrOutcomeUnknown,
		},
		{
			"a 3DS review",
			http.StatusOK, `{"action_code":"REVIEW"}`, 15000,
			payments.ChargeResult{
				Status:   payments.ChargeRequiresAuthentication,
				ChargeID: "", AmountCents: 0, UserMessage: "",
			},
			nil,
		},
		{
			"another action code",
			http.StatusOK, `{"action_code":"OTHER"}`, 15000,
			noResult,
			payments.ErrOutcomeUnknown,
		},
		{
			"a malformed 200",
			http.StatusOK, `[`, 15000,
			noResult,
			payments.ErrOutcomeUnknown,
		},
		{
			"a card decline",
			http.StatusPaymentRequired,
			`{"type":"card_error","code":"card_declined",` +
				`"user_message":"Tu tarjeta fue rechazada."}`,
			15000,
			payments.ChargeResult{
				Status: payments.ChargeDeclined, ChargeID: "", AmountCents: 0,
				UserMessage: "Tu tarjeta fue rechazada.",
			},
			nil,
		},
		{
			"a decline message with control characters",
			http.StatusPaymentRequired,
			`{"type":"card_error","user_message":"  Fondos\u0007 insuficientes\n "}`,
			15000,
			payments.ChargeResult{
				Status: payments.ChargeDeclined, ChargeID: "", AmountCents: 0,
				UserMessage: "Fondos insuficientes",
			},
			nil,
		},
		{
			"a decline without message",
			http.StatusPaymentRequired, `{"type":"card_error"}`, 15000,
			payments.ChargeResult{
				Status: payments.ChargeDeclined, ChargeID: "", AmountCents: 0,
				UserMessage: genericDeclined,
			},
			nil,
		},
		{
			"a decline message past 200 runes",
			http.StatusPaymentRequired,
			`{"type":"card_error","user_message":"` + strings.Repeat(
				"é",
				201,
			) + `"}`,
			15000,
			payments.ChargeResult{
				Status: payments.ChargeDeclined, ChargeID: "", AmountCents: 0,
				UserMessage: strings.Repeat("é", 200),
			},
			nil,
		},
		{
			"an invalid request",
			http.StatusBadRequest,
			`{"type":"invalid_request_error","code":"invalid_amount"}`,
			15000,
			noResult,
			payments.ErrRejected,
		},
		{
			"a malformed 4xx",
			http.StatusUnauthorized, `<html>`, 15000,
			noResult,
			payments.ErrRejected,
		},
		{
			"a request timeout",
			http.StatusRequestTimeout, ``, 15000,
			noResult,
			payments.ErrOutcomeUnknown,
		},
		{
			"a conflict",
			http.StatusConflict, `{"type":"card_error"}`, 15000,
			noResult,
			payments.ErrOutcomeUnknown,
		},
		{
			"a server error",
			http.StatusInternalServerError, `{"type":"api_error"}`, 15000,
			noResult,
			payments.ErrOutcomeUnknown,
		},
		{
			"an unexpected success status",
			http.StatusAccepted, succeededBody, 15000,
			noResult,
			payments.ErrOutcomeUnknown,
		},
		{
			"a body past the size cap",
			http.StatusCreated,
			`{"pad":"` + strings.Repeat("a", 1<<20) + `",` + succeededBody[1:],
			15000,
			noResult,
			payments.ErrOutcomeUnknown,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client, _ := newFakeCulqi(t, tt.status, tt.body)
			request := chargeRequest()
			request.AmountCents = tt.amount

			got, err := client.Charge(t.Context(), request)
			if !errors.Is(err, tt.wantErr) || got != tt.want {
				t.Errorf(
					"Charge() after %d %s = %+v, %v; want %+v, %v",
					tt.status, tt.name, got, err, tt.want, tt.wantErr,
				)
			}

			assertNoSecrets(
				t,
				err,
				testEmail,
				testTokenID,
				"999888777",
				"Pérez",
			)
		})
	}
}

func TestChargeWithoutAnAnswerIsOutcomeUnknown(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		start   func(t *testing.T) (*culqi.Client, context.Context)
		wantErr error
	}{
		{
			"a server that is down",
			func(t *testing.T) (*culqi.Client, context.Context) {
				t.Helper()

				server := httptest.NewServer(http.NotFoundHandler())
				server.Close()

				return culqi.New(
					server.URL,
					testKey,
					testTimeout,
				), t.Context()
			},
			nil,
		},
		{
			"a request cancelled while waiting",
			func(t *testing.T) (*culqi.Client, context.Context) {
				t.Helper()

				ctx, cancel := context.WithCancel(t.Context())
				server := httptest.NewServer(http.HandlerFunc(
					func(_ http.ResponseWriter, r *http.Request) {
						// The server notices the client leaving only once
						// the body is read.
						_, _ = io.Copy(io.Discard, r.Body)

						cancel()
						<-r.Context().Done()
					},
				))
				t.Cleanup(server.Close)

				return culqi.New(server.URL, testKey, testTimeout), ctx
			},
			context.Canceled,
		},
		{
			"a deadline already passed",
			func(t *testing.T) (*culqi.Client, context.Context) {
				t.Helper()

				client, _ := newFakeCulqi(t, http.StatusCreated, succeededBody)
				ctx, cancel := context.WithDeadline(
					t.Context(),
					api.FromUnix(0),
				)
				t.Cleanup(cancel)

				return client, ctx
			},
			context.DeadlineExceeded,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client, ctx := tt.start(t)

			_, err := client.Charge(ctx, chargeRequest())
			if !errors.Is(err, payments.ErrOutcomeUnknown) ||
				tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Errorf(
					"Charge() with %s error = %v, want %v and %v",
					tt.name, err, payments.ErrOutcomeUnknown, tt.wantErr,
				)
			}

			assertNoSecrets(t, err, testEmail, testTokenID)
		})
	}
}

func TestChargeNeverFollowsARedirect(t *testing.T) {
	t.Parallel()

	_, target := newFakeCulqi(t, http.StatusCreated, succeededBody)

	redirect := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(
				w,
				r,
				target.url+"/charges",
				http.StatusTemporaryRedirect,
			)
		},
	))
	t.Cleanup(redirect.Close)

	_, err := culqi.New(redirect.URL, testKey, testTimeout).
		Charge(t.Context(), chargeRequest())
	if !errors.Is(err, payments.ErrOutcomeUnknown) {
		t.Errorf("Charge() after a redirect error = %v, want %v",
			err, payments.ErrOutcomeUnknown)
	}

	if got := len(target.recorded()); got != 0 {
		t.Errorf("redirect target got %d requests, want 0", got)
	}
}
