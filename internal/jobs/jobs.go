// Package jobs runs the background work as River jobs on the app's SQLite
// database; only it and internal/migrate import River.
package jobs

import (
	"database/sql"
	"log/slog"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"dwb-courses/internal/api"
	"dwb-courses/internal/config"
	"dwb-courses/internal/mail"
)

const (
	// emailQueue runs one email job at a time, so sends are throttled.
	emailQueue = "email"
	// SQLite lets one writer in at a time; more workers would only wait.
	queueWorkers = 1
	// A periodic job runs once: its next run is the retry.
	runOnce = 1
	// River runs priority 1 first: confirmations before reminders.
	confirmationPriority = 1
	reminderPriority     = 2
)

func unixBefore(d time.Duration) int64 {
	return api.Now().Add(-d).Unix()
}

// paymentPendingBefore is the Unix time before which an online payment
// without an outcome no longer keeps the jobs away from its order.
func paymentPendingBefore(cfg *config.Config) int64 {
	return unixBefore(cfg.Registration.PaymentPendingWindow)
}

// Deps are the dependencies the workers use.
type Deps interface {
	DB() *sql.DB
	Cfg() *config.Config
	Mailer() *mail.Mailer
	// BaseLogger is the app's logger, outside any request.
	BaseLogger() *slog.Logger
}

// emailInsertOpts puts a job on the email queue; its max attempts are the
// client's, jobs.max_email_attempts.
func emailInsertOpts(priority int) river.InsertOpts {
	return river.InsertOpts{
		MaxAttempts: 0,
		Metadata:    nil,
		Pending:     false,
		Priority:    priority,
		Queue:       emailQueue,
		ScheduledAt: time.Time{},
		Tags:        nil,
		UniqueOpts: river.UniqueOpts{
			ByArgs:      false,
			ByPeriod:    0,
			ByQueue:     false,
			ByState:     nil,
			ExcludeKind: false,
		},
	}
}

// reminderInsertOpts never queues a reminder twice for the same order while
// one is waiting, running or retrying.
func reminderInsertOpts() river.InsertOpts {
	opts := emailInsertOpts(reminderPriority)
	opts.UniqueOpts.ByArgs = true
	opts.UniqueOpts.ByState = []rivertype.JobState{
		rivertype.JobStateAvailable,
		rivertype.JobStatePending,
		rivertype.JobStateRetryable,
		rivertype.JobStateRunning,
		rivertype.JobStateScheduled,
	}

	return opts
}

// emailRetryDelay is the wait after a failed attempt of an email job: base,
// doubled after each attempt.
func emailRetryDelay(base time.Duration, attempt int) time.Duration {
	return base << (attempt - 1)
}

// nextEmailRetry implements River's NextRetry for the email workers.
func nextEmailRetry(deps Deps, attempt int) time.Time {
	return api.Now().
		Add(emailRetryDelay(deps.Cfg().Jobs.EmailRetryBase, attempt))
}

func periodicInsertOpts() river.InsertOpts {
	//exhaustruct:ignore // River defaults wanted
	return river.InsertOpts{MaxAttempts: runOnce}
}
