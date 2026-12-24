package registration

import (
	"sync"
	"time"
)

var (
	DeriveToken       = deriveToken
	HashToken         = hashToken
	MaskTail          = maskTail
	MaskEmail         = maskEmail
	DeriveStatus      = deriveStatus
	DocumentMatches   = documentMatches
	TravelDateAllowed = travelDateAllowed
	RegistrationCSV   = registrationCSV
	CSVPaymentMethods = csvPaymentMethods
	CSVStatusLabel    = csvStatusLabel
)

// NewAttemptCounter returns a counter allowing limit attempts per window.
func NewAttemptCounter(limit int, window time.Duration) *attemptCounter {
	return &attemptCounter{
		mu:      sync.Mutex{},
		limit:   limit,
		window:  window,
		entries: map[string]attemptEntry{},
	}
}

// AllowAttempt is allowAttempt.
func (a *attemptCounter) AllowAttempt(key string) bool {
	return a.allowAttempt(key)
}
