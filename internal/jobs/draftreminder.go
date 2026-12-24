package jobs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"dwb-courses/internal/database"
	"dwb-courses/internal/mail"
	"dwb-courses/internal/registration"
)

// DraftReminderArgs queues the reminder to finish an idle draft.
type DraftReminderArgs struct {
	OrderID uuid.UUID `json:"orderId"`
}

// Kind implements river.JobArgs.
func (DraftReminderArgs) Kind() string { return "draft_reminder" }

// InsertOpts implements river.JobArgsWithInsertOpts.
func (DraftReminderArgs) InsertOpts() river.InsertOpts {
	return reminderInsertOpts()
}

type draftReminderWorker struct {
	river.WorkerDefaults[DraftReminderArgs]

	deps Deps
}

func newDraftReminderWorker(deps Deps) *draftReminderWorker {
	return &draftReminderWorker{
		WorkerDefaults: river.WorkerDefaults[DraftReminderArgs]{},
		deps:           deps,
	}
}

// NextRetry implements river.Worker.
func (w *draftReminderWorker) NextRetry(
	job *river.Job[DraftReminderArgs],
) time.Time {
	return nextEmailRetry(w.deps, job.Attempt)
}

// Work emails the reminder unless the draft no longer needs it.
func (w *draftReminderWorker) Work(
	ctx context.Context,
	job *river.Job[DraftReminderArgs],
) error {
	orderID := job.Args.OrderID
	q := database.New(w.deps.DB())

	draft, err := q.GetDraftNeedingEmail(
		ctx,
		database.GetDraftNeedingEmailParams{
			ID:                   orderID[:],
			PaymentPendingBefore: paymentPendingBefore(w.deps.Cfg()),
			IdleBefore:           unixBefore(w.deps.Cfg().Jobs.DraftIdle),
		},
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("load draft: %w", err)
	}

	token, err := registration.CurrentToken(
		ctx,
		q,
		w.deps.Cfg().Registration.TokenKey,
		orderID[:],
	)
	if err != nil {
		return fmt.Errorf("load registrant token: %w", err)
	}

	// Without a public page there is nothing to link to.
	if token == "" {
		return nil
	}

	if marked, err := w.markSent(ctx, q, orderID); err != nil || !marked {
		return err
	}

	err = w.deps.Mailer().SendEmail(ctx, draftReminderContent(
		draft,
		registration.RegistrantURL(w.deps.Cfg(), token),
		w.deps.Cfg().Jobs.DraftIdle,
	))
	if err != nil {
		return w.sendFailed(
			ctx,
			job,
			fmt.Errorf("send draft reminder: %w", err),
		)
	}

	return nil
}

// markSent marks the draft emailed, unless it no longer needs the email.
func (w *draftReminderWorker) markSent(
	ctx context.Context,
	q *database.Queries,
	orderID uuid.UUID,
) (bool, error) {
	marked, err := q.MarkDraftEmailSent(ctx, database.MarkDraftEmailSentParams{
		ID:                   orderID[:],
		MaxEmailAttempts:     int64(w.deps.Cfg().Jobs.MaxEmailAttempts),
		PaymentPendingBefore: paymentPendingBefore(w.deps.Cfg()),
		IdleBefore:           unixBefore(w.deps.Cfg().Jobs.DraftIdle),
	})
	if err != nil {
		return false, fmt.Errorf("mark draft reminder sent: %w", err)
	}

	return marked == 1, nil
}

// sendFailed unmarks the draft so a retry can email it, and gives the email up
// after the last attempt.
func (w *draftReminderWorker) sendFailed(
	ctx context.Context,
	job *river.Job[DraftReminderArgs],
	sendErr error,
) error {
	orderID := job.Args.OrderID

	// The send may have used up the job's time; the update still runs.
	undoCtx, cancel := w.deps.Cfg().MdCtx(context.WithoutCancel(ctx))
	defer cancel()

	err := database.New(w.deps.DB()).UndoDraftEmailSent(undoCtx, orderID[:])
	if err != nil {
		return errors.Join(sendErr, fmt.Errorf("undo draft reminder: %w", err))
	}

	if lastAttempt(job.JobRow) {
		return giveUpEmail(ctx, w.deps, orderID, sendErr)
	}

	return sendErr
}

func draftReminderContent(
	draft database.GetDraftNeedingEmailRow,
	link string,
	expiresIn time.Duration,
) mail.Content {
	return mail.Content{
		To:      draft.Email,
		Subject: "Termina tu inscripción",
		Name:    draft.FirstName,
		Intros: []string{
			"Empezaste una inscripción y aún no la has terminado.",
			"Tu enlace vence en " + hoursText(expiresIn) + " más. " +
				"Ignora este correo si ya terminaste tu inscripción.",
		},
		Details:    nil,
		ActionText: "Continuar mi inscripción",
		Link:       link,
		Table:      nil,
		QRPNG:      nil,
	}
}

// hoursText writes d in whole hours, in Spanish.
func hoursText(d time.Duration) string {
	hours := int(d.Hours())
	if hours == 1 {
		return "1 hora"
	}

	return strconv.Itoa(hours) + " horas"
}
