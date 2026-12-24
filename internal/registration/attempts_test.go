package registration_test

import (
	"testing"
	"testing/synctest"
	"time"

	"dwb-courses/internal/registration"
)

const orderKey = "order-1"

func TestAttemptCounterAllowsTheLimitPerWindow(t *testing.T) {
	t.Parallel()

	const limit = 5

	window := 24 * time.Hour

	tests := []struct {
		name  string
		used  int
		wait  time.Duration
		key   string
		allow bool
	}{
		{"the first attempt", 0, 0, orderKey, true},
		{"the last attempt within the limit", limit - 1, 0, orderKey, true},
		{"one past the limit", limit, 0, orderKey, false},
		{"another refusal", limit + 1, 0, orderKey, false},
		{"another key", limit, 0, "order-2", true},
		{"just before the window ends", limit, window - 1, orderKey, false},
		{"when the window ends", limit, window, orderKey, true},
		{
			"a refusal does not extend the window",
			limit + 1,
			window,
			orderKey,
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				counter := registration.NewAttemptCounter(limit, window)
				for range tt.used {
					counter.AllowAttempt(orderKey)
				}

				time.Sleep(tt.wait)

				if got := counter.AllowAttempt(tt.key); got != tt.allow {
					t.Errorf(
						"after %d attempts and %s, AllowAttempt(%s) = %t, "+
							"want %t",
						tt.used,
						tt.wait,
						tt.key,
						got,
						tt.allow,
					)
				}
			})
		})
	}
}
