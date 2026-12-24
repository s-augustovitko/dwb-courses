package publicform_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/apitest"
	"dwb-courses/internal/publicform"
)

const (
	successMessage = "Success"

	formPath    = "/api/v1/public/form"
	countryPath = "/api/v1/public/country"

	pen = "PEN"
	usd = "USD"
	eur = "EUR"
	ars = "ARS"

	sessionTable = "session"
	mealTable    = "meal"

	firstCreatedAt = 1700000000
	day            = 24 * 60 * 60
)

// newApp mounts the public form routes with the embedded country catalog.
func newApp(t *testing.T) *apitest.App {
	t.Helper()

	return apitest.New(t, publicform.Router)
}

func TestRoutesArePublic(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{"countries", countryPath, http.StatusOK},
		{"form list", formPath, http.StatusOK},
		{"form detail", formPath + "/" + uuid.NewString(), http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newApp(t)

			res := app.Do(t, apitest.Request{
				Method: http.MethodGet,
				Path:   tt.path,
				Body:   nil,
				Cookie: nil,
			})
			if res.Status != tt.wantStatus {
				t.Errorf(
					"GET %s without session = %d %s, want %d",
					tt.path, res.Status, res.Message, tt.wantStatus,
				)
			}
		})
	}
}

// formRow is a form to store, offering codes.
type formRow struct {
	title   string
	enabled bool
	codes   []string
}

// insertForm stores form; each form is created one second after the previous
// one.
func insertForm(t *testing.T, app *apitest.App, form formRow) uuid.UUID {
	t.Helper()

	formID := uuid.New()
	exec(
		t,
		app,
		"INSERT INTO forms (id, title, description, is_enabled, show_insurance, "+
			"disable_donation, created_at) "+
			"VALUES (?, ?, 'Descripción', ?, 1, 1, ? + (SELECT COUNT(*) FROM forms))",
		formID[:],
		form.title,
		form.enabled,
		firstCreatedAt,
	)

	for _, code := range form.codes {
		exec(
			t,
			app,
			"INSERT INTO form_currencies (form_id, currency_code) VALUES (?, ?)",
			formID[:],
			code,
		)
	}

	return formID
}

func exec(t *testing.T, app *apitest.App, query string, args ...any) {
	t.Helper()

	if _, err := app.Server.DB().
		ExecContext(t.Context(), query, args...); err != nil {
		t.Fatalf("exec %q: %v", query, err)
	}
}
