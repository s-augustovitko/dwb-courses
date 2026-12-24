package jobs_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"dwb-courses/internal/jobs"
	"dwb-courses/internal/registration"
)

var argsOrderID = uuid.MustParse("0193f0c2-7d1e-7000-8000-000000000001")

func TestArgsHaveStableKindsAndJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		args     river.JobArgs
		wantKind string
		wantJSON string
	}{
		{
			"registration confirmation",
			jobs.ConfirmationArgs{
				OrderID:      argsOrderID,
				Confirmation: registration.ConfirmationPaid,
			},
			"registration_confirmation",
			`{"orderId":"` + argsOrderID.String() + `","confirmation":"paid"}`,
		},
		{
			"draft reminder",
			jobs.DraftReminderArgs{OrderID: argsOrderID},
			kindDraftReminder,
			`{"orderId":"` + argsOrderID.String() + `"}`,
		},
		{
			"payment reminder",
			jobs.PaymentReminderArgs{OrderID: argsOrderID},
			kindPaymentReminder,
			`{"orderId":"` + argsOrderID.String() + `"}`,
		},
		{
			"draft reminder scan",
			jobs.DraftReminderScanArgs{},
			"draft_reminder_scan",
			`{}`,
		},
		{
			"payment reminder scan",
			jobs.PaymentReminderScanArgs{},
			"payment_reminder_scan",
			`{}`,
		},
		{
			"expired draft cleanup",
			jobs.ExpiredDraftCleanupArgs{},
			"expired_draft_cleanup",
			`{}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.args.Kind(); got != tt.wantKind {
				t.Errorf("Kind() = %q, want %q", got, tt.wantKind)
			}

			got, err := json.Marshal(tt.args)
			if err != nil || string(got) != tt.wantJSON {
				t.Errorf("json = %s, %v; want %s", got, err, tt.wantJSON)
			}
		})
	}
}

func TestJobsQueueWithTheirRetriesAndPriority(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		opts            river.InsertOpts
		wantQueue       string
		wantUnique      bool
		wantMaxAttempts int
		wantPriority    int
	}{
		{
			"confirmation runs first",
			jobs.ConfirmationArgs{
				OrderID:      argsOrderID,
				Confirmation: registration.ConfirmationRegistered,
			}.InsertOpts(),
			emailQueue,
			false,
			0,
			1,
		},
		{
			"draft reminder is queued once, after confirmations",
			jobs.DraftReminderArgs{OrderID: argsOrderID}.InsertOpts(),
			emailQueue,
			true,
			0,
			2,
		},
		{
			"payment reminder is queued once, after confirmations",
			jobs.PaymentReminderArgs{OrderID: argsOrderID}.InsertOpts(),
			emailQueue,
			true,
			0,
			2,
		},
		{
			"draft reminder scan runs once per interval",
			jobs.DraftReminderScanArgs{}.InsertOpts(),
			"",
			false,
			1,
			0,
		},
		{
			"payment reminder scan runs once per interval",
			jobs.PaymentReminderScanArgs{}.InsertOpts(),
			"",
			false,
			1,
			0,
		},
		{
			"expired draft cleanup runs once per interval",
			jobs.ExpiredDraftCleanupArgs{}.InsertOpts(),
			"",
			false,
			1,
			0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := tt.opts
			if got.Queue != tt.wantQueue ||
				got.UniqueOpts.ByArgs != tt.wantUnique ||
				got.MaxAttempts != tt.wantMaxAttempts ||
				got.Priority != tt.wantPriority {
				t.Errorf(
					"InsertOpts() = queue %q, unique %t, max attempts %d, "+
						"priority %d; want %q, %t, %d, %d",
					got.Queue,
					got.UniqueOpts.ByArgs,
					got.MaxAttempts,
					got.Priority,
					tt.wantQueue,
					tt.wantUnique,
					tt.wantMaxAttempts,
					tt.wantPriority,
				)
			}
		})
	}
}

func TestEmailRetryDelayDoublesFromTheBase(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		attempt int
		want    time.Duration
	}{
		{"after the first attempt", 1, 15 * time.Minute},
		{"after the second attempt", 2, 30 * time.Minute},
		{"after the third attempt", 3, time.Hour},
		{"after the fourth attempt", 4, 2 * time.Hour},
		{"after the fifth attempt", 5, 4 * time.Hour},
		{"after the sixth attempt", 6, 8 * time.Hour},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := jobs.EmailRetryDelay(15*time.Minute, tt.attempt)
			if got != tt.want {
				t.Errorf(
					"EmailRetryDelay(15m, %d) = %v, want %v",
					tt.attempt,
					got,
					tt.want,
				)
			}
		})
	}
}
