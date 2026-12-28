package config_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"strings"
	"testing"

	"dwb-courses/internal/config"
)

func TestParseRSAPublicKey(t *testing.T) {
	t.Parallel()

	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate RSA key: %v", err)
	}

	pkix, err := x509.MarshalPKIXPublicKey(&rsaKey.PublicKey)
	if err != nil {
		t.Fatalf("marshal PKIX key: %v", err)
	}

	pkcs1 := x509.MarshalPKCS1PublicKey(&rsaKey.PublicKey)

	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate EC key: %v", err)
	}

	ecPKIX, err := x509.MarshalPKIXPublicKey(&ecKey.PublicKey)
	if err != nil {
		t.Fatalf("marshal EC key: %v", err)
	}

	pkixPEM := string(pem.EncodeToMemory(&pem.Block{
		Type:    "PUBLIC KEY",
		Bytes:   pkix,
		Headers: nil,
	}))
	escapedPEM := strings.ReplaceAll(strings.TrimSpace(pkixPEM), "\n", `\n`)
	pkcs1PEM := string(pem.EncodeToMemory(&pem.Block{
		Type:    "RSA PUBLIC KEY",
		Bytes:   pkcs1,
		Headers: nil,
	}))
	ecPEM := string(pem.EncodeToMemory(&pem.Block{
		Type:    "PUBLIC KEY",
		Bytes:   ecPKIX,
		Headers: nil,
	}))

	tests := []struct {
		name    string
		value   string
		want    string
		wantErr error
	}{
		{
			"a PKIX key",
			pkixPEM,
			strings.TrimSpace(pkixPEM),
			nil,
		},
		{"a PKCS1 key", pkcs1PEM, strings.TrimSpace(pkcs1PEM), nil},
		{
			"escaped line breaks",
			escapedPEM,
			strings.TrimSpace(pkixPEM),
			nil,
		},
		{
			"surrounding white space",
			"\n  " + escapedPEM + "  \n",
			strings.TrimSpace(pkixPEM),
			nil,
		},
		{"empty", "", "", nil},
		{"not a key", "rsa-key", "", config.ErrInvalidRSAPublicKey},
		{
			"a truncated key",
			strings.TrimSpace(pkixPEM)[:len(strings.TrimSpace(pkixPEM))-24],
			"",
			config.ErrInvalidRSAPublicKey,
		},
		{
			"text after the key",
			pkixPEM + "trailing",
			"",
			config.ErrInvalidRSAPublicKey,
		},
		{
			"a non-RSA key",
			ecPEM,
			"",
			config.ErrInvalidRSAPublicKey,
		},
		{
			"a key with the wrong block type",
			strings.Replace(pkixPEM, "PUBLIC KEY", "EC PUBLIC KEY", 1),
			"",
			config.ErrInvalidRSAPublicKey,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := config.ParseRSAPublicKey(tt.value)
			if !errors.Is(err, tt.wantErr) || got != tt.want {
				t.Errorf(
					"ParseRSAPublicKey(%q) = %q, %v; want %q, %v",
					tt.name,
					got,
					err,
					tt.want,
					tt.wantErr,
				)
			}
		})
	}
}
