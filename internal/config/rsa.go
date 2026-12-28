package config

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"strings"
)

// ErrInvalidRSAPublicKey reports a CULQI_RSA_PUBLIC_KEY that is not a PEM RSA
// public key. The error never carries the key.
var ErrInvalidRSAPublicKey = errors.New(
	`CULQI_RSA_PUBLIC_KEY must be a one-line PEM-encoded RSA public key, with \n between its lines`,
)

// parseRSAPublicKey reads the public key from the single line the deploy
// environment carries, where PEM line breaks are written as \n.
func parseRSAPublicKey(value string) (string, error) {
	value = strings.TrimSpace(strings.ReplaceAll(value, `\n`, "\n"))
	if value == "" {
		return "", nil
	}

	block, rest := pem.Decode([]byte(value))
	if block == nil || strings.TrimSpace(string(rest)) != "" {
		return "", ErrInvalidRSAPublicKey
	}

	switch block.Type {
	case "PUBLIC KEY":
		key, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			return "", ErrInvalidRSAPublicKey
		}

		if _, ok := key.(*rsa.PublicKey); !ok {
			return "", ErrInvalidRSAPublicKey
		}
	case "RSA PUBLIC KEY":
		if _, err := x509.ParsePKCS1PublicKey(block.Bytes); err != nil {
			return "", ErrInvalidRSAPublicKey
		}
	default:
		return "", ErrInvalidRSAPublicKey
	}

	return value, nil
}
