package publicform_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
)

type detailJSON struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`

	ShowArrivalAndDeparture bool `json:"showArrivalAndDeparture"`
	ShowInsurance           bool `json:"showInsurance"`
	ShowEmergencyContact    bool `json:"showEmergencyContact"`

	DisableSessionSelection bool  `json:"disableSessionSelection"`
	DisableMealSelection    bool  `json:"disableMealSelection"`
	DisableDonation         bool  `json:"disableDonation"`
	MaxDonationCents        int64 `json:"maxDonationCents"`

	Currencies []currencyJSON `json:"currencies"`
	IDTypes    []idTypeJSON   `json:"idTypes"`
	Sessions   []optionJSON   `json:"sessions"`
	Meals      []optionJSON   `json:"meals"`
	Discounts  []discountJSON `json:"discounts"`
}

type currencyJSON struct {
	Code        string `json:"code"`
	DisplayName string `json:"displayName"`
	IsDefault   bool   `json:"isDefault"`
}

type idTypeJSON struct {
	Label        string `json:"label"`
	AllowLetters bool   `json:"allowLetters"`
	MaxLen       int64  `json:"maxLen"`
}

type priceJSON struct {
	CurrencyCode string `json:"currencyCode"`
	AmountCents  int64  `json:"amountCents"`
}

type optionJSON struct {
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	HintText string      `json:"hintText"`
	Date     time.Time   `json:"date"`
	Prices   []priceJSON `json:"prices"`
}

type discountJSON struct {
	ID           string      `json:"id"`
	DiscountType string      `json:"discountType"`
	Name         string      `json:"name"`
	HintText     string      `json:"hintText"`
	CutoffDate   *time.Time  `json:"cutoffDate"`
	Prices       []priceJSON `json:"prices"`
}

// itemRow is a session or meal (table) of the only form to store, with its
// prices.
type itemRow struct {
	table  string
	item   optionJSON
	active bool
}

func insertItem(t *testing.T, app *apitest.App, row itemRow) {
	t.Helper()

	table, item := row.table, row.item
	id := uuid.MustParse(item.ID)
	exec(
		t,
		app,
		"INSERT INTO "+table+"s (id, form_id, name, hint_text, sort_order, "+table+
			"_date, is_active) VALUES (?, (SELECT id FROM forms), ?, ?, "+
			"(SELECT COUNT(*) FROM "+table+"s), ?, ?)",
		id[:],
		item.Name,
		item.HintText,
		item.Date.Unix(),
		row.active,
	)

	for _, price := range item.Prices {
		exec(
			t,
			app,
			"INSERT INTO "+table+"_prices ("+table+"_id, currency_code, amount_cents) "+
				"VALUES (?, ?, ?)",
			id[:],
			price.CurrencyCode,
			price.AmountCents,
		)
	}
}

// insertDiscount stores a discount of the only form with its prices.
func insertDiscount(
	t *testing.T,
	app *apitest.App,
	discount discountJSON,
	active bool,
) {
	t.Helper()

	var cutoff any
	if discount.CutoffDate != nil {
		cutoff = discount.CutoffDate.Unix()
	}

	id := uuid.MustParse(discount.ID)
	exec(
		t,
		app,
		"INSERT INTO discounts (id, form_id, discount_type, name, hint_text, "+
			"sort_order, cutoff_date, is_active) VALUES (?, (SELECT id FROM forms), "+
			"?, ?, ?, (SELECT COUNT(*) FROM discounts), ?, ?)",
		id[:],
		discount.DiscountType,
		discount.Name,
		discount.HintText,
		cutoff,
		active,
	)

	for _, price := range discount.Prices {
		exec(
			t,
			app,
			"INSERT INTO discount_prices (discount_id, currency_code, amount_cents) "+
				"VALUES (?, ?, ?)",
			id[:],
			price.CurrencyCode,
			price.AmountCents,
		)
	}
}

func newOption(name string, unixDate int64, prices ...priceJSON) optionJSON {
	return optionJSON{
		ID:       uuid.NewString(),
		Name:     name,
		HintText: "Pista de " + name,
		Date:     api.FromUnix(unixDate),
		Prices:   prices,
	}
}

func newDiscount(
	discountType string,
	cutoff *time.Time,
	prices ...priceJSON,
) discountJSON {
	return discountJSON{
		ID:           uuid.NewString(),
		DiscountType: discountType,
		Name:         "Descuento " + discountType,
		HintText:     "",
		CutoffDate:   cutoff,
		Prices:       prices,
	}
}

func TestGetAnswersWhatTheFormOffers(t *testing.T) {
	t.Parallel()

	app := newApp(t)
	exec(
		t,
		app,
		"INSERT INTO currencies (code, display_name, is_active) VALUES ('EUR', 'Euros', FALSE)",
	)
	exec(
		t,
		app,
		"INSERT INTO id_types (id, label, is_active) VALUES (randomblob(16), 'Antiguo', FALSE)",
	)

	formID := insertForm(
		t,
		app,
		formRow{
			title:   "Retiro ☀ de verano",
			enabled: true,
			codes:   []string{usd, pen, eur},
		},
	)
	app.Server.Cfg().Registration.MaxDonationCents = 7000

	solesOnly := priceJSON{CurrencyCode: pen, AmountCents: 10000}
	session := newOption(
		"Sesión 1",
		firstCreatedAt,
		solesOnly,
		priceJSON{CurrencyCode: eur, AmountCents: 1},
	)
	free := newOption("Sesión gratis", firstCreatedAt+day)
	meal := newOption(
		"Almuerzo",
		firstCreatedAt,
		priceJSON{CurrencyCode: usd, AmountCents: 0},
	)

	insertItem(
		t,
		app,
		itemRow{table: sessionTable, item: session, active: true},
	)
	insertItem(
		t,
		app,
		itemRow{
			table:  "session",
			item:   newOption("Inactiva", firstCreatedAt, solesOnly),
			active: false,
		},
	)
	insertItem(t, app, itemRow{table: sessionTable, item: free, active: true})
	insertItem(t, app, itemRow{table: mealTable, item: meal, active: true})

	future := api.FromUnix(api.Now().Unix() + day)
	past := api.FromUnix(api.Now().Unix() - day)
	earlyBird := newDiscount("EARLY_BIRD", &future, solesOnly)
	allSessions := newDiscount(
		"ALL_SESSIONS",
		nil,
		solesOnly,
		priceJSON{CurrencyCode: eur, AmountCents: 2},
	)

	insertDiscount(t, app, earlyBird, true)
	insertDiscount(t, app, newDiscount("EARLY_BIRD", &past, solesOnly), true)
	insertDiscount(t, app, newDiscount("OTHER", nil, solesOnly), true)
	insertDiscount(t, app, newDiscount("MEALS_INCLUDED", nil, solesOnly), false)
	insertDiscount(
		t,
		app,
		newDiscount(
			"MEALS_INCLUDED",
			nil,
			priceJSON{CurrencyCode: eur, AmountCents: 3},
		),
		true,
	)
	insertDiscount(t, app, allSessions, true)

	res := app.Do(t, apitest.Request{
		Method: http.MethodGet,
		Path:   formPath + "/" + formID.String(),
		Body:   nil,
		Cookie: nil,
	})
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf("GET form = %d %s, want 200 Success", res.Status, res.Message)
	}

	var got detailJSON
	if err := json.Unmarshal(res.Data, &got); err != nil {
		t.Fatalf("decode form %s: %v", res.Data, err)
	}

	session.Prices = []priceJSON{solesOnly}
	free.Prices = []priceJSON{}
	allSessions.Prices = []priceJSON{solesOnly}

	want := detailJSON{
		ID:                      formID.String(),
		Title:                   "Retiro ☀ de verano",
		Description:             "Descripción",
		ShowArrivalAndDeparture: false,
		ShowInsurance:           true,
		ShowEmergencyContact:    false,
		DisableSessionSelection: false,
		DisableMealSelection:    false,
		DisableDonation:         true,
		MaxDonationCents:        7000,
		Currencies: []currencyJSON{
			{Code: pen, DisplayName: "Soles", IsDefault: true},
			{Code: usd, DisplayName: "Dólares", IsDefault: false},
		},
		IDTypes: []idTypeJSON{
			{Label: "DNI", AllowLetters: false, MaxLen: 8},
			{Label: "CE", AllowLetters: true, MaxLen: 12},
			{Label: "Pasaporte", AllowLetters: true, MaxLen: 12},
		},
		Sessions:  []optionJSON{session, free},
		Meals:     []optionJSON{meal},
		Discounts: []discountJSON{earlyBird, allSessions},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GET form =\n%+v\nwant\n%+v", got, want)
	}
}

func TestGetListsPricesInCurrencyOrder(t *testing.T) {
	t.Parallel()

	app := newApp(t)
	// ARS sorts first by code but last by the currencies' display order.
	exec(
		t,
		app,
		"INSERT INTO currencies (code, display_name, sort_order) VALUES ('ARS', 'Pesos', 2)",
	)

	formID := insertForm(
		t,
		app,
		formRow{
			title:   "Retiro",
			enabled: true,
			codes:   []string{ars, usd, pen},
		},
	)

	inserted := []priceJSON{
		{CurrencyCode: usd, AmountCents: 2},
		{CurrencyCode: ars, AmountCents: 3},
		{CurrencyCode: pen, AmountCents: 1},
	}
	insertItem(
		t,
		app,
		itemRow{
			table:  "session",
			item:   newOption("Sesión", firstCreatedAt, inserted...),
			active: true,
		},
	)
	insertItem(
		t,
		app,
		itemRow{
			table:  "meal",
			item:   newOption("Almuerzo", firstCreatedAt, inserted...),
			active: true,
		},
	)
	insertDiscount(t, app, newDiscount("ALL_SESSIONS", nil, inserted...), true)

	res := app.Do(t, apitest.Request{
		Method: http.MethodGet,
		Path:   formPath + "/" + formID.String(),
		Body:   nil,
		Cookie: nil,
	})
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf("GET form = %d %s, want 200 Success", res.Status, res.Message)
	}

	var got detailJSON
	if err := json.Unmarshal(res.Data, &got); err != nil {
		t.Fatalf("decode form %s: %v", res.Data, err)
	}

	if len(got.Sessions) != 1 || len(got.Meals) != 1 ||
		len(got.Discounts) != 1 {
		t.Fatalf("GET form = %+v, want one session, meal and discount", got)
	}

	want := []priceJSON{
		{CurrencyCode: pen, AmountCents: 1},
		{CurrencyCode: usd, AmountCents: 2},
		{CurrencyCode: ars, AmountCents: 3},
	}

	tests := []struct {
		name   string
		prices []priceJSON
	}{
		{"session prices", got.Sessions[0].Prices},
		{"meal prices", got.Meals[0].Prices},
		{"discount prices", got.Discounts[0].Prices},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if !reflect.DeepEqual(tt.prices, want) {
				t.Errorf("%s = %+v, want %+v", tt.name, tt.prices, want)
			}
		})
	}
}

// storedPath, unknownPath and invalidPath pick the form a Rejects case asks
// for: the stored one, one that does not exist or one whose id is not a UUID.
func storedPath(formID uuid.UUID) string {
	return formPath + "/" + formID.String()
}

func unknownPath(uuid.UUID) string { return formPath + "/" + uuid.NewString() }

func invalidPath(uuid.UUID) string { return formPath + "/not-a-uuid" }

func TestGetRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		enabled     bool
		codes       []string
		path        func(formID uuid.UUID) string
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"a disabled form",
			false,
			[]string{pen},
			storedPath,
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"a form without currencies",
			true,
			nil,
			storedPath,
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"a form with only inactive currencies",
			true,
			[]string{eur},
			storedPath,
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"an unknown form",
			true,
			[]string{pen},
			unknownPath,
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"an invalid id",
			true,
			[]string{pen},
			invalidPath,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newApp(t)
			exec(
				t,
				app,
				"INSERT INTO currencies (code, display_name, is_active) VALUES ('EUR', 'Euros', FALSE)",
			)

			path := tt.path(insertForm(
				t,
				app,
				formRow{title: "Curso", enabled: tt.enabled, codes: tt.codes},
			))

			res := app.Do(t, apitest.Request{
				Method: http.MethodGet,
				Path:   path,
				Body:   nil,
				Cookie: nil,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"GET %s (%s) = %d %s, want %d %s",
					path,
					tt.name,
					res.Status,
					res.Message,
					tt.wantStatus,
					tt.wantMessage,
				)
			}
		})
	}
}
