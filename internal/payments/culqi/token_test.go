package culqi_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"dwb-courses/internal/payments"
	"dwb-courses/internal/payments/culqi"
)

// noDetails is the answer to a lookup that failed.
var noDetails payments.ChargeDetails

// errAny marks a case that must fail without a specific sentinel.
var errAny = errors.New("any error")

func matches(err, want error) bool {
	if errors.Is(want, errAny) {
		return err != nil
	}

	return errors.Is(err, want)
}

func TestTokenEmail(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		tokenID      string
		status       int
		body         string
		want         string
		wantErr      error
		wantRequests int
	}{
		{
			"the payer's email",
			testTokenID, http.StatusOK, `{"email":"` + testEmail + `"}`,
			testEmail, nil, 1,
		},
		{
			"a Unicode email",
			testTokenID, http.StatusOK, `{"email":"josé@ejemplo.pe"}`,
			"josé@ejemplo.pe", nil, 1,
		},
		{
			"a token without email",
			testTokenID, http.StatusOK, `{"email":""}`,
			"", payments.ErrRejected, 1,
		},
		{
			"an unknown token",
			testTokenID, http.StatusNotFound, `{}`,
			"", payments.ErrNotFound, 1,
		},
		{
			"a failing provider",
			testTokenID, http.StatusInternalServerError, `{}`,
			"", errAny, 1,
		},
		{
			"a malformed answer",
			testTokenID, http.StatusOK, `{"email":`,
			"", errAny, 1,
		},
		{
			"an invalid token id is never sent",
			"tkn_live_../charges", http.StatusOK, `{}`,
			"", payments.ErrRejected, 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client, fake := newFakeCulqi(t, tt.status, tt.body)

			got, err := client.TokenEmail(t.Context(), tt.tokenID)
			if got != tt.want || !matches(err, tt.wantErr) {
				t.Errorf(
					"TokenEmail(%q) after %d %s = %q, %v; want %q, %v",
					tt.tokenID,
					tt.status,
					tt.body,
					got,
					err,
					tt.want,
					tt.wantErr,
				)
			}

			requests := fake.recorded()
			if len(requests) != tt.wantRequests {
				t.Fatalf("Culqi got %d requests, want %d",
					len(requests), tt.wantRequests)
			}

			if tt.wantRequests == 1 && (requests[0].method != http.MethodGet ||
				requests[0].path != "/tokens/"+tt.tokenID ||
				requests[0].authorization != "Bearer "+testKey) {
				t.Errorf("request = %+v, want GET /tokens/%s with the key",
					requests[0], tt.tokenID)
			}

			assertNoSecrets(t, err, testEmail)
		})
	}
}

func TestGetCharge(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		chargeID     string
		status       int
		body         string
		want         payments.ChargeDetails
		wantErr      error
		wantRequests int
	}{
		{
			"a paid charge",
			testChargeID, http.StatusOK, succeededBody[:len(succeededBody)-1] +
				`,"metadata":{"order_id":"orden-1"}}`,
			payments.ChargeDetails{
				ID: testChargeID, Paid: true, AmountCents: 15000,
				CurrencyCode: pen, OrderID: "orden-1",
			},
			nil, 1,
		},
		{
			"an unpaid charge reporting only currency",
			testChargeID, http.StatusOK,
			`{"id":"chr_live_0123456789ab","capture":false,"amount":500,` +
				`"currency":"USD","outcome":{"type":"venta_exitosa"}}`,
			payments.ChargeDetails{
				ID: testChargeID, Paid: false, AmountCents: 500,
				CurrencyCode: "USD", OrderID: "",
			},
			nil, 1,
		},
		{
			"an order id that is not text",
			testChargeID, http.StatusOK,
			`{"id":"chr_live_0123456789ab","metadata":{"order_id":42}}`,
			payments.ChargeDetails{
				ID: testChargeID, Paid: false, AmountCents: 0,
				CurrencyCode: "", OrderID: "",
			},
			nil, 1,
		},
		{
			"an unknown charge",
			testChargeID, http.StatusNotFound, `{}`,
			noDetails,
			payments.ErrNotFound, 1,
		},
		{
			"a failing provider",
			testChargeID, http.StatusBadGateway, `{}`,
			noDetails,
			errAny, 1,
		},
		{
			"a redirect",
			testChargeID, http.StatusFound, `{}`,
			noDetails,
			errAny, 1,
		},
		{
			"a malformed answer",
			testChargeID, http.StatusOK, `{"id":`,
			noDetails,
			errAny, 1,
		},
		{
			"an invalid charge id is never sent",
			"chr_live_../../tokens", http.StatusOK, succeededBody,
			noDetails,
			payments.ErrRejected, 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client, fake := newFakeCulqi(t, tt.status, tt.body)

			got, err := client.GetCharge(t.Context(), tt.chargeID)
			if got != tt.want || !matches(err, tt.wantErr) {
				t.Errorf(
					"GetCharge(%q) after %d %s = %+v, %v; want %+v, %v",
					tt.chargeID,
					tt.status,
					tt.body,
					got,
					err,
					tt.want,
					tt.wantErr,
				)
			}

			requests := fake.recorded()
			if len(requests) != tt.wantRequests {
				t.Fatalf("Culqi got %d requests, want %d",
					len(requests), tt.wantRequests)
			}

			if tt.wantRequests == 1 && (requests[0].method != http.MethodGet ||
				requests[0].path != "/charges/"+tt.chargeID) {
				t.Errorf("request = %+v, want GET /charges/%s",
					requests[0], tt.chargeID)
			}

			assertNoSecrets(t, err)
		})
	}
}

func TestGetChargeNeverResendsTheKeyToARedirect(t *testing.T) {
	t.Parallel()

	_, target := newFakeCulqi(t, http.StatusOK, succeededBody)
	redirect := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, target.url+"/charges/"+testChargeID,
				http.StatusMovedPermanently)
		},
	))
	t.Cleanup(redirect.Close)

	_, err := culqi.New(redirect.URL, testKey, testTimeout).
		GetCharge(t.Context(), testChargeID)
	if err == nil {
		t.Error("GetCharge() after a redirect error = nil, want an error")
	}

	if got := len(target.recorded()); got != 0 {
		t.Errorf("redirect target got %d requests, want 0", got)
	}

	assertNoSecrets(t, err)
}

func TestTokenEmailKeepsTheTokenOutOfNetworkErrors(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()

	_, err := culqi.New(server.URL, testKey, testTimeout).
		TokenEmail(t.Context(), testTokenID)
	if err == nil {
		t.Error("TokenEmail() with Culqi down error = nil, want an error")
	}

	assertNoSecrets(t, err, testTokenID)
}
