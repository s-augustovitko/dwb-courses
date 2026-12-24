package dashboard_test

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/apitest"
)

const day = 86400

// order is one registration a test stores: its form, status, currency and
// what it bought and paid.
type order struct {
	formID       uuid.UUID
	status       string
	currency     string
	sessionID    uuid.UUID
	sessionCents int64
	mealID       uuid.UUID
	mealCents    int64
	dietary      sql.NullString
	payment      string
	paidCents    int64
}

// insertForm stores a form with one session and one meal and returns the ids.
func insertForm(
	t *testing.T,
	app *apitest.App,
	title string,
	date int64,
) (uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()

	formID, sessionID, mealID := uuid.New(), uuid.New(), uuid.New()
	exec(
		t,
		app,
		"INSERT INTO forms (id, title) VALUES (?, ?)",
		formID[:],
		title,
	)
	exec(t, app,
		"INSERT INTO sessions (id, form_id, name, session_date) "+
			"VALUES (?, ?, ?, ?)",
		sessionID[:], formID[:], "Sesión "+title, date)
	exec(t, app,
		"INSERT INTO meals (id, form_id, name, meal_date) VALUES (?, ?, ?, ?)",
		mealID[:], formID[:], "Almuerzo "+title, date)

	return formID, sessionID, mealID
}

// insertOrder stores the submission, order, items and payment o describes.
func insertOrder(t *testing.T, app *apitest.App, o order) {
	t.Helper()

	submissionID, orderID := uuid.New(), uuid.New()
	exec(t, app,
		"INSERT INTO submissions (id, form_id, audience, dietary_preference, "+
			"id_type_id, document_number, first_name, last_name, "+
			"country_code, phone_number, email) SELECT ?, ?, 'LOCAL', ?, id, "+
			"?, 'Ana', 'Pérez', 'PE', '999999999', 'ana@example.com' "+
			"FROM id_types WHERE label = 'DNI'",
		submissionID[:], o.formID[:], o.dietary,
		strings.ToUpper(submissionID.String()[:8]))
	exec(t, app,
		"INSERT INTO orders (id, submission_id, currency_code, status) "+
			"VALUES (?, ?, ?, ?)",
		orderID[:], submissionID[:], o.currency, o.status)

	if o.sessionCents > 0 {
		itemID := uuid.New()
		exec(t, app,
			"INSERT INTO order_session_items (id, order_id, session_id, "+
				"name_snapshot, unit_price_cents) VALUES (?, ?, ?, 'S', ?)",
			itemID[:], orderID[:], o.sessionID[:], o.sessionCents)
	}

	if o.mealCents > 0 {
		itemID := uuid.New()
		exec(t, app,
			"INSERT INTO order_meal_items (id, order_id, meal_id, "+
				"name_snapshot, unit_price_cents) VALUES (?, ?, ?, 'M', ?)",
			itemID[:], orderID[:], o.mealID[:], o.mealCents)
	}

	if o.paidCents > 0 {
		paymentID := uuid.New()
		exec(t, app,
			"INSERT INTO payments (id, order_id, amount_cents, method, "+
				"provider_reference) VALUES (?, ?, ?, ?, ?)",
			paymentID[:], orderID[:], o.paidCents, o.payment,
			"chr_live_"+paymentID.String()[:8])
	}
}

func exec(t *testing.T, app *apitest.App, query string, args ...any) {
	t.Helper()

	if _, err := app.Server.DB().
		ExecContext(t.Context(), query, args...); err != nil {
		t.Fatalf("insert fixture %q: %v", query, err)
	}
}

// seedTwoForms stores a PEN course with a pending, a draft and a cancelled
// order, and a USD course with a paid order; it returns both form ids.
func seedTwoForms(t *testing.T, app *apitest.App) (uuid.UUID, uuid.UUID) {
	t.Helper()

	lima, limaSession, limaMeal := insertForm(t, app, "Lima", day)
	cusco, cuscoSession, cuscoMeal := insertForm(t, app, "Cusco", 2*day)

	vegetarian := sql.NullString{String: "VEGETARIAN", Valid: true}
	for _, status := range []string{"PENDING", "DRAFT", "CANCELLED"} {
		insertOrder(t, app, order{
			formID:       lima,
			status:       status,
			currency:     "PEN",
			sessionID:    limaSession,
			sessionCents: 1000,
			mealID:       limaMeal,
			mealCents:    500,
			dietary:      vegetarian,
			payment:      "CASH",
			paidCents:    700,
		})
	}

	insertOrder(t, app, order{
		formID:       cusco,
		status:       "PAID",
		currency:     "USD",
		sessionID:    cuscoSession,
		sessionCents: 2000,
		mealID:       cuscoMeal,
		mealCents:    0,
		dietary:      sql.NullString{String: "", Valid: false},
		payment:      "ONLINE_PAYMENT",
		paidCents:    2000,
	})

	return lima, cusco
}
