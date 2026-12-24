package registration_test

import (
	"testing"

	"dwb-courses/internal/registration"
)

func TestDeriveStatusFollowsTheTotals(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		total, paid int64
		hasPayments bool
		hasRefunds  bool
		want        string
	}{
		{"nothing paid", 1000, 0, false, false, "PENDING"},
		{"free", 0, 0, false, false, statusPaid},
		{"part paid", 1000, 400, true, false, "PARTIALLY_PAID"},
		{"paid in full", 1000, 1000, true, false, statusPaid},
		{"paid above the total", 1000, 1200, true, false, statusPaid},
		{
			"refunded and owing",
			1000,
			400,
			true,
			true,
			staffPartiallyRefunded,
		},
		{"refunded and owing nothing", 1000, 1000, true, true, statusPaid},
		{"refunded above the total", 1000, 1200, true, true, statusPaid},
		{"refunded free order with money kept", 0, 300, true, true, statusPaid},
		{"fully refunded", 1000, 0, true, true, "REFUNDED"},
		{"refunded free order", 0, 0, true, true, "REFUNDED"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := registration.DeriveStatus(
				tt.total, tt.paid, tt.hasPayments, tt.hasRefunds,
			)
			if got != tt.want {
				t.Errorf("DeriveStatus(%d, %d, %t, %t) = %s, want %s",
					tt.total, tt.paid, tt.hasPayments, tt.hasRefunds,
					got, tt.want)
			}
		})
	}
}
