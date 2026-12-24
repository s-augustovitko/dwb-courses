package discount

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
	CommonFields `validate:"validateFn=HasAmounts"`
}

// Create creates a discount with its prices at the end of the active ones.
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
	case errors.Is(err, ErrCutoffPast),
		errors.Is(err, validate.ErrDateOutOfRange),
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
) (discountResponse, error) {
	err := checkCutoff(body.CutoffDate, sql.NullInt64{Int64: 0, Valid: false})
	if err != nil {
		return discountResponse{}, err
	}

	body.Prices = storedPrices(body.CommonFields)

	var created discountResponse

	err = api.WithTx(ctx, s, logger, func(q *database.Queries) error {
		if _, err := q.GetFormById(ctx, body.FormID[:]); err != nil {
			return fmt.Errorf("load form %s: %w", body.FormID, err)
		}

		var err error

		created, err = insertDiscount(ctx, q, body)

		return err
	})

	return created, err
}

// insertDiscount stores the discount at the end of the form's active ones.
func insertDiscount(
	ctx context.Context,
	q *database.Queries,
	body createRequest,
) (discountResponse, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return discountResponse{}, fmt.Errorf("new discount id: %w", err)
	}

	nextOrder, err := q.GetNextDiscountSortOrder(
		ctx,
		database.GetNextDiscountSortOrderParams{
			FormID:   body.FormID[:],
			IsActive: true,
		},
	)
	if err != nil {
		return discountResponse{}, fmt.Errorf(
			"next discount sort order: %w",
			err,
		)
	}

	discount, err := q.CreateDiscount(ctx, database.CreateDiscountParams{
		ID:           id[:],
		FormID:       body.FormID[:],
		DiscountType: string(body.DiscountType),
		Name:         body.Name,
		HintText:     body.HintText,
		SortOrder:    nextOrder,
		CutoffDate:   cutoffToDB(body.CutoffDate),
	})
	if err != nil {
		return discountResponse{}, fmt.Errorf(
			"create discount in form %s: %w",
			body.FormID,
			err,
		)
	}

	err = replacePrices(ctx, q, validate.FormItemPath{
		ID:     id,
		FormID: body.FormID,
	}, body.Prices)
	if err != nil {
		return discountResponse{}, err
	}

	rows, err := q.ListDiscountPrices(ctx, id[:])
	if err != nil {
		return discountResponse{}, fmt.Errorf(
			"list prices of discount %s: %w",
			id,
			err,
		)
	}

	return discountResFromDB(discount, pricing.DiscountPrices(rows)), nil
}
