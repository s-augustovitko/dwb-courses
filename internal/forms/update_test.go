package forms_test

import (
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/forms"
)

type updateBody struct {
	Title       string `json:"title"`
	Description string `json:"description"`

	ShowArrivalAndDeparture bool `json:"showArrivalAndDeparture"`
	ShowInsurance           bool `json:"showInsurance"`
	ShowEmergencyContact    bool `json:"showEmergencyContact"`

	DisableSessionSelection bool `json:"disableSessionSelection"`
	DisableMealSelection    bool `json:"disableMealSelection"`
	DisableDonation         bool `json:"disableDonation"`
}

func newUpdateBody(title, description string) updateBody {
	return updateBody{
		Title:                   title,
		Description:             description,
		ShowArrivalAndDeparture: false,
		ShowInsurance:           true,
		ShowEmergencyContact:    false,
		DisableSessionSelection: true,
		DisableMealSelection:    false,
		DisableDonation:         true,
	}
}

func TestUpdateChangesTheFormDetails(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body updateBody
	}{
		{"new details", newUpdateBody("Retiro 2027", "Nueva descripción")},
		{"empty description", newUpdateBody("Retiro", "")},
		{
			"title and description at their Unicode limits",
			newUpdateBody(strings.Repeat("é", 200), strings.Repeat("ü", 2000)),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, forms.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)
			formID := insertForm(t, app, false, pen)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPut,
				Path:   formPath + "/" + formID.String(),
				Body:   tt.body,
				Cookie: cookie,
			})
			if res.Status != http.StatusOK || res.Message != successMessage {
				t.Fatalf(
					"PUT form = %d %s, want 200 Success",
					res.Status,
					res.Message,
				)
			}

			want := formJSON{
				ID:                      formID.String(),
				Title:                   tt.body.Title,
				Description:             tt.body.Description,
				ShowArrivalAndDeparture: false,
				ShowInsurance:           true,
				ShowEmergencyContact:    false,
				DisableSessionSelection: true,
				DisableMealSelection:    false,
				DisableDonation:         true,
				IsEnabled:               false,
				Currencies: []currencyRefJSON{
					{Code: pen, DisplayName: soles},
				},
			}
			if got := getForm(
				t,
				app,
				cookie,
				formID,
			); !reflect.DeepEqual(
				got,
				want,
			) {
				t.Errorf("form after update = %+v, want %+v", got, want)
			}
		})
	}
}

func TestUpdateRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		form        func(stored uuid.UUID) uuid.UUID
		body        any
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			unknownForm,
			missingForm,
			newUpdateBody("Curso", ""),
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"an empty title",
			storedForm,
			newUpdateBody("", ""),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a title one past 200 characters",
			storedForm,
			newUpdateBody(strings.Repeat("é", 201), ""),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a description one past 2000 characters",
			storedForm,
			newUpdateBody("Curso", strings.Repeat("ü", 2001)),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			malformedBody,
			storedForm,
			`{"title":`,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, forms.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)

			formID := tt.form(insertForm(t, app, true, pen))

			res := app.Do(t, apitest.Request{
				Method: http.MethodPut,
				Path:   formPath + "/" + formID.String(),
				Body:   tt.body,
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"PUT form with %s = %d %s, want %d %s",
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

func TestUpdateRejectsAnInvalidID(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, forms.Router)
	cookie, _ := app.Login(t, auth.RoleWriter)

	res := app.Do(t, apitest.Request{
		Method: http.MethodPut,
		Path:   formPath + "/not-a-uuid",
		Body:   newUpdateBody("Curso", ""),
		Cookie: cookie,
	})
	if res.Status != http.StatusBadRequest ||
		res.Message != string(api.ErrorTypeBadRequest) {
		t.Errorf(
			"PUT form/not-a-uuid = %d %s, want 400 BAD_REQUEST",
			res.Status,
			res.Message,
		)
	}
}
