package jobs

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"dwb-courses/internal/database"
)

// DraftReminderScanArgs queues a scan for drafts that need a reminder.
type DraftReminderScanArgs struct{}

// Kind implements river.JobArgs.
func (DraftReminderScanArgs) Kind() string { return "draft_reminder_scan" }

// InsertOpts implements river.JobArgsWithInsertOpts.
func (DraftReminderScanArgs) InsertOpts() river.InsertOpts {
	return periodicInsertOpts()
}

type draftReminderScanWorker struct {
	river.WorkerDefaults[DraftReminderScanArgs]

	deps   Deps
	client *Client
}

func newDraftReminderScanWorker(
	deps Deps,
	client *Client,
) *draftReminderScanWorker {
	return &draftReminderScanWorker{
		WorkerDefaults: river.WorkerDefaults[DraftReminderScanArgs]{},
		deps:           deps,
		client:         client,
	}
}

// Work queues one draft reminder per draft that needs it.
func (w *draftReminderScanWorker) Work(
	ctx context.Context,
	_ *river.Job[DraftReminderScanArgs],
) error {
	cfg := w.deps.Cfg().Jobs

	orderIDs, err := database.New(w.deps.DB()).ListDraftsNeedingEmail(
		ctx,
		database.ListDraftsNeedingEmailParams{
			MaxEmailAttempts:     int64(cfg.MaxEmailAttempts),
			PaymentPendingBefore: paymentPendingBefore(w.deps.Cfg()),
			IdleBefore:           unixBefore(cfg.DraftIdle),
			MaxFetch:             int64(cfg.MaxFetch),
		},
	)
	if err != nil {
		return fmt.Errorf("list drafts needing email: %w", err)
	}

	return w.client.insertPerOrder(
		ctx,
		orderIDs,
		func(orderID uuid.UUID) river.JobArgs {
			return DraftReminderArgs{OrderID: orderID}
		},
	)
}
