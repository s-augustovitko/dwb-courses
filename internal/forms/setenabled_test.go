package forms_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/forms"
)

type enabledBody struct {
	Enabled bool `json:"enabled"`
}

func TestSetEnabledChangesTheFormState(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		stored  bool
		enabled bool
	}{
		{"disable an enabled form", true, false},
		{"enable a disabled form", false, true},
		{"enable an enabled form", true, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, forms.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)
			formID := insertForm(t, app, tt.stored, pen)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPatch,
				Path:   formPath + "/" + formID.String() + "/enabled",
				Body:   enabledBody{Enabled: tt.enabled},
				Cookie: cookie,
			})
			if res.Status != http.StatusOK || res.Message != successMessage {
				t.Fatalf(
					"PATCH enabled = %d %s, want 200 Success",
					res.Status,
					res.Message,
				)
			}

			if got := getForm(
				t,
				app,
				cookie,
				formID,
			); got.IsEnabled != tt.enabled {
				t.Errorf(
					"isEnabled after PATCH %v = %v, want %v",
					tt.enabled,
					got.IsEnabled,
					tt.enabled,
				)
			}
		})
	}
}

func TestSetEnabledRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		path        string
		body        any
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			unknownForm,
			formPath + "/" + uuid.NewString() + "/enabled",
			enabledBody{Enabled: true},
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"an invalid id",
			formPath + "/not-a-uuid/enabled",
			enabledBody{Enabled: true},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			malformedBody,
			formPath + "/" + uuid.NewString() + "/enabled",
			`{"enabled":`,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, forms.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPatch,
				Path:   tt.path,
				Body:   tt.body,
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"PATCH %s %v = %d %s, want %d %s",
					tt.path,
					tt.body,
					res.Status,
					res.Message,
					tt.wantStatus,
					tt.wantMessage,
				)
			}
		})
	}
}
