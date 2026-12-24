package idtypes_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/idtypes"
)

func TestRoutesRequireTheirPermission(t *testing.T) {
	t.Parallel()

	item := idTypePath + "/" + uuid.NewString()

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
			idTypePath,
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"get without session",
			http.MethodGet,
			item,
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"create without session",
			http.MethodPost,
			idTypePath,
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"create as reader",
			http.MethodPost,
			idTypePath,
			auth.RoleReader,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
		{
			"update without session",
			http.MethodPut,
			item,
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"update as reader",
			http.MethodPut,
			item,
			auth.RoleReader,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
		{
			"order without session",
			http.MethodPatch,
			idTypePath + "/order",
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"order as reader",
			http.MethodPatch,
			idTypePath + "/order",
			auth.RoleReader,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
		{
			"active without session",
			http.MethodPatch,
			item + "/active",
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"active as writer",
			http.MethodPatch,
			item + "/active",
			auth.RoleWriter,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, idtypes.Router)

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
