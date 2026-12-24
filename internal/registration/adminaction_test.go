package registration_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
)

func TestStaffRoutesRequireTheirPermission(t *testing.T) {
	t.Parallel()

	orderPath := staffPath + "/" + uuid.NewString()
	linePath := orderPath + "/discounts/" + uuid.NewString()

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
			staffPath,
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"export without session",
			http.MethodGet,
			staffPath + "/export",
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"get without session",
			http.MethodGet,
			orderPath,
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"create without session",
			http.MethodPost,
			staffPath,
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"create as reader",
			http.MethodPost,
			staffPath,
			auth.RoleReader,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
		{
			"person without session",
			http.MethodPatch,
			orderPath,
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"person as reader",
			http.MethodPatch,
			orderPath,
			auth.RoleReader,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
		{
			"items without session",
			http.MethodPut,
			orderPath + "/items",
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"items as reader",
			http.MethodPut,
			orderPath + "/items",
			auth.RoleReader,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
		{
			"donation without session",
			http.MethodPut,
			orderPath + "/donation",
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"donation as reader",
			http.MethodPut,
			orderPath + "/donation",
			auth.RoleReader,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
		{
			"add discount without session",
			http.MethodPost,
			orderPath + "/discounts",
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"add discount as reader",
			http.MethodPost,
			orderPath + "/discounts",
			auth.RoleReader,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
		{
			"remove discount without session",
			http.MethodDelete,
			linePath,
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"remove discount as reader",
			http.MethodDelete,
			linePath,
			auth.RoleReader,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
		{
			"payment without session",
			http.MethodPost,
			orderPath + "/payments",
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"payment as reader",
			http.MethodPost,
			orderPath + "/payments",
			auth.RoleReader,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
		{
			"refund without session",
			http.MethodPost,
			orderPath + "/refunds",
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"refund as writer",
			http.MethodPost,
			orderPath + "/refunds",
			auth.RoleWriter,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
		{
			"cancel without session",
			http.MethodPost,
			orderPath + "/cancel",
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"cancel as writer",
			http.MethodPost,
			orderPath + "/cancel",
			auth.RoleWriter,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newStaffApp(t, newStaffJobs())

			res := app.Do(
				t,
				apitest.Request{
					Method: tt.method,
					Path:   tt.path,
					Body:   nil,
					Cookie: app.LoginAs(t, tt.role),
				},
			)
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
