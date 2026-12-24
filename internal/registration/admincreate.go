package registration

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
)

type priceOverride struct {
	ItemID     uuid.UUID `json:"itemId"     validate:"required"`
	PriceCents *int64    `json:"priceCents" validate:"required,min=0,max=100000000"`
}

type adminCreateRequest struct {
	registrationCore

	Overrides []priceOverride `json:"overrides" validate:"max=200,unique=ItemID,dive"`
}

// staffCreate is a validated staff registration, with the lock on the
// registration holding its document key.
type staffCreate struct {
	form database.Form
	body adminCreateRequest
	held heldKey
}

// AdminCreate registers someone from the admin (PENDING, or PAID when free)
// and queues the registrant's confirmation, which links their public page.
func (s server) AdminCreate(c fiber.Ctx) error {
	var body adminCreateRequest
	if err := c.Bind().Body(&body); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	form, held, err := s.prepareWithLock(c, &body.registrationCore)
	if err != nil {
		return adminCreateError(err)
	}
	defer held.release()

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	view, err := s.adminCreate(ctx, s.Logger(c), staffCreate{
		form: form, body: body, held: held,
	})
	if err != nil {
		return adminCreateError(err)
	}

	return api.Success(c, view)
}

func adminCreateError(err error) error {
	switch {
	case errors.Is(err, ErrInvalidPerson),
		errors.Is(err, ErrInvalidSelection),
		errors.Is(err, ErrOverrideNotAdded):
		return api.Error(api.ErrorTypeBadRequest, err)
	case errors.Is(err, ErrKeyTaken):
		return api.Error(api.ErrorTypeConflict, err)
	default:
		return err
	}
}

// adminCreate stores the registration and queues its confirmation email in the
// same transaction.
func (s server) adminCreate(
	ctx context.Context,
	logger *slog.Logger,
	create staffCreate,
) (staffResponse, error) {
	var view staffResponse

	err := api.WithSQLTx(ctx, s, logger, func(tx *sql.Tx) error {
		q := database.New(tx)

		orderID, err := s.createPending(ctx, q, create)
		if err != nil {
			return err
		}

		view, err = s.staffView(ctx, q, orderID[:])
		if err != nil {
			return err
		}

		err = s.Jobs().InsertConfirmationTx(
			ctx,
			tx,
			orderID,
			ConfirmationRegistered,
		)
		if err != nil {
			return fmt.Errorf(
				"queue confirmation of order %s: %w",
				orderID,
				err,
			)
		}

		return nil
	})
	if err != nil {
		return staffResponse{}, err
	}

	return view, nil
}

func (s server) createPending(
	ctx context.Context,
	q *database.Queries,
	create staffCreate,
) (uuid.UUID, error) {
	form, body := create.form, create.body

	err := s.replaceDraft(ctx, q, create.held, anyEmail)
	if err != nil {
		return uuid.UUID{}, err
	}

	sub, order, err := startRegistration(ctx, q, registrationStart{
		form: form,
		core: body.registrationCore,
		insertOrder: func(orderID, submissionID []byte) error {
			_, err := q.CreateOrder(ctx, database.CreateOrderParams{
				ID:           orderID,
				SubmissionID: submissionID,
				CurrencyCode: body.CurrencyCode,
			})
			if err != nil {
				return fmt.Errorf("create order: %w", err)
			}

			return nil
		},
	})
	if err != nil {
		return uuid.UUID{}, err
	}

	reg := registrationRef{form: form, sub: sub, order: order}
	if err := s.priceOrder(ctx, q, reg, body); err != nil {
		return uuid.UUID{}, err
	}

	return api.UUIDFromBytes(order.id)
}

func (s server) priceOrder(
	ctx context.Context,
	q *database.Queries,
	reg registrationRef,
	body adminCreateRequest,
) error {
	err := s.applySelection(ctx, q, reg, body.SelectionFields)
	if err != nil {
		return err
	}

	if err := applyOverrides(ctx, q, reg.order.id, body.Overrides); err != nil {
		return err
	}

	// Re-add automatic discounts so they are capped at the overridden prices.
	if err := q.ClearOrderDiscountItems(ctx, reg.order.id); err != nil {
		return fmt.Errorf("clear discount lines: %w", err)
	}

	if err := addEligibleDiscounts(ctx, q, reg, nil); err != nil {
		return err
	}

	if err := capAutomaticDiscounts(ctx, q, reg.order.id); err != nil {
		return err
	}

	_, err = refreshStatus(ctx, q, reg.order.id)

	return err
}

func applyOverrides(
	ctx context.Context,
	q *database.Queries,
	orderID []byte,
	overrides []priceOverride,
) error {
	if len(overrides) == 0 {
		return nil
	}

	var (
		items orderItems
		err   error
	)

	items.sessions, err = q.ListOrderSessionItems(ctx, orderID)
	if err != nil {
		return fmt.Errorf("list order session items: %w", err)
	}

	items.meals, err = q.ListOrderMealItems(ctx, orderID)
	if err != nil {
		return fmt.Errorf("list order meal items: %w", err)
	}

	for _, override := range overrides {
		if err := applyOverride(ctx, q, items, override); err != nil {
			return err
		}
	}

	return nil
}

// orderItems are the session and meal lines of an order.
type orderItems struct {
	sessions []database.OrderSessionItem
	meals    []database.OrderMealItem
}

func applyOverride(
	ctx context.Context,
	q *database.Queries,
	items orderItems,
	override priceOverride,
) error {
	for _, item := range items.sessions {
		if bytes.Equal(item.SessionID, override.ItemID[:]) {
			_, err := q.UpdateOrderSessionItem(
				ctx,
				database.UpdateOrderSessionItemParams{
					NameSnapshot:   item.NameSnapshot,
					UnitPriceCents: *override.PriceCents,
					ID:             item.ID,
				},
			)
			if err != nil {
				return fmt.Errorf(
					"override session %s price: %w",
					override.ItemID,
					err,
				)
			}

			return nil
		}
	}

	for _, item := range items.meals {
		if bytes.Equal(item.MealID, override.ItemID[:]) {
			_, err := q.UpdateOrderMealItem(
				ctx,
				database.UpdateOrderMealItemParams{
					NameSnapshot:   item.NameSnapshot,
					UnitPriceCents: *override.PriceCents,
					ID:             item.ID,
				},
			)
			if err != nil {
				return fmt.Errorf(
					"override meal %s price: %w",
					override.ItemID,
					err,
				)
			}

			return nil
		}
	}

	return ErrOverrideNotAdded
}
