package jobs_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"dwb-courses/internal/jobs"
)

func TestRiverLoggerWritesWarningsOnlyWithTheBaseAttributes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		level slog.Level
		want  bool
	}{
		{"debug", slog.LevelDebug, false},
		{"info", slog.LevelInfo, false},
		{"warn", slog.LevelWarn, true},
		{"error", slog.LevelError, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var out bytes.Buffer

			base := slog.New(slog.NewJSONHandler(&out, nil)).
				With(slog.String("service", "dwb"))
			logger := jobs.RiverLogger(base).
				WithGroup("river").
				With(slog.String("client", "c1"))

			logger.Log(t.Context(), tt.level, "message")

			got := out.String()
			if wrote := got != ""; wrote != tt.want {
				t.Fatalf(
					"river log at %s wrote %q, want written %t",
					tt.level,
					got,
					tt.want,
				)
			}

			if tt.want && (!strings.Contains(got, `"service":"dwb"`) ||
				!strings.Contains(got, `"river":{"client":"c1"}`)) {
				t.Errorf(
					"river log at %s = %q, want the service and river attributes",
					tt.level,
					got,
				)
			}
		})
	}
}
