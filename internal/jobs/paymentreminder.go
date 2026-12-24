package jobs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
	"dwb-courses/internal/mail"
	"dwb-courses/internal/registration"
)

// PaymentReminderArgs queues the reminder to pay an owing registration.
type PaymentReminderArgs struct {
	OrderID uuid.UUID `json:"orderId"`
}

// Kind implements river.JobArgs.
func (PaymentReminderArgs) Kind() string { return "payment_reminder" }

// InsertOpts implements river.JobArgsWithInsertOpts.
func (PaymentReminderArgs) InsertOpts() river.InsertOpts {
	return reminderInsertOpts()
}

type paymentReminderWorker struct {
	river.WorkerDefaults[PaymentReminderArgs]

	deps Deps
}

func newPaymentReminderWorker(deps Deps) *paymentReminderWorker {
	return &paymentReminderWorker{
		WorkerDefaults: river.WorkerDefaults[PaymentReminderArgs]{},
		deps:           deps,
	}
}

// NextRetry implements river.Worker.
func (w *paymentReminderWorker) NextRetry(
	job *river.Job[PaymentReminderArgs],
) time.Time {
	return nextEmailRetry(w.deps, job.Attempt)
}

// Work emails the reminder unless the order no longer needs it. A staff-made
// order gets its public page here, so the registrant can pay online.
func (w *paymentReminderWorker) Work(
	ctx context.Context,
	job *river.Job[PaymentReminderArgs],
) error {
	orderID := job.Args.OrderID
	q := database.New(w.deps.DB())

	order, err := q.GetOrderNeedingReminder(
		ctx,
		database.GetOrderNeedingReminderParams{
			ID:                   orderID[:],
			PaymentPendingBefore: paymentPendingBefore(w.deps.Cfg()),
			RemindedBefore: unixBefore(
				w.deps.Cfg().Jobs.ReminderInterval,
			),
			MaxReminders: int64(w.deps.Cfg().Jobs.MaxReminders),
		},
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("load order needing reminder: %w", err)
	}

	token, err := registration.IssueToken(
		ctx,
		q,
		w.deps.Cfg().Registration.TokenKey,
		orderID[:],
	)
	if err != nil {
		return fmt.Errorf("issue registrant token: %w", err)
	}

	marked, err := q.MarkReminderSent(ctx, database.MarkReminderSentParams{
		ID:                   orderID[:],
		PaymentPendingBefore: paymentPendingBefore(w.deps.Cfg()),
		MaxReminders:         int64(w.deps.Cfg().Jobs.MaxReminders),
		MaxEmailAttempts:     int64(w.deps.Cfg().Jobs.MaxEmailAttempts),
		RemindedBefore:       unixBefore(w.deps.Cfg().Jobs.ReminderInterval),
	})
	if err != nil {
		return fmt.Errorf("mark payment reminder sent: %w", err)
	}

	if marked == 0 {
		return nil
	}

	err = w.deps.Mailer().SendEmail(ctx, paymentReminderContent(
		order,
		registration.RegistrantURL(w.deps.Cfg(), token),
	))
	if err != nil {
		return w.sendFailed(ctx, job, order.LastReminderAt,
			fmt.Errorf("send payment reminder: %w", err))
	}

	return nil
}

// sendFailed restores the reminder's count and previous last_reminder_at so a
// retry can send it, and gives the email up after the last attempt.
func (w *paymentReminderWorker) sendFailed(
	ctx context.Context,
	job *river.Job[PaymentReminderArgs],
	previous sql.NullInt64,
	sendErr error,
) error {
	orderID := job.Args.OrderID

	// The send may have used up the job's time; the update still runs.
	undoCtx, cancel := w.deps.Cfg().MdCtx(context.WithoutCancel(ctx))
	defer cancel()

	err := database.New(w.deps.DB()).UndoReminderSent(
		undoCtx,
		database.UndoReminderSentParams{
			PreviousReminderAt: previous,
			ID:                 orderID[:],
		},
	)
	if err != nil {
		return errors.Join(
			sendErr,
			fmt.Errorf("undo payment reminder: %w", err),
		)
	}

	if lastAttempt(job.JobRow) {
		return giveUpEmail(ctx, w.deps, orderID, sendErr)
	}

	return sendErr
}

func paymentReminderContent(
	order database.GetOrderNeedingReminderRow,
	link string,
) mail.Content {
	balance := api.FormatCents(order.BalanceCents, order.CurrencyCode)

	return mail.Content{
		To:      order.Email,
		Subject: "Recordatorio de pago",
		Name:    order.FirstName,
		Intros: []string{
			"Tu inscripción tiene un saldo pendiente de " + balance + ".",
			"Ignora este correo si ya realizaste el pago.",
		},
		Details:    nil,
		ActionText: "Ver mi inscripción",
		Link:       link,
		Table:      nil,
		QRPNG:      nil,
	}
}
