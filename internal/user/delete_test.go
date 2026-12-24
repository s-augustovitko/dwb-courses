package user_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/user"
)

func TestDeleteRemovesTheUser(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		target auth.Role
	}{
		{"a reader", auth.RoleReader},
		{"one of two admins", auth.RoleAdmin},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, user.Router)
			cookie, _ := app.Login(t, auth.RoleAdmin)
			_, targetID := app.Login(t, tt.target)

			res := app.Do(t, apitest.Request{
				Method: http.MethodDelete,
				Path:   userPath + "/" + targetID.String(),
				Body:   nil,
				Cookie: cookie,
			})
			if res.Status != http.StatusOK || res.Message != successMessage {
				t.Fatalf(
					"delete %s = %d %s, want 200",
					tt.target,
					res.Status,
					res.Message,
				)
			}

			if got := userRole(t, app, targetID); got != "" {
				t.Errorf("deleted user still stored with role %s", got)
			}
		})
	}
}

func TestDeleteRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		target      func(sessionID uuid.UUID) string
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"the last admin",
			ownID,
			http.StatusBadRequest,
			api.ErrorTypeLastAdmin,
		},
		{
			"an unknown user",
			unknownID,
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"an invalid id",
			invalidID,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, user.Router)
			cookie, sessionID := app.Login(t, auth.RoleAdmin)

			target := tt.target(sessionID)

			res := app.Do(t, apitest.Request{
				Method: http.MethodDelete,
				Path:   userPath + "/" + target,
				Body:   nil,
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"delete %s = %d %s, want %d %s",
					target, res.Status, res.Message,
					tt.wantStatus, tt.wantMessage,
				)
			}

			if got := userRole(t, app, sessionID); got != auth.RoleAdmin {
				t.Errorf("session admin role = %s, want unchanged ADMIN", got)
			}
		})
	}
}
