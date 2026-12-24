package meal_test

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

	morning   = "Desayuno"
	afternoon = "Almuerzo"
	existing  = "Existente"
	first     = "Primero"
	second    = "Segundo"
	inactive  = "Inactivo"

	caseNotStored = "a meal not stored"
	caseOtherForm = "a meal of another form"
)

// mealJSON is a meal as the API answers it.
type mealJSON struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	HintText  string      `json:"hintText"`
	SortOrder int64       `json:"sortOrder"`
	MealDate  string      `json:"mealDate"`
	IsActive  bool        `json:"isActive"`
	Prices    []priceJSON `json:"prices"`
}

type priceJSON struct {
	CurrencyCode string `json:"currencyCode"`
	AmountCents  int64  `json:"amountCents"`
}

// fieldsBody is the body of create and update.
type fieldsBody struct {
	Name     string      `json:"name"`
	HintText string      `json:"hintText"`
	MealDate string      `json:"mealDate,omitempty"`
	Prices   []priceJSON `json:"prices"`
}

// mealRow is a meal stored straight in the database.
type mealRow struct {
	name      string
	sortOrder int64
	active    bool
}

func mealPath(formID uuid.UUID) string {
	return "/api/v1/form/" + formID.String() + "/meal"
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
// the stored meal's or another one.
func sameForm(_ *testing.T, _ *apitest.App, formID uuid.UUID) uuid.UUID {
	return formID
}

func otherForm(t *testing.T, app *apitest.App, _ uuid.UUID) uuid.UUID {
	t.Helper()

	return newForm(t, app)
}

// storedID, unknownID and invalidID pick the id a Rejects case sends: the
// stored meal's, one that does not exist or one that is not a UUID.
func storedID(id uuid.UUID) string { return id.String() }

func unknownID(uuid.UUID) string { return uuid.NewString() }

func invalidID(uuid.UUID) string { return "not-a-uuid" }

// newMeal stores a meal of formID priced in PEN and USD.
func newMeal(
	t *testing.T,
	app *apitest.App,
	formID uuid.UUID,
	row mealRow,
) uuid.UUID {
	t.Helper()

	db := app.Server.DB()
	id := uuid.New()

	if _, err := db.ExecContext(
		t.Context(),
		"INSERT INTO meals "+
			"(id, form_id, name, sort_order, meal_date, is_active) "+
			"VALUES (?, ?, ?, ?, unixepoch(?), ?)",
		id[:], formID[:], row.name, row.sortOrder, someDate, row.active,
	); err != nil {
		t.Fatalf("insert meal %q: %v", row.name, err)
	}

	if _, err := db.ExecContext(
		t.Context(),
		"INSERT INTO meal_prices (meal_id, currency_code, amount_cents) "+
			"VALUES (?1, 'PEN', ?2), (?1, 'USD', ?2)",
		id[:],
		storedAmount,
	); err != nil {
		t.Fatalf("insert prices of meal %q: %v", row.name, err)
	}

	return id
}

// listMeals returns the meals GET answers for formID and query.
func listMeals(
	t *testing.T,
	app *apitest.App,
	cookie *http.Cookie,
	path string,
) []mealJSON {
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

	var meals []mealJSON
	if err := json.Unmarshal(res.Data, &meals); err != nil {
		t.Fatalf("decode meals %s: %v", res.Data, err)
	}

	return meals
}

func names(meals []mealJSON) []string {
	out := make([]string, 0, len(meals))
	for _, d := range meals {
		out = append(out, d.Name)
	}

	return out
}
