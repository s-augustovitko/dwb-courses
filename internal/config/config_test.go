package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"dwb-courses/internal/config"
)

func TestReadFileIgnoresSecretsInTheYAML(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		yaml   string
		secret func(cfg *config.Config) string
	}{
		{
			"zoho api key",
			"zoho:\n  api_key: from-yaml\n",
			func(cfg *config.Config) string { return cfg.Zoho.APIKey },
		},
		{
			"smtp password",
			"smtp:\n  password: from-yaml\n",
			func(cfg *config.Config) string { return cfg.SMTP.Password },
		},
		{
			"culqi public key",
			"culqi:\n  public_key: from-yaml\n",
			func(cfg *config.Config) string { return cfg.Culqi.PublicKey },
		},
		{
			"culqi secret key",
			"culqi:\n  secret_key: from-yaml\n",
			func(cfg *config.Config) string { return cfg.Culqi.SecretKey },
		},
		{
			"culqi rsa id",
			"culqi:\n  rsa_id: from-yaml\n",
			func(cfg *config.Config) string { return cfg.Culqi.RSAID },
		},
		{
			"culqi rsa public key",
			"culqi:\n  rsa_public_key: from-yaml\n",
			func(cfg *config.Config) string { return cfg.Culqi.RSAPublicKey },
		},
		{
			"registration token key",
			"registration:\n  token_key: from-yaml\n",
			func(cfg *config.Config) string {
				return cfg.Registration.TokenKeyBase64
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(path, []byte(tt.yaml), 0o600); err != nil {
				t.Fatalf("write config: %v", err)
			}

			var cfg config.Config
			if err := config.ReadFile(path, &cfg); err != nil {
				t.Fatalf("ReadFile(%q) error = %v", tt.yaml, err)
			}

			if got := tt.secret(&cfg); got != "" {
				t.Errorf("ReadFile(%q) secret = %q, want empty", tt.yaml, got)
			}
		})
	}
}
