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
	"dwb-courses/internal/registration"
)

// ConfirmationArgs queues a registration's confirmation email.
type ConfirmationArgs struct {
	OrderID      uuid.UUID            `json:"orderId"`
	Confirmation api.ConfirmationKind `json:"confirmation"`
}

// Kind implements river.JobArgs.
func (ConfirmationArgs) Kind() string { return "registration_confirmation" }

// InsertOpts implements river.JobArgsWithInsertOpts.
func (ConfirmationArgs) InsertOpts() river.InsertOpts {
	return emailInsertOpts(confirmationPriority)
}

type confirmationWorker struct {
	river.WorkerDefaults[ConfirmationArgs]

	deps Deps
}

func newConfirmationWorker(deps Deps) *confirmationWorker {
	return &confirmationWorker{
		WorkerDefaults: river.WorkerDefaults[ConfirmationArgs]{},
		deps:           deps,
	}
}

// NextRetry implements river.Worker.
func (w *confirmationWorker) NextRetry(
	job *river.Job[ConfirmationArgs],
) time.Time {
	return nextEmailRetry(w.deps, job.Attempt)
}

// Work sends the confirmation; an order deleted or cancelled meanwhile needs
// none.
func (w *confirmationWorker) Work(
	ctx context.Context,
	job *river.Job[ConfirmationArgs],
) error {
	err := registration.SendConfirmation(
		ctx,
		w.deps,
		job.Args.OrderID,
		job.Args.Confirmation,
	)
	if errors.Is(err, sql.ErrNoRows) ||
		errors.Is(err, registration.ErrOrderCancelled) {
		return nil
	}

	if err != nil {
		return fmt.Errorf(
			"send %s confirmation: %w",
			job.Args.Confirmation,
			err,
		)
	}

	return nil
}
