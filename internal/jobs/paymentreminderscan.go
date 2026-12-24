package jobs

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"dwb-courses/internal/database"
)

// PaymentReminderScanArgs queues a scan for orders that need a reminder.
type PaymentReminderScanArgs struct{}

// Kind implements river.JobArgs.
func (PaymentReminderScanArgs) Kind() string { return "payment_reminder_scan" }

// InsertOpts implements river.JobArgsWithInsertOpts.
func (PaymentReminderScanArgs) InsertOpts() river.InsertOpts {
	return periodicInsertOpts()
}

type paymentReminderScanWorker struct {
	river.WorkerDefaults[PaymentReminderScanArgs]

	deps   Deps
	client *Client
}

func newPaymentReminderScanWorker(
	deps Deps,
	client *Client,
) *paymentReminderScanWorker {
	return &paymentReminderScanWorker{
		WorkerDefaults: river.WorkerDefaults[PaymentReminderScanArgs]{},
		deps:           deps,
		client:         client,
	}
}

// Work queues one payment reminder per order that needs it.
func (w *paymentReminderScanWorker) Work(
	ctx context.Context,
	_ *river.Job[PaymentReminderScanArgs],
) error {
	cfg := w.deps.Cfg().Jobs

	orderIDs, err := database.New(w.deps.DB()).ListOrdersNeedingReminder(
		ctx,
		database.ListOrdersNeedingReminderParams{
			PaymentPendingBefore: paymentPendingBefore(w.deps.Cfg()),
			MaxEmailAttempts:     int64(cfg.MaxEmailAttempts),
			RemindedBefore:       unixBefore(cfg.ReminderInterval),
			MaxReminders:         int64(cfg.MaxReminders),
			MaxFetch:             int64(cfg.MaxFetch),
		},
	)
	if err != nil {
		return fmt.Errorf("list orders needing reminder: %w", err)
	}

	return w.client.insertPerOrder(
		ctx,
		orderIDs,
		func(orderID uuid.UUID) river.JobArgs {
			return PaymentReminderArgs{OrderID: orderID}
		},
	)
}
