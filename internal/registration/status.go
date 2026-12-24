package registration

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	"dwb-courses/internal/database"
)

// deriveStatus maps the totals to a status (not CANCELLED or DRAFT). A refunded
// order still owing is PARTIALLY_REFUNDED, which pay and reminders skip.
func deriveStatus(
	totalCents, paidCents int64,
	hasPayments, hasRefunds bool,
) string {
	switch {
	case hasPayments && paidCents <= 0:
		return statusRefunded
	case totalCents <= 0:
		return statusPaid
	case paidCents <= 0:
		return statusPending
	case paidCents < totalCents && hasRefunds:
		return statusPartiallyRefunded
	case paidCents < totalCents:
		return statusPartiallyPaid
	default:
		return statusPaid
	}
}

func (s server) requireDraft(status string, pendingAt sql.NullInt64) error {
	if status != statusDraft || paymentPending(pendingAt, s.pendingWindow()) {
		return ErrNotDraft
	}

	return nil
}

func (s server) requireEditable(order database.GetOrderByIdRow) error {
	if order.Status == statusCancelled {
		return ErrNotEditable
	}

	return s.requireRefundable(order)
}

func (s server) requireRefundable(order database.GetOrderByIdRow) error {
	if order.Status == statusDraft ||
		paymentPending(order.PaymentPendingAt, s.pendingWindow()) {
		return ErrNotEditable
	}

	return nil
}

// refreshStatus stores the status from the current items and payments;
// cancelled orders keep theirs.
func refreshStatus(
	ctx context.Context, q *database.Queries, orderID []byte,
) (database.GetOrderByIdRow, error) {
	order, err := q.GetOrderById(ctx, orderID)
	if err != nil {
		return database.GetOrderByIdRow{}, fmt.Errorf("load order: %w", err)
	}

	if order.Status == statusCancelled {
		return order, nil
	}

	payments, err := q.ListPaymentsByOrder(ctx, orderID)
	if err != nil {
		return database.GetOrderByIdRow{}, fmt.Errorf("list payments: %w", err)
	}

	hasRefunds := slices.ContainsFunc(
		payments,
		func(p database.Payment) bool { return p.Method == methodRefund },
	)

	status := deriveStatus(
		order.TotalAmountCents,
		order.AmountPaidCents,
		len(payments) > 0,
		hasRefunds,
	)

	err = q.SetOrderStatus(
		ctx,
		database.SetOrderStatusParams{Status: status, ID: order.ID},
	)
	if err != nil {
		return database.GetOrderByIdRow{}, fmt.Errorf("store status: %w", err)
	}

	order.Status = status

	return order, nil
}
