package user

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/database"
	"dwb-courses/internal/validate"
)

type updateRoleRequest struct {
	validate.IDPath

	Role auth.Role `json:"role" validate:"required,oneof=READER WRITER ADMIN"`
}

// UpdateRole changes a user's role, refusing to demote the last admin.
func (s server) UpdateRole(c fiber.Ctx) error {
	var body updateRoleRequest
	if err := c.Bind().All(&body); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	if err := s.updateRole(ctx, s.Logger(c), body); err != nil {
		return updateRoleError(err)
	}

	return api.Success(c, true)
}

func updateRoleError(err error) error {
	switch {
	case errors.Is(err, ErrLastAdmin):
		return api.Error(api.ErrorTypeLastAdmin, err)
	default:
		return err
	}
}

func (s server) updateRole(
	ctx context.Context,
	logger *slog.Logger,
	body updateRoleRequest,
) error {
	return api.WithTx(ctx, s, logger, func(q *database.Queries) error {
		err := requireNotLastAdmin(ctx, q, body.ID, body.Role)
		if err != nil {
			return err
		}

		if err := q.UpdateUserRole(ctx, database.UpdateUserRoleParams{
			Role: string(body.Role),
			ID:   body.ID[:],
		}); err != nil {
			return fmt.Errorf("update role of user %s: %w", body.ID, err)
		}

		return nil
	})
}
