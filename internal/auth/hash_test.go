package auth_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"dwb-courses/internal/auth"
)

const secret = "secreto"

func TestCompareMatchesOnlyTheHashedPassword(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		password string
		attempt  string
		want     bool
	}{
		{"same password", secret, secret, true},
		{"other password", secret, "Secreto", false},
		{"unicode password", "contraseña ñandú 🔐", "contraseña ñandú 🔐", true},
		{"empty password", "", "", true},
		{"empty attempt", secret, "", false},
		{
			"255 character password",
			strings.Repeat("a", 255),
			strings.Repeat("a", 255),
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			hasher := auth.NewTestHasher(t)

			hash, err := hasher.Hash(t.Context(), tt.password)
			if err != nil {
				t.Fatalf("Hash(%q) error = %v", tt.password, err)
			}

			got, err := hasher.Compare(t.Context(), hash, tt.attempt)
			if err != nil || got != tt.want {
				t.Errorf(
					"Compare(Hash(%q), %q) = %v, %v; want %v, nil",
					tt.password, tt.attempt, got, err, tt.want,
				)
			}
		})
	}
}

func TestHashSaltsEveryHash(t *testing.T) {
	t.Parallel()

	hasher := auth.NewTestHasher(t)

	first, err := hasher.Hash(t.Context(), secret)
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}

	second, err := hasher.Hash(t.Context(), secret)
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}

	if first == second {
		t.Errorf(
			"Hash(%q) twice = %q both times, want different salts",
			secret,
			first,
		)
	}
}

func TestNewHasherUsesTheProductionParameters(t *testing.T) {
	t.Parallel()

	hasher, err := auth.NewHasher(1)
	if err != nil {
		t.Fatalf("NewHasher(1) error = %v", err)
	}

	hash, err := hasher.Hash(t.Context(), secret)
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}

	const wantPrefix = "$argon2id$v=19$m=65536,t=1,p=2$"
	if !strings.HasPrefix(hash, wantPrefix) {
		t.Errorf("Hash() = %q, want prefix %q", hash, wantPrefix)
	}
}

func TestCompareRejectsAnInvalidHash(t *testing.T) {
	t.Parallel()

	const salt, key = "c29tZXNhbHQ", "RdescudvJCsgt3ub+b+dWRWJTmaaJObG"

	tests := []struct {
		name string
		hash string
	}{
		{"empty", ""},
		{"other algorithm", "$argon2i$v=19$m=64,t=1,p=1$" + salt + "$" + key},
		{"too few parts", "$argon2id$v=19$m=64,t=1,p=1$" + salt},
		{"other version", "$argon2id$v=16$m=64,t=1,p=1$" + salt + "$" + key},
		{
			"unreadable version",
			"$argon2id$v=x$m=64,t=1,p=1$" + salt + "$" + key,
		},
		{
			"unreadable parameters",
			"$argon2id$v=19$m=x,t=1,p=1$" + salt + "$" + key,
		},
		{"zero iterations", "$argon2id$v=19$m=64,t=0,p=1$" + salt + "$" + key},
		{"zero parallelism", "$argon2id$v=19$m=64,t=1,p=0$" + salt + "$" + key},
		{"salt not base64", "$argon2id$v=19$m=64,t=1,p=1$!!$" + key},
		{"key not base64", "$argon2id$v=19$m=64,t=1,p=1$" + salt + "$!!"},
		{"empty key", "$argon2id$v=19$m=64,t=1,p=1$" + salt + "$"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := auth.NewTestHasher(t).
				Compare(t.Context(), tt.hash, secret)
			if got || !errors.Is(err, auth.ErrInvalidHash) {
				t.Errorf(
					"Compare(%q) = %v, %v; want false, ErrInvalidHash",
					tt.hash, got, err,
				)
			}
		})
	}
}

func TestHashingStopsWaitingForASlotWhenTheContextEnds(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		hash func(context.Context, *auth.Hasher, string) error
	}{
		{
			"hash",
			func(ctx context.Context, h *auth.Hasher, _ string) error {
				_, err := h.Hash(ctx, secret)

				return err
			},
		},
		{
			"compare",
			func(ctx context.Context, h *auth.Hasher, hash string) error {
				_, err := h.Compare(ctx, hash, secret)

				return err
			},
		},
		{
			"compare dummy",
			func(ctx context.Context, h *auth.Hasher, _ string) error {
				return h.CompareDummy(ctx, secret)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			hasher := auth.NewTestHasher(t)

			hash, err := hasher.Hash(t.Context(), secret)
			if err != nil {
				t.Fatalf("Hash() error = %v", err)
			}

			hasher.HoldAllSlots(t)

			ctx, cancel := context.WithCancel(t.Context())
			cancel()

			if err := tt.hash(
				ctx,
				hasher,
				hash,
			); !errors.Is(
				err,
				context.Canceled,
			) {
				t.Errorf(
					"%s with every slot taken and a canceled context = %v, want %v",
					tt.name,
					err,
					context.Canceled,
				)
			}
		})
	}
}
