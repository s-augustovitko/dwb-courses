package registration

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
)

const onlinePaymentNote = "Pago en línea"

type onlineCharge struct {
	id           string
	amountCents  int64
	currencyCode string
}

// orderPayment is an online charge made for an order.
type orderPayment struct {
	orderID uuid.UUID
	charge  onlineCharge
}

// paymentPending reports whether an online payment without an outcome started
// less than window ago, so it still blocks the order and the jobs skip it.
func paymentPending(at sql.NullInt64, window time.Duration) bool {
	return at.Valid && api.Now().Sub(api.FromUnix(at.Int64)) < window
}

func (s server) pendingWindow() time.Duration {
	return s.Cfg().Registration.PaymentPendingWindow
}

func onlineCurrency(code string) bool {
	return code == currencyPEN || code == currencyUSD
}

// recordOnlinePayment stores a charge and, in the same transaction, queues the
// payment email when one is due, reporting whether it did.
func (s server) recordOnlinePayment(
	ctx context.Context,
	logger *slog.Logger,
	orderID uuid.UUID,
	charge onlineCharge,
) (bool, error) {
	var notify bool

	err := api.WithSQLTx(ctx, s, logger, func(tx *sql.Tx) error {
		var err error

		notify, err = storeOnlinePayment(ctx, database.New(tx), logger,
			orderPayment{orderID: orderID, charge: charge})
		if err != nil || !notify {
			return err
		}

		err = s.Jobs().InsertConfirmationTx(ctx, tx, orderID, ConfirmationPaid)
		if err != nil {
			return fmt.Errorf("queue confirmation: %w", err)
		}

		return nil
	})
	if err != nil {
		return false, err
	}

	return notify, nil
}

func storeOnlinePayment(
	ctx context.Context,
	q *database.Queries,
	logger *slog.Logger,
	payment orderPayment,
) (bool, error) {
	orderID, charge := payment.orderID, payment.charge

	order, err := q.GetOrderById(ctx, orderID[:])
	if err != nil {
		return false, fmt.Errorf("load order: %w", err)
	}

	if charge.currencyCode != order.CurrencyCode {
		logger.Error(
			"online payment currency differs from the order; settle it by hand",
		)

		return false, errCurrencyMismatch
	}

	paymentID, err := uuid.NewV7()
	if err != nil {
		return false, fmt.Errorf("new payment id: %w", err)
	}

	inserted, err := q.CreateOnlinePaymentIfNew(
		ctx,
		database.CreateOnlinePaymentIfNewParams{
			ID:                paymentID[:],
			OrderID:           orderID[:],
			AmountCents:       charge.amountCents,
			ProviderReference: sql.NullString{String: charge.id, Valid: true},
			Note: sql.NullString{
				String: onlinePaymentNote,
				Valid:  true,
			},
		},
	)
	if err != nil {
		return false, fmt.Errorf("store online payment: %w", err)
	}

	if inserted != 1 {
		return false, nil
	}

	return settleOnlinePayment(ctx, q, logger, payment)
}

// settleOnlinePayment lifts the pending block, derives the status and reports
// whether to email; money not owed is logged for a refund in Culqi.
func settleOnlinePayment(
	ctx context.Context,
	q *database.Queries,
	logger *slog.Logger,
	payment orderPayment,
) (bool, error) {
	orderID, charge := payment.orderID, payment.charge

	if err := q.ClearPaymentPending(ctx, orderID[:]); err != nil {
		return false, fmt.Errorf("clear payment pending: %w", err)
	}

	settled, err := refreshStatus(ctx, q, orderID[:])
	if err != nil {
		return false, err
	}

	if settled.Status == statusCancelled {
		logger.Error(
			"online payment received for a cancelled registration; "+
				"refund it in Culqi",
			slog.Int64("amountCents", charge.amountCents),
		)

		return false, nil
	}

	if settled.AmountPaidCents > settled.TotalAmountCents {
		logger.Error(
			"online payment exceeds order total; "+
				"refund the difference in Culqi",
			slog.Int64("amountPaidCents", settled.AmountPaidCents),
			slog.Int64("totalAmountCents", settled.TotalAmountCents),
		)
	}

	return true, nil
}
