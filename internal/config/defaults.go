package config

import "time"

const (
	defaultCulqiBaseURL     = "https://api.culqi.com/v2"
	defaultCulqiCheckoutURL = "https://js.culqi.com/checkout-js"
	defaultCulqiThreeDSURL  = "https://3ds.culqi.com"
	defaultZohoBaseURL      = "https://cpaas.zoho.com/v1.1"
)

// defaultConfig holds the values used when neither YAML nor env sets them.
func defaultConfig() *Config {
	return &Config{
		Email:        defaultEmail(),
		Templates:    templates{PrimaryColor: "", OnPrimaryColor: ""},
		Zoho:         defaultZoho(),
		SMTP:         defaultSMTP(),
		Service:      defaultService(),
		Auth:         defaultAuth(),
		Cors:         defaultCors(),
		Timeout:      defaultTimeout(),
		Database:     DefaultDatabase(),
		DefaultUser:  defaultUser{Name: "", Email: ""},
		Culqi:        defaultCulqi(),
		Jobs:         defaultJobs(),
		RateLimit:    defaultRateLimit(),
		Registration: defaultRegistration(),
		Dashboard:    defaultDashboard(),
	}
}

func defaultEmail() email {
	return email{
		Provider:     "",
		From:         "",
		Name:         "",
		Reply:        "",
		Link:         "",
		Header:       "",
		Copyright:    "",
		Troubleshoot: "",
		Greeting:     "Hola",
		Signature:    "Atentamente",
	}
}

//nolint:mnd // defaults literal
func defaultZoho() zohoAPI {
	return zohoAPI{
		BaseURL: defaultZohoBaseURL,
		APIKey:  "",
		Timeout: 10 * time.Second,
	}
}

//nolint:mnd // defaults literal
func defaultSMTP() smtpServer {
	return smtpServer{
		Host:     "",
		Port:     0,
		Username: "",
		TLS:      "",
		Timeout:  10 * time.Second,
		Password: "",
	}
}

//nolint:mnd // defaults literal
func defaultAuth() auth {
	return auth{
		CookieMaxAge: time.Hour,
		CookieName:   "__Host-session",
		RefreshRate:  15 * time.Minute,

		RotationGrace: 30 * time.Second,

		MaxConcurrentHashes: 1,
	}
}

func defaultCors() cors {
	return cors{
		Origins: nil,
		Methods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		Headers: []string{"Content-Type", "Accept"},
	}
}

//nolint:mnd // defaults literal
func defaultTimeout() timeout {
	return timeout{
		Sm: 2 * time.Second,
		Md: 5 * time.Second,
		Lg: 15 * time.Second,
	}
}

//nolint:mnd // defaults literal
func defaultCulqi() culqi {
	return culqi{
		BaseURL:      defaultCulqiBaseURL,
		CheckoutURL:  defaultCulqiCheckoutURL,
		ThreeDSURL:   defaultCulqiThreeDSURL,
		PublicKey:    "",
		SecretKey:    "",
		RSAID:        "",
		RSAPublicKey: "",
		Timeout:      10 * time.Second,
	}
}

//nolint:mnd // defaults literal
func defaultRegistration() registration {
	return registration{
		MaxDonationCents:     1000000,
		PaymentPendingWindow: 15 * time.Minute,

		TokenKeyBase64: "",
		TokenKey:       nil,

		ChargeTimeout: 12 * time.Second,

		MaxChargeAttempts:   5,
		ChargeAttemptWindow: 24 * time.Hour,
	}
}

//nolint:mnd // defaults literal
func defaultDashboard() dashboard {
	return dashboard{CacheTTL: time.Minute, MaxFormIDs: 50}
}

//nolint:mnd // defaults literal
func defaultRateLimit() rateLimit {
	return rateLimit{
		Window: time.Minute,

		GlobalIP:             300,
		AuthEmail:            10,
		AuthIP:               20,
		PublicFormIP:         120,
		PublicRegistrationIP: 120,
		PaymentIP:            10,
		PaymentConfigIP:      120,
		WebhookIP:            240,
	}
}

// DefaultDatabase is the database section's defaults; the migrations, which
// read no config, open the database with them.
//
//nolint:mnd // defaults literal
func DefaultDatabase() Database {
	return Database{
		Host:            "/data/main.db",
		MaxConnections:  8,
		ConnMaxLifetime: 30 * time.Minute,
		ConnMaxIdleTime: 10 * time.Minute,
		PingTimeout:     5 * time.Second,
		BusyTimeout:     5 * time.Second,
	}
}

//nolint:mnd // defaults literal
func defaultService() service {
	return service{
		Name:        "",
		Env:         "",
		Hosts:       nil,
		Host:        "0.0.0.0",
		Port:        "3000",
		Concurrency: 256,
		// Caps every request body, the Culqi webhook's included; Caddy's
		// request_body max_size matches.
		BodyLimit: 4 << 20,
		// Above Caddy's 2-minute upstream keepalive, so Caddy always closes
		// an idle connection first.
		IdleTimeout:   3 * time.Minute,
		CacheMaxBytes: 32 << 20,
	}
}

//nolint:mnd // defaults literal
func defaultJobs() jobs {
	return jobs{
		ScanInterval: 15 * time.Minute,
		Timeout:      15 * time.Minute,
		MaxFetch:     150,

		MaxEmailAttempts: 7,
		EmailRetryBase:   15 * time.Minute,

		SoftStopTimeout: 10 * time.Second,

		DraftIdle:        24 * time.Hour,
		GivenUpDraftIdle: 48 * time.Hour,

		ReminderInterval: 14 * 24 * time.Hour,
		MaxReminders:     25,
	}
}
