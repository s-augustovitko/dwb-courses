package registration

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
	"dwb-courses/internal/payments"
)

const (
	eventChargeSucceeded = "charge.creation.succeeded"
	// maxEventTypeLen keeps an unhandled event type short enough to log.
	maxEventTypeLen = 100
)

type webhookEvent struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

type webhookResource struct {
	ID string `json:"id"`
}

// CulqiWebhook confirms charges: the body is untrusted, so only the charge id
// is read and the charge is fetched.
func (s server) CulqiWebhook(c fiber.Ctx) error {
	logger := s.Logger(c)

	event, err := parseWebhook(c.Body())
	if err != nil {
		logger.Warn(
			"culqi webhook rejected: body is not a valid event",
			slog.Any("error", err),
			slog.Int("bodyBytes", len(c.Body())),
		)

		return api.Error(api.ErrorTypeBadRequest, err)
	}

	if event.Type != eventChargeSucceeded {
		logger.Info(
			"culqi webhook ignored: event type is not handled",
			slog.String("eventType", event.Type),
		)

		return api.Success(c, true)
	}

	chargeID, err := s.chargeIDFromEvent(event.Data)
	if err != nil {
		logger.Warn(
			"culqi webhook rejected: data has no valid charge id",
			slog.Any("error", err),
			slog.String("eventType", event.Type),
		)

		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().LgCtx(c)
	defer cancel()

	chargeLogger := logger.With(slog.String("charge", chargeID))

	if err := s.confirmCharge(ctx, chargeLogger, chargeID); err != nil {
		chargeLogger.Error(
			"culqi webhook failed; Culqi will retry",
			slog.Any("error", err),
		)

		return err
	}

	return api.Success(c, true)
}

func parseWebhook(body []byte) (webhookEvent, error) {
	var event webhookEvent

	if err := json.Unmarshal(body, &event); err != nil {
		return event, fmt.Errorf("%w: %w", ErrInvalidWebhook, err)
	}

	if len(event.Type) > maxEventTypeLen {
		return event, fmt.Errorf("%w: event type too long", ErrInvalidWebhook)
	}

	return event, nil
}

// chargeIDFromEvent reads the charge id from Culqi's data field (a JSON
// string or an object) and validates it.
func (s server) chargeIDFromEvent(raw json.RawMessage) (string, error) {
	data := bytes.TrimSpace(raw)
	if len(data) == 0 {
		return "", fmt.Errorf("%w: no data", ErrInvalidWebhook)
	}

	if data[0] == '"' {
		var inner string
		if err := json.Unmarshal(data, &inner); err != nil {
			return "", fmt.Errorf("%w: %w", ErrInvalidWebhook, err)
		}

		data = []byte(inner)
	}

	var resource webhookResource
	if err := json.Unmarshal(data, &resource); err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidWebhook, err)
	}

	if !s.Gateway().ValidChargeID(resource.ID) {
		return "", fmt.Errorf("%w: invalid charge id", ErrInvalidWebhook)
	}

	return resource.ID, nil
}

// confirmCharge records a charge Culqi reports as paid; unusable charges
// are acknowledged so Culqi stops retrying. The logger carries the charge id.
func (s server) confirmCharge(
	ctx context.Context,
	logger *slog.Logger,
	chargeID string,
) error {
	_, err := database.New(s.DB()).GetOnlinePaymentByReference(
		ctx, sql.NullString{String: chargeID, Valid: true},
	)
	if err == nil {
		logger.Info("culqi webhook: charge already recorded")

		return nil
	}

	if !errors.Is(err, sql.ErrNoRows) {
		logger.Error(
			"culqi webhook: could not look up the payment by reference",
			slog.Any("error", err),
		)

		return fmt.Errorf("load payment by reference: %w", err)
	}

	details, err := s.Gateway().GetCharge(ctx, chargeID)
	if errors.Is(err, payments.ErrNotFound) {
		logger.Warn("webhook charge does not exist at the provider")

		return nil
	}

	if err != nil {
		logger.Error(
			"culqi webhook: could not fetch the charge from the provider",
			slog.Any("error", err),
		)

		return fmt.Errorf("fetch charge: %w", err)
	}

	orderID, usable := usableCharge(ctx, logger, details, chargeID)
	if !usable {
		return nil
	}

	return s.recordWebhookPayment(ctx, logger, orderID, details)
}

func usableCharge(
	ctx context.Context,
	logger *slog.Logger,
	details payments.ChargeDetails,
	chargeID string,
) (uuid.UUID, bool) {
	orderID, err := uuid.Parse(details.OrderID)
	if err == nil && details.ID == chargeID && details.Paid &&
		onlineCurrency(details.CurrencyCode) && details.AmountCents > 0 {
		return orderID, true
	}

	level := slog.LevelWarn
	if details.Paid {
		level = slog.LevelError
	}

	logger.LogAttrs(
		ctx,
		level,
		"webhook charge is not a usable payment; check it in Culqi",
		slog.String("order", details.OrderID),
		slog.Bool("paid", details.Paid),
	)

	return uuid.UUID{}, false
}

// recordWebhookPayment records the charge and queues the email once; outcomes a
// retry can't change (gone order, currency mismatch) are logged and acked.
func (s server) recordWebhookPayment(
	ctx context.Context,
	logger *slog.Logger,
	orderID uuid.UUID,
	details payments.ChargeDetails,
) error {
	orderLogger := logger.With(slog.String("order", orderID.String()))

	notify, err := s.recordLocked(ctx, orderLogger, orderID, onlineCharge{
		id:           details.ID,
		amountCents:  details.AmountCents,
		currencyCode: details.CurrencyCode,
	})

	switch {
	case errors.Is(err, errCurrencyMismatch):
		return nil
	case errors.Is(err, sql.ErrNoRows):
		logOrphanCharge(logger, details)

		return nil
	case err != nil:
		orderLogger.Error(
			"culqi webhook: could not record the payment",
			slog.Any("error", err),
		)

		return fmt.Errorf("record payment: %w", err)
	case !notify:
		orderLogger.Info("culqi webhook: payment recorded, no email needed")

		return nil
	}

	orderLogger.Info(
		"culqi webhook: payment recorded",
		slog.Int64("amountCents", details.AmountCents),
		slog.String("currency", details.CurrencyCode),
	)

	return nil
}

func (s server) recordLocked(
	ctx context.Context,
	logger *slog.Logger,
	orderID uuid.UUID,
	charge onlineCharge,
) (bool, error) {
	defer s.locks.Lock(orderID.String())()

	return s.recordOnlinePayment(ctx, logger, orderID, charge)
}

// logOrphanCharge reports a paid charge with no registration so staff can
// refund it in the Culqi panel.
func logOrphanCharge(logger *slog.Logger, details payments.ChargeDetails) {
	logger.Error(
		"paid online charge has no registration; refund it in Culqi",
		slog.String("order", details.OrderID),
		slog.Int64("amountCents", details.AmountCents),
		slog.String("currency", details.CurrencyCode),
	)
}
