package registration_test

import (
	"database/sql"
	"testing"
	"time"

	"dwb-courses/internal/database"
	"dwb-courses/internal/registration"
)

func TestDocumentMatchesTheIDType(t *testing.T) {
	t.Parallel()

	digits := idType(false, 8)
	letters := idType(true, 12)

	tests := []struct {
		name     string
		document string
		idType   database.IDType
		want     bool
	}{
		{"DNI of 8 digits", "12345678", digits, true},
		{"DNI one digit short", "1234567", digits, false},
		{"DNI one digit long", "123456789", digits, false},
		{"DNI with a letter", "1234567A", digits, false},
		{"passport with letters", "AB1234", letters, true},
		{"passport at the maximum", "AB1234567890", letters, true},
		{"passport one past the maximum", "AB12345678901", letters, false},
		{"empty", "", letters, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := registration.DocumentMatches(tt.document, tt.idType)
			if got != tt.want {
				t.Errorf("DocumentMatches(%q, letters=%t max=%d) = %t, want %t",
					tt.document, tt.idType.AllowLetters, tt.idType.MaxLen,
					got, tt.want)
			}
		})
	}
}

func TestTravelDateAllowedFromThreeMonthsBackToOneYearAhead(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 6, 15, 10, 0, 0, 0, time.UTC)
	today := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	oldest := today.AddDate(0, -3, 0).Unix()
	latest := today.AddDate(1, 0, 0).Unix()
	none := sql.NullInt64{Int64: 0, Valid: false}

	tests := []struct {
		name   string
		date   int64
		stored sql.NullInt64
		want   bool
	}{
		{"today", today.Unix(), none, true},
		{"three months back", oldest, none, true},
		{"one second before that", oldest - 1, none, false},
		{"one year ahead", latest, none, true},
		{"one second after that", latest + 1, none, false},
		{
			"an old date already stored",
			oldest - 1,
			sql.NullInt64{Int64: oldest - 1, Valid: true},
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := registration.TravelDateAllowed(tt.date, tt.stored, now)
			if got != tt.want {
				t.Errorf("TravelDateAllowed(%d, %v, %s) = %t, want %t",
					tt.date, tt.stored, now, got, tt.want)
			}
		})
	}
}

func idType(allowLetters bool, maxLen int64) database.IDType {
	return database.IDType{
		ID:           nil,
		Label:        "",
		SortOrder:    0,
		AllowLetters: allowLetters,
		MaxLen:       maxLen,
		IsActive:     true,
		CreatedAt:    0,
		UpdatedAt:    0,
	}
}
