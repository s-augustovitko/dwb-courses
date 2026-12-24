package forms_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/forms"
)

const (
	successMessage = "Success"
	formPath       = "/api/v1/form"

	pen = "PEN"
	usd = "USD"
	eur = "EUR"
	gbp = "GBP"

	soles = "Soles"

	unknownForm   = "an unknown form"
	malformedBody = "a malformed body"

	firstCreatedAt = 1700000000
)

// formJSON is a form as the API answers it.
type formJSON struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`

	ShowArrivalAndDeparture bool `json:"showArrivalAndDeparture"`
	ShowInsurance           bool `json:"showInsurance"`
	ShowEmergencyContact    bool `json:"showEmergencyContact"`

	DisableSessionSelection bool `json:"disableSessionSelection"`
	DisableMealSelection    bool `json:"disableMealSelection"`
	DisableDonation         bool `json:"disableDonation"`

	IsEnabled bool `json:"isEnabled"`

	Currencies []currencyRefJSON `json:"currencies"`
}

type currencyRefJSON struct {
	Code        string `json:"code"`
	DisplayName string `json:"displayName"`
}

func TestRoutesRequireTheirPermission(t *testing.T) {
	t.Parallel()

	formURL := formPath + "/" + uuid.NewString()

	tests := []struct {
		name        string
		method      string
		path        string
		role        auth.Role
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"list without session",
			http.MethodGet,
			formPath,
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"get without session",
			http.MethodGet,
			formURL,
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"create without session",
			http.MethodPost,
			formPath,
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"create as reader",
			http.MethodPost,
			formPath,
			auth.RoleReader,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
		{
			"update without session",
			http.MethodPut,
			formURL,
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"update as reader",
			http.MethodPut,
			formURL,
			auth.RoleReader,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
		{
			"enabled without session",
			http.MethodPatch,
			formURL + "/enabled",
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"enabled as reader",
			http.MethodPatch,
			formURL + "/enabled",
			auth.RoleReader,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
		{
			"add currency without session",
			http.MethodPut,
			formURL + "/currencies/USD",
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"add currency as writer",
			http.MethodPut,
			formURL + "/currencies/USD",
			auth.RoleWriter,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
		{
			"remove currency without session",
			http.MethodDelete,
			formURL + "/currencies/USD",
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"remove currency as writer",
			http.MethodDelete,
			formURL + "/currencies/USD",
			auth.RoleWriter,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, forms.Router)

			res := app.Do(t, apitest.Request{
				Method: tt.method,
				Path:   tt.path,
				Body:   nil,
				Cookie: app.LoginAs(t, tt.role),
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"%s %s as %q = %d %s, want %d %s",
					tt.method, tt.path, tt.role,
					res.Status, res.Message,
					tt.wantStatus, tt.wantMessage,
				)
			}
		})
	}
}

// insertForm stores a form offering codes; each form is created one second
// after the previous one.
func insertForm(
	t *testing.T,
	app *apitest.App,
	enabled bool,
	codes ...string,
) uuid.UUID {
	t.Helper()

	db := app.Server.DB()
	formID := uuid.New()

	if _, err := db.ExecContext(
		t.Context(),
		"INSERT INTO forms (id, title, is_enabled, created_at, updated_at) "+
			"VALUES (?, 'Curso', ?, ? + (SELECT COUNT(*) FROM forms), ?)",
		formID[:],
		enabled,
		firstCreatedAt,
		firstCreatedAt,
	); err != nil {
		t.Fatalf("insert form: %v", err)
	}

	for _, code := range codes {
		if _, err := db.ExecContext(
			t.Context(),
			"INSERT INTO form_currencies (form_id, currency_code) VALUES (?, ?)",
			formID[:],
			code,
		); err != nil {
			t.Fatalf("insert form currency %s: %v", code, err)
		}
	}

	return formID
}

// storedForm and missingForm pick the form a Rejects case sends its request
// to: the one it stored or one that does not exist.
func storedForm(id uuid.UUID) uuid.UUID { return id }

func missingForm(uuid.UUID) uuid.UUID { return uuid.New() }

// insertCurrency stores a currency named after its code.
func insertCurrency(t *testing.T, app *apitest.App, code string, active bool) {
	t.Helper()

	if _, err := app.Server.DB().ExecContext(
		t.Context(),
		"INSERT INTO currencies (code, display_name, sort_order, is_active) "+
			"VALUES (?, ?, 10 + (SELECT COUNT(*) FROM currencies), ?)",
		code,
		code,
		active,
	); err != nil {
		t.Fatalf("insert currency %s: %v", code, err)
	}
}

// getForm returns the form GET /form/:id answers.
func getForm(
	t *testing.T,
	app *apitest.App,
	cookie *http.Cookie,
	formID uuid.UUID,
) formJSON {
	t.Helper()

	res := app.Do(t, apitest.Request{
		Method: http.MethodGet,
		Path:   formPath + "/" + formID.String(),
		Body:   nil,
		Cookie: cookie,
	})
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf(
			"GET form %s = %d %s, want 200",
			formID,
			res.Status,
			res.Message,
		)
	}

	var form formJSON
	if err := json.Unmarshal(res.Data, &form); err != nil {
		t.Fatalf("decode form %s: %v", res.Data, err)
	}

	return form
}

func currencyCodes(form formJSON) []string {
	out := make([]string, 0, len(form.Currencies))
	for _, currency := range form.Currencies {
		out = append(out, currency.Code)
	}

	return out
}
