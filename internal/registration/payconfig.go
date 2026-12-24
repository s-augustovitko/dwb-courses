package registration

import (
	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
)

type paymentConfigResponse struct {
	Provider     string `json:"provider"`
	PublicKey    string `json:"publicKey"`
	RSAID        string `json:"rsaId"`
	RSAPublicKey string `json:"rsaPublicKey"`
	CheckoutURL  string `json:"checkoutUrl"`
	ThreeDSURL   string `json:"threeDsUrl"`
}

// PaymentConfig tells the browser how to start a payment, never with a secret;
// the optional RSA pair is returned only when both halves are set.
func (s server) PaymentConfig(c fiber.Ctx) error {
	culqiCfg := s.Cfg().Culqi

	rsaID, rsaPublicKey := "", ""
	if culqiCfg.RSAID != "" && culqiCfg.RSAPublicKey != "" {
		rsaID, rsaPublicKey = culqiCfg.RSAID, culqiCfg.RSAPublicKey
	}

	return api.Success(c, paymentConfigResponse{
		Provider:     s.Gateway().Provider(),
		PublicKey:    culqiCfg.PublicKey,
		RSAID:        rsaID,
		RSAPublicKey: rsaPublicKey,
		CheckoutURL:  culqiCfg.CheckoutURL,
		ThreeDSURL:   culqiCfg.ThreeDSURL,
	})
}
