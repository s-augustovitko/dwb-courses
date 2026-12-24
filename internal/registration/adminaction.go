package registration

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
)

// orderChange is one staff change applied to an order inside a transaction,
// which it gets itself so it can also queue a job in it.
type orderChange func(ctx context.Context, tx *sql.Tx, order database.GetOrderByIdRow) error

type orderGuard func(order database.GetOrderByIdRow) error

// orderEdit is a staff change and the guard the order must pass first.
type orderEdit struct {
	orderID uuid.UUID
	guard   orderGuard
	change  orderChange
}

// changeOrder runs a staff change on an order that passes the edit's guard
// and returns the refreshed staff view.
func (s server) changeOrder(
	ctx context.Context,
	logger *slog.Logger,
	edit orderEdit,
) (staffResponse, error) {
	defer s.locks.Lock(edit.orderID.String())()

	var view staffResponse

	err := api.WithSQLTx(ctx, s, logger, func(tx *sql.Tx) error {
		q := database.New(tx)

		order, err := q.GetOrderById(ctx, edit.orderID[:])
		if err != nil {
			return fmt.Errorf("load order %s: %w", edit.orderID, err)
		}

		if err := edit.guard(order); err != nil {
			return err
		}

		if err := edit.change(ctx, tx, order); err != nil {
			return err
		}

		view, err = s.staffView(ctx, q, order.ID)

		return err
	})
	if err != nil {
		return staffResponse{}, err
	}

	if view.BalanceCents < 0 && view.Status != statusCancelled {
		logger.Warn(
			"payments exceed the order total; refund the difference",
			slog.String("order", edit.orderID.String()),
			slog.Int64("balanceCents", view.BalanceCents),
		)
	}

	return view, nil
}
