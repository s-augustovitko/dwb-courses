package mail_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/matcornic/hermes/v2"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/mail"
)

const (
	testRecipient = "ana@example.com"
	testLink      = "https://app.example.test/registrations/abc/qr"
	testDetail    = "detalle-unico"
)

var errProvider = errors.New("provider down")

func newMailApp(t *testing.T) *apitest.App {
	t.Helper()

	return apitest.New(t, func(fiber.Router, api.Server) {})
}

func TestSendEmailRendersTheContent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		link        string
		qr          []byte
		details     []hermes.Entry
		wantLink    bool
		wantImages  int
		wantMarker  bool
		wantDetails bool
	}{
		{"link and QR", testLink, []byte("png"), nil, true, 1, false, false},
		{"QR only", "", []byte("png"), nil, false, 1, false, false},
		{
			"no QR keeps the marker text",
			testLink, nil, nil, true, 0, true, false,
		},
		{
			"details",
			testLink, nil,
			[]hermes.Entry{{Key: "Usuario", Value: testDetail}},
			true, 0, true, true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newMailApp(t)

			err := app.Server.Mailer().SendEmail(
				t.Context(),
				mail.Content{
					To:         testRecipient,
					Subject:    "Tu inscripción fue registrada",
					Name:       "Ana",
					Intros:     []string{"Hola " + mail.QRMarker},
					Details:    tt.details,
					Table:      nil,
					ActionText: "Ver inscripción",
					Link:       tt.link,
					QRPNG:      tt.qr,
				},
			)
			if err != nil {
				t.Fatalf("SendEmail() error = %v", err)
			}

			sent := app.Mail.Messages()
			if len(sent) != 1 || sent[0].To != testRecipient ||
				sent[0].From != app.Server.Cfg().Email.From {
				t.Fatalf(
					"sent = %+v, want one email to %s",
					sent,
					testRecipient,
				)
			}

			html := sent[0].HTML
			if got := strings.Contains(html, testLink); got != tt.wantLink {
				t.Errorf("email has the link = %v, want %v", got, tt.wantLink)
			}

			if got := len(sent[0].InlineImages); got != tt.wantImages {
				t.Errorf("inline images = %d, want %d", got, tt.wantImages)
			}

			if got := strings.Contains(
				html,
				mail.QRMarker,
			); got != tt.wantMarker {
				t.Errorf(
					"email has the QR marker = %v, want %v",
					got,
					tt.wantMarker,
				)
			}

			if got := strings.Contains(
				html,
				testDetail,
			); got != tt.wantDetails {
				t.Errorf(
					"email has the details = %v, want %v",
					got,
					tt.wantDetails,
				)
			}
		})
	}
}

func TestSendEmailReturnsTheProviderError(t *testing.T) {
	t.Parallel()

	app := newMailApp(t)
	app.Mail.Fail(errProvider)

	err := app.Server.Mailer().SendEmail(t.Context(), mail.Content{
		To:         testRecipient,
		Subject:    "Asunto",
		Name:       "Ana",
		Intros:     []string{"Hola"},
		Details:    nil,
		Table:      nil,
		ActionText: "",
		Link:       "",
		QRPNG:      nil,
	})
	if !errors.Is(err, errProvider) {
		t.Errorf("SendEmail() error = %v, want %v", err, errProvider)
	}
}
