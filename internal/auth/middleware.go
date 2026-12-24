package auth

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
)

// Guard is the only way to register a handler on an authenticated route.
func Guard(
	s api.Server,
	requiredPerm Permission,
	handler fiber.Handler,
) fiber.Handler {
	return func(c fiber.Ctx) error {
		session, err := authorize(c, s, requiredPerm)
		if err != nil {
			return guardError(err)
		}

		setSessionLocals(c, session)

		return handler(c)
	}
}

func guardError(err error) error {
	switch {
	case errors.Is(err, ErrUnauthorized):
		return api.Error(api.ErrorTypeUnauthorized, err)
	case errors.Is(err, ErrPermission):
		return api.Error(api.ErrorTypePermission, err)
	default:
		return err
	}
}

// authorize validates the session and checks requiredPerm. Once per RefreshRate
// it also reloads the user's role and rotates the session.
func authorize(
	c fiber.Ctx,
	s api.Server,
	requiredPerm Permission,
) (UserSession, error) {
	session, err := authenticate(c, s)
	if err != nil {
		return UserSession{}, err
	}

	needsRefresh := session.needsRefresh(s.Cfg().Auth.RefreshRate)
	if needsRefresh {
		role, err := loadRole(c, s, session.UserID)
		if err != nil {
			return UserSession{}, err
		}

		session.Role = role
	}

	if !session.Role.hasPermission(requiredPerm) {
		return UserSession{}, ErrPermission
	}

	if needsRefresh {
		session.CreatedAt = api.Now()
		if err := session.rotate(c, s); err != nil {
			return UserSession{}, fmt.Errorf("rotate session: %w", err)
		}
	}

	return session, nil
}

// authenticate loads the session from its cookie, revoking it if invalid.
func authenticate(c fiber.Ctx, s api.Server) (UserSession, error) {
	session, err := getSessionCookie(c, s)
	if errors.Is(err, ErrUnauthorized) {
		revokeSessionAndLog(c, s)

		return UserSession{}, err
	}

	if err != nil {
		return UserSession{}, err
	}

	if !session.isValid(c) {
		revokeSessionAndLog(c, s)

		return UserSession{}, ErrUnauthorized
	}

	return session, nil
}

// loadRole reads the session user's current role, revoking the session of a
// deleted user (ErrUnauthorized). A database error keeps the session.
func loadRole(
	c fiber.Ctx,
	s api.Server,
	userID uuid.UUID,
) (Role, error) {
	ctx, cancel := s.Cfg().SmCtx(c)
	defer cancel()

	user, err := database.New(s.DB()).GetUserById(ctx, userID[:])
	if errors.Is(err, sql.ErrNoRows) {
		revokeSessionAndLog(c, s)

		return "", fmt.Errorf("%w: user no longer exists", ErrUnauthorized)
	}

	if err != nil {
		return "", fmt.Errorf("load role: %w", err)
	}

	return Role(user.Role), nil
}

func revokeSessionAndLog(c fiber.Ctx, s api.Server) {
	if err := revokeSession(c, s); err != nil {
		s.Logger(c).Error("could not revoke session", slog.Any("error", err))
	}
}
