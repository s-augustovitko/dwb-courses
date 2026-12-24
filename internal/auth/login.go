package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
)

type logInRequest struct {
	Email    string `json:"email"    validate:"required,emailaddress,max=254"`
	Password string `json:"password" validate:"required,max=254,singleline"`
}

// LogIn authenticates a user and starts a new session.
func (s server) LogIn(c fiber.Ctx) error {
	var body logInRequest
	if err := c.Bind().Body(&body); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().SmCtx(c)
	defer cancel()

	user, err := s.checkCredentials(ctx, body)
	if err != nil {
		return logInError(err)
	}

	role := Role(user.Role)
	if !role.isValid() {
		return fmt.Errorf("user has unknown role %q", user.Role)
	}

	userID, err := api.UUIDFromBytes(user.ID)
	if err != nil {
		return fmt.Errorf("read user id: %w", err)
	}

	if err := StartSession(c, s, userID, role); err != nil {
		return fmt.Errorf("start session: %w", err)
	}

	return api.Success(c, true)
}

func logInError(err error) error {
	switch {
	case errors.Is(err, ErrInvalidLogin):
		return api.Error(api.ErrorTypeInvalidLogin, err)
	default:
		return err
	}
}

// checkCredentials loads the user by email and checks the password. An unknown
// email, a wrong password or an invalid stored hash is ErrInvalidLogin.
func (s server) checkCredentials(
	ctx context.Context,
	body logInRequest,
) (database.GetUserByEmailRow, error) {
	user, err := database.New(s.DB()).GetUserByEmail(ctx, body.Email)
	if errors.Is(err, sql.ErrNoRows) {
		// A missing email takes as long and fails like a wrong password, so
		// neither timing nor errors reveal valid emails.
		if err := s.Hasher().CompareDummy(ctx, body.Password); err != nil {
			return user, fmt.Errorf("compare dummy password: %w", err)
		}

		return user, ErrInvalidLogin
	}

	if err != nil {
		return user, fmt.Errorf("load user: %w", err)
	}

	isValidPass, err := s.Hasher().
		Compare(ctx, user.PasswordHash, body.Password)
	if errors.Is(err, errInvalidHash) {
		return user, fmt.Errorf("%w: %w", ErrInvalidLogin, err)
	}

	if err != nil {
		return user, fmt.Errorf("compare password: %w", err)
	}

	if !isValidPass {
		return user, ErrInvalidLogin
	}

	return user, nil
}
