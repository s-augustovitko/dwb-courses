package api_test

import (
	"database/sql"
	"reflect"
	"testing"
	"time"

	"dwb-courses/internal/api"
)

func TestNowIsUTC(t *testing.T) {
	t.Parallel()

	if got := api.Now().Location(); got != time.UTC {
		t.Errorf("Now().Location() = %v, want UTC", got)
	}
}

func TestFromUnixIsUTC(t *testing.T) {
	t.Parallel()

	tests := []struct {
		seconds int64
		want    string
	}{
		{0, "1970-01-01T00:00:00Z"},
		{1700000000, "2023-11-14T22:13:20Z"},
		{-1, "1969-12-31T23:59:59Z"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()

			got := api.FromUnix(tt.seconds)
			if got.Location() != time.UTC ||
				got.Format(time.RFC3339) != tt.want {
				t.Errorf(
					"FromUnix(%d) = %v, want %s in UTC",
					tt.seconds,
					got,
					tt.want,
				)
			}
		})
	}
}

func TestFromNullUnixIsNilWithoutATime(t *testing.T) {
	t.Parallel()

	epoch := api.FromUnix(0)

	tests := []struct {
		name  string
		value sql.NullInt64
		want  *time.Time
	}{
		{"NULL", sql.NullInt64{Int64: 0, Valid: false}, nil},
		{"the epoch", sql.NullInt64{Int64: 0, Valid: true}, &epoch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := api.FromNullUnix(tt.value)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("FromNullUnix(%v) = %v, want %v",
					tt.value, got, tt.want)
			}
		})
	}
}
