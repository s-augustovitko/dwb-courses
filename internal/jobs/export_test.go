package jobs

import (
	"context"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

func WorkConfirmation(
	ctx context.Context,
	deps Deps,
	args ConfirmationArgs,
) error {
	return newConfirmationWorker(deps).Work(ctx, newJob(args))
}

var EmailRetryDelay = emailRetryDelay

func WorkDraftReminder(
	ctx context.Context,
	deps Deps,
	args DraftReminderArgs,
) error {
	return WorkDraftReminderAttempt(ctx, deps, args, 1)
}

func WorkDraftReminderAttempt(
	ctx context.Context,
	deps Deps,
	args DraftReminderArgs,
	attempt int,
) error {
	return newDraftReminderWorker(deps).
		Work(ctx, newEmailJob(deps, args, attempt))
}

func WorkPaymentReminder(
	ctx context.Context,
	deps Deps,
	args PaymentReminderArgs,
) error {
	return WorkPaymentReminderAttempt(ctx, deps, args, 1)
}

func WorkPaymentReminderAttempt(
	ctx context.Context,
	deps Deps,
	args PaymentReminderArgs,
	attempt int,
) error {
	return newPaymentReminderWorker(deps).
		Work(ctx, newEmailJob(deps, args, attempt))
}

func WorkDraftReminderScan(
	ctx context.Context,
	deps Deps,
	client *Client,
) error {
	return newDraftReminderScanWorker(deps, client).
		Work(ctx, newJob(DraftReminderScanArgs{}))
}

func WorkPaymentReminderScan(
	ctx context.Context,
	deps Deps,
	client *Client,
) error {
	return newPaymentReminderScanWorker(deps, client).
		Work(ctx, newJob(PaymentReminderScanArgs{}))
}

func WorkExpiredDraftCleanup(ctx context.Context, deps Deps) error {
	return newExpiredDraftCleanupWorker(deps).
		Work(ctx, newJob(ExpiredDraftCleanupArgs{}))
}

func newJob[A river.JobArgs](args A) *river.Job[A] {
	return &river.Job[A]{JobRow: nil, Args: args}
}

// newEmailJob is an email job row at attempt, with the configured max attempts.
func newEmailJob[A river.JobArgs](
	deps Deps,
	args A,
	attempt int,
) *river.Job[A] {
	//exhaustruct:ignore // large external struct; a test row needs few fields
	row := &rivertype.JobRow{
		Attempt:     attempt,
		MaxAttempts: deps.Cfg().Jobs.MaxEmailAttempts,
	}

	return &river.Job[A]{JobRow: row, Args: args}
}

var RiverLogger = riverLogger
