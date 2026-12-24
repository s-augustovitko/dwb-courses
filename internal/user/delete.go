package user

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
	"dwb-courses/internal/validate"
)

// Delete deletes a user, refusing to delete the last admin.
func (s server) Delete(c fiber.Ctx) error {
	var params validate.IDPath
	if err := c.Bind().URI(&params); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	if err := s.deleteUser(ctx, s.Logger(c), params.ID); err != nil {
		return deleteError(err)
	}

	return api.Success(c, true)
}

func deleteError(err error) error {
	switch {
	case errors.Is(err, ErrLastAdmin):
		return api.Error(api.ErrorTypeLastAdmin, err)
	default:
		return err
	}
}

func (s server) deleteUser(
	ctx context.Context,
	logger *slog.Logger,
	userID uuid.UUID,
) error {
	return api.WithTx(ctx, s, logger, func(q *database.Queries) error {
		if err := requireNotLastAdmin(ctx, q, userID, ""); err != nil {
			return err
		}

		if err := q.DeleteUser(ctx, userID[:]); err != nil {
			return fmt.Errorf("delete user %s: %w", userID, err)
		}

		return nil
	})
}
