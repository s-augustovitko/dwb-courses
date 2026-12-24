package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/database"
)

// ErrLastAdmin reports a change that would leave no admin.
var ErrLastAdmin = errors.New("would leave no admin")

// Router registers user-management routes, all admin-only.
func Router(router fiber.Router, srv api.Server) {
	s := server{srv}
	r := router.Group("/user")

	r.Get("", auth.Guard(s, auth.PermissionAdmin, s.List))
	r.Patch("/:id/role", auth.Guard(s, auth.PermissionAdmin, s.UpdateRole))
	r.Delete("/:id", auth.Guard(s, auth.PermissionAdmin, s.Delete))
}

type server struct {
	api.Server
}

// requireNotLastAdmin returns ErrLastAdmin when the change would leave no
// admin; newRole is "" for a delete.
func requireNotLastAdmin(
	ctx context.Context,
	q *database.Queries,
	userID uuid.UUID,
	newRole auth.Role,
) error {
	target, err := q.GetUserById(ctx, userID[:])
	if err != nil {
		return fmt.Errorf("load user %s: %w", userID, err)
	}

	if target.Role != string(auth.RoleAdmin) || newRole == auth.RoleAdmin {
		return nil
	}

	adminCount, err := q.CountUsersByRole(ctx, string(auth.RoleAdmin))
	if err != nil {
		return fmt.Errorf("count admins: %w", err)
	}

	if adminCount <= 1 {
		return ErrLastAdmin
	}

	return nil
}
