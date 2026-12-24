package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/utils/v2"
	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
)

const tempPasswordLength = 12

type (
	createUserRequest struct {
		Name  string `json:"name"  validate:"required,max=100,trimmed,singleline"`
		Email string `json:"email" validate:"required,emailaddress,max=254"`
		Role  Role   `json:"role"  validate:"required,oneof=READER WRITER ADMIN"`
	}

	createUserResponse struct {
		ID        string    `json:"id"`
		Name      string    `json:"name"`
		Email     string    `json:"email"`
		Role      Role      `json:"role"`
		CreatedAt time.Time `json:"createdAt"`
	}
)

// CreateUser handles admin-created users.
func (s server) CreateUser(c fiber.Ctx) error {
	var body createUserRequest
	if err := c.Bind().Body(&body); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	user, err := s.createUser(body, s.Logger(c))
	if err != nil {
		return createUserError(err)
	}

	return api.Success(c, createUserResponse{
		ID:        api.UUIDString(user.ID),
		Name:      user.Name,
		Email:     user.Email,
		Role:      Role(user.Role),
		CreatedAt: api.FromUnix(user.CreatedAt),
	})
}

func createUserError(err error) error {
	switch {
	case errors.Is(err, ErrEmailSend):
		return api.Error(api.ErrorTypeEmailSend, err)
	default:
		return err
	}
}

// createUser emails a random password inline, never through a job, so the
// password is never stored; data is already validated.
func (s server) createUser(
	data createUserRequest,
	logger *slog.Logger,
) (database.CreateUserRow, error) {
	userID, err := uuid.NewV7()
	if err != nil {
		return database.CreateUserRow{}, fmt.Errorf("new user id: %w", err)
	}

	pass := utils.GenerateSecureToken(tempPasswordLength)

	ctx, cancel := s.Cfg().MdCtx(context.Background())
	defer cancel()

	hashPass, err := s.Hasher().Hash(ctx, pass)
	if err != nil {
		return database.CreateUserRow{}, fmt.Errorf("hash password: %w", err)
	}

	user, err := database.
		New(s.DB()).
		CreateUser(ctx, database.CreateUserParams{
			ID:           userID[:],
			Name:         data.Name,
			Email:        data.Email,
			Role:         string(data.Role),
			PasswordHash: hashPass,
		})
	if err != nil {
		return database.CreateUserRow{}, fmt.Errorf("insert user: %w", err)
	}

	if err := s.sendCredentials(user, pass, logger); err != nil {
		return database.CreateUserRow{}, err
	}

	return user, nil
}

// sendCredentials emails the password, removing the user when it fails.
func (s server) sendCredentials(
	user database.CreateUserRow,
	pass string,
	logger *slog.Logger,
) error {
	sendCtx, sendCancel := s.Cfg().LgCtx(context.Background())
	defer sendCancel()

	err := sendCreateUserEmail(sendCtx, s, emailDataCreateUser{
		Email:    user.Email,
		Name:     user.Name,
		Password: pass,
	})
	if err == nil {
		return nil
	}

	// A fresh context: the send may have outlived the one used for the insert.
	ctx, cancel := s.Cfg().MdCtx(context.Background())
	defer cancel()

	delErr := database.New(s.DB()).DeleteUser(ctx, user.ID)
	if delErr != nil {
		logger.Error(
			"remove user after failed credentials email",
			slog.Any("error", delErr),
		)
	}

	return fmt.Errorf("%w: %w", ErrEmailSend, err)
}
