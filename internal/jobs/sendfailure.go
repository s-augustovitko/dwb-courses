package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/riverqueue/river/rivertype"

	"dwb-courses/internal/database"
)

// lastAttempt reports whether River retries job no more after it fails.
func lastAttempt(job *rivertype.JobRow) bool {
	return job.Attempt >= job.MaxAttempts
}

// giveUpEmail marks the order's email given up after the reminder's last
// attempt failed with sendErr, so the scans stop picking it; returns sendErr.
func giveUpEmail(
	ctx context.Context,
	deps Deps,
	orderID uuid.UUID,
	sendErr error,
) error {
	// The send may have used up the job's time; the update still runs.
	updateCtx, cancel := deps.Cfg().MdCtx(context.WithoutCancel(ctx))
	defer cancel()

	err := database.New(deps.DB()).GiveUpEmail(
		updateCtx,
		database.GiveUpEmailParams{
			MaxEmailAttempts: int64(deps.Cfg().Jobs.MaxEmailAttempts),
			ID:               orderID[:],
		},
	)
	if err != nil {
		return errors.Join(sendErr, fmt.Errorf("give up email: %w", err))
	}

	deps.BaseLogger().Error(
		"gave up emailing this order; "+
			"check the email provider and the registrant's email",
		slog.String("order", orderID.String()),
	)

	return sendErr
}
