package auth

import (
	"context"
	"fmt"
	"log/slog"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
	"dwb-courses/internal/validate"
)

// CreateInitialAdmin creates the configured default user as an admin when no
// admin exists yet.
func CreateInitialAdmin(
	srv api.Server,
	logger *slog.Logger,
) error {
	ctx, cancel := srv.Cfg().MdCtx(context.Background())
	defer cancel()

	adminCount, err := database.New(srv.DB()).
		CountUsersByRole(ctx, string(RoleAdmin))
	if err != nil {
		return fmt.Errorf("count admins: %w", err)
	}

	if adminCount > 0 {
		return nil
	}

	admin := createUserRequest{
		Name:  srv.Cfg().DefaultUser.Name,
		Email: srv.Cfg().DefaultUser.Email,
		Role:  RoleAdmin,
	}

	// The handler's request is validated by Fiber; this one comes from config.
	if err := validate.New(srv.Cfg()).Struct(admin); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidUser, err)
	}

	s := server{Server: srv}
	if _, err := s.createUser(admin, logger); err != nil {
		return fmt.Errorf("create initial admin: %w", err)
	}

	logger.Info("successfully created first admin user")

	return nil
}
