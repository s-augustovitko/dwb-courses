package registration

import (
	"context"
	"errors"
	"log/slog"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
	"dwb-courses/internal/payments"
)

func (s server) chargeOnline(
	ctx context.Context,
	logger *slog.Logger,
	attempt payAttempt,
	body payRequest,
) payResponse {
	// Detached from the request so a client disconnect cannot turn a charge
	// into an unknown outcome.
	chargeCtx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx),
		s.Cfg().Registration.ChargeTimeout,
	)
	defer cancel()

	payerEmail, err := s.Gateway().TokenEmail(chargeCtx, body.TokenID)
	if err != nil {
		logger.Error(
			"could not read the payer email from the card token",
			slog.Any("error", err),
		)

		return unconfirmed(payStatusFailed, messageFailed)
	}

	result, err := s.Gateway().Charge(
		chargeCtx,
		newChargeRequest(attempt, body, payerEmail),
	)

	switch {
	case errors.Is(err, payments.ErrOutcomeUnknown):
		logger.Error("online payment outcome unknown", slog.Any("error", err))

		return s.awaitConfirmation(ctx, logger, attempt)
	case err != nil:
		logger.Error("online payment rejected", slog.Any("error", err))

		return unconfirmed(payStatusFailed, messageFailed)
	}

	switch result.Status {
	case payments.ChargeRequiresAuthentication:
		return unconfirmed(payStatusNeedsAuth, messageNeedsAuth)
	case payments.ChargeDeclined:
		return unconfirmed(payStatusFailed, result.UserMessage)
	case payments.ChargeSucceeded:
		return s.finishPayment(ctx, logger, attempt, result)
	default:
		return unconfirmed(payStatusFailed, messageFailed)
	}
}

func newChargeRequest(
	attempt payAttempt,
	body payRequest,
	payerEmail string,
) payments.ChargeRequest {
	request := payments.ChargeRequest{
		AmountCents:  attempt.balance,
		CurrencyCode: attempt.order.CurrencyCode,
		Email:        payerEmail,
		TokenID:      body.TokenID,
		Description:  descriptionPrefix + attempt.title,
		OrderID:      attempt.orderText,
		Customer: payments.Customer{
			FirstName:   attempt.sub.FirstName,
			LastName:    attempt.sub.LastName,
			PhoneNumber: attempt.sub.PhoneNumber,
			DeviceID:    body.DeviceID,
		},
		Authentication: nil,
	}

	if body.Authentication3DS != nil {
		request.Authentication = &payments.Authentication3DS{
			ECI:                          body.Authentication3DS.ECI,
			XID:                          body.Authentication3DS.XID,
			CAVV:                         body.Authentication3DS.CAVV,
			ProtocolVersion:              body.Authentication3DS.ProtocolVersion,
			DirectoryServerTransactionID: body.Authentication3DS.DirectoryServerTransactionID,
		}
	}

	return request
}

// awaitConfirmation blocks new charges while this one's outcome is unknown. It
// answers PROCESSING even if the block isn't stored: waiting beats a retry.
func (s server) awaitConfirmation(
	ctx context.Context,
	logger *slog.Logger,
	attempt payAttempt,
) payResponse {
	pendingCtx, cancel := s.Cfg().LgCtx(context.WithoutCancel(ctx))
	defer cancel()

	err := database.New(s.DB()).SetPaymentPending(pendingCtx, attempt.order.ID)
	if err != nil {
		logger.Error(
			"could not mark the payment as pending; "+
				"a retry could charge the card twice",
			slog.Any("error", err),
		)
	}

	return unconfirmed(payStatusProcessing, messageProcessing)
}

func (s server) finishPayment(
	ctx context.Context,
	logger *slog.Logger,
	attempt payAttempt,
	result payments.ChargeResult,
) payResponse {
	recordCtx, cancel := s.Cfg().LgCtx(context.WithoutCancel(ctx))
	defer cancel()

	chargeLogger := logger.With(slog.String("charge", result.ChargeID))

	orderID, err := api.UUIDFromBytes(attempt.order.ID)
	if err == nil {
		_, err = s.recordOnlinePayment(
			recordCtx,
			chargeLogger,
			orderID,
			// Gateway.Charge succeeds only in the requested currency; the
			// currency check is for the webhook.
			onlineCharge{
				id: result.ChargeID, amountCents: result.AmountCents,
				currencyCode: attempt.order.CurrencyCode,
			},
		)
	}

	if err != nil {
		chargeLogger.Error(
			"charge succeeded but recording failed",
			slog.Any("error", err),
		)

		return s.awaitConfirmation(ctx, logger, attempt)
	}

	return payResponse{Status: payStatusPaid, Message: messagePaid}
}
