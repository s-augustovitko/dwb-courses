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

type roleBody struct {
	Role string `json:"role"`
}

func TestUpdateRoleChangesTheRole(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		target     auth.Role
		newRole    auth.Role
		wantStored auth.Role
	}{
		{"promote a reader", auth.RoleReader, auth.RoleWriter, auth.RoleWriter},
		{
			"demote one of two admins",
			auth.RoleAdmin,
			auth.RoleReader,
			auth.RoleReader,
		},
		{
			"keep an admin an admin",
			auth.RoleAdmin,
			auth.RoleAdmin,
			auth.RoleAdmin,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, user.Router)
			cookie, _ := app.Login(t, auth.RoleAdmin)
			_, targetID := app.Login(t, tt.target)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPatch,
				Path:   userPath + "/" + targetID.String() + "/role",
				Body:   roleBody{Role: string(tt.newRole)},
				Cookie: cookie,
			})
			if res.Status != http.StatusOK || res.Message != successMessage {
				t.Fatalf(
					"set role %s = %d %s, want 200 Success",
					tt.newRole,
					res.Status,
					res.Message,
				)
			}

			if got := userRole(t, app, targetID); got != tt.wantStored {
				t.Errorf("stored role = %s, want %s", got, tt.wantStored)
			}
		})
	}
}

func TestUpdateRoleKeepsTheLastAdminAnAdmin(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, user.Router)
	cookie, sessionID := app.Login(t, auth.RoleAdmin)

	res := app.Do(t, apitest.Request{
		Method: http.MethodPatch,
		Path:   userPath + "/" + sessionID.String() + "/role",
		Body:   roleBody{Role: string(auth.RoleAdmin)},
		Cookie: cookie,
	})
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf(
			"set last admin role ADMIN = %d %s, want 200 Success",
			res.Status,
			res.Message,
		)
	}

	if got := userRole(t, app, sessionID); got != auth.RoleAdmin {
		t.Errorf("stored role = %s, want ADMIN", got)
	}
}

func TestUpdateRoleRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		target      func(sessionID uuid.UUID) string
		role        string
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"demoting the last admin",
			ownID,
			string(auth.RoleReader),
			http.StatusBadRequest,
			api.ErrorTypeLastAdmin,
		},
		{
			"an unknown user",
			unknownID,
			string(auth.RoleReader),
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"an invalid id",
			invalidID,
			string(auth.RoleReader),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a lowercase role",
			ownID,
			"reader",
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"an unknown role",
			ownID,
			"OWNER",
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"an empty role",
			ownID,
			"",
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
				Method: http.MethodPatch,
				Path:   userPath + "/" + target + "/role",
				Body:   roleBody{Role: tt.role},
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"set role of %s to %q = %d %s, want %d %s",
					target, tt.role, res.Status, res.Message,
					tt.wantStatus, tt.wantMessage,
				)
			}

			if got := userRole(t, app, sessionID); got != auth.RoleAdmin {
				t.Errorf("session admin role = %s, want unchanged ADMIN", got)
			}
		})
	}
}
