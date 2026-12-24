package registration

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"dwb-courses/internal/database"
)

// lineQueries are the queries that add one kind of item (sessions or meals)
// to an order and link it to the submission.
type lineQueries struct {
	name  func(ctx context.Context, itemID []byte) (string, error)
	price func(ctx context.Context, itemID []byte) (int64, error)
	store func(ctx context.Context, line newLine) error
}

// newLine is an order line to store, with its catalog name and price.
type newLine struct {
	id, itemID []byte
	name       string
	cents      int64
}

// addLine adds an item to the order at the staff override price, else its
// price in the order currency; a missing price is sql.ErrNoRows.
func addLine(
	queries lineQueries,
) func(ctx context.Context, itemID uuid.UUID, price *int64) error {
	return func(ctx context.Context, itemID uuid.UUID, price *int64) error {
		name, err := queries.name(ctx, itemID[:])
		if err != nil {
			return fmt.Errorf("load item %s: %w", itemID, err)
		}

		var cents int64
		if price != nil {
			cents = *price
		} else if cents, err = queries.price(ctx, itemID[:]); err != nil {
			return fmt.Errorf("load price of item %s: %w", itemID, err)
		}

		lineID, err := uuid.NewV7()
		if err != nil {
			return fmt.Errorf("new line id: %w", err)
		}

		line := newLine{
			id:     lineID[:],
			itemID: itemID[:],
			name:   name,
			cents:  cents,
		}
		if err := queries.store(ctx, line); err != nil {
			return fmt.Errorf("create line: %w", err)
		}

		return nil
	}
}

func sessionLineQueries(
	q *database.Queries, sub database.Submission, order orderRef,
) lineQueries {
	return lineQueries{
		name: func(ctx context.Context, itemID []byte) (string, error) {
			session, err := q.GetSessionById(ctx, itemID)

			return session.Name, err
		},
		price: func(ctx context.Context, itemID []byte) (int64, error) {
			row, err := q.GetSessionPrice(ctx, database.GetSessionPriceParams{
				SessionID: itemID, CurrencyCode: order.currency,
			})

			return row.AmountCents, err
		},
		store: storeSessionLine(q, sub, order),
	}
}

func mealLineQueries(
	q *database.Queries, sub database.Submission, order orderRef,
) lineQueries {
	return lineQueries{
		name: func(ctx context.Context, itemID []byte) (string, error) {
			meal, err := q.GetMealById(ctx, itemID)

			return meal.Name, err
		},
		price: func(ctx context.Context, itemID []byte) (int64, error) {
			row, err := q.GetMealPrice(ctx, database.GetMealPriceParams{
				MealID: itemID, CurrencyCode: order.currency,
			})

			return row.AmountCents, err
		},
		store: storeMealLine(q, sub, order),
	}
}

func storeSessionLine(
	q *database.Queries, sub database.Submission, order orderRef,
) func(ctx context.Context, line newLine) error {
	return func(ctx context.Context, line newLine) error {
		_, err := q.CreateOrderSessionItem(
			ctx,
			database.CreateOrderSessionItemParams{
				ID: line.id, OrderID: order.id, SessionID: line.itemID,
				NameSnapshot: line.name, UnitPriceCents: line.cents,
			},
		)
		if err != nil {
			return err
		}

		return q.AddSubmissionSession(ctx, database.AddSubmissionSessionParams{
			SubmissionID: sub.ID, SessionID: line.itemID,
		})
	}
}

func storeMealLine(
	q *database.Queries, sub database.Submission, order orderRef,
) func(ctx context.Context, line newLine) error {
	return func(ctx context.Context, line newLine) error {
		_, err := q.CreateOrderMealItem(ctx, database.CreateOrderMealItemParams{
			ID: line.id, OrderID: order.id, MealID: line.itemID,
			NameSnapshot: line.name, UnitPriceCents: line.cents,
		})
		if err != nil {
			return err
		}

		return q.AddSubmissionMeal(ctx, database.AddSubmissionMealParams{
			SubmissionID: sub.ID, MealID: line.itemID,
		})
	}
}
