package registration

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/database"
)

// itemKind is what differs between the sessions and the meals of a form: the
// queries that link them to a submission and snapshot them into an order.
type itemKind struct {
	selectAll bool
	linkAll   func(ctx context.Context) error
	link      func(ctx context.Context, itemID uuid.UUID) error
	lines     func(ctx context.Context) (map[uuid.UUID][]byte, error)
	active    func(ctx context.Context) (map[uuid.UUID]bool, error)
	remove    func(ctx context.Context, itemID uuid.UUID, lineID []byte) error
	add       func(ctx context.Context, itemID uuid.UUID, price *int64) error
}

func sessionKind(
	q *database.Queries,
	form database.Form,
	sub database.Submission,
	order orderRef,
) itemKind {
	return itemKind{
		selectAll: form.DisableSessionSelection,
		linkAll:   linkAllSessions(q, form, sub, order),
		link:      linkSession(q, sub),
		lines:     sessionLines(q, order),
		active:    activeSessions(q, form),
		remove:    removeSession(q, sub),
		add:       addLine(sessionLineQueries(q, sub, order)),
	}
}

func mealKind(
	q *database.Queries,
	form database.Form,
	sub database.Submission,
	order orderRef,
) itemKind {
	return itemKind{
		selectAll: form.DisableMealSelection,
		linkAll:   linkAllMeals(q, form, sub, order),
		link:      linkMeal(q, sub),
		lines:     mealLines(q, order),
		active:    activeMeals(q, form),
		remove:    removeMeal(q, sub),
		add:       addLine(mealLineQueries(q, sub, order)),
	}
}

func linkAllSessions(
	q *database.Queries,
	form database.Form,
	sub database.Submission,
	order orderRef,
) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		return q.LinkAllActiveSessionsToSubmission(
			ctx,
			database.LinkAllActiveSessionsToSubmissionParams{
				SubmissionID: sub.ID,
				CurrencyCode: order.currency,
				FormID:       form.ID,
			},
		)
	}
}

func linkAllMeals(
	q *database.Queries,
	form database.Form,
	sub database.Submission,
	order orderRef,
) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		return q.LinkAllActiveMealsToSubmission(
			ctx,
			database.LinkAllActiveMealsToSubmissionParams{
				SubmissionID: sub.ID,
				CurrencyCode: order.currency,
				FormID:       form.ID,
			},
		)
	}
}

func linkSession(
	q *database.Queries, sub database.Submission,
) func(ctx context.Context, itemID uuid.UUID) error {
	return func(ctx context.Context, itemID uuid.UUID) error {
		return q.AddSubmissionSession(
			ctx,
			database.AddSubmissionSessionParams{
				SubmissionID: sub.ID, SessionID: itemID[:],
			},
		)
	}
}

func linkMeal(
	q *database.Queries, sub database.Submission,
) func(ctx context.Context, itemID uuid.UUID) error {
	return func(ctx context.Context, itemID uuid.UUID) error {
		return q.AddSubmissionMeal(
			ctx,
			database.AddSubmissionMealParams{
				SubmissionID: sub.ID, MealID: itemID[:],
			},
		)
	}
}

func sessionLines(
	q *database.Queries, order orderRef,
) func(ctx context.Context) (map[uuid.UUID][]byte, error) {
	return func(ctx context.Context) (map[uuid.UUID][]byte, error) {
		rows, err := q.ListOrderSessionItems(ctx, order.id)
		if err != nil {
			return nil, fmt.Errorf("list order sessions: %w", err)
		}

		return lineIndex(
			rows,
			func(row database.OrderSessionItem) ([]byte, []byte) {
				return row.SessionID, row.ID
			},
		)
	}
}

func mealLines(
	q *database.Queries, order orderRef,
) func(ctx context.Context) (map[uuid.UUID][]byte, error) {
	return func(ctx context.Context) (map[uuid.UUID][]byte, error) {
		rows, err := q.ListOrderMealItems(ctx, order.id)
		if err != nil {
			return nil, fmt.Errorf("list order meals: %w", err)
		}

		return lineIndex(
			rows,
			func(row database.OrderMealItem) ([]byte, []byte) {
				return row.MealID, row.ID
			},
		)
	}
}

func activeSessions(
	q *database.Queries, form database.Form,
) func(ctx context.Context) (map[uuid.UUID]bool, error) {
	return func(ctx context.Context) (map[uuid.UUID]bool, error) {
		rows, err := q.ListSessionsByForm(
			ctx,
			database.ListSessionsByFormParams{FormID: form.ID, IsActive: true},
		)
		if err != nil {
			return nil, fmt.Errorf("list active sessions: %w", err)
		}

		return idSet(rows, func(row database.Session) []byte {
			return row.ID
		})
	}
}

func activeMeals(
	q *database.Queries, form database.Form,
) func(ctx context.Context) (map[uuid.UUID]bool, error) {
	return func(ctx context.Context) (map[uuid.UUID]bool, error) {
		rows, err := q.ListMealsByForm(
			ctx,
			database.ListMealsByFormParams{FormID: form.ID, IsActive: true},
		)
		if err != nil {
			return nil, fmt.Errorf("list active meals: %w", err)
		}

		return idSet(rows, func(row database.Meal) []byte {
			return row.ID
		})
	}
}

func removeSession(
	q *database.Queries, sub database.Submission,
) func(ctx context.Context, itemID uuid.UUID, lineID []byte) error {
	return func(ctx context.Context, itemID uuid.UUID, lineID []byte) error {
		if err := errors.Join(
			q.DeleteOrderSessionItem(ctx, lineID),
			q.RemoveSubmissionSession(
				ctx,
				database.RemoveSubmissionSessionParams{
					SubmissionID: sub.ID, SessionID: itemID[:],
				},
			),
		); err != nil {
			return fmt.Errorf("remove session %s: %w", itemID, err)
		}

		return nil
	}
}

func removeMeal(
	q *database.Queries, sub database.Submission,
) func(ctx context.Context, itemID uuid.UUID, lineID []byte) error {
	return func(ctx context.Context, itemID uuid.UUID, lineID []byte) error {
		if err := errors.Join(
			q.DeleteOrderMealItem(ctx, lineID),
			q.RemoveSubmissionMeal(
				ctx,
				database.RemoveSubmissionMealParams{
					SubmissionID: sub.ID, MealID: itemID[:],
				},
			),
		); err != nil {
			return fmt.Errorf("remove meal %s: %w", itemID, err)
		}

		return nil
	}
}

func idSet[T any](
	rows []T, id func(T) []byte,
) (map[uuid.UUID]bool, error) {
	ids := make(map[uuid.UUID]bool, len(rows))
	for _, row := range rows {
		itemID, err := api.UUIDFromBytes(id(row))
		if err != nil {
			return nil, fmt.Errorf("read item id: %w", err)
		}

		ids[itemID] = true
	}

	return ids, nil
}

func lineIndex[T any](
	rows []T, ids func(T) (itemID, lineID []byte),
) (map[uuid.UUID][]byte, error) {
	index := make(map[uuid.UUID][]byte, len(rows))

	for _, row := range rows {
		rawItemID, lineID := ids(row)

		itemID, err := api.UUIDFromBytes(rawItemID)
		if err != nil {
			return nil, fmt.Errorf("read item id: %w", err)
		}

		index[itemID] = lineID
	}

	return index, nil
}
