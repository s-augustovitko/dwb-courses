package registration_test

import (
	"testing"

	"dwb-courses/internal/registration"
)

func TestMaskTailKeepsTheLastCharacters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		value   string
		visible int
		want    string
	}{
		{"document", "12345678", 3, "*****678"},
		{"as long as the visible part", "123", 3, "***"},
		{"shorter than the visible part", "12", 3, "**"},
		{"empty", "", 3, ""},
		{"unicode", "ÑAÑ123", 3, "***123"},
		{"nothing visible", "abc", 0, "***"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := registration.MaskTail(
				tt.value,
				tt.visible,
			); got != tt.want {
				t.Errorf("MaskTail(%q, %d) = %q, want %q",
					tt.value, tt.visible, got, tt.want)
			}
		})
	}
}

func TestMaskEmailKeepsTheFirstLetterAndDomain(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		email string
		want  string
	}{
		{"email", "ana@example.com", maskedEmail},
		{"one letter name", "a@example.com", maskedEmail},
		{"unicode name", "ñandú@example.com", "ñ***@example.com"},
		{"no at sign", "anaexample", "**********"},
		{"empty name", "@example.com", "************"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := registration.MaskEmail(tt.email); got != tt.want {
				t.Errorf("MaskEmail(%q) = %q, want %q", tt.email, got, tt.want)
			}
		})
	}
}
