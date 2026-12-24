package config_test

import (
	"bytes"
	"encoding/base64"
	"errors"
	"testing"

	"dwb-courses/internal/config"
	"dwb-courses/internal/mail/smtp"
)

func TestParseTokenKeyRequiresBase64OfAtLeast32Bytes(t *testing.T) {
	t.Parallel()

	key32 := bytes.Repeat([]byte{7}, 32)
	key64 := bytes.Repeat([]byte{9}, 64)

	tests := []struct {
		name    string
		encoded string
		want    []byte
		wantErr error
	}{
		{
			"32 bytes",
			base64.StdEncoding.EncodeToString(key32),
			key32,
			nil,
		},
		{
			"64 bytes",
			base64.StdEncoding.EncodeToString(key64),
			key64,
			nil,
		},
		{
			"31 bytes",
			base64.StdEncoding.EncodeToString(key32[:31]),
			nil,
			config.ErrInvalidTokenKey,
		},
		{"empty", "", nil, config.ErrInvalidTokenKey},
		{"not base64", "not base64 at all!!", nil, config.ErrInvalidTokenKey},
		{
			"url-safe alphabet",
			base64.URLEncoding.EncodeToString(
				bytes.Repeat([]byte{0xfb}, 33),
			),
			nil,
			config.ErrInvalidTokenKey,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := config.ParseTokenKey(tt.encoded)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf(
					"ParseTokenKey(%q) error = %v, want %v",
					tt.encoded,
					err,
					tt.wantErr,
				)
			}

			if !bytes.Equal(got, tt.want) {
				t.Errorf(
					"ParseTokenKey(%q) = %x, want %x",
					tt.encoded,
					got,
					tt.want,
				)
			}
		})
	}
}

// validConfig is the defaults plus every always-required value, using provider.
func validConfig(provider string) *config.Config {
	cfg := config.DefaultConfig()
	cfg.Service.Name = "dwb-courses"
	cfg.Service.Env = "test"
	cfg.Service.Hosts = []string{"app.example.test"}
	cfg.Cors.Origins = []string{"https://app.example.test"}
	cfg.Email.Provider = provider
	cfg.Email.From = "no-reply@example.test"
	cfg.Email.Reply = "contacto@example.test"
	cfg.Email.Copyright = "©"
	cfg.Email.Link = "https://app.example.test"
	cfg.Email.Name = "DWB"
	cfg.Email.Header = "https://app.example.test/header.webp"
	cfg.Email.Troubleshoot = "copia la URL"
	cfg.Templates.PrimaryColor = "#A91E22"
	cfg.Templates.OnPrimaryColor = "#F4F4F3"
	cfg.DefaultUser.Name = "Admin"
	cfg.DefaultUser.Email = "admin@example.test"
	cfg.Culqi.PublicKey = "pk"
	cfg.Culqi.SecretKey = "sk"
	cfg.Culqi.RSAID = "rsa-id"
	cfg.Culqi.RSAPublicKey = "rsa-key"
	cfg.Registration.TokenKeyBase64 = "key"
	cfg.Zoho.APIKey = "zoho-key"
	cfg.SMTP.Host = "mailpit"
	cfg.SMTP.Port = 1025
	cfg.SMTP.TLS = smtp.TLSNone

	return cfg
}

func TestValidateRequiredChecksTheEmailProviderSettings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		edit    func(cfg *config.Config)
		wantErr error
	}{
		{"zoho", func(*config.Config) {}, nil},
		{"smtp", func(cfg *config.Config) {
			cfg.Email.Provider = config.EmailProviderSMTP
		}, nil},
		{"smtp with username and password", func(cfg *config.Config) {
			cfg.Email.Provider = config.EmailProviderSMTP
			cfg.SMTP.TLS = smtp.TLSStartTLS
			cfg.SMTP.Username = "user"
			cfg.SMTP.Password = "secret"
		}, nil},
		{"smtp ignores missing zoho key", func(cfg *config.Config) {
			cfg.Email.Provider = config.EmailProviderSMTP
			cfg.Zoho.APIKey = ""
		}, nil},
		{"zoho ignores missing smtp settings", func(cfg *config.Config) {
			cfg.SMTP = config.DefaultConfig().SMTP
		}, nil},
		{"missing rate limit window", func(cfg *config.Config) {
			cfg.RateLimit.Window = 0
		}, config.ErrMissingConfig},
		{"missing max reminders", func(cfg *config.Config) {
			cfg.Jobs.MaxReminders = 0
		}, config.ErrMissingConfig},
		{"missing dashboard max form ids", func(cfg *config.Config) {
			cfg.Dashboard.MaxFormIDs = 0
		}, config.ErrMissingConfig},
		{"missing database busy timeout", func(cfg *config.Config) {
			cfg.Database.BusyTimeout = 0
		}, config.ErrMissingConfig},
		{"missing charge timeout", func(cfg *config.Config) {
			cfg.Registration.ChargeTimeout = 0
		}, config.ErrMissingConfig},
		{"zoho missing timeout", func(cfg *config.Config) {
			cfg.Zoho.Timeout = 0
		}, config.ErrMissingConfig},
		{"smtp missing timeout", func(cfg *config.Config) {
			cfg.Email.Provider = config.EmailProviderSMTP
			cfg.SMTP.Timeout = 0
		}, config.ErrMissingConfig},
		{"missing email retry base", func(cfg *config.Config) {
			cfg.Jobs.EmailRetryBase = 0
		}, config.ErrMissingConfig},
		{"missing payment pending window", func(cfg *config.Config) {
			cfg.Registration.PaymentPendingWindow = 0
		}, config.ErrMissingConfig},
		{"missing on primary color", func(cfg *config.Config) {
			cfg.Templates.OnPrimaryColor = ""
		}, config.ErrMissingConfig},
		{"missing provider", func(cfg *config.Config) {
			cfg.Email.Provider = ""
		}, config.ErrMissingConfig},
		{"unknown provider", func(cfg *config.Config) {
			cfg.Email.Provider = "mailgun"
		}, config.ErrInvalidConfig},
		{"zoho without api key", func(cfg *config.Config) {
			cfg.Zoho.APIKey = ""
		}, config.ErrMissingConfig},
		{"zoho without base url", func(cfg *config.Config) {
			cfg.Zoho.BaseURL = ""
		}, config.ErrMissingConfig},
		{"smtp without host", func(cfg *config.Config) {
			cfg.Email.Provider = config.EmailProviderSMTP
			cfg.SMTP.Host = ""
		}, config.ErrMissingConfig},
		{"smtp without port", func(cfg *config.Config) {
			cfg.Email.Provider = config.EmailProviderSMTP
			cfg.SMTP.Port = 0
		}, config.ErrMissingConfig},
		{"smtp without tls", func(cfg *config.Config) {
			cfg.Email.Provider = config.EmailProviderSMTP
			cfg.SMTP.TLS = ""
		}, config.ErrMissingConfig},
		{"smtp with unknown tls", func(cfg *config.Config) {
			cfg.Email.Provider = config.EmailProviderSMTP
			cfg.SMTP.TLS = "ssl"
		}, config.ErrInvalidConfig},
		{"smtp username without password", func(cfg *config.Config) {
			cfg.Email.Provider = config.EmailProviderSMTP
			cfg.SMTP.Username = "user"
		}, config.ErrMissingConfig},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg := validConfig(config.EmailProviderZoho)
			tt.edit(cfg)

			err := config.ValidateRequired(cfg)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf(
					"ValidateRequired() error = %v, want %v",
					err,
					tt.wantErr,
				)
			}
		})
	}
}

func TestValidateRequiredRejectsEmptyValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		edit func(cfg *config.Config)
	}{
		{"service host", func(cfg *config.Config) {
			cfg.Service.Host = ""
		}},
		{"service port", func(cfg *config.Config) {
			cfg.Service.Port = ""
		}},
		{"auth cookie name", func(cfg *config.Config) {
			cfg.Auth.CookieName = ""
		}},
		{"cors methods", func(cfg *config.Config) {
			cfg.Cors.Methods = nil
		}},
		{"cors headers", func(cfg *config.Config) {
			cfg.Cors.Headers = nil
		}},
		{"database host", func(cfg *config.Config) {
			cfg.Database.Host = ""
		}},
		{"email greeting", func(cfg *config.Config) {
			cfg.Email.Greeting = ""
		}},
		{"email signature", func(cfg *config.Config) {
			cfg.Email.Signature = ""
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg := validConfig(config.EmailProviderZoho)
			tt.edit(cfg)

			err := config.ValidateRequired(cfg)
			if !errors.Is(err, config.ErrMissingConfig) {
				t.Errorf(
					"ValidateRequired() error = %v, want %v",
					err,
					config.ErrMissingConfig,
				)
			}
		})
	}
}

func TestValidateRequiredRejectsNonPositiveNumbers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		edit func(cfg *config.Config)
	}{
		{"zero service concurrency", func(cfg *config.Config) {
			cfg.Service.Concurrency = 0
		}},
		{"negative service concurrency", func(cfg *config.Config) {
			cfg.Service.Concurrency = -1
		}},
		{"zero auth cookie max age", func(cfg *config.Config) {
			cfg.Auth.CookieMaxAge = 0
		}},
		{"negative auth cookie max age", func(cfg *config.Config) {
			cfg.Auth.CookieMaxAge = -1
		}},
		{"zero auth refresh rate", func(cfg *config.Config) {
			cfg.Auth.RefreshRate = 0
		}},
		{"negative auth refresh rate", func(cfg *config.Config) {
			cfg.Auth.RefreshRate = -1
		}},
		{"zero max donation", func(cfg *config.Config) {
			cfg.Registration.MaxDonationCents = 0
		}},
		{"negative max donation", func(cfg *config.Config) {
			cfg.Registration.MaxDonationCents = -1
		}},
		{"zero global ip rate limit", func(cfg *config.Config) {
			cfg.RateLimit.GlobalIP = 0
		}},
		{"negative global ip rate limit", func(cfg *config.Config) {
			cfg.RateLimit.GlobalIP = -1
		}},
		{"zero auth email rate limit", func(cfg *config.Config) {
			cfg.RateLimit.AuthEmail = 0
		}},
		{"negative auth email rate limit", func(cfg *config.Config) {
			cfg.RateLimit.AuthEmail = -1
		}},
		{"zero auth ip rate limit", func(cfg *config.Config) {
			cfg.RateLimit.AuthIP = 0
		}},
		{"negative auth ip rate limit", func(cfg *config.Config) {
			cfg.RateLimit.AuthIP = -1
		}},
		{"zero public form ip rate limit", func(cfg *config.Config) {
			cfg.RateLimit.PublicFormIP = 0
		}},
		{"negative public form ip rate limit", func(cfg *config.Config) {
			cfg.RateLimit.PublicFormIP = -1
		}},
		{"zero public registration ip rate limit", func(cfg *config.Config) {
			cfg.RateLimit.PublicRegistrationIP = 0
		}},
		{
			"negative public registration ip rate limit",
			func(cfg *config.Config) {
				cfg.RateLimit.PublicRegistrationIP = -1
			},
		},
		{"zero payment ip rate limit", func(cfg *config.Config) {
			cfg.RateLimit.PaymentIP = 0
		}},
		{"negative payment ip rate limit", func(cfg *config.Config) {
			cfg.RateLimit.PaymentIP = -1
		}},
		{"zero payment config ip rate limit", func(cfg *config.Config) {
			cfg.RateLimit.PaymentConfigIP = 0
		}},
		{"negative payment config ip rate limit", func(cfg *config.Config) {
			cfg.RateLimit.PaymentConfigIP = -1
		}},
		{"zero webhook ip rate limit", func(cfg *config.Config) {
			cfg.RateLimit.WebhookIP = 0
		}},
		{"negative webhook ip rate limit", func(cfg *config.Config) {
			cfg.RateLimit.WebhookIP = -1
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg := validConfig(config.EmailProviderZoho)
			tt.edit(cfg)

			err := config.ValidateRequired(cfg)
			if !errors.Is(err, config.ErrMissingConfig) {
				t.Errorf(
					"ValidateRequired() error = %v, want %v",
					err,
					config.ErrMissingConfig,
				)
			}
		})
	}
}
