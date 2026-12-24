package meal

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

// Create creates a meal with its prices at the end of the form's active meals.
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
) (mealResponse, error) {
	err := validate.CheckDate(
		body.MealDate,
		sql.NullInt64{Int64: 0, Valid: false},
	)
	if err != nil {
		return mealResponse{}, err
	}

	var created mealResponse

	err = api.WithTx(ctx, s, logger, func(q *database.Queries) error {
		if _, err := q.GetFormById(ctx, body.FormID[:]); err != nil {
			return fmt.Errorf("load form %s: %w", body.FormID, err)
		}

		var err error

		created, err = insertMeal(ctx, q, body)

		return err
	})

	return created, err
}

// insertMeal stores the meal at the end of the form's active ones.
func insertMeal(
	ctx context.Context,
	q *database.Queries,
	body createRequest,
) (mealResponse, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return mealResponse{}, fmt.Errorf("new meal id: %w", err)
	}

	nextOrder, err := q.GetNextMealSortOrder(
		ctx,
		database.GetNextMealSortOrderParams{
			FormID:   body.FormID[:],
			IsActive: true,
		},
	)
	if err != nil {
		return mealResponse{}, fmt.Errorf(
			"next meal sort order: %w",
			err,
		)
	}

	meal, err := q.CreateMeal(ctx, database.CreateMealParams{
		ID:        id[:],
		FormID:    body.FormID[:],
		Name:      body.Name,
		HintText:  body.HintText,
		SortOrder: nextOrder,
		MealDate:  body.MealDate.UTC().Unix(),
	})
	if err != nil {
		return mealResponse{}, fmt.Errorf(
			"create meal in form %s: %w",
			body.FormID,
			err,
		)
	}

	err = replacePrices(ctx, q, validate.FormItemPath{
		ID:     id,
		FormID: body.FormID,
	}, body.Prices)
	if err != nil {
		return mealResponse{}, err
	}

	rows, err := q.ListMealPrices(ctx, id[:])
	if err != nil {
		return mealResponse{}, fmt.Errorf(
			"list prices of meal %s: %w",
			id,
			err,
		)
	}

	return mealResFromDB(meal, pricing.MealPrices(rows)), nil
}
