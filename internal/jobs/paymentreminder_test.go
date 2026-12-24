package jobs_test

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"

	"dwb-courses/internal/api"
	"dwb-courses/internal/jobs"
)

func TestPaymentReminderEmailsAnOwingOrder(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		publicPage bool
	}{
		{"registration with a public page", true},
		{"registration made by staff gets a page", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			deps, sender := newDeps(t, nil)
			orderID, _ := insertOrder(t, deps, order{
				status:        statusPending,
				publicPage:    tt.publicPage,
				idle:          15 * day,
				draftEmailed:  never,
				lastReminder:  never,
				emailFailures: 1,
				donationCents: 5050,
			})

			start := api.Now().Unix()

			err := jobs.WorkPaymentReminder(
				t.Context(),
				deps,
				jobs.PaymentReminderArgs{OrderID: orderID},
			)
			if err != nil {
				t.Fatalf("WorkPaymentReminder() error = %v", err)
			}

			window := [2]int64{start, api.Now().Unix()}
			sent := sender.Messages()

			if len(sent) != 1 || sent[0].To != testEmail ||
				sent[0].Subject != "Recordatorio de pago" ||
				!strings.Contains(sent[0].HTML, "50.50 PEN") {
				t.Fatalf("sent = %+v, want one reminder of 50.50 PEN", sent)
			}

			got := loadOrder(t, deps, orderID)
			assertStampedDuring(
				t,
				"last_reminder_at",
				got.LastReminderAt,
				window,
			)

			if got.ReminderCount != 1 || got.EmailFailures != 0 {
				t.Errorf(
					"reminder_count = %d, email_failures = %d; want 1, 0",
					got.ReminderCount,
					got.EmailFailures,
				)
			}

			assertLinkOpensOrder(t, sent[0].HTML, got.AccessTokenHash.String)
		})
	}
}

// assertLinkOpensOrder checks that the token in the email's registration link
// hashes to the order's stored hash.
func assertLinkOpensOrder(t *testing.T, html, storedHash string) {
	t.Helper()

	match := linkToken.FindStringSubmatch(html)
	if match == nil {
		t.Fatalf("email has no registration link: %s", html)
	}

	sum := sha256.Sum256([]byte(match[1]))
	if got := hex.EncodeToString(sum[:]); got != storedHash {
		t.Errorf("link token hash = %s, want the order's %s", got, storedHash)
	}
}

func TestPaymentReminderSkipsAnOrderThatNoLongerNeedsIt(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		order order
	}{
		{"reminded a week ago", order{
			status:        statusPending,
			publicPage:    true,
			idle:          30 * day,
			draftEmailed:  never,
			lastReminder:  ago(7 * day),
			emailFailures: 0,
			donationCents: 5050,
		}},
		{"submitted a week ago", order{
			status:        statusPending,
			publicPage:    true,
			idle:          7 * day,
			draftEmailed:  never,
			lastReminder:  never,
			emailFailures: 0,
			donationCents: 5050,
		}},
		{"nothing owed", order{
			status:        statusPaid,
			publicPage:    true,
			idle:          30 * day,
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

			err := jobs.WorkPaymentReminder(
				t.Context(),
				deps,
				jobs.PaymentReminderArgs{OrderID: orderID},
			)
			if err != nil || len(sender.Messages()) != 0 {
				t.Errorf(
					"WorkPaymentReminder() = %v, sent %d; want nil, none",
					err,
					len(sender.Messages()),
				)
			}
		})
	}
}

func TestPaymentReminderGivesUpOnlyWhenTheLastAttemptFails(t *testing.T) {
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
				status:        statusPending,
				publicPage:    true,
				idle:          15 * day,
				draftEmailed:  never,
				lastReminder:  never,
				emailFailures: 0,
				donationCents: 5050,
			})

			err := jobs.WorkPaymentReminderAttempt(
				t.Context(),
				deps,
				jobs.PaymentReminderArgs{OrderID: orderID},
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
			if got.ReminderCount != 0 || got.LastReminderAt.Valid ||
				got.EmailFailures != tt.wantFailures {
				t.Errorf(
					"attempt %d: reminder_count = %d, last_reminder_at = %v, "+
						"email_failures = %d; want 0, unset, %d",
					tt.attempt,
					got.ReminderCount,
					got.LastReminderAt,
					got.EmailFailures,
					tt.wantFailures,
				)
			}
		})
	}
}

func TestPaymentReminderStopsAtTheConfiguredMaximum(t *testing.T) {
	t.Parallel()

	const maxReminders = 2

	tests := []struct {
		name          string
		reminderCount int
		wantSent      int
	}{
		{"one below the maximum", maxReminders - 1, 1},
		{"at the maximum", maxReminders, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			deps, sender := newDeps(t, nil)
			deps.Cfg().Jobs.MaxReminders = maxReminders
			orderID, _ := insertOrder(t, deps, order{
				status:        statusPending,
				publicPage:    true,
				idle:          30 * day,
				draftEmailed:  never,
				lastReminder:  never,
				emailFailures: 0,
				donationCents: 5050,
			})

			if _, err := deps.DB().ExecContext(
				t.Context(),
				"UPDATE orders SET reminder_count = ? WHERE id = ?",
				tt.reminderCount, orderID[:],
			); err != nil {
				t.Fatalf("set reminder_count: %v", err)
			}

			err := jobs.WorkPaymentReminder(
				t.Context(),
				deps,
				jobs.PaymentReminderArgs{OrderID: orderID},
			)
			if err != nil {
				t.Fatalf("WorkPaymentReminder() error = %v", err)
			}

			if got := len(sender.Messages()); got != tt.wantSent {
				t.Errorf("reminder_count %d of %d: sent %d, want %d",
					tt.reminderCount, maxReminders, got, tt.wantSent)
			}
		})
	}
}

func TestPaymentReminderOverlappingJobsSendOneEmail(t *testing.T) {
	t.Parallel()

	deps, sender := newDeps(t, nil)
	orderID, _ := insertOrder(t, deps, order{
		status:        statusPending,
		publicPage:    true,
		idle:          15 * day,
		draftEmailed:  never,
		lastReminder:  never,
		emailFailures: 0,
		donationCents: 5050,
	})
	args := jobs.PaymentReminderArgs{OrderID: orderID}

	var overlapErr error

	sender.BeforeNextSend(func() {
		overlapErr = jobs.WorkPaymentReminder(t.Context(), deps, args)
	})

	err := jobs.WorkPaymentReminder(t.Context(), deps, args)
	if err != nil || overlapErr != nil {
		t.Fatalf("WorkPaymentReminder() = %v, overlapping = %v; want nil, nil",
			err, overlapErr)
	}

	got := loadOrder(t, deps, orderID)
	if sent := len(sender.Messages()); sent != 1 || got.ReminderCount != 1 {
		t.Errorf("two overlapping jobs sent %d emails, reminder_count = %d; "+
			"want 1, 1", sent, got.ReminderCount)
	}
}
