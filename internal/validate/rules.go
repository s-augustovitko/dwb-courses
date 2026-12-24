package validate

import (
	"database/sql"
	"errors"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/go-playground/validator/v10"

	"dwb-courses/internal/api"
	"dwb-courses/internal/config"
)

// ErrDateOutOfRange means a date is more than a year and a day from now.
var ErrDateOutOfRange = errors.New("the date is outside the allowed range")

// personNamePattern is letters separated by one space, hyphen, apostrophe or
// period; the SPA's NAME_PATTERN mirrors it.
var personNamePattern = regexp.MustCompile(
	`^[\p{L}\p{M}]+(?:(?:\. |[ '.-])[\p{L}\p{M}]+)*\.?$`,
)

// emailPattern is a lowercase address with a dotted domain; the SPA's
// EMAIL_PATTERN mirrors it.
var emailPattern = regexp.MustCompile(
	"^[a-z0-9!#$%&'*+/=?^_`{|}~-]+(?:\\.[a-z0-9!#$%&'*+/=?^_`{|}~-]+)*" +
		`@(?:[a-z0-9](?:[a-z0-9-]*[a-z0-9])?\.)+[a-z](?:[a-z0-9-]*[a-z0-9])$`,
)

func isEmailAddress(fl validator.FieldLevel) bool {
	return emailPattern.MatchString(fl.Field().String())
}

func isPersonName(fl validator.FieldLevel) bool {
	return personNamePattern.MatchString(fl.Field().String())
}

// hasMaxWords accepts text with at most the param's count of words.
func hasMaxWords(fl validator.FieldLevel) bool {
	limit, err := strconv.Atoi(fl.Param())

	return err == nil && len(strings.Fields(fl.Field().String())) <= limit
}

// hasMaxFormIDs returns a rule accepting a list of at most
// dashboard.max_form_ids items, read from cfg on every check.
func hasMaxFormIDs(cfg *config.Config) validator.Func {
	return func(fl validator.FieldLevel) bool {
		field := fl.Field()

		return field.Kind() == reflect.Slice &&
			field.Len() <= cfg.Dashboard.MaxFormIDs
	}
}

// isTrimmed rejects leading or trailing white space.
func isTrimmed(fl validator.FieldLevel) bool {
	text := fl.Field().String()

	return strings.TrimSpace(text) == text
}

// isSingleLine rejects control characters, line and paragraph separators and
// bidi controls.
func isSingleLine(fl validator.FieldLevel) bool {
	return !strings.ContainsFunc(fl.Field().String(), isForbidden)
}

// isMultiLine is isSingleLine that also allows tabs and line breaks.
func isMultiLine(fl validator.FieldLevel) bool {
	return !strings.ContainsFunc(fl.Field().String(), func(r rune) bool {
		return r != '\t' && r != '\n' && r != '\r' && isForbidden(r)
	})
}

func isForbidden(r rune) bool {
	return unicode.IsControl(r) ||
		unicode.In(r, unicode.Zl, unicode.Zp) ||
		(r >= '\u202a' && r <= '\u202e') ||
		(r >= '\u2066' && r <= '\u2069')
}

// CheckDate rejects a date more than a year and a day from now, unless it is
// the stored one: an item may keep a date that has left the window.
func CheckDate(date time.Time, stored sql.NullInt64) error {
	if stored.Valid && date.Unix() == stored.Int64 {
		return nil
	}

	if !inDateRange(date) {
		return ErrDateOutOfRange
	}

	return nil
}

// inDateRange accepts a time within a year and a day of now, either way.
func inDateRange(date time.Time) bool {
	now := api.Now()

	return !date.Before(now.AddDate(-1, 0, -1)) &&
		!date.After(now.AddDate(1, 0, 1))
}
