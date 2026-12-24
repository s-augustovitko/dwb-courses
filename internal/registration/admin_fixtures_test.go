package registration_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/registration"
)

const (
	staffPath = "/api/v1/registration"

	staffSessionPEN  = 10000
	staffSession2PEN = 8000
	staffMealPEN     = 2000
	staffSessionUSD  = 3000
	staffOtherPEN    = 1500

	staffPending           = "PENDING"
	staffPartiallyPaid     = "PARTIALLY_PAID"
	staffPaid              = "PAID"
	staffPartiallyRefunded = "PARTIALLY_REFUNDED"
	staffRefunded          = "REFUNDED"
	staffCancelled         = "CANCELLED"
	staffDraft             = "DRAFT"

	staffFirstName  = "Ana"
	staffLastName   = "Pérez"
	staffDNILabel   = "DNI"
	staffRefundNote = "Devolución"

	staffCaseDraft         = "a draft"
	staffCasePaying        = "an online payment in progress"
	staffCaseMalformed     = "a malformed body"
	staffCaseCancelled     = "a cancelled order"
	staffCaseNoSession     = "no session"
	staffCaseUnknownIDType = "an unknown id type"
	staffCaseUnknownOrder  = "an unknown order"
)

// seededOrder and unknownOrder pick the order a Rejects case sends its request
// to: the one it seeded or one that does not exist.
func seededOrder(id uuid.UUID) uuid.UUID { return id }

func unknownOrder(uuid.UUID) uuid.UUID { return uuid.New() }

// staffQueued is one confirmation the fake jobs queued.
type staffQueued struct {
	OrderID uuid.UUID
	Kind    api.ConfirmationKind
}

// staffJobs is a fake api.Jobs: it records queued confirmations, or
// fails every insert when err is set.
type staffJobs struct {
	mu     sync.Mutex
	err    error
	queued []staffQueued
}

func (j *staffJobs) InsertConfirmationTx(
	_ context.Context,
	_ *sql.Tx,
	orderID uuid.UUID,
	kind api.ConfirmationKind,
) error {
	j.mu.Lock()
	defer j.mu.Unlock()

	if j.err != nil {
		return j.err
	}

	j.queued = append(j.queued, staffQueued{OrderID: orderID, Kind: kind})

	return nil
}

func (j *staffJobs) Queued() []staffQueued {
	j.mu.Lock()
	defer j.mu.Unlock()

	return append([]staffQueued(nil), j.queued...)
}

// newStaffApp mounts the registration routes with the fake jobs and no
// payment gateway.
func newStaffApp(t *testing.T, jobs *staffJobs) *apitest.App {
	t.Helper()

	return apitest.New(t, registration.Router, apitest.WithJobs(jobs))
}

func newStaffJobs() *staffJobs {
	return &staffJobs{mu: sync.Mutex{}, err: nil, queued: nil}
}

// staffForm is a form with PEN and USD, two sessions, a meal and discounts.
type staffForm struct {
	ID         uuid.UUID
	Session    uuid.UUID
	Session2   uuid.UUID
	Meal       uuid.UUID
	Other      uuid.UUID
	Inactive   uuid.UUID
	AllSession uuid.UUID
	DNI        uuid.UUID
	Passport   uuid.UUID
}

func seedStaffForm(t *testing.T, db *sql.DB) staffForm {
	t.Helper()

	form := staffForm{
		ID:         uuid.New(),
		Session:    uuid.New(),
		Session2:   uuid.New(),
		Meal:       uuid.New(),
		Other:      uuid.New(),
		Inactive:   uuid.New(),
		AllSession: uuid.New(),
		DNI:        uuid.Nil,
		Passport:   uuid.Nil,
	}
	date := time.Date(2030, 1, 10, 0, 0, 0, 0, time.UTC).Unix()

	staffExec(t, db,
		"INSERT INTO forms (id, title) VALUES (?, 'Curso')", form.ID[:])
	staffExec(t, db, "INSERT INTO form_currencies (form_id, currency_code) "+
		"VALUES (?, 'PEN'), (?, 'USD')", form.ID[:], form.ID[:])
	staffExec(t, db, "INSERT INTO sessions (id, form_id, name, sort_order, "+
		"session_date) VALUES (?, ?, 'Sesión 1', 0, ?), (?, ?, 'Sesión 2', 1, ?)",
		form.Session[:], form.ID[:], date, form.Session2[:], form.ID[:], date)
	staffExec(t, db, "INSERT INTO session_prices (session_id, currency_code, "+
		"amount_cents) VALUES (?, 'PEN', ?), (?, 'USD', ?), (?, 'PEN', ?)",
		form.Session[:], staffSessionPEN, form.Session[:], staffSessionUSD,
		form.Session2[:], staffSession2PEN)
	staffExec(t, db, "INSERT INTO meals (id, form_id, name, meal_date) "+
		"VALUES (?, ?, 'Almuerzo', ?)", form.Meal[:], form.ID[:], date)
	staffExec(t, db, "INSERT INTO meal_prices (meal_id, currency_code, "+
		"amount_cents) VALUES (?, 'PEN', ?)", form.Meal[:], staffMealPEN)
	staffExec(
		t,
		db,
		"INSERT INTO discounts (id, form_id, discount_type, name, "+
			"is_active) VALUES (?, ?, 'OTHER', 'Beca', TRUE), "+
			"(?, ?, 'OTHER', 'Vieja', FALSE), (?, ?, 'ALL_SESSIONS', 'Todas', TRUE)",
		form.Other[:],
		form.ID[:],
		form.Inactive[:],
		form.ID[:],
		form.AllSession[:],
		form.ID[:],
	)
	staffExec(
		t,
		db,
		"INSERT INTO discount_prices (discount_id, currency_code, "+
			"amount_cents) VALUES (?, 'PEN', ?), (?, 'PEN', ?), (?, 'PEN', ?)",
		form.Other[:],
		staffOtherPEN,
		form.Inactive[:],
		staffOtherPEN,
		form.AllSession[:],
		staffOtherPEN,
	)

	form.DNI = staffIDType(t, db, staffDNILabel)
	form.Passport = staffIDType(t, db, "Pasaporte")

	return form
}

func staffIDType(t *testing.T, db *sql.DB, label string) uuid.UUID {
	t.Helper()

	var id []byte
	if err := db.QueryRowContext(
		t.Context(),
		"SELECT id FROM id_types WHERE label = ?",
		label,
	).Scan(&id); err != nil {
		t.Fatalf("load id type %s: %v", label, err)
	}

	return uuid.UUID(id)
}

// staffOrder describes the order seedStaffOrder stores: Sesión 1 in PEN,
// paid in cash for PaidCents.
type staffOrder struct {
	Status    string
	Document  string
	PaidCents int64
	Pending   bool
}

// staffPendingOrder is an unpaid order that staff can edit.
func staffPendingOrder() staffOrder {
	return staffOrder{
		Status:    staffPending,
		Document:  testDocument,
		PaidCents: 0,
		Pending:   false,
	}
}

func seedStaffOrder(
	t *testing.T,
	db *sql.DB,
	form staffForm,
	order staffOrder,
) uuid.UUID {
	t.Helper()

	submissionID, orderID := uuid.New(), uuid.New()

	var pendingAt sql.NullInt64
	if order.Pending {
		pendingAt = sql.NullInt64{Int64: api.Now().Unix(), Valid: true}
	}

	staffExec(t, db, "INSERT INTO submissions (id, form_id, audience, "+
		"id_type_id, document_number, first_name, last_name, country_code, "+
		"phone_number, email, search_text) VALUES (?, ?, 'LOCAL', ?, ?, "+
		"'Ana', 'Pérez', '+51', '999999999', 'ana@example.com', ?)",
		submissionID[:], form.ID[:], form.DNI[:], order.Document,
		registration.SearchText(staffFirstName, staffLastName, order.Document,
			testEmail))
	staffExec(t, db, "INSERT INTO submission_sessions (submission_id, "+
		"session_id) VALUES (?, ?)", submissionID[:], form.Session[:])
	staffExec(t, db, "INSERT INTO orders (id, submission_id, currency_code, "+
		"status, payment_pending_at) VALUES (?, ?, 'PEN', ?, ?)",
		orderID[:], submissionID[:], order.Status, pendingAt)
	staffExec(t, db, "INSERT INTO order_session_items (id, order_id, "+
		"session_id, name_snapshot, unit_price_cents) "+
		"VALUES (?, ?, ?, 'Sesión 1', ?)",
		staffID(), orderID[:], form.Session[:], staffSessionPEN)

	if order.PaidCents > 0 {
		staffExec(t, db, "INSERT INTO payments (id, order_id, amount_cents, "+
			"method) VALUES (?, ?, ?, 'CASH')",
			staffID(), orderID[:], order.PaidCents)
	}

	return orderID
}

// staffID is a UUIDv7, so seeded rows sort before the ones a request adds.
func staffID() []byte {
	id := uuid.Must(uuid.NewV7())

	return id[:]
}

func staffExec(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()

	if _, err := db.ExecContext(t.Context(), query, args...); err != nil {
		t.Fatalf("exec %q: %v", query, err)
	}
}

// staffView is the staff registration view as the API answers it.
type staffView struct {
	OrderID      string          `json:"orderId"`
	FormID       string          `json:"formId"`
	FormTitle    string          `json:"formTitle"`
	Status       string          `json:"status"`
	CurrencyCode string          `json:"currencyCode"`
	TotalCents   int64           `json:"totalCents"`
	PaidCents    int64           `json:"paidCents"`
	BalanceCents int64           `json:"balanceCents"`
	FirstName    string          `json:"firstName"`
	Email        string          `json:"email"`
	IDTypeLabel  string          `json:"idTypeLabel"`
	Document     string          `json:"documentNumber"`
	Donation     int64           `json:"donationCents"`
	MaxDonation  int64           `json:"maxDonationCents"`
	Sessions     []staffLine     `json:"sessions"`
	Meals        []staffLine     `json:"meals"`
	Discounts    []staffLine     `json:"discounts"`
	Payments     []staffPayment  `json:"payments"`
	CancelledAt  json.RawMessage `json:"cancelledAt"`
}

type staffLine struct {
	Manual      bool   `json:"manual"`
	LineID      string `json:"lineId"`
	ItemID      string `json:"itemId"`
	Name        string `json:"name"`
	AmountCents int64  `json:"amountCents"`
}

type staffPayment struct {
	Method      string `json:"method"`
	AmountCents int64  `json:"amountCents"`
	Note        string `json:"note"`
}

// staffDecode decodes a successful staff view, failing the test otherwise.
func staffDecode(t *testing.T, res apitest.Response) staffView {
	t.Helper()

	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf("response = %d %s, want 200 Success", res.Status, res.Message)
	}

	var view staffView
	if err := json.Unmarshal(res.Data, &view); err != nil {
		t.Fatalf("decode staff view %s: %v", res.Data, err)
	}

	return view
}

// staffAdmin returns an app over a seeded form and an admin session cookie.
func staffAdmin(t *testing.T) (*apitest.App, *http.Cookie, staffForm) {
	t.Helper()

	app := newStaffApp(t, newStaffJobs())
	cookie, _ := app.Login(t, auth.RoleAdmin)

	return app, cookie, seedStaffForm(t, app.Server.DB())
}

// staffWant is the error a staff request named name must answer.
type staffWant struct {
	name    string
	status  int
	message api.ErrorType
}

func staffWantError(t *testing.T, res apitest.Response, want staffWant) {
	t.Helper()

	if res.Status != want.status || res.Message != string(want.message) {
		t.Errorf("%s = %d %s, want %d %s",
			want.name, res.Status, res.Message, want.status, want.message)
	}
}

func staffOrderPath(orderID uuid.UUID, suffix string) string {
	return staffPath + "/" + orderID.String() + suffix
}
