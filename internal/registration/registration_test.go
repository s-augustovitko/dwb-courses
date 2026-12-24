package registration_test

import (
	"net/http"
	"strings"
	"testing"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/config"
	"dwb-courses/internal/registration"
)

func TestPublicRoutesNeedNoSession(t *testing.T) {
	t.Parallel()

	token := strings.Repeat("A", 43)

	tests := []struct {
		method     string
		path       string
		wantStatus int
	}{
		{http.MethodPost, publicPath, http.StatusBadRequest},
		{http.MethodGet, publicPath + "/" + token, http.StatusNotFound},
		{http.MethodPut, publicPath + "/" + token, http.StatusBadRequest},
		{
			http.MethodPost,
			publicPath + "/" + token + "/submit",
			http.StatusNotFound,
		},
		{
			http.MethodPost,
			publicPath + "/" + token + "/pay",
			http.StatusBadRequest,
		},
		{http.MethodGet, publicPath + "/" + token + "/qr", http.StatusNotFound},
		{http.MethodPost, webhookPath, http.StatusBadRequest},
		{http.MethodGet, "/api/v1/public/payment/config", http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)

			res := app.Do(t, apitest.Request{
				Method: tt.method,
				Path:   tt.path,
				Body:   nil,
				Cookie: nil,
			})
			if res.Status != tt.wantStatus ||
				res.Message == string(api.ErrorTypeUnauthorized) {
				t.Errorf("%s %s without session = %d %s, want %d",
					tt.method, tt.path, res.Status, res.Message, tt.wantStatus)
			}
		})
	}
}

func TestPayAndWebhookAreLimitedPerClient(t *testing.T) {
	t.Parallel()

	token := strings.Repeat("A", 43)

	tests := []struct {
		name string
		path string
	}{
		{"pay", publicPath + "/" + token + "/pay"},
		{"webhook", webhookPath},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(
				t,
				registration.Router,
				apitest.WithConfig(func(cfg *config.Config) {
					cfg.RateLimit.PaymentIP = 1
					cfg.RateLimit.WebhookIP = 1
				}),
			)
			request := apitest.Request{
				Method: http.MethodPost,
				Path:   tt.path,
				Body:   nil,
				Cookie: nil,
			}

			app.Do(t, request)

			res := app.Do(t, request)
			if res.Status != http.StatusTooManyRequests ||
				res.Message != string(api.ErrorTypeRateLimit) {
				t.Errorf("second POST %s = %d %s, want 429 RATE_LIMIT",
					tt.path, res.Status, res.Message)
			}
		})
	}
}

func TestRegistrantURLLinksTheTokenPage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		link  string
		token string
		want  string
	}{
		{
			"token",
			"https://cursos.example.com",
			"abc_-123",
			"https://cursos.example.com/registrations/abc_-123",
		},
		{
			"local link",
			"http://localhost:3000",
			"t",
			"http://localhost:3000/registrations/t",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var cfg config.Config

			cfg.Email.Link = tt.link

			if got := registration.RegistrantURL(
				&cfg,
				tt.token,
			); got != tt.want {
				t.Errorf(
					"RegistrantURL(%q, %q) = %q, want %q",
					tt.link, tt.token, got, tt.want,
				)
			}
		})
	}
}
