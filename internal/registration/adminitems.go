package registration

import (
	"context"
	"database/sql"
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
	"dwb-courses/internal/validate"
)

type itemsRequest struct {
	validate.IDPath

	SessionIDs        []uuid.UUID     `json:"sessionIds"        validate:"unique,max=100,dive,required"`
	MealIDs           []uuid.UUID     `json:"mealIds"           validate:"unique,max=100,dive,required"`
	DietaryPreference string          `json:"dietaryPreference" validate:"omitempty,oneof=REGULAR VEGETARIAN"`
	Overrides         []priceOverride `json:"overrides"         validate:"max=200,unique=ItemID,dive"`
}

type itemChanges struct {
	add    []uuid.UUID
	remove map[uuid.UUID][]byte // item id -> order line id
}

// AdminEditItems replaces the selected sessions and meals; existing lines keep
// their price snapshots.
func (s server) AdminEditItems(c fiber.Ctx) error {
	var body itemsRequest
	if err := c.Bind().All(&body); err != nil {
		return api.Error(api.ErrorTypeBadRequest, err)
	}

	ctx, cancel := s.Cfg().MdCtx(c)
	defer cancel()

	view, err := s.changeOrder(ctx, s.Logger(c), orderEdit{
		orderID: body.ID,
		guard:   s.requireEditable,
		change: func(ctx context.Context, tx *sql.Tx, order database.GetOrderByIdRow) error {
			return editItems(ctx, database.New(tx), order, body)
		},
	})
	if err != nil {
		return adminEditItemsError(err)
	}

	return api.Success(c, view)
}

func adminEditItemsError(err error) error {
	switch {
	case errors.Is(err, ErrNotEditable):
		return api.Error(api.ErrorTypeConflict, err)
	case errors.Is(err, ErrInvalidSelection),
		errors.Is(err, ErrOverrideNotAdded):
		return api.Error(api.ErrorTypeBadRequest, err)
	default:
		return err
	}
}

func editItems(
	ctx context.Context,
	q *database.Queries,
	order database.GetOrderByIdRow,
	body itemsRequest,
) error {
	sub, form, err := loadSubmissionAndForm(ctx, q, order)
	if err != nil {
		return err
	}

	reg := registrationRef{
		form:  form,
		sub:   sub,
		order: orderRef{id: order.ID, currency: order.CurrencyCode},
	}

	keptSessions, err := replaceItems(ctx, q, reg, body)
	if err != nil {
		return err
	}

	if err := storeDietary(ctx, q, sub.ID, body.DietaryPreference); err != nil {
		return err
	}

	if err := syncAutomaticDiscounts(ctx, q, reg, keptSessions); err != nil {
		return err
	}

	_, err = refreshStatus(ctx, q, order.ID)

	return err
}

// replaceItems adds and removes what changed and reports whether the order
// still has sessions and kept every one the form offers.
func replaceItems(
	ctx context.Context,
	q *database.Queries,
	reg registrationRef,
	body itemsRequest,
) (bool, error) {
	sessions := sessionKind(q, reg.form, reg.sub, reg.order)
	meals := mealKind(q, reg.form, reg.sub, reg.order)

	sessionChanges, err := diffKind(ctx, sessions, body.SessionIDs)
	if err != nil {
		return false, err
	}

	mealChanges, err := diffKind(ctx, meals, body.MealIDs)
	if err != nil {
		return false, err
	}

	if err := requireEditedItems(reg.form, body, sessionChanges); err != nil {
		return false, err
	}

	prices, err := overridePrices(
		body.Overrides,
		sessionChanges.add,
		mealChanges.add,
	)
	if err != nil {
		return false, err
	}

	if err := applyChanges(ctx, sessions, sessionChanges, prices); err != nil {
		return false, err
	}

	if err := applyChanges(ctx, meals, mealChanges, prices); err != nil {
		return false, err
	}

	if len(body.SessionIDs) == 0 {
		return false, nil
	}

	return keepsOffered(ctx, sessions, sessionChanges)
}

// requireEditedItems rejects an order without items, or taking out the last
// session when the registrant picks them.
func requireEditedItems(
	form database.Form,
	body itemsRequest,
	sessions itemChanges,
) error {
	switch {
	case len(body.SessionIDs) > 0:
		return nil
	case !form.DisableSessionSelection && len(sessions.remove) > 0:
		return errNoSession
	case len(body.MealIDs) == 0:
		return errNoItems
	default:
		return nil
	}
}

// keepsOffered reports whether the changes remove no item the form still
// offers.
func keepsOffered(
	ctx context.Context,
	kind itemKind,
	changes itemChanges,
) (bool, error) {
	active, err := kind.active(ctx)
	if err != nil {
		return false, err
	}

	for id := range changes.remove {
		if active[id] {
			return false, nil
		}
	}

	return true, nil
}

// overridePrices indexes the overrides by item id; each must name an item this
// request adds.
func overridePrices(
	overrides []priceOverride,
	added ...[]uuid.UUID,
) (map[uuid.UUID]*int64, error) {
	addedIDs := make(map[uuid.UUID]bool)

	for _, ids := range added {
		for _, id := range ids {
			addedIDs[id] = true
		}
	}

	prices := make(map[uuid.UUID]*int64, len(overrides))

	for _, override := range overrides {
		if !addedIDs[override.ItemID] {
			return nil, ErrOverrideNotAdded
		}

		prices[override.ItemID] = override.PriceCents
	}

	return prices, nil
}

// diffKind compares the requested ids with the order's lines; lines already on
// the order stay allowed even if the item was deactivated since.
func diffKind(
	ctx context.Context,
	kind itemKind,
	requested []uuid.UUID,
) (itemChanges, error) {
	existing, err := kind.lines(ctx)
	if err != nil {
		return itemChanges{}, err
	}

	allowed, err := kind.active(ctx)
	if err != nil {
		return itemChanges{}, err
	}

	for id := range existing {
		allowed[id] = true
	}

	return diffItems(requested, existing, allowed)
}

func diffItems(
	requested []uuid.UUID,
	existing map[uuid.UUID][]byte,
	allowed map[uuid.UUID]bool,
) (itemChanges, error) {
	changes := itemChanges{add: nil, remove: make(map[uuid.UUID][]byte)}
	wanted := make(map[uuid.UUID]bool, len(requested))

	for _, id := range requested {
		if !allowed[id] {
			return itemChanges{}, errItemNotOffered
		}

		wanted[id] = true

		if _, found := existing[id]; !found {
			changes.add = append(changes.add, id)
		}
	}

	for id, line := range existing {
		if !wanted[id] {
			changes.remove[id] = line
		}
	}

	return changes, nil
}

func applyChanges(
	ctx context.Context,
	kind itemKind,
	changes itemChanges,
	prices map[uuid.UUID]*int64,
) error {
	for id, line := range changes.remove {
		if err := kind.remove(ctx, id, line); err != nil {
			return err
		}
	}

	for _, id := range changes.add {
		if err := kind.add(ctx, id, prices[id]); err != nil {
			return err
		}
	}

	return nil
}
