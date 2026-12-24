package jobs_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/jobs"
)

func TestDraftReminderEmailsAnIdleDraftOnce(t *testing.T) {
	t.Parallel()

	deps, sender := newDeps(t, nil)
	orderID, token := insertOrder(t, deps, order{
		status:        statusDraft,
		publicPage:    true,
		idle:          2 * day,
		draftEmailed:  never,
		lastReminder:  never,
		emailFailures: 2,
		donationCents: 0,
	})

	start := api.Now().Unix()

	err := jobs.WorkDraftReminder(
		t.Context(),
		deps,
		jobs.DraftReminderArgs{OrderID: orderID},
	)
	if err != nil {
		t.Fatalf("WorkDraftReminder() error = %v", err)
	}

	window := [2]int64{start, api.Now().Unix()}
	sent := sender.Messages()
	wantLink := testLink + "/registrations/" + token

	if len(sent) != 1 || sent[0].To != testEmail ||
		sent[0].Subject != "Termina tu inscripción" ||
		!strings.Contains(sent[0].HTML, wantLink) {
		t.Fatalf("sent = %+v, want one reminder to %s linking %s",
			sent, testEmail, wantLink)
	}

	got := loadOrder(t, deps, orderID)
	assertStampedDuring(t, "draft_email_sent_at", got.DraftEmailSentAt, window)

	if got.EmailFailures != 0 {
		t.Errorf("email_failures = %d, want 0", got.EmailFailures)
	}
}

func TestDraftReminderSaysWhenTheLinkExpires(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		draftIdle time.Duration
		want      string
	}{
		{"one day", 24 * time.Hour, "vence en 24 horas más"},
		{"two days", 48 * time.Hour, "vence en 48 horas más"},
		{"one hour", time.Hour, "vence en 1 hora más"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			deps, sender := newDeps(t, nil)
			deps.Cfg().Jobs.DraftIdle = tt.draftIdle
			orderID, _ := insertOrder(t, deps, order{
				status:        statusDraft,
				publicPage:    true,
				idle:          3 * day,
				draftEmailed:  never,
				lastReminder:  never,
				emailFailures: 0,
				donationCents: 0,
			})

			err := jobs.WorkDraftReminder(
				t.Context(),
				deps,
				jobs.DraftReminderArgs{OrderID: orderID},
			)
			if err != nil {
				t.Fatalf("WorkDraftReminder() error = %v", err)
			}

			sent := sender.Messages()
			if len(sent) != 1 || !strings.Contains(sent[0].HTML, tt.want) {
				t.Errorf("draft idle %s: sent = %+v, want one email with %q",
					tt.draftIdle, sent, tt.want)
			}
		})
	}
}

func TestDraftReminderSkipsADraftThatNoLongerNeedsIt(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		order order
	}{
		{"already emailed", order{
			status:        statusDraft,
			publicPage:    true,
			idle:          2 * day,
			draftEmailed:  ago(day),
			lastReminder:  never,
			emailFailures: 0,
			donationCents: 0,
		}},
		{"active in the last day", order{
			status:        statusDraft,
			publicPage:    true,
			idle:          day - 60,
			draftEmailed:  never,
			lastReminder:  never,
			emailFailures: 0,
			donationCents: 0,
		}},
		{"submitted", order{
			status:        statusPending,
			publicPage:    true,
			idle:          2 * day,
			draftEmailed:  never,
			lastReminder:  never,
			emailFailures: 0,
			donationCents: 0,
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			deps, sender := newDeps(t, nil)
			orderID, _ := insertOrder(t, deps, tt.order)

			err := jobs.WorkDraftReminder(
				t.Context(),
				deps,
				jobs.DraftReminderArgs{OrderID: orderID},
			)
			if err != nil || len(sender.Messages()) != 0 {
				t.Errorf(
					"WorkDraftReminder() = %v, sent %d; want nil, none",
					err,
					len(sender.Messages()),
				)
			}
		})
	}
}

func TestDraftReminderSkipsADeletedDraft(t *testing.T) {
	t.Parallel()

	deps, sender := newDeps(t, nil)

	err := jobs.WorkDraftReminder(
		t.Context(),
		deps,
		jobs.DraftReminderArgs{OrderID: uuid.Must(uuid.NewV7())},
	)
	if err != nil || len(sender.Messages()) != 0 {
		t.Errorf("WorkDraftReminder(deleted) = %v, sent %d; want nil, none",
			err, len(sender.Messages()))
	}
}

func TestDraftReminderGivesUpOnlyWhenTheLastAttemptFails(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		attempt      int
		wantFailures int64
	}{
		{"first attempt is retried", 1, 0},
		{"one before the last is retried", maxTestAttempts - 1, 0},
		{"last attempt gives up", maxTestAttempts, maxTestAttempts},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			deps, _ := newDeps(t, errProvider)
			orderID, _ := insertOrder(t, deps, order{
				status:        statusDraft,
				publicPage:    true,
				idle:          2 * day,
				draftEmailed:  never,
				lastReminder:  never,
				emailFailures: 0,
				donationCents: 0,
			})

			err := jobs.WorkDraftReminderAttempt(
				t.Context(),
				deps,
				jobs.DraftReminderArgs{OrderID: orderID},
				tt.attempt,
			)
			if !errors.Is(err, errProvider) {
				t.Fatalf(
					"attempt %d error = %v, want %v",
					tt.attempt,
					err,
					errProvider,
				)
			}

			got := loadOrder(t, deps, orderID)
			if got.DraftEmailSentAt.Valid ||
				got.EmailFailures != tt.wantFailures {
				t.Errorf(
					"attempt %d: draft_email_sent_at = %v, email_failures = %d; "+
						"want unset, %d",
					tt.attempt,
					got.DraftEmailSentAt,
					got.EmailFailures,
					tt.wantFailures,
				)
			}
		})
	}
}

func TestDraftReminderOverlappingJobsSendOneEmail(t *testing.T) {
	t.Parallel()

	deps, sender := newDeps(t, nil)
	orderID, _ := insertOrder(t, deps, order{
		status:        statusDraft,
		publicPage:    true,
		idle:          2 * day,
		draftEmailed:  never,
		lastReminder:  never,
		emailFailures: 0,
		donationCents: 0,
	})
	args := jobs.DraftReminderArgs{OrderID: orderID}

	var overlapErr error

	sender.BeforeNextSend(func() {
		overlapErr = jobs.WorkDraftReminder(t.Context(), deps, args)
	})

	err := jobs.WorkDraftReminder(t.Context(), deps, args)
	if err != nil || overlapErr != nil {
		t.Fatalf("WorkDraftReminder() = %v, overlapping = %v; want nil, nil",
			err, overlapErr)
	}

	if sent := len(sender.Messages()); sent != 1 {
		t.Errorf("two overlapping jobs sent %d emails, want 1", sent)
	}
}
