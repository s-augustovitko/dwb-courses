package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"slices"

	"dwb-courses/internal/mail/smtp"
)

// Email providers of email.provider.
const (
	EmailProviderZoho = "zoho"
	EmailProviderSMTP = "smtp"
)

const minTokenKeyBytes = 32

var (
	// ErrMissingConfig reports a required value that is empty or not positive.
	ErrMissingConfig = errors.New("missing or non-positive config value")
	// ErrInvalidConfig reports a value outside its allowed set.
	ErrInvalidConfig = errors.New("invalid config value")
)

// ErrInvalidTokenKey reports a REGISTRATION_TOKEN_KEY that is not standard
// base64 of at least 32 bytes.
var ErrInvalidTokenKey = errors.New(
	"REGISTRATION_TOKEN_KEY must be standard base64 of at least 32 bytes",
)

type requiredValue struct {
	set  bool
	name string
}

// validateRequired reports the first required value that is empty, or not
// positive if a number, then any value outside its allowed set.
func validateRequired(cfg *Config) error {
	required := slices.Concat(
		commonRequired(cfg),
		tuningRequired(cfg),
		rateLimitRequired(cfg),
		emailProviderRequired(cfg),
	)
	for _, r := range required {
		if !r.set {
			return fmt.Errorf("%w: %s", ErrMissingConfig, r.name)
		}
	}

	if !slices.Contains(
		[]string{EmailProviderZoho, EmailProviderSMTP},
		cfg.Email.Provider,
	) {
		return fmt.Errorf(
			"%w: email.provider must be zoho or smtp",
			ErrInvalidConfig,
		)
	}

	if cfg.Email.Provider == EmailProviderSMTP && !slices.Contains(
		[]string{smtp.TLSNone, smtp.TLSStartTLS, smtp.TLSImplicit},
		cfg.SMTP.TLS,
	) {
		return fmt.Errorf(
			"%w: smtp.tls must be none, starttls or tls",
			ErrInvalidConfig,
		)
	}

	return nil
}

func commonRequired(cfg *Config) []requiredValue {
	return []requiredValue{
		{cfg.Service.Name != "", "service.name"},
		{cfg.Service.Env != "", "service.env"},
		{len(cfg.Service.Hosts) != 0, "service.hosts"},
		{cfg.Service.Host != "", "service.host"},
		{cfg.Service.Port != "", "service.port"},

		{cfg.Database.Host != "", "database.host"},

		{len(cfg.Cors.Origins) != 0, "cors.origins"},
		{len(cfg.Cors.Methods) != 0, "cors.methods"},
		{len(cfg.Cors.Headers) != 0, "cors.headers"},

		{cfg.Auth.CookieName != "", "auth.cookie_name"},
		{cfg.Auth.CookieMaxAge > 0, "auth.cookie_max_age"},
		{cfg.Auth.RefreshRate > 0, "auth.refresh_rate"},
		{cfg.Auth.MaxConcurrentHashes > 0, "auth.max_concurrent_hashes"},
		{cfg.Auth.RotationGrace > 0, "auth.rotation_grace"},

		{cfg.Timeout.Sm > 0, "timeout.sm"},
		{cfg.Timeout.Md > 0, "timeout.md"},
		{cfg.Timeout.Lg > 0, "timeout.lg"},
		{cfg.Jobs.Timeout > 0, "jobs.timeout"},
		{cfg.Jobs.ScanInterval > 0, "jobs.scan_interval"},
		{cfg.Jobs.MaxFetch > 0, "jobs.max_fetch"},
		{cfg.Jobs.MaxEmailAttempts > 0, "jobs.max_email_attempts"},
		{cfg.Jobs.EmailRetryBase > 0, "jobs.email_retry_base"},
		{
			cfg.Registration.PaymentPendingWindow > 0,
			"registration.payment_pending_window",
		},

		{cfg.Email.Provider != "", "email.provider"},
		{cfg.Email.From != "", "email.from"},
		{cfg.Email.Reply != "", "email.reply"},
		{cfg.Email.Copyright != "", "email.copyright"},
		{cfg.Email.Link != "", "email.link"},
		{cfg.Email.Name != "", "email.name"},
		{cfg.Email.Header != "", "email.header"},
		{cfg.Email.Troubleshoot != "", "email.troubleshoot"},
		{cfg.Email.Greeting != "", "email.greeting"},
		{cfg.Email.Signature != "", "email.signature"},

		{cfg.Templates.PrimaryColor != "", "templates.primary_color"},
		{cfg.Templates.OnPrimaryColor != "", "templates.on_primary_color"},

		{cfg.DefaultUser.Email != "", "default_user.email"},
		{cfg.DefaultUser.Name != "", "default_user.name"},

		{cfg.Culqi.BaseURL != "", "culqi.base_url"},
		{cfg.Culqi.CheckoutURL != "", "culqi.checkout_url"},
		{cfg.Culqi.ThreeDSURL != "", "culqi.threeds_url"},
		{cfg.Culqi.PublicKey != "", "CULQI_PUBLIC_KEY"},
		{cfg.Culqi.SecretKey != "", "CULQI_SECRET_KEY"},
		{cfg.Culqi.RSAID != "", "CULQI_RSA_ID"},
		{cfg.Culqi.RSAPublicKey != "", "CULQI_RSA_PUBLIC_KEY"},

		{cfg.Registration.TokenKeyBase64 != "", "REGISTRATION_TOKEN_KEY"},
	}
}

// tuningRequired lists the limits and timeouts, which all have defaults but
// break the app when set to zero.
func tuningRequired(cfg *Config) []requiredValue {
	return []requiredValue{
		{cfg.Service.Concurrency > 0, "service.concurrency"},
		{cfg.Service.BodyLimit > 0, "service.body_limit"},
		{cfg.Service.IdleTimeout > 0, "service.idle_timeout"},
		{cfg.Service.CacheMaxBytes > 0, "service.cache_max_bytes"},

		{cfg.Database.MaxConnections > 0, "database.max_connections"},
		{cfg.Database.ConnMaxLifetime > 0, "database.conn_max_lifetime"},
		{cfg.Database.ConnMaxIdleTime > 0, "database.conn_max_idle_time"},
		{cfg.Database.PingTimeout > 0, "database.ping_timeout"},
		{cfg.Database.BusyTimeout > 0, "database.busy_timeout"},

		{cfg.Jobs.SoftStopTimeout > 0, "jobs.soft_stop_timeout"},
		{cfg.Jobs.DraftIdle > 0, "jobs.draft_idle"},
		{cfg.Jobs.GivenUpDraftIdle > 0, "jobs.given_up_draft_idle"},
		{cfg.Jobs.ReminderInterval > 0, "jobs.reminder_interval"},
		{cfg.Jobs.MaxReminders > 0, "jobs.max_reminders"},

		{
			cfg.Registration.MaxDonationCents > 0,
			"registration.max_donation_cents",
		},
		{cfg.Registration.ChargeTimeout > 0, "registration.charge_timeout"},
		{
			cfg.Registration.MaxChargeAttempts > 0,
			"registration.max_charge_attempts",
		},
		{
			cfg.Registration.ChargeAttemptWindow > 0,
			"registration.charge_attempt_window",
		},
		{cfg.Dashboard.CacheTTL > 0, "dashboard.cache_ttl"},
		{cfg.Dashboard.MaxFormIDs > 0, "dashboard.max_form_ids"},

		{cfg.Culqi.Timeout > 0, "culqi.timeout"},
	}
}

// rateLimitRequired lists the rate limits; Fiber replaces a limit of zero or
// less with its own default.
func rateLimitRequired(cfg *Config) []requiredValue {
	return []requiredValue{
		{cfg.RateLimit.Window > 0, "rate_limit.window"},
		{cfg.RateLimit.GlobalIP > 0, "rate_limit.global_ip"},
		{cfg.RateLimit.AuthEmail > 0, "rate_limit.auth_email"},
		{cfg.RateLimit.AuthIP > 0, "rate_limit.auth_ip"},
		{cfg.RateLimit.PublicFormIP > 0, "rate_limit.public_form_ip"},
		{
			cfg.RateLimit.PublicRegistrationIP > 0,
			"rate_limit.public_registration_ip",
		},
		{cfg.RateLimit.PaymentIP > 0, "rate_limit.payment_ip"},
		{cfg.RateLimit.PaymentConfigIP > 0, "rate_limit.payment_config_ip"},
		{cfg.RateLimit.WebhookIP > 0, "rate_limit.webhook_ip"},
	}
}

// emailProviderRequired lists the settings only the picked provider needs.
func emailProviderRequired(cfg *Config) []requiredValue {
	switch cfg.Email.Provider {
	case EmailProviderZoho:
		return []requiredValue{
			{cfg.Zoho.BaseURL != "", "zoho.base_url"},
			{cfg.Zoho.Timeout > 0, "zoho.timeout"},
			{cfg.Zoho.APIKey != "", "ZOHO_API_KEY"},
		}
	case EmailProviderSMTP:
		return []requiredValue{
			{cfg.SMTP.Host != "", "smtp.host"},
			{cfg.SMTP.Port > 0, "smtp.port"},
			{cfg.SMTP.TLS != "", "smtp.tls"},
			{cfg.SMTP.Timeout > 0, "smtp.timeout"},
			{
				cfg.SMTP.Username == "" || cfg.SMTP.Password != "",
				"SMTP_PASSWORD",
			},
		}
	default:
		return nil
	}
}

// parseTokenKey decodes the registration token key; the error never carries
// the secret.
func parseTokenKey(encoded string) ([]byte, error) {
	key, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(key) < minTokenKeyBytes {
		return nil, ErrInvalidTokenKey
	}

	return key, nil
}
