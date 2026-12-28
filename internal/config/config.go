package config

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/kelseyhightower/envconfig"
	"go.yaml.in/yaml/v3"
)

type (
	service struct {
		Host string `envconfig:"SERVICE_HOST" yaml:"host"`
		Port string `envconfig:"SERVICE_PORT" yaml:"port"`

		Concurrency int `envconfig:"SERVICE_CONCURRENCY" yaml:"concurrency"`

		// BodyLimit is the largest request body in bytes.
		BodyLimit     int           `envconfig:"SERVICE_BODY_LIMIT"      yaml:"body_limit"`
		IdleTimeout   time.Duration `envconfig:"SERVICE_IDLE_TIMEOUT"    yaml:"idle_timeout"`
		CacheMaxBytes int64         `envconfig:"SERVICE_CACHE_MAX_BYTES" yaml:"cache_max_bytes"`

		Name  string   `envconfig:"SERVICE_NAME"  yaml:"name"`
		Env   string   `envconfig:"SERVICE_ENV"   yaml:"env"`
		Hosts []string `envconfig:"SERVICE_HOSTS" yaml:"hosts"`
	}

	cors struct {
		Origins []string `envconfig:"CORS_ORIGINS" yaml:"origins"`

		Methods []string `envconfig:"CORS_METHODS" yaml:"methods"`
		Headers []string `envconfig:"CORS_HEADERS" yaml:"headers"`
	}

	timeout struct {
		Sm time.Duration `envconfig:"TIMEOUT_SM" yaml:"sm"`
		Md time.Duration `envconfig:"TIMEOUT_MD" yaml:"md"`
		Lg time.Duration `envconfig:"TIMEOUT_LG" yaml:"lg"`
	}

	// Database opens the SQLite file at Host.
	Database struct {
		Host string `envconfig:"DATABASE_HOST" yaml:"host"`

		MaxConnections  int           `envconfig:"DATABASE_MAX_CONNECTIONS"    yaml:"max_connections"`
		ConnMaxLifetime time.Duration `envconfig:"DATABASE_CONN_MAX_LIFETIME"  yaml:"conn_max_lifetime"`
		ConnMaxIdleTime time.Duration `envconfig:"DATABASE_CONN_MAX_IDLE_TIME" yaml:"conn_max_idle_time"`
		PingTimeout     time.Duration `envconfig:"DATABASE_PING_TIMEOUT"       yaml:"ping_timeout"`
		// BusyTimeout is how long a write waits for SQLite's lock.
		BusyTimeout time.Duration `envconfig:"DATABASE_BUSY_TIMEOUT" yaml:"busy_timeout"`
	}

	defaultUser struct {
		Name  string `envconfig:"DEFAULT_USER_NAME"  yaml:"name"`
		Email string `envconfig:"DEFAULT_USER_EMAIL" yaml:"email"`
	}

	auth struct {
		CookieMaxAge time.Duration `envconfig:"AUTH_COOKIE_MAX_AGE" yaml:"cookie_max_age"`
		CookieName   string        `envconfig:"AUTH_COOKIE_NAME"    yaml:"cookie_name"`
		RefreshRate  time.Duration `envconfig:"AUTH_REFRESH_RATE"   yaml:"refresh_rate"`

		RotationGrace time.Duration `envconfig:"AUTH_ROTATION_GRACE" yaml:"rotation_grace"`

		MaxConcurrentHashes int `envconfig:"AUTH_MAX_CONCURRENT_HASHES" yaml:"max_concurrent_hashes"`
	}

	email struct {
		Provider string `envconfig:"EMAIL_PROVIDER" yaml:"provider"`

		From         string `envconfig:"EMAIL_FROM"         yaml:"from"`
		Name         string `envconfig:"EMAIL_NAME"         yaml:"name"`
		Reply        string `envconfig:"EMAIL_REPLY"        yaml:"reply"`
		Link         string `envconfig:"EMAIL_LINK"         yaml:"link"`
		Header       string `envconfig:"EMAIL_HEADER"       yaml:"header"`
		Copyright    string `envconfig:"EMAIL_COPYRIGHT"    yaml:"copyright"`
		Troubleshoot string `envconfig:"EMAIL_TROUBLESHOOT" yaml:"troubleshoot"`

		Greeting  string `envconfig:"EMAIL_GREETING"  yaml:"greeting"`
		Signature string `envconfig:"EMAIL_SIGNATURE" yaml:"signature"`
	}

	templates struct {
		PrimaryColor   string `envconfig:"TEMPLATES_PRIMARY_COLOR"    yaml:"primary_color"`
		OnPrimaryColor string `envconfig:"TEMPLATES_ON_PRIMARY_COLOR" yaml:"on_primary_color"`
	}

	zohoAPI struct {
		BaseURL string `envconfig:"ZOHO_BASE_URL" yaml:"base_url"`
		APIKey  string `envconfig:"ZOHO_API_KEY"  yaml:"-"`

		Timeout time.Duration `envconfig:"ZOHO_TIMEOUT" yaml:"timeout"`
	}

	smtpServer struct {
		Host     string `envconfig:"SMTP_HOST"     yaml:"host"`
		Port     int    `envconfig:"SMTP_PORT"     yaml:"port"`
		Username string `envconfig:"SMTP_USERNAME" yaml:"username"`
		TLS      string `envconfig:"SMTP_TLS"      yaml:"tls"`

		Timeout time.Duration `envconfig:"SMTP_TIMEOUT" yaml:"timeout"`

		Password string `envconfig:"SMTP_PASSWORD" yaml:"-"`
	}

	culqi struct {
		BaseURL      string `envconfig:"CULQI_BASE_URL"       yaml:"base_url"`
		CheckoutURL  string `envconfig:"CULQI_CHECKOUT_URL"   yaml:"checkout_url"`
		ThreeDSURL   string `envconfig:"CULQI_THREEDS_URL"    yaml:"threeds_url"`
		PublicKey    string `envconfig:"CULQI_PUBLIC_KEY"     yaml:"-"`
		SecretKey    string `envconfig:"CULQI_SECRET_KEY"     yaml:"-"`
		RSAID        string `envconfig:"CULQI_RSA_ID"         yaml:"-"`
		RSAPublicKey string `envconfig:"CULQI_RSA_PUBLIC_KEY" yaml:"-"`

		Timeout time.Duration `envconfig:"CULQI_TIMEOUT" yaml:"timeout"`
	}

	jobs struct {
		ScanInterval time.Duration `envconfig:"JOBS_SCAN_INTERVAL" yaml:"scan_interval"`
		Timeout      time.Duration `envconfig:"JOBS_TIMEOUT"       yaml:"timeout"`
		MaxFetch     int           `envconfig:"JOBS_MAX_FETCH"     yaml:"max_fetch"`

		MaxEmailAttempts int           `envconfig:"JOBS_MAX_EMAIL_ATTEMPTS" yaml:"max_email_attempts"`
		EmailRetryBase   time.Duration `envconfig:"JOBS_EMAIL_RETRY_BASE"   yaml:"email_retry_base"`

		// SoftStopTimeout is how long running jobs get to finish at shutdown.
		SoftStopTimeout time.Duration `envconfig:"JOBS_SOFT_STOP_TIMEOUT" yaml:"soft_stop_timeout"`

		// DraftIdle is how long an untouched draft waits for its reminder, and
		// then to be deleted; GivenUpDraftIdle when its reminder was given up.
		DraftIdle        time.Duration `envconfig:"JOBS_DRAFT_IDLE"          yaml:"draft_idle"`
		GivenUpDraftIdle time.Duration `envconfig:"JOBS_GIVEN_UP_DRAFT_IDLE" yaml:"given_up_draft_idle"`

		// An owing order gets up to MaxReminders, ReminderInterval apart.
		ReminderInterval time.Duration `envconfig:"JOBS_REMINDER_INTERVAL" yaml:"reminder_interval"`
		MaxReminders     int           `envconfig:"JOBS_MAX_REMINDERS"     yaml:"max_reminders"`
	}

	registration struct {
		MaxDonationCents int64 `envconfig:"REGISTRATION_MAX_DONATION_CENTS" yaml:"max_donation_cents"`

		// PaymentPendingWindow is how long an online payment without an
		// outcome locks its order.
		PaymentPendingWindow time.Duration `envconfig:"REGISTRATION_PAYMENT_PENDING_WINDOW" yaml:"payment_pending_window"`

		// TokenKeyBase64 is the secret REGISTRATION_TOKEN_KEY; Load decodes it
		// into TokenKey.
		TokenKeyBase64 string `envconfig:"REGISTRATION_TOKEN_KEY" yaml:"-"`

		TokenKey []byte `ignored:"true" yaml:"-"`

		ChargeTimeout time.Duration `envconfig:"REGISTRATION_CHARGE_TIMEOUT" yaml:"charge_timeout"`

		// An order takes at most MaxChargeAttempts online payment attempts per
		// ChargeAttemptWindow.
		MaxChargeAttempts   int           `envconfig:"REGISTRATION_MAX_CHARGE_ATTEMPTS"   yaml:"max_charge_attempts"`
		ChargeAttemptWindow time.Duration `envconfig:"REGISTRATION_CHARGE_ATTEMPT_WINDOW" yaml:"charge_attempt_window"`
	}

	dashboard struct {
		CacheTTL time.Duration `envconfig:"DASHBOARD_CACHE_TTL" yaml:"cache_ttl"`
		// MaxFormIDs is how many forms one dashboard filter may select.
		MaxFormIDs int `envconfig:"DASHBOARD_MAX_FORM_IDS" yaml:"max_form_ids"`
	}

	rateLimit struct {
		// Window is the period every limit counts requests over.
		Window time.Duration `envconfig:"RATE_LIMIT_WINDOW" yaml:"window"`

		GlobalIP             int `envconfig:"RATE_LIMIT_GLOBAL_IP"              yaml:"global_ip"`
		AuthEmail            int `envconfig:"RATE_LIMIT_AUTH_EMAIL"             yaml:"auth_email"`
		AuthIP               int `envconfig:"RATE_LIMIT_AUTH_IP"                yaml:"auth_ip"`
		PublicFormIP         int `envconfig:"RATE_LIMIT_PUBLIC_FORM_IP"         yaml:"public_form_ip"`
		PublicRegistrationIP int `envconfig:"RATE_LIMIT_PUBLIC_REGISTRATION_IP" yaml:"public_registration_ip"`

		PaymentIP       int `envconfig:"RATE_LIMIT_PAYMENT_IP"        yaml:"payment_ip"`
		PaymentConfigIP int `envconfig:"RATE_LIMIT_PAYMENT_CONFIG_IP" yaml:"payment_config_ip"`
		WebhookIP       int `envconfig:"RATE_LIMIT_WEBHOOK_IP"        yaml:"webhook_ip"`
	}

	// Config holds the application's configuration.
	Config struct {
		Email        email        `yaml:"email"`
		Templates    templates    `yaml:"templates"`
		Zoho         zohoAPI      `yaml:"zoho"`
		SMTP         smtpServer   `yaml:"smtp"`
		Service      service      `yaml:"service"`
		Auth         auth         `yaml:"auth"`
		Cors         cors         `yaml:"cors"`
		Timeout      timeout      `yaml:"timeout"`
		Database     Database     `yaml:"database"`
		DefaultUser  defaultUser  `yaml:"default_user"`
		Culqi        culqi        `yaml:"culqi"`
		Jobs         jobs         `yaml:"jobs"`
		RateLimit    rateLimit    `yaml:"rate_limit"`
		Registration registration `yaml:"registration"`
		Dashboard    dashboard    `yaml:"dashboard"`
	}
)

// SmCtx returns a context with the short timeout.
func (c Config) SmCtx(
	ctx context.Context,
) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, c.Timeout.Sm)
}

// MdCtx returns a context with the medium timeout.
func (c Config) MdCtx(
	ctx context.Context,
) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, c.Timeout.Md)
}

// LgCtx returns a context with the long timeout.
func (c Config) LgCtx(
	ctx context.Context,
) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, c.Timeout.Lg)
}

// Load reads config from the YAML file, then overlays it with env vars.
func Load(configPath string) (*Config, error) {
	if configPath == "" {
		return nil, errors.New("provide a config path with the -config flag")
	}

	cfg := defaultConfig()

	if err := readFile(configPath, cfg); err != nil {
		return nil, err
	}

	if err := readEnv(cfg); err != nil {
		return nil, err
	}

	rsaPublicKey, err := parseRSAPublicKey(cfg.Culqi.RSAPublicKey)
	if err != nil {
		return nil, err
	}

	cfg.Culqi.RSAPublicKey = rsaPublicKey

	if err := validateRequired(cfg); err != nil {
		return nil, err
	}

	tokenKey, err := parseTokenKey(cfg.Registration.TokenKeyBase64)
	if err != nil {
		return nil, err
	}

	cfg.Registration.TokenKey = tokenKey

	return cfg, nil
}

func readFile(path string, cfg *Config) error {
	f, err := os.Open(
		path,
	) // #nosec G304 -- the operator passes it with -config
	if err != nil {
		return fmt.Errorf("open config file: %w", err)
	}

	defer func() { _ = f.Close() }()

	if err := yaml.NewDecoder(f).Decode(cfg); err != nil {
		return fmt.Errorf("decode config file %s: %w", path, err)
	}

	return nil
}

func readEnv(cfg *Config) error {
	if err := envconfig.Process("", cfg); err != nil {
		return fmt.Errorf("read config env vars: %w", err)
	}

	return nil
}
