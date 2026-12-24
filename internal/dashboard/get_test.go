package dashboard_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/dashboard"
)

// dashboardJSON is the dashboard as the API answers it.
type dashboardJSON struct {
	Earnings []struct {
		CurrencyCode string `json:"currencyCode"`
		TotalCents   int64  `json:"totalCents"`
		PaidCents    int64  `json:"paidCents"`
	} `json:"earnings"`
	Statuses []struct {
		Status string `json:"status"`
		People int64  `json:"people"`
	} `json:"statuses"`
	Sessions []struct {
		SessionID   string    `json:"sessionId"`
		Name        string    `json:"name"`
		SessionDate time.Time `json:"sessionDate"`
		FormTitle   string    `json:"formTitle"`
		Status      string    `json:"status"`
		People      int64     `json:"people"`
	} `json:"sessions"`
	Meals []struct {
		MealID            string    `json:"mealId"`
		Name              string    `json:"name"`
		MealDate          time.Time `json:"mealDate"`
		FormTitle         string    `json:"formTitle"`
		Status            string    `json:"status"`
		DietaryPreference string    `json:"dietaryPreference"`
		People            int64     `json:"people"`
	} `json:"meals"`
	Payments []struct {
		CurrencyCode string `json:"currencyCode"`
		CurrencyName string `json:"currencyName"`
		Method       string `json:"method"`
		Status       string `json:"status"`
		AmountCents  int64  `json:"amountCents"`
	} `json:"payments"`
	MaxFormIDs int `json:"maxFormIds"`
}

// summary flattens a dashboard to comparable lines, statuses sorted.
func (d dashboardJSON) summary() []string {
	lines := make(
		[]string,
		0,
		len(d.Earnings)+len(d.Statuses)+len(d.Sessions)+len(d.Meals)+
			len(d.Payments),
	)
	for _, e := range d.Earnings {
		lines = append(lines, "earning "+e.CurrencyCode+" "+
			cents(e.TotalCents)+"/"+cents(e.PaidCents))
	}

	statuses := make([]string, 0, len(d.Statuses))
	for _, s := range d.Statuses {
		statuses = append(statuses, "status "+s.Status+" "+cents(s.People))
	}

	slices.Sort(statuses)
	lines = append(lines, statuses...)

	for _, s := range d.Sessions {
		lines = append(lines, "session "+s.Name+" ("+s.FormTitle+") "+
			s.SessionDate.Format(
				time.DateOnly,
			)+" "+s.Status+" "+cents(s.People))
	}

	for _, m := range d.Meals {
		lines = append(lines, "meal "+m.Name+" "+m.DietaryPreference+" "+
			m.Status+" "+cents(m.People))
	}

	for _, p := range d.Payments {
		lines = append(lines, "payment "+p.CurrencyName+" "+p.Method+" "+
			p.Status+" "+cents(p.AmountCents))
	}

	return lines
}

func cents(n int64) string {
	return strconv.FormatInt(n, 10)
}

var (
	limaLines = []string{
		"earning PEN 1500/700",
		"status PENDING 1",
		"session Sesión Lima (Lima) 1970-01-02 PENDING 1",
		"meal Almuerzo Lima VEGETARIAN PENDING 1",
		"payment Soles CASH PENDING 700",
	}
	cuscoLines = []string{
		"earning USD 2000/2000",
		"status PAID 1",
		"session Sesión Cusco (Cusco) 1970-01-03 PAID 1",
		"payment Dólares ONLINE_PAYMENT PAID 2000",
	}
	bothLines = []string{
		"earning PEN 1500/700",
		"earning USD 2000/2000",
		"status PAID 1",
		"status PENDING 1",
		"session Sesión Lima (Lima) 1970-01-02 PENDING 1",
		"session Sesión Cusco (Cusco) 1970-01-03 PAID 1",
		"meal Almuerzo Lima VEGETARIAN PENDING 1",
		"payment Soles CASH PENDING 700",
		"payment Dólares ONLINE_PAYMENT PAID 2000",
	}
)

func TestGetSumsTheSubmittedOrdersOfTheChosenForms(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		query func(lima, cusco uuid.UUID) []uuid.UUID
		want  []string
	}{
		{
			"every form",
			func(_, _ uuid.UUID) []uuid.UUID { return nil },
			bothLines,
		},
		{
			"one form",
			func(lima, _ uuid.UUID) []uuid.UUID { return []uuid.UUID{lima} },
			limaLines,
		},
		{
			"the other form",
			func(_, cusco uuid.UUID) []uuid.UUID { return []uuid.UUID{cusco} },
			cuscoLines,
		},
		{
			"both forms in any order",
			func(lima, cusco uuid.UUID) []uuid.UUID {
				return []uuid.UUID{cusco, lima}
			},
			bothLines,
		},
		{
			"a repeated form",
			func(lima, _ uuid.UUID) []uuid.UUID {
				return []uuid.UUID{lima, lima}
			},
			limaLines,
		},
		{
			"a form without orders",
			func(_, _ uuid.UUID) []uuid.UUID { return []uuid.UUID{uuid.New()} },
			[]string{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, dashboard.Router)
			cookie, _ := app.Login(t, auth.RoleReader)
			lima, cusco := seedTwoForms(t, app)

			got := getDashboard(t, app, cookie, tt.query(lima, cusco)...)
			if !reflect.DeepEqual(got.summary(), tt.want) {
				t.Errorf(
					"dashboard for %s = %q, want %q",
					tt.name,
					got.summary(),
					tt.want,
				)
			}
		})
	}
}

func TestGetAnswersEmptyListsWithoutOrders(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, dashboard.Router)
	cookie, _ := app.Login(t, auth.RoleReader)

	res := app.Do(t, apitest.Request{
		Method: http.MethodGet,
		Path:   dashboardPath,
		Body:   nil,
		Cookie: cookie,
	})

	want := `{"earnings":[],"statuses":[],"sessions":[],"meals":[],` +
		`"payments":[],"maxFormIds":50}`
	if res.Status != http.StatusOK || res.Message != successMessage ||
		string(res.Data) != want {
		t.Errorf(
			"empty dashboard = %d %s, want 200 %s",
			res.Status,
			res.Data,
			want,
		)
	}
}

func TestGetCachesEachFormFilter(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, dashboard.Router)
	cookie, _ := app.Login(t, auth.RoleReader)

	before := getDashboard(t, app, cookie)
	lima, _ := seedTwoForms(t, app)

	tests := []struct {
		name    string
		formIDs []uuid.UUID
		want    []string
	}{
		{"a cached filter answers the cached totals", nil, before.summary()},
		{"a new filter loads fresh totals", []uuid.UUID{lima}, limaLines},
	}
	// The requests share one cache, so they run in order.
	for _, tt := range tests {
		got := getDashboard(t, app, cookie, tt.formIDs...)
		if !reflect.DeepEqual(got.summary(), tt.want) {
			t.Errorf(
				"%s: dashboard = %q, want %q",
				tt.name,
				got.summary(),
				tt.want,
			)
		}
	}
}

// brokenCache is the real storage, except that for dashboard keys Get
// answers data, err and Set answers err; sessions keep working.
type brokenCache struct {
	fiber.Storage

	data []byte
	err  error
}

func (c brokenCache) Get(key string) ([]byte, error) {
	if !strings.HasPrefix(key, "dashboard:") {
		return c.Storage.Get(key)
	}

	return c.data, c.err
}

func (c brokenCache) Set(key string, val []byte, exp time.Duration) error {
	if !strings.HasPrefix(key, "dashboard:") {
		return c.Storage.Set(key, val, exp)
	}

	return c.err
}

func TestGetLoadsFreshTotalsWhenTheCacheFails(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		cache brokenCache
	}{
		{
			"a failing cache",
			brokenCache{Storage: nil, data: nil, err: errors.New("cache down")},
		},
		{
			"a corrupt cached value",
			brokenCache{Storage: nil, data: []byte("{"), err: nil},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(
				t,
				dashboard.Router,
				apitest.WithStorage(func(storage fiber.Storage) fiber.Storage {
					tt.cache.Storage = storage

					return tt.cache
				}),
			)
			cookie, _ := app.Login(t, auth.RoleReader)
			lima, _ := seedTwoForms(t, app)

			got := getDashboard(t, app, cookie, lima)
			if !reflect.DeepEqual(got.summary(), limaLines) {
				t.Errorf(
					"dashboard with %s = %q, want %q",
					tt.name,
					got.summary(),
					limaLines,
				)
			}
		})
	}
}

func TestGetRejectsInvalidFormIDs(t *testing.T) {
	t.Parallel()

	id := uuid.NewString()
	atLimit := strings.Repeat("&formIds="+id, 50)

	tests := []struct {
		name        string
		query       string
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{"50 ids, the limit", atLimit, http.StatusOK, successMessage},
		{
			"51 ids, one past the limit",
			atLimit + "&formIds=" + id,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"an invalid id",
			"&formIds=no-es-un-id",
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"an empty id",
			"&formIds=" + id + "&formIds=",
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"comma-separated ids in one key",
			"&formIds=" + id + "," + id,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a non-ASCII id",
			"&formIds=" + url.QueryEscape("ñandú"),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, dashboard.Router)
			cookie, _ := app.Login(t, auth.RoleReader)

			res := app.Do(t, apitest.Request{
				Method: http.MethodGet,
				Path:   dashboardPath + "?" + tt.query,
				Body:   nil,
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"GET dashboard with %s = %d %s, want %d %s",
					tt.name, res.Status, res.Message,
					tt.wantStatus, tt.wantMessage,
				)
			}
		})
	}
}

func TestGetLimitsFormIDsToTheConfiguredMax(t *testing.T) {
	t.Parallel()

	id := uuid.NewString()

	tests := []struct {
		name        string
		maxFormIDs  int
		ids         int
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{"one id, max 1", 1, 1, http.StatusOK, successMessage},
		{
			"two ids, one past max 1",
			1,
			2,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{"3 ids, max 3", 3, 3, http.StatusOK, successMessage},
		{
			"4 ids, one past max 3",
			3,
			4,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{"no ids, max 3", 3, 0, http.StatusOK, successMessage},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, dashboard.Router)
			app.Server.Cfg().Dashboard.MaxFormIDs = tt.maxFormIDs
			cookie, _ := app.Login(t, auth.RoleReader)

			res := app.Do(t, apitest.Request{
				Method: http.MethodGet,
				Path: dashboardPath + "?" + strings.Repeat(
					"&formIds="+id,
					tt.ids,
				),
				Body:   nil,
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"GET dashboard with %d ids, max %d = %d %s, want %d %s",
					tt.ids, tt.maxFormIDs, res.Status, res.Message,
					tt.wantStatus, tt.wantMessage,
				)
			}
		})
	}
}

func TestGetAnswersTheConfiguredMaxFormIDs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		maxFormIDs int
	}{
		{"max 1", 1},
		{"max 50", 50},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, dashboard.Router)
			cookie, _ := app.Login(t, auth.RoleReader)
			getDashboard(t, app, cookie)
			app.Server.Cfg().Dashboard.MaxFormIDs = tt.maxFormIDs

			got := getDashboard(t, app, cookie).MaxFormIDs
			if got != tt.maxFormIDs {
				t.Errorf(
					"cached dashboard maxFormIds = %d, want %d",
					got,
					tt.maxFormIDs,
				)
			}
		})
	}
}

// getDashboard returns the dashboard GET /dashboard answers for formIDs.
func getDashboard(
	t *testing.T,
	app *apitest.App,
	cookie *http.Cookie,
	formIDs ...uuid.UUID,
) dashboardJSON {
	t.Helper()

	query := url.Values{}
	for _, id := range formIDs {
		query.Add("formIds", id.String())
	}

	path := dashboardPath + "?" + query.Encode()

	res := app.Do(t, apitest.Request{
		Method: http.MethodGet,
		Path:   path,
		Body:   nil,
		Cookie: cookie,
	})
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf("GET %s = %d %s, want 200", path, res.Status, res.Message)
	}

	var dashboard dashboardJSON
	if err := json.Unmarshal(res.Data, &dashboard); err != nil {
		t.Fatalf("decode dashboard %s: %v", res.Data, err)
	}

	return dashboard
}

func TestHexFormIDsSortsAndDeduplicates(t *testing.T) {
	t.Parallel()

	low := "00000000-0000-7000-8000-000000000001"
	high := "ffffffff-0000-7000-8000-000000000002"
	lowHex := "00000000000070008000000000000001"
	highHex := "ffffffff000070008000000000000002"

	tests := []struct {
		name      string
		ids       []string
		want      string
		wantValid bool
	}{
		{"no filter", nil, "", false},
		{"one id", []string{low}, lowHex, true},
		{"sorted ids", []string{high, low}, lowHex + "," + highHex, true},
		{"repeated ids", []string{low, low}, lowHex, true},
		{"uppercase id", []string{strings.ToUpper(high)}, highHex, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := dashboard.HexFormIDs(tt.ids)
			if err != nil || got.String != tt.want ||
				got.Valid != tt.wantValid {
				t.Errorf(
					"HexFormIDs(%v) = %q %v, %v; want %q %v, nil",
					tt.ids, got.String, got.Valid, err, tt.want, tt.wantValid,
				)
			}
		})
	}
}
