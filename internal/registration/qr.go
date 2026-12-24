package registration

import (
	"context"
	"errors"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
)

// QR returns the staff URL to encode for a submitted registration.
func (s server) QR(c fiber.Ctx) error {
	var params TokenPath
	if err := c.Bind().URI(&params); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().SmCtx(c)
	defer cancel()

	response, err := s.qr(ctx, params.Token)
	if err != nil {
		return qrError(err)
	}

	return api.Success(c, response)
}

func qrError(err error) error {
	switch {
	case errors.Is(err, ErrNotSubmitted):
		return api.Error(api.ErrorTypeConflict, err)
	default:
		return err
	}
}

func (s server) qr(ctx context.Context, token string) (submitResponse, error) {
	row, err := orderByToken(ctx, database.New(s.DB()), token)
	if err != nil {
		return submitResponse{}, err
	}

	if row.Status == statusDraft {
		return submitResponse{}, ErrNotSubmitted
	}

	orderID := api.UUIDString(row.ID)

	return submitResponse{
		OrderID: orderID,
		QRURL:   staffRegistrationURL(s.Cfg(), orderID),
	}, nil
}
