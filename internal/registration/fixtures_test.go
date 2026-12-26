package registration_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/config"
	"dwb-courses/internal/payments"
	"dwb-courses/internal/registration"
)

const (
	publicPath     = "/api/v1/public/registration"
	successMessage = "Success"

	maxDonationCents = 50000
	sessionPEN       = 10000
	sessionUSD       = 3000
	mealPEN          = 2500
	mealUSD          = 800

	testEmail    = "ana@example.com"
	maskedEmail  = "a***@example.com"
	provider     = "culqi"
	testDocument = "12345678"
	pen          = "PEN"
	usd          = "USD"
	local        = "LOCAL"
	foreigner    = "FOREIGNER"
	vegetarian   = "VEGETARIAN"

	// The kinds of item seedItem stores.
	sessionItem = "session"
	mealItem    = "meal"

	updateSessionPrices = "UPDATE session_prices SET amount_cents = ?"
)

var testTokenKey = bytes.Repeat([]byte{42}, 32)

// fakeJobs records the confirmations queued, or fails every insert once err is
// set.
type fakeJobs struct {
	mu     sync.Mutex
	err    error
	queued []queuedConfirmation
}

type queuedConfirmation struct {
	orderID uuid.UUID
	kind    api.ConfirmationKind
}

func (f *fakeJobs) InsertConfirmationTx(
	_ context.Context,
	_ *sql.Tx,
	orderID uuid.UUID,
	kind api.ConfirmationKind,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.err != nil {
		return f.err
	}

	f.queued = append(
		f.queued,
		queuedConfirmation{orderID: orderID, kind: kind},
	)

	return nil
}

func (f *fakeJobs) fail(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.err = err
}

func (f *fakeJobs) confirmations() []queuedConfirmation {
	f.mu.Lock()
	defer f.mu.Unlock()

	return append([]queuedConfirmation(nil), f.queued...)
}

// fakeGateway answers charges with result and chargeErr and charge lookups
// with details and detailsErr. Token ids start with tkn_, charge ids with chr_.
type fakeGateway struct {
	mu            sync.Mutex
	tokenEmailErr error
	result        payments.ChargeResult
	chargeErr     error
	details       payments.ChargeDetails
	detailsErr    error
	charges       []payments.ChargeRequest
	lookups       int
}

func (g *fakeGateway) Provider() string { return provider }

func (g *fakeGateway) ValidTokenID(id string) bool {
	return strings.HasPrefix(id, "tkn_")
}

func (g *fakeGateway) ValidChargeID(id string) bool {
	return strings.HasPrefix(id, "chr_")
}

func (g *fakeGateway) TokenEmail(context.Context, string) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	return "payer@example.com", g.tokenEmailErr
}

func (g *fakeGateway) Charge(
	_ context.Context,
	request payments.ChargeRequest,
) (payments.ChargeResult, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.charges = append(g.charges, request)

	return g.result, g.chargeErr
}

func (g *fakeGateway) GetCharge(
	context.Context,
	string,
) (payments.ChargeDetails, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.lookups++

	return g.details, g.detailsErr
}

func (g *fakeGateway) chargeRequests() []payments.ChargeRequest {
	g.mu.Lock()
	defer g.mu.Unlock()

	return append([]payments.ChargeRequest(nil), g.charges...)
}

func (g *fakeGateway) chargeLookups() int {
	g.mu.Lock()
	defer g.mu.Unlock()

	return g.lookups
}

// testApp is the registration routes with their fakes.
type testApp struct {
	*apitest.App

	jobs    *fakeJobs
	gateway *fakeGateway
}

func newTestApp(t *testing.T) testApp {
	t.Helper()

	jobs := &fakeJobs{mu: sync.Mutex{}, err: nil, queued: nil}
	gateway := &fakeGateway{
		mu:            sync.Mutex{},
		tokenEmailErr: nil,
		result: payments.ChargeResult{
			Status:      payments.ChargeSucceeded,
			ChargeID:    "chr_test",
			AmountCents: 0,
			UserMessage: "",
		},
		chargeErr: nil,
		details: payments.ChargeDetails{
			ID:           "",
			Paid:         false,
			AmountCents:  0,
			CurrencyCode: "",
			OrderID:      "",
		},
		detailsErr: nil,
		charges:    nil,
		lookups:    0,
	}

	app := apitest.New(
		t,
		registration.Router,
		apitest.WithJobs(jobs),
		apitest.WithGateway(gateway),
		apitest.WithConfig(func(cfg *config.Config) {
			cfg.Registration.TokenKey = testTokenKey
			cfg.Registration.MaxDonationCents = maxDonationCents
		}),
	)

	return testApp{App: app, jobs: jobs, gateway: gateway}
}

func (a testApp) exec(t *testing.T, query string, args ...any) {
	t.Helper()

	if _, err := a.Server.DB().ExecContext(
		t.Context(),
		query,
		args...); err != nil {
		t.Fatalf("exec %q: %v", query, err)
	}
}

// formOptions are the form flags a test needs; without flags the form is
// enabled and the registrant picks sessions and meals.
type formOptions struct {
	disabled        bool
	allSessions     bool
	allMeals        bool
	disableDonation bool
	showTravel      bool
	showEmergency   bool
	sessions        int
	meals           int
}

type formFlag int

const (
	flagDisabled formFlag = iota
	flagAllSessions
	flagAllMeals
	flagNoDonation
	flagTravel
	flagEmergency
)

func formWith(sessions, meals int, flags ...formFlag) formOptions {
	return formOptions{
		disabled:        slices.Contains(flags, flagDisabled),
		allSessions:     slices.Contains(flags, flagAllSessions),
		allMeals:        slices.Contains(flags, flagAllMeals),
		disableDonation: slices.Contains(flags, flagNoDonation),
		showTravel:      slices.Contains(flags, flagTravel),
		showEmergency:   slices.Contains(flags, flagEmergency),
		sessions:        sessions,
		meals:           meals,
	}
}

type testForm struct {
	id       uuid.UUID
	sessions []uuid.UUID
	meals    []uuid.UUID
}

// seedForm stores a form offering PEN and USD with sessions and meals priced
// at sessionPEN/sessionUSD and mealPEN/mealUSD.
func (a testApp) seedForm(t *testing.T, opts formOptions) testForm {
	t.Helper()

	form := testForm{id: uuid.New(), sessions: nil, meals: nil}
	a.exec(t,
		"INSERT INTO forms (id, title, is_enabled, disable_session_selection, "+
			"disable_meal_selection, disable_donation, "+
			"show_arrival_and_departure, show_emergency_contact) "+
			"VALUES (?, 'Curso', ?, ?, ?, ?, ?, ?)",
		form.id[:], !opts.disabled, opts.allSessions, opts.allMeals,
		opts.disableDonation, opts.showTravel, opts.showEmergency)
	a.exec(t,
		"INSERT INTO form_currencies (form_id, currency_code) "+
			"VALUES (?, 'PEN'), (?, 'USD')",
		form.id[:], form.id[:])

	for range opts.sessions {
		form.sessions = append(
			form.sessions,
			a.seedItem(t, form.id, sessionItem),
		)
	}

	for range opts.meals {
		form.meals = append(form.meals, a.seedItem(t, form.id, mealItem))
	}

	return form
}

func (a testApp) seedItem(
	t *testing.T,
	formID uuid.UUID,
	kind string,
) uuid.UUID {
	t.Helper()

	id := uuid.New()
	penCents, usdCents := sessionPEN, sessionUSD

	if kind == mealItem {
		penCents, usdCents = mealPEN, mealUSD
	}

	a.exec(t,
		"INSERT INTO "+kind+"s (id, form_id, name, "+kind+"_date) "+
			"VALUES (?, ?, ?, unixepoch())",
		id[:], formID[:], kind+" "+id.String()[:4])
	a.exec(
		t,
		"INSERT INTO "+kind+"_prices ("+kind+"_id, currency_code, amount_cents) "+
			"VALUES (?, 'PEN', ?), (?, 'USD', ?)",
		id[:],
		penCents,
		id[:],
		usdCents,
	)

	return id
}

func (a testApp) idTypeID(t *testing.T, label string) uuid.UUID {
	t.Helper()

	var raw []byte
	if err := a.Server.DB().QueryRowContext(
		t.Context(),
		"SELECT id FROM id_types WHERE label = ?",
		label,
	).Scan(&raw); err != nil {
		t.Fatalf("load id type %s: %v", label, err)
	}

	return uuid.UUID(raw)
}

// createBody is the POST /public/registration body.
type createBody struct {
	FormID            uuid.UUID   `json:"formId"`
	Audience          string      `json:"audience"`
	IDTypeID          uuid.UUID   `json:"idTypeId"`
	DocumentNumber    string      `json:"documentNumber"`
	FirstName         string      `json:"firstName"`
	LastName          string      `json:"lastName"`
	CountryCode       string      `json:"countryCode"`
	PhoneNumber       string      `json:"phoneNumber"`
	Email             string      `json:"email"`
	CurrencyCode      string      `json:"currencyCode"`
	SessionIDs        []uuid.UUID `json:"sessionIds"`
	MealIDs           []uuid.UUID `json:"mealIds"`
	DonationCents     int64       `json:"donationCents"`
	DietaryPreference string      `json:"dietaryPreference"`
	ArrivalDate       *int64      `json:"arrivalDate"`
	DepartureDate     *int64      `json:"departureDate"`

	InsuranceProvider           *string `json:"insuranceProvider"`
	InsurancePolicyNumber       *string `json:"insurancePolicyNumber"`
	EmergencyContactPhone       *string `json:"emergencyContactPhone"`
	EmergencyContactCountryCode *string `json:"emergencyContactCountryCode"`
	EmergencyContactName        *string `json:"emergencyContactName"`
	EmergencyContactEmail       *string `json:"emergencyContactEmail"`
}

const caseUnknownToken = "an unknown token"

// createdToken and unknownToken pick the token a Rejects case sends its request
// to: the created draft's or one that matches no registration.
func createdToken(token string) string { return token }

func unknownToken(string) string { return strings.Repeat("A", 43) }

// sendBody and sendMalformed pick what a Rejects case sends: its body or
// truncated JSON.
func sendBody(body any) any { return body }

func sendMalformed(any) any { return `{"formId":` }

// validBody is a LOCAL registration with a DNI choosing every session.
func (a testApp) validBody(t *testing.T, form testForm) createBody {
	t.Helper()

	return createBody{
		FormID:            form.id,
		Audience:          local,
		IDTypeID:          a.idTypeID(t, "DNI"),
		DocumentNumber:    testDocument,
		FirstName:         "Ana",
		LastName:          "Pérez",
		CountryCode:       "+51",
		PhoneNumber:       "999999999",
		Email:             testEmail,
		CurrencyCode:      pen,
		SessionIDs:        form.sessions,
		MealIDs:           nil,
		DonationCents:     0,
		DietaryPreference: "",
		ArrivalDate:       nil,
		DepartureDate:     nil,

		InsuranceProvider:           nil,
		InsurancePolicyNumber:       nil,
		EmergencyContactPhone:       nil,
		EmergencyContactCountryCode: nil,
		EmergencyContactName:        nil,
		EmergencyContactEmail:       nil,
	}
}

// cartJSON is a cart as the API answers it.
type cartJSON struct {
	OrderID        string     `json:"orderId"`
	FormID         string     `json:"formId"`
	Status         string     `json:"status"`
	Audience       string     `json:"audience"`
	CurrencyCode   string     `json:"currencyCode"`
	FirstName      string     `json:"firstName"`
	MaskedDocument string     `json:"maskedDocument"`
	MaskedEmail    string     `json:"maskedEmail"`
	Dietary        string     `json:"dietaryPreference"`
	TotalCents     int64      `json:"totalCents"`
	PaidCents      int64      `json:"paidCents"`
	PaymentPending bool       `json:"paymentPending"`
	OnlinePayable  bool       `json:"onlinePayable"`
	Sessions       []lineJSON `json:"sessions"`
	Meals          []lineJSON `json:"meals"`
	Discounts      []lineJSON `json:"discounts"`
	DonationCents  int64      `json:"donationCents"`
}

type lineJSON struct {
	ItemID      string `json:"itemId"`
	Name        string `json:"name"`
	AmountCents int64  `json:"amountCents"`
}

type createJSON struct {
	Token string   `json:"token"`
	Cart  cartJSON `json:"cart"`
}

func (a testApp) createDraft(t *testing.T, body createBody) createJSON {
	t.Helper()

	res := a.Do(t, apitest.Request{
		Method: http.MethodPost,
		Path:   publicPath,
		Body:   body,
		Cookie: nil,
	})
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf(
			"POST %s = %d %s, want 200",
			publicPath,
			res.Status,
			res.Message,
		)
	}

	var out createJSON
	decode(t, res, &out)

	return out
}

func (a testApp) submitDraft(t *testing.T, token string) {
	t.Helper()

	res := a.post(t, publicPath+"/"+token+"/submit", nil)
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf("submit = %d %s, want 200", res.Status, res.Message)
	}
}

func (a testApp) post(t *testing.T, path string, body any) apitest.Response {
	t.Helper()

	return a.Do(t, apitest.Request{
		Method: http.MethodPost,
		Path:   path,
		Body:   body,
		Cookie: nil,
	})
}

func (a testApp) get(t *testing.T, path string) apitest.Response {
	t.Helper()

	return a.Do(t, apitest.Request{
		Method: http.MethodGet,
		Path:   path,
		Body:   nil,
		Cookie: nil,
	})
}

func (a testApp) queryInt(t *testing.T, query string, args ...any) int64 {
	t.Helper()

	var n int64
	if err := a.Server.DB().QueryRowContext(
		t.Context(),
		query,
		args...).Scan(&n); err != nil {
		t.Fatalf("query %q: %v", query, err)
	}

	return n
}

func (a testApp) orderStatus(t *testing.T, orderID string) string {
	t.Helper()

	id := uuid.MustParse(orderID)

	var status string
	if err := a.Server.DB().QueryRowContext(
		t.Context(),
		"SELECT status FROM orders WHERE id = ?",
		id[:],
	).Scan(&status); err != nil {
		t.Fatalf("load status of %s: %v", orderID, err)
	}

	return status
}

func decode(t *testing.T, res apitest.Response, out any) {
	t.Helper()

	if err := json.Unmarshal(res.Data, out); err != nil {
		t.Fatalf("decode %s: %v", res.Data, err)
	}
}

// insertOrderWithID stores a form, a submission and the order orderID with
// the given token hash (NULL when not valid) and returns the order id.
func insertOrderWithID(
	t *testing.T,
	db *sql.DB,
	orderID uuid.UUID,
	tokenHash sql.NullString,
) []byte {
	t.Helper()

	formID, submissionID := uuid.New(), uuid.New()

	statements := []struct {
		query string
		args  []any
	}{
		{"INSERT INTO forms (id, title) VALUES (?, 'Curso')", []any{formID[:]}},
		{
			"INSERT INTO submissions (id, form_id, audience, id_type_id, " +
				"document_number, first_name, last_name, country_code, " +
				"phone_number, email) SELECT ?, ?, 'LOCAL', id, ?, 'Ana', " +
				"'Pérez', 'PE', '999999999', 'ana@example.com' " +
				"FROM id_types WHERE label = 'DNI'",
			[]any{
				submissionID[:],
				formID[:],
				strings.ToUpper(submissionID.String()[:8]),
			},
		},
		{
			"INSERT INTO orders (id, submission_id, currency_code, status, " +
				"access_token_hash) VALUES (?, ?, 'PEN', 'PENDING', ?)",
			[]any{orderID[:], submissionID[:], tokenHash},
		},
	}
	for _, s := range statements {
		if _, err := db.ExecContext(
			t.Context(),
			s.query,
			s.args...); err != nil {
			t.Fatalf("insert fixture: %v", err)
		}
	}

	return orderID[:]
}
