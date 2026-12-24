package jobs_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/apitest"
	"dwb-courses/internal/jobs"
)

func TestReminderScansQueueOneJobPerOrder(t *testing.T) {
	t.Parallel()

	idleDraft := order{
		status:        statusDraft,
		publicPage:    true,
		idle:          2 * day,
		draftEmailed:  never,
		lastReminder:  never,
		emailFailures: 0,
		donationCents: 0,
	}
	givenUpDraft := order{
		status:        statusDraft,
		publicPage:    true,
		idle:          2 * day,
		draftEmailed:  never,
		lastReminder:  never,
		emailFailures: maxTestAttempts,
		donationCents: 0,
	}
	owingOrder := order{
		status:        statusPending,
		publicPage:    true,
		idle:          15 * day,
		draftEmailed:  never,
		lastReminder:  never,
		emailFailures: 0,
		donationCents: 5050,
	}

	tests := []struct {
		name     string
		scan     func(t *testing.T, deps apitest.Server, client *jobs.Client) error
		orders   []order
		wantKind string
		wantJobs int
	}{
		{
			"draft reminders",
			func(t *testing.T, deps apitest.Server, client *jobs.Client) error {
				t.Helper()

				return jobs.WorkDraftReminderScan(t.Context(), deps, client)
			},
			[]order{idleDraft, idleDraft, givenUpDraft, owingOrder},
			kindDraftReminder,
			2,
		},
		{
			"payment reminders",
			func(t *testing.T, deps apitest.Server, client *jobs.Client) error {
				t.Helper()

				return jobs.WorkPaymentReminderScan(t.Context(), deps, client)
			},
			[]order{owingOrder, idleDraft},
			kindPaymentReminder,
			1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			deps, _ := newDeps(t, nil)
			client := newClient(t, deps)

			for _, o := range tt.orders {
				insertOrder(t, deps, o)
			}

			// The second scan finds the same orders with their jobs pending.
			for run := 1; run <= 2; run++ {
				if err := tt.scan(t, deps, client); err != nil {
					t.Fatalf("scan run %d error = %v", run, err)
				}

				if got := countJobs(t, deps, tt.wantKind); got != tt.wantJobs {
					t.Errorf(
						"after scan run %d: %s jobs = %d, want %d",
						run,
						tt.wantKind,
						got,
						tt.wantJobs,
					)
				}
			}
		})
	}
}

func TestReminderScansSkipAnOrderWhoseReminderIsRetrying(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		order order
		scan  func(t *testing.T, deps apitest.Server, client *jobs.Client) error
		work  func(t *testing.T, deps apitest.Server, orderID uuid.UUID) error
		kind  string
	}{
		{
			"draft reminder",
			order{
				status:        statusDraft,
				publicPage:    true,
				idle:          2 * day,
				draftEmailed:  never,
				lastReminder:  never,
				emailFailures: 0,
				donationCents: 0,
			},
			func(t *testing.T, deps apitest.Server, client *jobs.Client) error {
				t.Helper()

				return jobs.WorkDraftReminderScan(t.Context(), deps, client)
			},
			func(t *testing.T, deps apitest.Server, orderID uuid.UUID) error {
				t.Helper()

				return jobs.WorkDraftReminder(
					t.Context(),
					deps,
					jobs.DraftReminderArgs{OrderID: orderID},
				)
			},
			kindDraftReminder,
		},
		{
			"payment reminder",
			order{
				status:        statusPending,
				publicPage:    true,
				idle:          15 * day,
				draftEmailed:  never,
				lastReminder:  never,
				emailFailures: 0,
				donationCents: 5050,
			},
			func(t *testing.T, deps apitest.Server, client *jobs.Client) error {
				t.Helper()

				return jobs.WorkPaymentReminderScan(t.Context(), deps, client)
			},
			func(t *testing.T, deps apitest.Server, orderID uuid.UUID) error {
				t.Helper()

				return jobs.WorkPaymentReminder(
					t.Context(),
					deps,
					jobs.PaymentReminderArgs{OrderID: orderID},
				)
			},
			kindPaymentReminder,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			deps, _ := newDeps(t, errProvider)
			client := newClient(t, deps)
			orderID, _ := insertOrder(t, deps, tt.order)

			if err := tt.scan(t, deps, client); err != nil {
				t.Fatalf("first scan error = %v", err)
			}

			if err := tt.work(t, deps, orderID); !errors.Is(err, errProvider) {
				t.Fatalf("work error = %v, want %v", err, errProvider)
			}

			failJobs(t, deps, tt.kind)

			if err := tt.scan(t, deps, client); err != nil {
				t.Fatalf("second scan error = %v", err)
			}

			got := loadOrder(t, deps, orderID).EmailFailures
			if retrying := countJobsIn(
				t,
				deps,
				tt.kind,
				"retryable",
			); retrying != 1 ||
				countJobs(t, deps, tt.kind) != 1 ||
				got != 0 {
				t.Errorf(
					"after a failed send: %s jobs = %d (%d retryable), "+
						"email_failures = %d; want 1 (1 retryable), 0",
					tt.kind,
					countJobs(t, deps, tt.kind),
					retrying,
					got,
				)
			}
		})
	}
}
