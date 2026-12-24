package jobs_test

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/apitest"
	"dwb-courses/internal/database"
	"dwb-courses/internal/jobs"
)

func TestExpiredDraftCleanupDeletesOnlyExpiredDrafts(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		order       order
		wantDeleted bool
	}{
		{"draft emailed a day ago", order{
			status:        statusDraft,
			publicPage:    true,
			idle:          2 * day,
			draftEmailed:  ago(day),
			lastReminder:  never,
			emailFailures: 0,
			donationCents: 0,
		}, true},
		{"draft whose email was given up two days ago", order{
			status:        statusDraft,
			publicPage:    true,
			idle:          2 * day,
			draftEmailed:  never,
			lastReminder:  never,
			emailFailures: maxTestAttempts,
			donationCents: 0,
		}, true},
		{"draft emailed an hour ago", order{
			status:        statusDraft,
			publicPage:    true,
			idle:          2 * day,
			draftEmailed:  ago(3600),
			lastReminder:  never,
			emailFailures: 0,
			donationCents: 0,
		}, false},
		{"draft not emailed yet", order{
			status:        statusDraft,
			publicPage:    true,
			idle:          2 * day,
			draftEmailed:  never,
			lastReminder:  never,
			emailFailures: 0,
			donationCents: 0,
		}, false},
		{"submitted registration", order{
			status:        statusPending,
			publicPage:    true,
			idle:          30 * day,
			draftEmailed:  ago(20 * day),
			lastReminder:  never,
			emailFailures: 0,
			donationCents: 0,
		}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			deps, _ := newDeps(t, nil)
			orderID, _ := insertOrder(t, deps, tt.order)

			if err := jobs.WorkExpiredDraftCleanup(
				t.Context(),
				deps,
			); err != nil {
				t.Fatalf("WorkExpiredDraftCleanup() error = %v", err)
			}

			assertOrderDeleted(t, deps, orderID, tt.wantDeleted)
		})
	}
}

func assertOrderDeleted(
	t *testing.T,
	deps apitest.Server,
	orderID uuid.UUID,
	wantDeleted bool,
) {
	t.Helper()

	_, err := database.New(deps.DB()).GetOrderById(t.Context(), orderID[:])
	if deleted := errors.Is(err, sql.ErrNoRows); deleted != wantDeleted {
		t.Errorf(
			"order deleted = %t (err %v), want %t",
			deleted,
			err,
			wantDeleted,
		)
	}
}
