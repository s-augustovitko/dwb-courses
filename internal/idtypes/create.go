package idtypes

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
)

type createRequest struct {
	CommonFields `validate:"validateFn=HoldsLetterDocuments"`
}

// Create creates an id type at the end of the active id types.
func (s server) Create(c fiber.Ctx) error {
	var body createRequest
	if err := c.Bind().Body(&body); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	created, err := s.create(ctx, s.Logger(c), body)
	if err != nil {
		return err
	}

	return api.Success(c, idTypeResFromDB(created))
}

func (s server) create(
	ctx context.Context,
	logger *slog.Logger,
	body createRequest,
) (database.IDType, error) {
	var created database.IDType

	err := api.WithTx(ctx, s, logger, func(q *database.Queries) error {
		id, err := uuid.NewV7()
		if err != nil {
			return fmt.Errorf("new id type id: %w", err)
		}

		nextOrder, err := q.GetNextIdTypeSortOrder(ctx, true)
		if err != nil {
			return fmt.Errorf("next id type sort order: %w", err)
		}

		created, err = q.CreateIdType(ctx, database.CreateIdTypeParams{
			ID:           id[:],
			Label:        body.Label,
			SortOrder:    nextOrder,
			AllowLetters: body.AllowLetters,
			MaxLen:       body.MaxLen,
		})
		if err != nil {
			return fmt.Errorf("create id type: %w", err)
		}

		return nil
	})

	return created, err
}
