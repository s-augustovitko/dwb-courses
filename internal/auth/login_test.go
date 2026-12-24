package auth_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/config"
)

type loginBody struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func TestLogInStartsASession(t *testing.T) {
	t.Parallel()

	app, hasher := newApp(t, nil)
	addAna(t, app, hasher, auth.RoleWriter)

	res := app.Do(t, apitest.Request{
		Method: http.MethodPost,
		Path:   loginPath,
		Body:   loginBody{Email: anaEmail, Password: anaPhrase},
		Cookie: nil,
	})
	if res.Status != http.StatusOK || res.Message != successMessage ||
		string(res.Data) != trueData {
		t.Fatalf(
			"log in = %d %s %s, want 200 true",
			res.Status,
			res.Message,
			res.Data,
		)
	}

	cookie := sessionCookie(app, res)
	if cookie == nil || !cookie.HttpOnly || !cookie.Secure ||
		cookie.SameSite != http.SameSiteStrictMode {
		t.Fatalf(
			"session cookie = %+v, want HttpOnly, Secure, SameSite=Strict",
			cookie,
		)
	}

	validated := app.Do(t, apitest.Request{
		Method: http.MethodGet,
		Path:   validatePath,
		Body:   nil,
		Cookie: cookie,
	})
	if validated.Status != http.StatusOK ||
		validated.Message != successMessage {
		t.Errorf(
			"validate with the new session = %d %s, want 200",
			validated.Status,
			validated.Message,
		)
	}
}

func TestLogInRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		body        any
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"a wrong password",
			loginBody{Email: anaEmail, Password: anaPhrase + "-otra"},
			http.StatusUnauthorized,
			api.ErrorTypeInvalidLogin,
		},
		{
			"an unknown email",
			loginBody{Email: luisEmail, Password: anaPhrase},
			http.StatusUnauthorized,
			api.ErrorTypeInvalidLogin,
		},
		{
			"a password at the 254 character limit",
			loginBody{Email: anaEmail, Password: strings.Repeat("a", 254)},
			http.StatusUnauthorized,
			api.ErrorTypeInvalidLogin,
		},
		{
			"a password one past the limit",
			loginBody{Email: anaEmail, Password: strings.Repeat("a", 255)},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a password with a line break",
			loginBody{Email: anaEmail, Password: anaPhrase + "\n"},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"an uppercase email",
			loginBody{Email: "ANA@example.com", Password: anaPhrase},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"an invalid email",
			loginBody{Email: "ana", Password: anaPhrase},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"an empty password",
			loginBody{Email: anaEmail, Password: ""},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"malformed JSON",
			`{"email":`,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, hasher := newApp(t, nil)
			addAna(t, app, hasher, auth.RoleWriter)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPost,
				Path:   loginPath,
				Body:   tt.body,
				Cookie: nil,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"log in with %s = %d %s, want %d %s",
					tt.name, res.Status, res.Message,
					tt.wantStatus, tt.wantMessage,
				)
			}

			if cookie := sessionCookie(
				app,
				res,
			); cookie != nil &&
				cookie.MaxAge > 0 {
				t.Errorf("failed log in set session cookie %+v", cookie)
			}
		})
	}
}

func TestLogInRejectsBrokenStoredUsers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		update      string
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"an invalid stored hash",
			"UPDATE users SET password_hash = 'not-a-hash'",
			http.StatusUnauthorized,
			api.ErrorTypeInvalidLogin,
		},
		{
			"an unknown stored role",
			"UPDATE users SET role = 'OWNER'",
			http.StatusInternalServerError,
			api.ErrorTypeUnexpected,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, hasher := newApp(t, nil)
			addAna(t, app, hasher, auth.RoleWriter)

			if _, err := app.Server.DB().
				ExecContext(t.Context(), tt.update); err != nil {
				t.Fatalf("%s: %v", tt.update, err)
			}

			res := app.Do(t, apitest.Request{
				Method: http.MethodPost,
				Path:   loginPath,
				Body:   loginBody{Email: anaEmail, Password: anaPhrase},
				Cookie: nil,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"log in after %q = %d %s, want %d %s",
					tt.update, res.Status, res.Message,
					tt.wantStatus, tt.wantMessage,
				)
			}
		})
	}
}

func TestLogInAnswersUnexpectedWhenTheDatabaseFails(t *testing.T) {
	t.Parallel()

	app, hasher := newApp(t, nil)
	addAna(t, app, hasher, auth.RoleWriter)

	if err := app.Server.DB().Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}

	res := app.Do(t, apitest.Request{
		Method: http.MethodPost,
		Path:   loginPath,
		Body:   loginBody{Email: anaEmail, Password: anaPhrase},
		Cookie: nil,
	})
	if res.Status != http.StatusInternalServerError ||
		res.Message != string(api.ErrorTypeUnexpected) {
		t.Errorf(
			"log in with the database closed = %d %s, want %d %s",
			res.Status, res.Message,
			http.StatusInternalServerError, api.ErrorTypeUnexpected,
		)
	}
}

// Both emails answer the same, so a busy hasher never reveals which one exists.
func TestLogInAnswersUnexpectedWhenNoHashSlotIsFree(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		email string
	}{
		{"known email", anaEmail},
		{"unknown email", luisEmail},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, hasher := newApp(t, func(cfg *config.Config) {
				cfg.Timeout.Sm = 200 * time.Millisecond
			})
			addAna(t, app, hasher, auth.RoleWriter)
			hasher.HoldAllSlots(t)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPost,
				Path:   loginPath,
				Body:   loginBody{Email: tt.email, Password: anaPhrase},
				Cookie: nil,
			})
			if res.Status != http.StatusInternalServerError ||
				res.Message != string(api.ErrorTypeUnexpected) {
				t.Errorf(
					"log in as %s with every hash slot taken = %d %s, want %d %s",
					tt.email,
					res.Status,
					res.Message,
					http.StatusInternalServerError,
					api.ErrorTypeUnexpected,
				)
			}
		})
	}
}

func TestLogInLimitsAttemptsPerEmail(t *testing.T) {
	t.Parallel()

	app, hasher := newApp(t, func(cfg *config.Config) {
		cfg.RateLimit.AuthEmail = 2
	})
	addAna(t, app, hasher, auth.RoleWriter)

	tests := []struct {
		email       string
		password    string
		wantStatus  int
		wantMessage string
	}{
		// Every attempt counts, successful or not.
		{anaEmail, anaPhrase, http.StatusOK, successMessage},
		{
			anaEmail,
			"incorrecta",
			http.StatusUnauthorized,
			string(api.ErrorTypeInvalidLogin),
		},
		{
			anaEmail,
			anaPhrase,
			http.StatusTooManyRequests,
			string(api.ErrorTypeRateLimit),
		},
		{
			luisEmail,
			"incorrecta",
			http.StatusUnauthorized,
			string(api.ErrorTypeInvalidLogin),
		},
	}
	// The attempts share one limiter, so they run in order.
	for i, tt := range tests {
		res := app.Do(t, apitest.Request{
			Method: http.MethodPost,
			Path:   loginPath,
			Body:   loginBody{Email: tt.email, Password: tt.password},
			Cookie: nil,
		})
		if res.Status != tt.wantStatus || res.Message != tt.wantMessage {
			t.Errorf(
				"attempt %d for %s = %d %s, want %d %s",
				i+1, tt.email, res.Status, res.Message,
				tt.wantStatus, tt.wantMessage,
			)
		}
	}
}

func TestLogInFailsWhenTheOldSessionCannotBeRevoked(t *testing.T) {
	t.Parallel()

	app, hasher, storage := newFailingStorageApp(t)
	addAna(t, app, hasher, auth.RoleWriter)
	cookie, _ := app.Login(t, auth.RoleReader)

	storage.fail()

	res := app.Do(t, apitest.Request{
		Method: http.MethodPost,
		Path:   loginPath,
		Body:   loginBody{Email: anaEmail, Password: anaPhrase},
		Cookie: cookie,
	})
	if res.Status != http.StatusInternalServerError ||
		res.Message != string(api.ErrorTypeUnexpected) {
		t.Errorf(
			"log in with the storage down = %d %s, want 500 UNEXPECTED",
			res.Status,
			res.Message,
		)
	}
}
