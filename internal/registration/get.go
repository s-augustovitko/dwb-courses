package registration

import (
	"context"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
)

// Get returns the cart for a token, with the registrant's data masked.
func (s server) Get(c fiber.Ctx) error {
	var params TokenPath
	if err := c.Bind().URI(&params); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	cart, err := s.get(ctx, params.Token)
	if err != nil {
		return err
	}

	return api.Success(c, cart)
}

func (s server) get(ctx context.Context, token string) (cartResponse, error) {
	q := database.New(s.DB())

	row, err := orderByToken(ctx, q, token)
	if err != nil {
		return cartResponse{}, err
	}

	sub, form, err := loadSubmissionAndForm(ctx, q, row)
	if err != nil {
		return cartResponse{}, err
	}

	return buildCart(
		ctx,
		q,
		orderRecords{order: row, sub: sub, form: form},
		s.pendingWindow(),
	)
}
