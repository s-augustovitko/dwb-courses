package smtp_test

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"dwb-courses/internal/mail"
	"dwb-courses/internal/mail/smtp"
)

const (
	recipient = "ana.perez@example.com"
	sender    = "no-reply@example.test"
	okReply   = "250 ok"
	localhost = "127.0.0.1"
	username  = "user"
)

func settings(port int, tls string) smtp.Settings {
	return smtp.Settings{
		Host:     localhost,
		Port:     port,
		Username: "",
		Password: "",
		TLS:      tls,
		Timeout:  5 * time.Second,
	}
}

func newClient(t *testing.T, s smtp.Settings) *smtp.Client {
	t.Helper()

	client, err := smtp.New(s)
	if err != nil {
		t.Fatalf("New(%+v) error = %v", s, err)
	}

	return client
}

func message(to string, images ...mail.InlineImage) mail.Message {
	return mail.Message{
		From:         sender,
		To:           to,
		Subject:      "Confirmación de inscripción",
		HTML:         `<p>Hola</p><img src="cid:qr">`,
		InlineImages: images,
	}
}

func TestNewAcceptsEveryTLSMode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		tls      string
		username string
	}{
		{"none without auth", smtp.TLSNone, ""},
		{"starttls with auth", smtp.TLSStartTLS, username},
		{"implicit tls with auth", smtp.TLSImplicit, username},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := settings(587, tt.tls)
			s.Username = tt.username
			s.Password = "secret"

			if _, err := smtp.New(s); err != nil {
				t.Errorf("New(tls %q) error = %v, want nil", tt.tls, err)
			}
		})
	}
}

func TestNewRejectsInvalidSettings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		host string
		tls  string
	}{
		{"unknown tls mode", localhost, "ssl"},
		{"empty tls mode", localhost, ""},
		{"empty host", "", smtp.TLSNone},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := settings(587, tt.tls)
			s.Host = tt.host

			if _, err := smtp.New(s); err == nil {
				t.Errorf("New(%+v) error = nil, want an error", s)
			}
		})
	}
}

func TestSendDeliversHTMLWithInlineImages(t *testing.T) {
	t.Parallel()

	qr := mail.InlineImage{
		CID:      "qr",
		Name:     "qr.png",
		MimeType: "image/png",
		Content:  []byte("png bytes"),
	}

	tests := []struct {
		name    string
		images  []mail.InlineImage
		want    []string
		notWant []string
	}{
		{
			name:   "without images",
			images: nil,
			want: []string{
				"From: <" + sender + ">",
				"To: <" + recipient + ">",
				"Subject: =?UTF-8?q?Confirmaci=C3=B3n_de_inscripci=C3=B3n?=",
				"Content-Type: text/html",
				`<p>Hola</p><img src=3D"cid:qr">`,
			},
			notWant: []string{"Content-Id:", "Content-ID:"},
		},
		{
			name:   "with the qr image",
			images: []mail.InlineImage{qr},
			want: []string{
				"Content-Type: text/html",
				"Content-Type: image/png",
				"<qr>",
				"Content-Disposition: inline",
				base64.StdEncoding.EncodeToString(qr.Content),
			},
			notWant: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := newFakeServer(t, okReply)
			client := newClient(t, settings(server.port(), smtp.TLSNone))

			err := client.Send(t.Context(), message(recipient, tt.images...))
			if err != nil {
				t.Fatalf("Send() error = %v, want nil", err)
			}

			_, messages := server.received()
			if len(messages) != 1 {
				t.Fatalf("server got %d messages, want 1", len(messages))
			}

			for _, want := range tt.want {
				if !strings.Contains(messages[0], want) {
					t.Errorf("message %q lacks %q", messages[0], want)
				}
			}

			for _, notWant := range tt.notWant {
				if strings.Contains(messages[0], notWant) {
					t.Errorf("message %q has %q", messages[0], notWant)
				}
			}
		})
	}
}

func TestSendAuthenticatesOnlyWithAUsername(t *testing.T) {
	t.Parallel()

	plain := base64.StdEncoding.EncodeToString([]byte("\x00user\x00secret"))

	tests := []struct {
		name     string
		username string
		wantAuth string
	}{
		{"no username", "", ""},
		{"username and password", username, "AUTH PLAIN " + plain},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := newFakeServer(t, okReply)
			s := settings(server.port(), smtp.TLSNone)
			s.Username = tt.username
			s.Password = "secret"

			err := newClient(t, s).Send(t.Context(), message(recipient))
			if err != nil {
				t.Fatalf("Send() error = %v, want nil", err)
			}

			commands, _ := server.received()

			var gotAuth string

			for _, command := range commands {
				if strings.HasPrefix(command, "AUTH") {
					gotAuth = command
				}
			}

			if gotAuth != tt.wantAuth {
				t.Errorf("AUTH command = %q, want %q", gotAuth, tt.wantAuth)
			}
		})
	}
}

func TestSendNeverInjectsHeaders(t *testing.T) {
	t.Parallel()

	server := newFakeServer(t, okReply)
	msg := message(recipient)
	msg.Subject = "Asunto\r\nBcc: intruso@example.com"

	err := newClient(t, settings(server.port(), smtp.TLSNone)).
		Send(t.Context(), msg)
	if err != nil {
		t.Fatalf("Send() error = %v, want nil", err)
	}

	commands, messages := server.received()
	for _, command := range commands {
		if strings.Contains(command, "intruso") {
			t.Errorf("server got command %q for the injected address", command)
		}
	}

	if strings.Contains(messages[0], "\r\nBcc:") {
		t.Errorf("message %q has an injected Bcc header", messages[0])
	}
}

func TestSendErrorsNeverContainTheRecipient(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		to        string
		rcptReply string
		tls       string
	}{
		{
			"recipient rejected",
			recipient,
			"550 5.1.1 <" + recipient + ">: Recipient address rejected",
			smtp.TLSNone,
		},
		{
			"temporary failure",
			recipient,
			"451 4.3.0 " + recipient + " try again later",
			smtp.TLSNone,
		},
		{"starttls unsupported", recipient, okReply, smtp.TLSStartTLS},
		{"invalid recipient", "ana.perez@", okReply, smtp.TLSNone},
		{
			"header injection in recipient",
			recipient + "\nBcc: x@y.z",
			okReply,
			smtp.TLSNone,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := newFakeServer(t, tt.rcptReply)
			client := newClient(t, settings(server.port(), tt.tls))

			err := client.Send(t.Context(), message(tt.to))
			if err == nil {
				t.Fatal("Send() error = nil, want an error")
			}

			if strings.Contains(err.Error(), "ana.perez") {
				t.Errorf("Send() error %q contains the recipient", err)
			}

			if _, messages := server.received(); len(messages) != 0 {
				t.Errorf("server got %d messages, want 0", len(messages))
			}
		})
	}
}
