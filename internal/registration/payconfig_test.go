package registration_test

import (
	"net/http"
	"strings"
	"testing"
)

const (
	publicKey = "pk_test"
	secretKey = "sk_test"
	rsaID     = "rsa-id"

	checkoutURL = "https://checkout.test/checkout-js"
	threeDSURL  = "https://checkout.test/3ds"
)

type paymentConfigJSON struct {
	Provider     string `json:"provider"`
	PublicKey    string `json:"publicKey"`
	RSAID        string `json:"rsaId"`
	RSAPublicKey string `json:"rsaPublicKey"`
	CheckoutURL  string `json:"checkoutUrl"`
	ThreeDSURL   string `json:"threeDsUrl"`
}

func TestPaymentConfigNeverIncludesTheSecret(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		rsaID, rsaKey string
		want          paymentConfigJSON
	}{
		{
			"with the RSA pair",
			rsaID, "rsa-key",
			paymentConfigJSON{
				Provider: provider, PublicKey: publicKey,
				RSAID: rsaID, RSAPublicKey: "rsa-key",
				CheckoutURL: checkoutURL, ThreeDSURL: threeDSURL,
			},
		},
		{
			"half of the RSA pair",
			rsaID, "",
			paymentConfigJSON{
				Provider: provider, PublicKey: publicKey,
				RSAID: "", RSAPublicKey: "",
				CheckoutURL: checkoutURL, ThreeDSURL: threeDSURL,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			culqi := &app.Server.Cfg().Culqi
			culqi.PublicKey, culqi.SecretKey = publicKey, secretKey
			culqi.RSAID, culqi.RSAPublicKey = tt.rsaID, tt.rsaKey
			culqi.CheckoutURL, culqi.ThreeDSURL = checkoutURL, threeDSURL

			res := app.get(t, "/api/v1/public/payment/config")
			if res.Status != http.StatusOK || res.Message != successMessage {
				t.Fatalf("GET payment config = %d %s, want 200",
					res.Status, res.Message)
			}

			if strings.Contains(string(res.Data), secretKey) {
				t.Errorf("GET payment config = %s, holds the secret", res.Data)
			}

			var got paymentConfigJSON
			decode(t, res, &got)

			if got != tt.want {
				t.Errorf("GET payment config = %+v, want %+v", got, tt.want)
			}
		})
	}
}
