package main

import (
	"testing"

	"dwb-courses/internal/config"
	"dwb-courses/internal/mail/smtp"
	"dwb-courses/internal/mail/zoho"
)

func TestNewSenderPicksTheConfiguredProvider(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		provider string
		check    func(sender any) bool
	}{
		{"zoho", config.EmailProviderZoho, func(sender any) bool {
			_, ok := sender.(*zoho.Client)

			return ok
		}},
		{"smtp", config.EmailProviderSMTP, func(sender any) bool {
			_, ok := sender.(*smtp.Client)

			return ok
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			sender, err := newSender(senderConfig(tt.provider))
			if err != nil {
				t.Fatalf("newSender(%q) error = %v, want nil", tt.provider, err)
			}

			if !tt.check(sender) {
				t.Errorf(
					"newSender(%q) = %T, want the %s client",
					tt.provider,
					sender,
					tt.name,
				)
			}
		})
	}
}

func TestNewSenderRejectsAnInvalidSMTPServer(t *testing.T) {
	t.Parallel()

	cfg := senderConfig(config.EmailProviderSMTP)
	cfg.SMTP.Host = ""

	sender, err := newSender(cfg)
	if err == nil {
		t.Fatal("newSender(empty smtp host) error = nil, want an error")
	}

	if sender != nil {
		t.Errorf("newSender(empty smtp host) = %#v, want nil", sender)
	}
}

func senderConfig(provider string) *config.Config {
	var cfg config.Config

	cfg.Email.Provider = provider
	cfg.Zoho.BaseURL = "https://mail.zoho.example.test"
	cfg.Zoho.APIKey = "zoho-key"
	cfg.SMTP.Host = "mailpit"
	cfg.SMTP.Port = 1025
	cfg.SMTP.TLS = smtp.TLSNone

	return &cfg
}
