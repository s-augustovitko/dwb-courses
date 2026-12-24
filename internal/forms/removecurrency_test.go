package forms_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/forms"
)

func TestRemoveCurrencyStopsOfferingIt(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, forms.Router)
	cookie, _ := app.Login(t, auth.RoleAdmin)
	formID := insertForm(t, app, true, pen, usd)

	res := app.Do(t, apitest.Request{
		Method: http.MethodDelete,
		Path:   formPath + "/" + formID.String() + "/currencies/" + pen,
		Body:   nil,
		Cookie: cookie,
	})
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf(
			"DELETE currency PEN = %d %s, want 200 Success",
			res.Status,
			res.Message,
		)
	}

	got := currencyCodes(getForm(t, app, cookie, formID))
	if want := []string{usd}; !slices.Equal(got, want) {
		t.Errorf("currencies after removing PEN = %v, want %v", got, want)
	}
}

func TestRemoveCurrencyRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		form        func(stored uuid.UUID) uuid.UUID
		stored      []string
		code        string
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"the last currency",
			storedForm,
			[]string{pen},
			pen,
			http.StatusConflict,
			api.ErrorTypeConflict,
		},
		{
			"a currency not offered",
			storedForm,
			[]string{pen, usd},
			gbp,
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			unknownForm,
			missingForm,
			[]string{pen, usd},
			pen,
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"an invalid code",
			storedForm,
			[]string{pen, usd},
			"pen",
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, forms.Router)
			cookie, _ := app.Login(t, auth.RoleAdmin)

			formID := tt.form(insertForm(t, app, true, tt.stored...))

			res := app.Do(t, apitest.Request{
				Method: http.MethodDelete,
				Path:   formPath + "/" + formID.String() + "/currencies/" + tt.code,
				Body:   nil,
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"DELETE currency %s (%s) = %d %s, want %d %s",
					tt.code,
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
