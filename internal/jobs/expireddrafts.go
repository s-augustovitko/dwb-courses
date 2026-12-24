package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/riverqueue/river"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
)

// ExpiredDraftCleanupArgs queues the deletion of expired drafts.
type ExpiredDraftCleanupArgs struct{}

// Kind implements river.JobArgs.
func (ExpiredDraftCleanupArgs) Kind() string { return "expired_draft_cleanup" }

// InsertOpts implements river.JobArgsWithInsertOpts.
func (ExpiredDraftCleanupArgs) InsertOpts() river.InsertOpts {
	return periodicInsertOpts()
}

type expiredDraftCleanupWorker struct {
	river.WorkerDefaults[ExpiredDraftCleanupArgs]

	deps Deps
}

func newExpiredDraftCleanupWorker(deps Deps) *expiredDraftCleanupWorker {
	return &expiredDraftCleanupWorker{
		WorkerDefaults: river.WorkerDefaults[ExpiredDraftCleanupArgs]{},
		deps:           deps,
	}
}

// Work deletes one batch of expired drafts; a draft that fails is retried
// by the next run, after the others are deleted.
func (w *expiredDraftCleanupWorker) Work(
	ctx context.Context,
	_ *river.Job[ExpiredDraftCleanupArgs],
) error {
	cfg := w.deps.Cfg().Jobs

	drafts, err := database.New(w.deps.DB()).ListExpiredDrafts(
		ctx,
		database.ListExpiredDraftsParams{
			EmailedBefore:        unixBefore(cfg.DraftIdle),
			MaxEmailAttempts:     int64(cfg.MaxEmailAttempts),
			GivenUpBefore:        unixBefore(cfg.GivenUpDraftIdle),
			PaymentPendingBefore: paymentPendingBefore(w.deps.Cfg()),
			IdleBefore:           unixBefore(cfg.DraftIdle),
			MaxFetch:             int64(cfg.MaxFetch),
		},
	)
	if err != nil {
		return fmt.Errorf("list expired drafts: %w", err)
	}

	var errs []error

	for _, draft := range drafts {
		if err := w.deleteDraft(ctx, draft); err != nil {
			errs = append(errs, fmt.Errorf(
				"delete draft %s: %w",
				api.UUIDString(draft.ID),
				err,
			))
		}
	}

	return errors.Join(errs...)
}

func (w *expiredDraftCleanupWorker) deleteDraft(
	ctx context.Context,
	draft database.ListExpiredDraftsRow,
) error {
	var deleted int64

	err := api.WithTx(
		ctx,
		w.deps,
		w.deps.BaseLogger(),
		func(q *database.Queries) error {
			var err error

			deleted, err = q.DeleteDraftOrder(
				ctx,
				database.DeleteDraftOrderParams{
					ID:                   draft.ID,
					PaymentPendingBefore: paymentPendingBefore(w.deps.Cfg()),
					IdleBefore: unixBefore(
						w.deps.Cfg().Jobs.DraftIdle,
					),
				},
			)
			if err != nil {
				return fmt.Errorf("delete draft order: %w", err)
			}

			if deleted == 0 {
				return nil
			}

			if err := q.DeleteSubmission(ctx, draft.SubmissionID); err != nil {
				return fmt.Errorf("delete draft submission: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return err
	}

	if deleted > 0 && draft.PaymentPendingAt.Valid {
		w.deps.BaseLogger().Error(
			"deleted a draft whose online payment never got an "+
				"outcome; check Culqi for a charge on this order",
			slog.String("order", api.UUIDString(draft.ID)),
		)
	}

	return nil
}
