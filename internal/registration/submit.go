package registration

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/config"
	"dwb-courses/internal/database"
)

type submitResponse struct {
	OrderID string `json:"orderId"`
	QRURL   string `json:"qrUrl"`
}

func staffRegistrationURL(cfg *config.Config, orderID string) string {
	return cfg.Email.Link + api.AdminPath + "/registrations/" + orderID
}

func registrantQRPageURL(cfg *config.Config, token string) string {
	if token == "" {
		return ""
	}

	return RegistrantURL(cfg, token) + "/qr"
}

// Submit confirms a draft as a pay-in-person registration.
func (s server) Submit(c fiber.Ctx) error {
	var params TokenPath
	if err := c.Bind().URI(&params); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	release, err := s.lockByToken(c, params.Token)
	if err != nil {
		return err
	}
	defer release()

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	orderID, err := s.submit(ctx, s.Logger(c), params.Token)
	if err != nil {
		return submitError(err)
	}

	return api.Success(
		c,
		submitResponse{
			OrderID: orderID.String(),
			QRURL:   staffRegistrationURL(s.Cfg(), orderID.String()),
		},
	)
}

func submitError(err error) error {
	switch {
	case errors.Is(err, ErrNotDraft):
		return api.Error(api.ErrorTypeConflict, err)
	case errors.Is(err, ErrCartChanged):
		return api.Error(api.ErrorTypeCartChanged, err)
	case errors.Is(err, ErrSelectionChanged):
		return api.Error(api.ErrorTypeSelectionChanged, err)
	case errors.Is(err, ErrInvalidSelection):
		return api.Error(api.ErrorTypeSelectionUnavailable, err)
	default:
		return err
	}
}

// submit reprices the draft, then confirms it and queues its confirmation
// email in the same transaction.
func (s server) submit(
	ctx context.Context,
	logger *slog.Logger,
	token string,
) (uuid.UUID, error) {
	if err := s.repriceBeforeConfirm(ctx, logger, token); err != nil {
		return uuid.UUID{}, err
	}

	var orderID uuid.UUID

	err := api.WithSQLTx(ctx, s, logger, func(tx *sql.Tx) error {
		var err error

		orderID, err = s.confirmDraft(ctx, database.New(tx), token)
		if err != nil {
			return err
		}

		if err := s.Jobs().InsertConfirmationTx(
			ctx,
			tx,
			orderID,
			ConfirmationRegistered,
		); err != nil {
			return fmt.Errorf("queue confirmation: %w", err)
		}

		return nil
	})

	return orderID, err
}

func (s server) confirmDraft(
	ctx context.Context,
	q *database.Queries,
	token string,
) (uuid.UUID, error) {
	row, err := orderByToken(ctx, q, token)
	if err != nil {
		return uuid.UUID{}, err
	}

	if err := s.requireDraft(row.Status, row.PaymentPendingAt); err != nil {
		return uuid.UUID{}, err
	}

	sub, form, err := loadSubmissionAndVisibleForm(ctx, q, row)
	if err != nil {
		return uuid.UUID{}, err
	}

	if err := requireSelection(ctx, q, form, sub.ID); err != nil {
		return uuid.UUID{}, err
	}

	if err := q.SetOrderPending(ctx, row.ID); err != nil {
		return uuid.UUID{}, fmt.Errorf("set order pending: %w", err)
	}

	if _, err := refreshStatus(ctx, q, row.ID); err != nil {
		return uuid.UUID{}, err
	}

	return api.UUIDFromBytes(row.ID)
}
