package auth_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/config"
)

func TestGuardRejectsAMissingOrInvalidSession(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		cookie *http.Cookie
	}{
		{"no cookie", nil},
		{"empty token", testCookie("")},
		{"unknown token", testCookie(strings.Repeat("a", 86))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, _ := newApp(t, nil)

			res := app.Do(t, apitest.Request{
				Method: http.MethodGet,
				Path:   validatePath,
				Body:   nil,
				Cookie: tt.cookie,
			})
			if res.Status != http.StatusUnauthorized ||
				res.Message != string(api.ErrorTypeUnauthorized) {
				t.Errorf(
					"validate with %s = %d %s, want 401 UNAUTHORIZED",
					tt.name,
					res.Status,
					res.Message,
				)
			}
		})
	}
}

func TestGuardRejectsAMalformedTokenWithoutReadingStorage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		token string
	}{
		{"one character short", strings.Repeat("a", 85)},
		{"one character long", strings.Repeat("a", 87)},
		{"outside the URL-safe base64 alphabet", strings.Repeat("a", 85) + "+"},
		{"a padding character", strings.Repeat("a", 85) + "="},
		{"a dot", strings.Repeat("a", 85) + "."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, _, storage := newFailingStorageApp(t)
			storage.fail()

			res := app.Do(t, apitest.Request{
				Method: http.MethodGet,
				Path:   validatePath,
				Body:   nil,
				Cookie: testCookie(tt.token),
			})
			if res.Status != http.StatusUnauthorized ||
				res.Message != string(api.ErrorTypeUnauthorized) {
				t.Errorf(
					"validate with a token %s = %d %s, want 401 UNAUTHORIZED",
					tt.name,
					res.Status,
					res.Message,
				)
			}
		})
	}
}

func TestGuardRevokesASessionUsedFromAnotherBrowser(t *testing.T) {
	t.Parallel()

	app, _ := newApp(t, nil)
	cookie, _ := app.Login(t, auth.RoleReader)

	req := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodGet,
		validatePath,
		http.NoBody,
	)
	req.Header.Set("User-Agent", "another-browser")
	req.AddCookie(cookie)

	res := app.Send(t, req)
	if res.Status != http.StatusUnauthorized ||
		res.Message != string(api.ErrorTypeUnauthorized) {
		t.Fatalf(
			"validate from another browser = %d %s, want 401 UNAUTHORIZED",
			res.Status,
			res.Message,
		)
	}

	again := app.Do(t, apitest.Request{
		Method: http.MethodGet,
		Path:   validatePath,
		Body:   nil,
		Cookie: cookie,
	})
	if again.Status != http.StatusUnauthorized {
		t.Errorf(
			"validate from the first browser after revoke = %d %s, want 401",
			again.Status,
			again.Message,
		)
	}
}

func TestGuardChecksThePermissionOfTheRole(t *testing.T) {
	t.Parallel()

	tests := []struct {
		role        auth.Role
		wantStatus  int
		wantMessage string
	}{
		{
			auth.RoleReader,
			http.StatusForbidden,
			string(api.ErrorTypePermission),
		},
		{
			auth.RoleWriter,
			http.StatusForbidden,
			string(api.ErrorTypePermission),
		},
		// An admin passes the guard; the empty body then fails validation.
		{
			auth.RoleAdmin,
			http.StatusBadRequest,
			string(api.ErrorTypeBadRequest),
		},
	}
	for _, tt := range tests {
		t.Run(string(tt.role), func(t *testing.T) {
			t.Parallel()

			app, _ := newApp(t, nil)
			cookie, _ := app.Login(t, tt.role)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPost,
				Path:   createPath,
				Body:   createUserBody{Name: "", Email: "", Role: ""},
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus || res.Message != tt.wantMessage {
				t.Errorf(
					"create user as %s = %d %s, want %d %s",
					tt.role, res.Status, res.Message,
					tt.wantStatus, tt.wantMessage,
				)
			}
		})
	}
}

// refreshEveryRequest makes the guard refresh the session on every request.
func refreshEveryRequest(cfg *config.Config) {
	cfg.Auth.RefreshRate = 0
}

func TestGuardReloadsTheRoleOnlyOnRefresh(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		configure   func(*config.Config)
		wantStatus  int
		wantMessage api.ErrorType
	}{
		// The admin role still passes the guard, so the empty body is rejected.
		{
			"refresh not due",
			nil,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"refresh due",
			refreshEveryRequest,
			http.StatusForbidden,
			api.ErrorTypePermission,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, _ := newApp(t, tt.configure)
			cookie, userID := app.Login(t, auth.RoleAdmin)

			if _, err := app.Server.DB().ExecContext(
				t.Context(),
				"UPDATE users SET role = 'READER' WHERE id = ?",
				userID[:],
			); err != nil {
				t.Fatalf("demote user: %v", err)
			}

			res := app.Do(t, apitest.Request{
				Method: http.MethodPost,
				Path:   createPath,
				Body:   createUserBody{Name: "", Email: "", Role: ""},
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"create user after demotion = %d %s, want %d %s",
					res.Status, res.Message, tt.wantStatus, tt.wantMessage,
				)
			}
		})
	}
}

func TestGuardKeepsTheSessionWhenTheRoleCannotBeLoaded(t *testing.T) {
	t.Parallel()

	app, _ := newApp(t, refreshEveryRequest)
	cookie, _ := app.Login(t, auth.RoleReader)

	// Without its table the role query fails; renaming it back is the recovery.
	tests := []struct {
		update      string
		wantStatus  int
		wantMessage string
	}{
		{
			"ALTER TABLE users RENAME TO users_away",
			http.StatusInternalServerError,
			string(api.ErrorTypeUnexpected),
		},
		{
			"ALTER TABLE users_away RENAME TO users",
			http.StatusOK,
			successMessage,
		},
	}
	// The updates build on each other, so they run in order.
	for _, tt := range tests {
		if _, err := app.Server.DB().ExecContext(
			t.Context(),
			tt.update,
		); err != nil {
			t.Fatalf("%s: %v", tt.update, err)
		}

		res := app.Do(t, apitest.Request{
			Method: http.MethodGet,
			Path:   validatePath,
			Body:   nil,
			Cookie: cookie,
		})
		if res.Status != tt.wantStatus || res.Message != tt.wantMessage {
			t.Errorf(
				"validate after %q = %d %s, want %d %s",
				tt.update, res.Status, res.Message,
				tt.wantStatus, tt.wantMessage,
			)
		}
	}
}

func TestGuardRotatesTheSessionOnRefresh(t *testing.T) {
	t.Parallel()

	app, _ := newApp(t, refreshEveryRequest)
	oldCookie, _ := app.Login(t, auth.RoleReader)

	res := app.Do(t, apitest.Request{
		Method: http.MethodGet,
		Path:   validatePath,
		Body:   nil,
		Cookie: oldCookie,
	})

	newCookie := sessionCookie(app, res)
	if res.Status != http.StatusOK || res.Message != successMessage ||
		newCookie == nil ||
		newCookie.Value == oldCookie.Value {
		t.Fatalf(
			"validate on refresh = %d %s with cookie %+v, want 200 and a new token",
			res.Status,
			res.Message,
			newCookie,
		)
	}

	tests := []struct {
		name   string
		cookie *http.Cookie
	}{
		{"the new token", newCookie},
		{"the old token during the rotation grace", oldCookie},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			res := app.Do(t, apitest.Request{
				Method: http.MethodGet,
				Path:   validatePath,
				Body:   nil,
				Cookie: tt.cookie,
			})
			if res.Status != http.StatusOK || res.Message != successMessage {
				t.Errorf(
					"validate with %s after rotation = %d %s, want 200",
					tt.cookie.Value,
					res.Status,
					res.Message,
				)
			}
		})
	}
}

func TestGuardAnswersUnauthorizedWhenTheUserWasDeleted(t *testing.T) {
	t.Parallel()

	app, _ := newApp(t, refreshEveryRequest)
	cookie, userID := app.Login(t, auth.RoleReader)

	if _, err := app.Server.DB().ExecContext(
		t.Context(),
		"DELETE FROM users WHERE id = ?",
		userID[:],
	); err != nil {
		t.Fatalf("delete user: %v", err)
	}

	tests := []struct {
		wantStatus  int
		wantMessage api.ErrorType
	}{
		// The guard finds no user and ends the session, so the next
		// request has no session either.
		{http.StatusUnauthorized, api.ErrorTypeUnauthorized},
		{http.StatusUnauthorized, api.ErrorTypeUnauthorized},
	}
	// The requests share one session, so they run in order.
	for i, tt := range tests {
		res := app.Do(t, apitest.Request{
			Method: http.MethodGet,
			Path:   validatePath,
			Body:   nil,
			Cookie: cookie,
		})
		if res.Status != tt.wantStatus ||
			res.Message != string(tt.wantMessage) {
			t.Errorf(
				"request %d after deleting the user = %d %s, want %d %s",
				i+1, res.Status, res.Message, tt.wantStatus, tt.wantMessage,
			)
		}
	}
}

func testCookie(value string) *http.Cookie {
	//exhaustruct:ignore // cookie defaults wanted
	return &http.Cookie{
		Name:     "session",
		Value:    value,
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	}
}

func TestGuardAnswersUnexpectedWhenTheSessionStorageFails(t *testing.T) {
	t.Parallel()

	app, _, storage := newFailingStorageApp(t)
	cookie, _ := app.Login(t, auth.RoleReader)

	storage.fail()

	res := app.Do(t, apitest.Request{
		Method: http.MethodGet,
		Path:   validatePath,
		Body:   nil,
		Cookie: cookie,
	})
	if res.Status != http.StatusInternalServerError ||
		res.Message != string(api.ErrorTypeUnexpected) {
		t.Errorf(
			"validate with the storage down = %d %s, want 500 UNEXPECTED",
			res.Status,
			res.Message,
		)
	}
}
