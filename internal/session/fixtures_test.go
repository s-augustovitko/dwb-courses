package session_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
)

// someDate is a date inside the allowed range as the API answers it;
// someDateLima is the same instant in UTC-5 and tooLate one past the window.
var (
	soon         = api.Now().AddDate(0, 1, 0).Truncate(time.Hour)
	someDate     = soon.Format(time.RFC3339)
	someDateLima = soon.In(time.FixedZone("", -5*60*60)).Format(time.RFC3339)
	tooLate      = api.Now().AddDate(1, 0, 2).Format(time.RFC3339)

	longAgo      = soon.AddDate(-3, 0, 0)
	oldDate      = longAgo.Format(time.RFC3339)
	oldDateLima  = longAgo.In(time.FixedZone("", -5*60*60)).Format(time.RFC3339)
	otherOldDate = longAgo.Add(time.Hour).Format(time.RFC3339)
)

const (
	successMessage = "Success"

	pen = "PEN"
	usd = "USD"
	eur = "EUR"

	storedAmount = 1000

	morning   = "Mañana"
	afternoon = "Tarde"
	existing  = "Existente"
	first     = "Primero"
	second    = "Segundo"
	inactive  = "Inactivo"

	caseNotStored = "a session not stored"
	caseOtherForm = "a session of another form"
)

// sessionJSON is a session as the API answers it.
type sessionJSON struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	HintText    string      `json:"hintText"`
	SortOrder   int64       `json:"sortOrder"`
	SessionDate string      `json:"sessionDate"`
	IsActive    bool        `json:"isActive"`
	Prices      []priceJSON `json:"prices"`
}

type priceJSON struct {
	CurrencyCode string `json:"currencyCode"`
	AmountCents  int64  `json:"amountCents"`
}

// fieldsBody is the body of create and update.
type fieldsBody struct {
	Name        string      `json:"name"`
	HintText    string      `json:"hintText"`
	SessionDate string      `json:"sessionDate,omitempty"`
	Prices      []priceJSON `json:"prices"`
}

// sessionRow is a session stored straight in the database.
type sessionRow struct {
	name      string
	sortOrder int64
	active    bool
}

func sessionPath(formID uuid.UUID) string {
	return "/api/v1/form/" + formID.String() + "/session"
}

func prices(penCents, usdCents int64) []priceJSON {
	return []priceJSON{
		{CurrencyCode: pen, AmountCents: penCents},
		{CurrencyCode: usd, AmountCents: usdCents},
	}
}

// newForm stores a form that offers PEN and USD and returns its id.
func newForm(t *testing.T, app *apitest.App) uuid.UUID {
	t.Helper()

	formID := uuid.New()
	for _, query := range []string{
		"INSERT INTO forms (id, title) VALUES (?, 'Curso')",
		"INSERT INTO form_currencies (form_id, currency_code) " +
			"VALUES (?1, 'PEN'), (?1, 'USD')",
	} {
		if _, err := app.Server.DB().ExecContext(
			t.Context(),
			query,
			formID[:],
		); err != nil {
			t.Fatalf("insert form: %v", err)
		}
	}

	return formID
}

// sameForm and otherForm pick the form a Rejects case sends its request to:
// the stored session's or another one.
func sameForm(_ *testing.T, _ *apitest.App, formID uuid.UUID) uuid.UUID {
	return formID
}

func otherForm(t *testing.T, app *apitest.App, _ uuid.UUID) uuid.UUID {
	t.Helper()

	return newForm(t, app)
}

// storedID, unknownID and invalidID pick the id a Rejects case sends: the
// stored session's, one that does not exist or one that is not a UUID.
func storedID(id uuid.UUID) string { return id.String() }

func unknownID(uuid.UUID) string { return uuid.NewString() }

func invalidID(uuid.UUID) string { return "not-a-uuid" }

// newSession stores a session of formID priced in PEN and USD.
func newSession(
	t *testing.T,
	app *apitest.App,
	formID uuid.UUID,
	row sessionRow,
) uuid.UUID {
	t.Helper()

	db := app.Server.DB()
	id := uuid.New()

	if _, err := db.ExecContext(
		t.Context(),
		"INSERT INTO sessions "+
			"(id, form_id, name, sort_order, session_date, is_active) "+
			"VALUES (?, ?, ?, ?, unixepoch(?), ?)",
		id[:], formID[:], row.name, row.sortOrder, someDate, row.active,
	); err != nil {
		t.Fatalf("insert session %q: %v", row.name, err)
	}

	if _, err := db.ExecContext(
		t.Context(),
		"INSERT INTO session_prices (session_id, currency_code, amount_cents) "+
			"VALUES (?1, 'PEN', ?2), (?1, 'USD', ?2)",
		id[:],
		storedAmount,
	); err != nil {
		t.Fatalf("insert prices of session %q: %v", row.name, err)
	}

	return id
}

// listSessions returns the sessions GET answers for formID and query.
func listSessions(
	t *testing.T,
	app *apitest.App,
	cookie *http.Cookie,
	path string,
) []sessionJSON {
	t.Helper()

	res := app.Do(t, apitest.Request{
		Method: http.MethodGet,
		Path:   path,
		Body:   nil,
		Cookie: cookie,
	})
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf("GET %s = %d %s, want 200", path, res.Status, res.Message)
	}

	var sessions []sessionJSON
	if err := json.Unmarshal(res.Data, &sessions); err != nil {
		t.Fatalf("decode sessions %s: %v", res.Data, err)
	}

	return sessions
}

func names(sessions []sessionJSON) []string {
	out := make([]string, 0, len(sessions))
	for _, d := range sessions {
		out = append(out, d.Name)
	}

	return out
}
