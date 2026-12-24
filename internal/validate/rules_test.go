package validate_test

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"dwb-courses/internal/api"
	"dwb-courses/internal/config"
	"dwb-courses/internal/validate"
)

const (
	tagTrimmed    = "trimmed"
	tagSingleLine = "singleline"
	tagMultiLine  = "multiline"
	tagEmail      = "emailaddress"
	tagPersonName = "personname"
	tagMaxWords   = "maxwords=2"
)

func TestRulesValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value any
		tag   string
		valid bool
	}{
		{"trimmed text", "Curso de verano", tagTrimmed, true},
		{"trimmed empty", "", tagTrimmed, true},
		{"trimmed Unicode", "Ñandú ü", tagTrimmed, true},
		{"leading space", " Curso", tagTrimmed, false},
		{"trailing space", "Curso ", tagTrimmed, false},
		{"trailing newline", "Curso\n", tagTrimmed, false},
		{"only spaces", "   ", tagTrimmed, false},
		{"single line", "Curso — Año 2026", tagSingleLine, true},
		{"single line empty", "", tagSingleLine, true},
		{"single line with newline", "a\nb", tagSingleLine, false},
		{"single line with tab", "a\tb", tagSingleLine, false},
		{"single line with NUL", "a\x00b", tagSingleLine, false},
		{"single line with DEL", "a\x7fb", tagSingleLine, false},
		{"single line with C1 control", "a\u0085b", tagSingleLine, false},
		{"single line with line separator", "a\u2028b", tagSingleLine, false},
		{
			"single line with paragraph separator",
			"a\u2029b",
			tagSingleLine,
			false,
		},
		{"single line with bidi embedding", "a\u202ab", tagSingleLine, false},
		{"single line with bidi override", "a\u202eb", tagSingleLine, false},
		{"single line with bidi isolate", "a\u2066b", tagSingleLine, false},
		{"single line with bidi isolate end", "a\u2069b", tagSingleLine, false},
		{"multi line", "Línea 1\r\nLínea 2\n\tfin", tagMultiLine, true},
		{"multi line empty", "", tagMultiLine, true},
		{"multi line with NUL", "a\x00b", tagMultiLine, false},
		{"multi line with line separator", "a\u2028b", tagMultiLine, false},
		{"multi line with bidi override", "a\u202eb", tagMultiLine, false},
		{"person name", "Ana", tagPersonName, true},
		{"person name Unicode", "José Ñandú", tagPersonName, true},
		{
			"person name with separators",
			"O'Neil-Smith Jr.",
			tagPersonName,
			true,
		},
		{"person name with initial", "J. R. Tolkien", tagPersonName, true},
		{"person name with combining mark", "Jose\u0301", tagPersonName, true},
		{"person name empty", "", tagPersonName, false},
		{"person name leading space", " Ana", tagPersonName, false},
		{"person name double space", "Ana  María", tagPersonName, false},
		{"person name with digit", "Ana2", tagPersonName, false},
		{"person name double separator", "Ana--María", tagPersonName, false},
		{"no words", "", tagMaxWords, true},
		{"words at the limit", "ana  maría", tagMaxWords, true},
		{"words past the limit", "ana maría josé", tagMaxWords, false},
		{"Unicode words past the limit", "ñ ü é", tagMaxWords, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var cfg config.Config

			err := validate.New(&cfg).Var(tt.value, tt.tag)
			if (err == nil) != tt.valid {
				t.Errorf(
					"Var(%q, %q) error = %v, want valid %v",
					tt.value,
					tt.tag,
					err,
					tt.valid,
				)
			}
		})
	}
}

func TestMaxFormIDsFollowsTheConfig(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		ids   []string
		valid bool
	}{
		{"no ids", nil, true},
		{"empty list", []string{}, true},
		{"ids at the limit", []string{"a", "b"}, true},
		{"ids one past the limit", []string{"a", "b", "c"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var cfg config.Config

			cfg.Dashboard.MaxFormIDs = 2

			err := validate.New(&cfg).Var(tt.ids, "maxformids")
			if (err == nil) != tt.valid {
				t.Errorf(
					"Var(%q, maxformids) with max 2 error = %v, want valid %v",
					tt.ids,
					err,
					tt.valid,
				)
			}
		})
	}
}

// The same cases as "email format" in web/src/utils/validation.test.ts.
func TestEmailAddress(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		email string
		valid bool
	}{
		{"simple", "ana@example.com", true},
		{"apostrophe", "o'brien@example.com", true},
		{"plus and dots", "ana.maria+x@mail.example.pe", true},
		{"hyphens in the domain", "ana@a--b.example.com", true},
		{"punycode domain", "ana@example.xn--p1ai", true},
		{"no domain dot", "ana@example", false},
		{"one letter ending", "ana@example.c", false},
		{"numeric ending", "ana@127.0.0.1", false},
		{"two dots together", "ana..maria@example.com", false},
		{"leading dot", ".ana@example.com", false},
		{"domain starting with a hyphen", "ana@-a.com", false},
		{"underscore in the domain", "ana@a_b.com", false},
		{"quoted name", "\"ana maria\"@example.com", false},
		{"with a display name", "ana <a@example.com>", false},
		{"accent", "añá@example.com", false},
		{"uppercase", "Ana@example.com", false},
		{"trailing newline", "ana@example.com\n", false},
		{"empty", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var cfg config.Config

			err := validate.New(&cfg).Var(tt.email, tagEmail)
			if (err == nil) != tt.valid {
				t.Errorf(
					"Var(%q, %q) error = %v, want valid %v",
					tt.email, tagEmail, err, tt.valid,
				)
			}
		})
	}
}

func TestCheckDate(t *testing.T) {
	t.Parallel()

	now := api.Now()
	longAgo := now.AddDate(-3, 0, 0)
	none := sql.NullInt64{Int64: 0, Valid: false}

	tests := []struct {
		name   string
		date   time.Time
		stored sql.NullInt64
		want   error
	}{
		{"now", now, none, nil},
		{
			"almost a year and a day ago",
			now.AddDate(-1, 0, -1).Add(time.Hour), none, nil,
		},
		{
			"past a year and a day ago",
			now.AddDate(-1, 0, -1).Add(-time.Hour),
			none,
			validate.ErrDateOutOfRange,
		},
		{
			"almost a year and a day ahead",
			now.AddDate(1, 0, 1).Add(-time.Hour), none, nil,
		},
		{
			"past a year and a day ahead",
			now.AddDate(1, 0, 1).Add(time.Hour),
			none,
			validate.ErrDateOutOfRange,
		},
		{"zero", time.Time{}, none, validate.ErrDateOutOfRange},
		{
			"the stored old date",
			longAgo,
			sql.NullInt64{Int64: longAgo.Unix(), Valid: true},
			nil,
		},
		{
			"an old date other than the stored one",
			longAgo.Add(time.Hour),
			sql.NullInt64{Int64: longAgo.Unix(), Valid: true},
			validate.ErrDateOutOfRange,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := validate.CheckDate(tt.date, tt.stored)
			if !errors.Is(err, tt.want) {
				t.Errorf(
					"CheckDate(%s, %v) = %v, want %v",
					tt.date, tt.stored, err, tt.want,
				)
			}
		})
	}
}
