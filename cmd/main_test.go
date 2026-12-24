package main

import (
	"errors"
	"testing"
)

func TestRequireVersionRejectsAMissingVersion(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		version string
		want    error
	}{
		{"set at build time", "1.2.3", nil},
		{"missing", "", errMissingVersion},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if err := requireVersion(tt.version); !errors.Is(err, tt.want) {
				t.Errorf(
					"requireVersion(%q) = %v, want %v",
					tt.version,
					err,
					tt.want,
				)
			}
		})
	}
}
