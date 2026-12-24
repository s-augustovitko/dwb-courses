package dashboard_test

import (
	"net/http"
	"testing"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/dashboard"
)

const (
	dashboardPath  = "/api/v1/dashboard"
	successMessage = "Success"
)

// The dashboard only needs READ, which every role has, so no role is denied.
func TestRoutesRequireTheirPermission(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		role        auth.Role
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"without session",
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{"as reader", auth.RoleReader, http.StatusOK, successMessage},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, dashboard.Router)

			res := app.Do(t, apitest.Request{
				Method: http.MethodGet,
				Path:   dashboardPath,
				Body:   nil,
				Cookie: app.LoginAs(t, tt.role),
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"GET %s as %q = %d %s, want %d %s",
					dashboardPath, tt.role, res.Status, res.Message,
					tt.wantStatus, tt.wantMessage,
				)
			}
		})
	}
}
