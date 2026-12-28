package auth_test

import (
	"net/http"
	"sync"
	"testing"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
)

func TestLogOutRevokesTheSession(t *testing.T) {
	t.Parallel()

	app, _ := newApp(t, nil)
	cookie, _ := app.Login(t, auth.RoleReader)

	res := app.Do(t, apitest.Request{
		Method: http.MethodDelete,
		Path:   logoutPath,
		Body:   nil,
		Cookie: cookie,
	})
	if res.Status != http.StatusOK || res.Message != successMessage ||
		string(res.Data) != trueData {
		t.Fatalf(
			"log out = %d %s %s, want 200 true",
			res.Status,
			res.Message,
			res.Data,
		)
	}

	if cleared := sessionCookie(
		app,
		res,
	); cleared == nil ||
		cleared.Value != "" {
		t.Errorf(
			"log out cookie = %+v, want the session cookie cleared",
			cleared,
		)
	}

	validated := app.Do(t, apitest.Request{
		Method: http.MethodGet,
		Path:   validatePath,
		Body:   nil,
		Cookie: cookie,
	})
	if validated.Status != http.StatusUnauthorized ||
		validated.Message != string(api.ErrorTypeUnauthorized) {
		t.Errorf(
			"validate after log out = %d %s, want 401 UNAUTHORIZED",
			validated.Status,
			validated.Message,
		)
	}
}

// Browsers ignore a __Host- cookie without Secure and Path=/.
func TestLogOutExpiresTheCookieInTheBrowser(t *testing.T) {
	t.Parallel()

	app, _ := newApp(t, nil)
	cookie, _ := app.Login(t, auth.RoleReader)

	res := app.Do(t, apitest.Request{
		Method: http.MethodDelete,
		Path:   logoutPath,
		Body:   nil,
		Cookie: cookie,
	})

	cleared := sessionCookie(app, res)
	if cleared == nil || cleared.MaxAge >= 0 || cleared.Path != "/" ||
		!cleared.Secure {
		t.Errorf(
			"log out cookie = %+v, want it expired with Path=/ and Secure",
			cleared,
		)
	}
}

func TestLogOutWithoutSessionSucceeds(t *testing.T) {
	t.Parallel()

	app, _ := newApp(t, nil)

	res := app.Do(t, apitest.Request{
		Method: http.MethodDelete,
		Path:   logoutPath,
		Body:   nil,
		Cookie: nil,
	})
	if res.Status != http.StatusOK || res.Message != successMessage ||
		string(res.Data) != trueData {
		t.Errorf(
			"log out without session = %d %s %s, want 200 true",
			res.Status,
			res.Message,
			res.Data,
		)
	}
}

func TestLogOutWithAMalformedTokenSucceedsWithoutStorage(t *testing.T) {
	t.Parallel()

	app, _, storage := newFailingStorageApp(t)
	storage.fail()

	res := app.Do(t, apitest.Request{
		Method: http.MethodDelete,
		Path:   logoutPath,
		Body:   nil,
		Cookie: testCookie("not-a-session-token"),
	})
	if res.Status != http.StatusOK || res.Message != successMessage ||
		string(res.Data) != trueData {
		t.Errorf("log out with a malformed token = %d %s %s, want 200 true",
			res.Status, res.Message, res.Data)
	}
}

func TestLogOutWithARotatedCookieRevokesTheNewSession(t *testing.T) {
	t.Parallel()

	app, _ := newApp(t, refreshEveryRequest)
	oldCookie, _ := app.Login(t, auth.RoleReader)

	rotated := app.Do(t, apitest.Request{
		Method: http.MethodGet,
		Path:   validatePath,
		Body:   nil,
		Cookie: oldCookie,
	})

	newCookie := sessionCookie(app, rotated)
	if newCookie == nil {
		t.Fatalf("validate on refresh = %d, want a new cookie", rotated.Status)
	}

	res := app.Do(t, apitest.Request{
		Method: http.MethodDelete,
		Path:   logoutPath,
		Body:   nil,
		Cookie: oldCookie,
	})
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf("log out = %d %s, want 200", res.Status, res.Message)
	}

	tests := []struct {
		name   string
		cookie *http.Cookie
	}{
		{"the old cookie", oldCookie},
		{"the new cookie", newCookie},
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
			if res.Status != http.StatusUnauthorized ||
				res.Message != string(api.ErrorTypeUnauthorized) {
				t.Errorf(
					"validate with %s after log out = %d %s, want 401 UNAUTHORIZED",
					tt.name,
					res.Status,
					res.Message,
				)
			}
		})
	}
}

func TestLogOutDuringARotationLeavesNoSession(t *testing.T) {
	t.Parallel()

	app, _ := newApp(t, refreshEveryRequest)

	for range 200 {
		cookie, _ := app.Login(t, auth.RoleReader)

		var (
			requests sync.WaitGroup
			rotated  apitest.Response
		)

		requests.Go(func() {
			rotated = app.Do(t, apitest.Request{
				Method: http.MethodGet,
				Path:   validatePath,
				Body:   nil,
				Cookie: cookie,
			})
		})
		requests.Go(func() {
			app.Do(t, apitest.Request{
				Method: http.MethodDelete,
				Path:   logoutPath,
				Body:   nil,
				Cookie: cookie,
			})
		})
		requests.Wait()

		res := app.Do(t, apitest.Request{
			Method: http.MethodGet,
			Path:   validatePath,
			Body:   nil,
			Cookie: sessionCookie(app, rotated),
		})
		if res.Status != http.StatusUnauthorized ||
			res.Message != string(api.ErrorTypeUnauthorized) {
			t.Fatalf(
				"validate after log out during a rotation = %d %s, want 401 UNAUTHORIZED",
				res.Status,
				res.Message,
			)
		}
	}
}

func TestLogOutAnswersUnexpectedWhenTheSessionStorageFails(t *testing.T) {
	t.Parallel()

	app, _, storage := newFailingStorageApp(t)
	cookie, _ := app.Login(t, auth.RoleReader)

	storage.fail()

	res := app.Do(t, apitest.Request{
		Method: http.MethodDelete,
		Path:   logoutPath,
		Body:   nil,
		Cookie: cookie,
	})
	if res.Status != http.StatusInternalServerError ||
		res.Message != string(api.ErrorTypeUnexpected) {
		t.Errorf(
			"log out with the storage down = %d %s, want 500 UNEXPECTED",
			res.Status,
			res.Message,
		)
	}
}
