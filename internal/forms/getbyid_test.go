package forms_test

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/forms"
)

func TestGetByIDAnswersTheFormWithItsCurrencies(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		enabled   bool
		codes     []string
		wantCodes []string
	}{
		{
			"enabled with two currencies",
			true,
			[]string{usd, pen},
			[]string{pen, usd},
		},
		{"disabled", false, []string{pen}, []string{pen}},
		{"without currencies", true, nil, []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, forms.Router)
			cookie, _ := app.Login(t, auth.RoleReader)
			formID := insertForm(t, app, tt.enabled, tt.codes...)

			got := getForm(t, app, cookie, formID)

			if got.ID != formID.String() || got.Title != "Curso" ||
				got.IsEnabled != tt.enabled ||
				!reflect.DeepEqual(currencyCodes(got), tt.wantCodes) {
				t.Errorf(
					"GET form = %+v, want id %s, title Curso, enabled %v, currencies %v",
					got,
					formID,
					tt.enabled,
					tt.wantCodes,
				)
			}
		})
	}
}

func TestGetByIDRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		path        string
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"an unknown id",
			formPath + "/" + uuid.NewString(),
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"an invalid id",
			formPath + "/not-a-uuid",
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, forms.Router)
			cookie, _ := app.Login(t, auth.RoleReader)

			res := app.Do(t, apitest.Request{
				Method: http.MethodGet,
				Path:   tt.path,
				Body:   nil,
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"GET %s = %d %s, want %d %s",
					tt.path,
					res.Status,
					res.Message,
					tt.wantStatus,
					tt.wantMessage,
				)
			}
		})
	}
}
