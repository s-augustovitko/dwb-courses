package session

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
	"dwb-courses/internal/pricing"
	"dwb-courses/internal/validate"
)

type createRequest struct {
	validate.WithFormPath
	CommonFields
}

// Create creates a session with its prices at the end of the active ones.
func (s server) Create(c fiber.Ctx) error {
	var body createRequest
	if err := c.Bind().All(&body); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	created, err := s.create(ctx, s.Logger(c), body)
	if err != nil {
		return createError(err)
	}

	return api.Success(c, created)
}

func createError(err error) error {
	switch {
	case errors.Is(err, validate.ErrDateOutOfRange),
		errors.Is(err, pricing.ErrPricesMismatch):
		return api.Error(api.ErrorTypeBadRequest, err)
	default:
		return err
	}
}

func (s server) create(
	ctx context.Context,
	logger *slog.Logger,
	body createRequest,
) (sessionResponse, error) {
	err := validate.CheckDate(
		body.SessionDate,
		sql.NullInt64{Int64: 0, Valid: false},
	)
	if err != nil {
		return sessionResponse{}, err
	}

	var created sessionResponse

	err = api.WithTx(ctx, s, logger, func(q *database.Queries) error {
		if _, err := q.GetFormById(ctx, body.FormID[:]); err != nil {
			return fmt.Errorf("load form %s: %w", body.FormID, err)
		}

		var err error

		created, err = insertSession(ctx, q, body)

		return err
	})

	return created, err
}

// insertSession stores the session at the end of the form's active ones.
func insertSession(
	ctx context.Context,
	q *database.Queries,
	body createRequest,
) (sessionResponse, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return sessionResponse{}, fmt.Errorf("new session id: %w", err)
	}

	nextOrder, err := q.GetNextSessionSortOrder(
		ctx,
		database.GetNextSessionSortOrderParams{
			FormID:   body.FormID[:],
			IsActive: true,
		},
	)
	if err != nil {
		return sessionResponse{}, fmt.Errorf(
			"next session sort order: %w",
			err,
		)
	}

	session, err := q.CreateSession(ctx, database.CreateSessionParams{
		ID:          id[:],
		FormID:      body.FormID[:],
		Name:        body.Name,
		HintText:    body.HintText,
		SortOrder:   nextOrder,
		SessionDate: body.SessionDate.UTC().Unix(),
	})
	if err != nil {
		return sessionResponse{}, fmt.Errorf(
			"create session in form %s: %w",
			body.FormID,
			err,
		)
	}

	err = replacePrices(ctx, q, validate.FormItemPath{
		ID:     id,
		FormID: body.FormID,
	}, body.Prices)
	if err != nil {
		return sessionResponse{}, err
	}

	rows, err := q.ListSessionPrices(ctx, id[:])
	if err != nil {
		return sessionResponse{}, fmt.Errorf(
			"list prices of session %s: %w",
			id,
			err,
		)
	}

	return sessionResFromDB(session, pricing.SessionPrices(rows)), nil
}
