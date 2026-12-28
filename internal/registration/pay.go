package registration

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
)

const (
	minChargeCents    = 300
	maxChargeCents    = 999900
	minGatewayNameLen = 2
	descriptionPrefix = "Inscripción "

	payStatusPaid       = "PAID"
	payStatusNeedsAuth  = "REQUIRES_AUTHENTICATION"
	payStatusFailed     = "FAILED"
	payStatusProcessing = "PROCESSING"

	messagePaid       = "Pago recibido."
	messageNeedsAuth  = "El banco necesita confirmar tu identidad."
	messageFailed     = "No se pudo procesar el pago. Intenta de nuevo o paga en persona."
	messageProcessing = "Estamos confirmando tu pago. Te enviaremos un correo."
)

type authentication3DSRequest struct {
	ECI             string `json:"eci"             validate:"required,len=2,number"`
	XID             string `json:"xid"             validate:"omitempty,max=128,base64|base64rawurl|hexadecimal"`
	CAVV            string `json:"cavv"            validate:"required,max=128,base64|base64rawurl|hexadecimal"`
	ProtocolVersion string `json:"protocolVersion" validate:"required,max=16,semver"`

	DirectoryServerTransactionID string `json:"directoryServerTransactionId" validate:"omitempty,uuid_rfc4122"`
}

type payRequest struct {
	TokenPath

	TokenID             string                    `json:"tokenId"             validate:"required,max=64,printascii"`
	DeviceID            string                    `json:"deviceId"            validate:"required,uuid4_rfc4122"`
	ExpectedAmountCents int64                     `json:"expectedAmountCents" validate:"required,min=1"`
	Authentication3DS   *authentication3DSRequest `json:"authentication"      validate:"omitempty"`
}

type payResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

// payAttempt is the order state a charge is based on, read while holding the
// order's lock.
type payAttempt struct {
	order     database.GetOrderByIdRow
	sub       database.Submission
	orderText string
	title     string
	balance   int64
}

func unconfirmed(status, message string) payResponse {
	return payResponse{Status: status, Message: message}
}

// Pay charges the full balance with a gateway card token and settles the
// registration.
func (s server) Pay(c fiber.Ctx) error {
	var body payRequest
	if err := c.Bind().All(&body); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	if !s.Gateway().ValidTokenID(body.TokenID) {
		return api.Error(api.ErrorTypeBadRequest, nil)
	}

	response, err := s.payLocked(c, body)
	if err != nil {
		return payError(err)
	}

	return api.Success(c, response)
}

func payError(err error) error {
	switch {
	case errors.Is(err, ErrFormClosed):
		return api.Error(api.ErrorTypeNotFound, err)
	case errors.Is(err, ErrNotPayable):
		return api.Error(api.ErrorTypeConflict, err)
	case errors.Is(err, ErrCartChanged):
		return api.Error(api.ErrorTypeCartChanged, err)
	case errors.Is(err, ErrSelectionChanged):
		return api.Error(api.ErrorTypeSelectionChanged, err)
	case errors.Is(err, ErrInvalidSelection):
		return api.Error(api.ErrorTypeSelectionUnavailable, err)
	case errors.Is(err, ErrTooManyAttempts):
		return api.Error(api.ErrorTypeRateLimit, err)
	default:
		return err
	}
}

func (s server) payLocked(c fiber.Ctx, body payRequest) (payResponse, error) {
	release, err := s.lockByToken(c, body.Token)
	if err != nil {
		return payResponse{}, err
	}
	defer release()

	// Created after the lock wait, so queueing behind another payment does not
	// use up this request's budget.
	ctx, cancel := s.Cfg().LgCtx(c)
	defer cancel()

	if err := s.repriceBeforeConfirm(ctx, s.Logger(c), body.Token); err != nil {
		return payResponse{}, err
	}

	attempt, err := s.loadPayAttempt(ctx, database.New(s.DB()), body.Token)
	if err != nil {
		return payResponse{}, err
	}

	// The person agreed to the amount shown, which may be out of date.
	if attempt.balance != body.ExpectedAmountCents {
		return payResponse{}, ErrCartChanged
	}

	logger := s.Logger(c).With(slog.String("order", attempt.orderText))

	if attempt.order.PaymentPendingAt.Valid {
		if err := s.clearExpiredPending(ctx, logger, attempt); err != nil {
			return payResponse{}, err
		}
	}

	if !s.attempts.allowAttempt(attempt.orderText) {
		logger.Warn("too many online payment attempts for the order")

		return payResponse{}, ErrTooManyAttempts
	}

	return s.chargeOnline(ctx, logger, attempt, body), nil
}

func (s server) loadPayAttempt(
	ctx context.Context,
	q *database.Queries,
	token string,
) (payAttempt, error) {
	order, err := orderByToken(ctx, q, token)
	if err != nil {
		return payAttempt{}, err
	}

	sub, form, err := loadSubmissionAndForm(ctx, q, order)
	if err != nil {
		return payAttempt{}, err
	}

	if order.Status == statusDraft && !form.IsEnabled {
		return payAttempt{}, ErrFormClosed
	}

	if err := requireItems(ctx, q, sub.ID); err != nil {
		return payAttempt{}, err
	}

	rec := orderRecords{order: order, sub: sub, form: form}
	if !onlinePayable(rec, true, s.pendingWindow()) {
		return payAttempt{}, ErrNotPayable
	}

	// An order being paid is active: this keeps the idle-draft cleanup from
	// deleting it mid-payment, and any attempt postpones the draft reminder.
	if err := q.TouchOrder(ctx, order.ID); err != nil {
		return payAttempt{}, fmt.Errorf("touch order: %w", err)
	}

	return payAttempt{
		order:     order,
		sub:       sub,
		orderText: api.UUIDString(order.ID),
		title:     form.Title,
		balance:   order.TotalAmountCents - order.AmountPaidCents,
	}, nil
}

func onlinePayable(
	rec orderRecords,
	hasItems bool,
	pendingWindow time.Duration,
) bool {
	order, sub, form := rec.order, rec.sub, rec.form
	balance := order.TotalAmountCents - order.AmountPaidCents

	return hasItems && payableStatus(order.Status, form.IsEnabled) &&
		!paymentPending(order.PaymentPendingAt, pendingWindow) &&
		onlineCurrency(order.CurrencyCode) &&
		balance >= minChargeCents && balance <= maxChargeCents && gatewayAcceptsPayer(sub)
}

func payableStatus(status string, formEnabled bool) bool {
	switch status {
	case statusDraft:
		return formEnabled
	case statusPending, statusPartiallyPaid:
		return true
	default:
		return false
	}
}

func gatewayAcceptsPayer(sub database.Submission) bool {
	return utf8.RuneCountInString(sub.FirstName) >= minGatewayNameLen &&
		utf8.RuneCountInString(sub.LastName) >= minGatewayNameLen
}

// clearExpiredPending lifts a pending block whose window ran out without an
// outcome, logging it once.
func (s server) clearExpiredPending(
	ctx context.Context,
	logger *slog.Logger,
	attempt payAttempt,
) error {
	if err := database.New(s.DB()).
		ClearPaymentPending(ctx, attempt.order.ID); err != nil {
		return fmt.Errorf("clear expired payment pending: %w", err)
	}

	logger.Error(
		"a pending online payment expired without an outcome; " +
			"check Culqi for a charge on this order",
	)

	return nil
}
