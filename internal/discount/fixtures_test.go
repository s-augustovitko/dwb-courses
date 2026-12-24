package discount_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
)

// cutoff is in the allowed range as the API answers it, cutoffLima the
// same instant in UTC-5, tooLate and longAgo outside it, yesterday inside it.
var (
	soon       = api.Now().AddDate(0, 1, 0).Truncate(time.Hour)
	yesterday  = api.Now().AddDate(0, 0, -1).Truncate(time.Hour)
	longAgo    = api.Now().AddDate(-2, 0, 0).Truncate(time.Hour)
	cutoff     = soon.Format(time.RFC3339)
	cutoffLima = soon.In(time.FixedZone("", -5*60*60)).Format(time.RFC3339)
	tooLate    = api.Now().AddDate(1, 0, 2).Format(time.RFC3339)
)

const (
	successMessage = "Success"

	pen = "PEN"
	usd = "USD"
	eur = "EUR"

	typeOther         = "OTHER"
	typeAllSessions   = "ALL_SESSIONS"
	typeEarlyBird     = "EARLY_BIRD"
	typeMealsIncluded = "MEALS_INCLUDED"

	storedAmount = 1000

	beca     = "Beca"
	comidas  = "Comidas"
	existing = "Existente"
	first    = "Primero"
	second   = "Segundo"
	inactive = "Inactivo"

	caseNotStored = "a discount not stored"
	caseOtherForm = "a discount of another form"
)

// discountJSON is a discount as the API answers it.
type discountJSON struct {
	ID           string      `json:"id"`
	DiscountType string      `json:"discountType"`
	Name         string      `json:"name"`
	HintText     string      `json:"hintText"`
	SortOrder    int64       `json:"sortOrder"`
	CutoffDate   string      `json:"cutoffDate"`
	IsActive     bool        `json:"isActive"`
	Prices       []priceJSON `json:"prices"`
}

type priceJSON struct {
	CurrencyCode string `json:"currencyCode"`
	AmountCents  int64  `json:"amountCents"`
}

// fieldsBody is the body of create and update.
type fieldsBody struct {
	DiscountType string      `json:"discountType"`
	Name         string      `json:"name"`
	HintText     string      `json:"hintText"`
	Prices       []priceJSON `json:"prices"`
	CutoffDate   string      `json:"cutoffDate,omitempty"`
}

// discountRow is a discount stored straight in the database.
type discountRow struct {
	name      string
	sortOrder int64
	active    bool
}

func discountPath(formID uuid.UUID) string {
	return "/api/v1/form/" + formID.String() + "/discount"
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
// the stored discount's or another one.
func sameForm(_ *testing.T, _ *apitest.App, formID uuid.UUID) uuid.UUID {
	return formID
}

func otherForm(t *testing.T, app *apitest.App, _ uuid.UUID) uuid.UUID {
	t.Helper()

	return newForm(t, app)
}

// storedID, unknownID and invalidID pick the id a Rejects case sends: the
// stored discount's, one that does not exist or one that is not a UUID.
func storedID(id uuid.UUID) string { return id.String() }

func unknownID(uuid.UUID) string { return uuid.NewString() }

func invalidID(uuid.UUID) string { return "not-a-uuid" }

// newDiscount stores an OTHER discount of formID priced in PEN and USD.
func newDiscount(
	t *testing.T,
	app *apitest.App,
	formID uuid.UUID,
	row discountRow,
) uuid.UUID {
	t.Helper()

	db := app.Server.DB()
	id := uuid.New()

	if _, err := db.ExecContext(
		t.Context(),
		"INSERT INTO discounts "+
			"(id, form_id, discount_type, name, sort_order, is_active) "+
			"VALUES (?, ?, 'OTHER', ?, ?, ?)",
		id[:], formID[:], row.name, row.sortOrder, row.active,
	); err != nil {
		t.Fatalf("insert discount %q: %v", row.name, err)
	}

	if _, err := db.ExecContext(
		t.Context(),
		"INSERT INTO discount_prices (discount_id, currency_code, amount_cents) "+
			"VALUES (?1, 'PEN', ?2), (?1, 'USD', ?2)",
		id[:],
		storedAmount,
	); err != nil {
		t.Fatalf("insert prices of discount %q: %v", row.name, err)
	}

	return id
}

// listDiscounts returns the discounts GET answers for formID and query.
func listDiscounts(
	t *testing.T,
	app *apitest.App,
	cookie *http.Cookie,
	path string,
) []discountJSON {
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

	var discounts []discountJSON
	if err := json.Unmarshal(res.Data, &discounts); err != nil {
		t.Fatalf("decode discounts %s: %v", res.Data, err)
	}

	return discounts
}

func names(discounts []discountJSON) []string {
	out := make([]string, 0, len(discounts))
	for _, d := range discounts {
		out = append(out, d.Name)
	}

	return out
}
