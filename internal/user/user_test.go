package user_test

import (
	"database/sql"
	"errors"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/config"
	"dwb-courses/internal/user"
)

const (
	successMessage = "Success"
	userPath       = "/api/v1/user"
)

func TestRoutesRequireAdmin(t *testing.T) {
	t.Parallel()

	someID := "/" + uuid.NewString()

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
			userPath,
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"list as writer",
			http.MethodGet,
			userPath,
			auth.RoleWriter,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
		{
			"role without session",
			http.MethodPatch,
			userPath + someID + "/role",
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"role as writer",
			http.MethodPatch,
			userPath + someID + "/role",
			auth.RoleWriter,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
		{
			"delete without session",
			http.MethodDelete,
			userPath + someID,
			"",
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"delete as reader",
			http.MethodDelete,
			userPath + someID,
			auth.RoleReader,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, user.Router)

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

// ownID, unknownID and invalidID pick the user a Rejects case targets: the
// session's own, one that does not exist or one whose id is not a UUID.
func ownID(sessionID uuid.UUID) string { return sessionID.String() }

func unknownID(uuid.UUID) string { return uuid.NewString() }

func invalidID(uuid.UUID) string { return "not-a-uuid" }

// userRole reads the stored role of the user, or "" when it doesn't exist.
func userRole(t *testing.T, app *apitest.App, userID uuid.UUID) auth.Role {
	t.Helper()

	var role string

	err := app.Server.DB().QueryRowContext(
		t.Context(),
		"SELECT role FROM users WHERE id = ?",
		userID[:],
	).Scan(&role)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("load role of %s: %v", userID, err)
	}

	return auth.Role(role)
}

func TestChangedUserLosesAccessOnTheNextRefresh(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		method      string
		pathSuffix  string
		body        any
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"deleted admin",
			http.MethodDelete,
			"",
			nil,
			http.StatusUnauthorized,
			api.ErrorTypeUnauthorized,
		},
		{
			"admin demoted to reader",
			http.MethodPatch,
			"/role",
			roleBody{Role: string(auth.RoleReader)},
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(
				t,
				user.Router,
				apitest.WithConfig(func(cfg *config.Config) {
					// Every request refreshes its session.
					cfg.Auth.RefreshRate = 0
				}),
			)
			cookie, _ := app.Login(t, auth.RoleAdmin)
			targetCookie, targetID := app.Login(t, auth.RoleAdmin)

			res := app.Do(t, apitest.Request{
				Method: tt.method,
				Path:   userPath + "/" + targetID.String() + tt.pathSuffix,
				Body:   tt.body,
				Cookie: cookie,
			})
			if res.Status != http.StatusOK || res.Message != successMessage {
				t.Fatalf(
					"%s = %d %s, want 200 Success",
					tt.name,
					res.Status,
					res.Message,
				)
			}

			res = app.Do(t, apitest.Request{
				Method: http.MethodGet,
				Path:   userPath,
				Body:   nil,
				Cookie: targetCookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"list users as the %s = %d %s, want %d %s",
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
