package auth_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
)

type createUserBody struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

// emailedPassword is the second dictionary value of the welcome email; the
// first is the email address.
var emailedPassword = regexp.MustCompile(`<dd[^>]*>\s*([^<\s]+)\s*</dd>`)

func TestCreateUserStoresTheUserAndEmailsThePassword(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body createUserBody
	}{
		{
			"a reader",
			createUserBody{
				Name:  luisName,
				Email: luisEmail,
				Role:  string(auth.RoleReader),
			},
		},
		{
			"a 100 character unicode name",
			createUserBody{
				Name:  strings.Repeat("ñ", 100),
				Email: luisEmail,
				Role:  string(auth.RoleAdmin),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, _ := newApp(t, nil)
			cookie, _ := app.Login(t, auth.RoleAdmin)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPost,
				Path:   createPath,
				Body:   tt.body,
				Cookie: cookie,
			})
			if res.Status != http.StatusOK || res.Message != successMessage {
				t.Fatalf(
					"create user %+v = %d %s, want 200",
					tt.body,
					res.Status,
					res.Message,
				)
			}

			var got createUserBody
			if err := json.Unmarshal(res.Data, &got); err != nil {
				t.Fatalf("decode %s: %v", res.Data, err)
			}

			if got != tt.body {
				t.Errorf("created user = %+v, want %+v", got, tt.body)
			}

			assertEmailedPasswordLogsIn(t, app, tt.body.Email)
		})
	}
}

// assertEmailedPasswordLogsIn checks that one welcome email went to email
// and that its password logs in.
func assertEmailedPasswordLogsIn(
	t *testing.T,
	app *apitest.App,
	email string,
) {
	t.Helper()

	sent := app.Mail.Messages()
	if len(sent) != 1 || sent[0].To != email {
		t.Fatalf("sent = %+v, want one email to %s", sent, email)
	}

	matches := emailedPassword.FindAllStringSubmatch(sent[0].HTML, -1)
	if len(matches) != 2 {
		t.Fatalf(
			"welcome email dictionary = %v, want email and password",
			matches,
		)
	}

	login := app.Do(t, apitest.Request{
		Method: http.MethodPost,
		Path:   loginPath,
		Body:   loginBody{Email: email, Password: matches[1][1]},
		Cookie: nil,
	})
	if login.Status != http.StatusOK || login.Message != successMessage {
		t.Errorf("log in with the emailed password = %d %s, want 200 Success",
			login.Status, login.Message)
	}
}

func TestCreateUserRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		body        any
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"a taken email",
			createUserBody{
				Name:  anaName,
				Email: anaEmail,
				Role:  string(auth.RoleReader),
			},
			http.StatusBadRequest,
			api.ErrorTypeDuplicate,
		},
		{
			"an empty name",
			createUserBody{
				Name:  "",
				Email: luisEmail,
				Role:  string(auth.RoleReader),
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a name with a trailing space",
			createUserBody{
				Name:  luisName + " ",
				Email: luisEmail,
				Role:  string(auth.RoleReader),
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a name with a line break",
			createUserBody{
				Name:  "Luis\nGómez",
				Email: luisEmail,
				Role:  string(auth.RoleReader),
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a name one past the limit",
			createUserBody{
				Name:  strings.Repeat("ñ", 101),
				Email: luisEmail,
				Role:  string(auth.RoleReader),
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"an uppercase email",
			createUserBody{
				Name:  luisName,
				Email: "Luis@example.com",
				Role:  string(auth.RoleReader),
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a non-ASCII email",
			createUserBody{
				Name:  luisName,
				Email: "luís@example.com",
				Role:  string(auth.RoleReader),
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a lowercase role",
			createUserBody{
				Name:  luisName,
				Email: luisEmail,
				Role:  "reader",
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"malformed JSON",
			`{"name":`,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, hasher := newApp(t, nil)
			cookie, _ := app.Login(t, auth.RoleAdmin)
			addAna(t, app, hasher, auth.RoleReader)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPost,
				Path:   createPath,
				Body:   tt.body,
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"create user %v = %d %s, want %d %s",
					tt.body, res.Status, res.Message,
					tt.wantStatus, tt.wantMessage,
				)
			}

			if sent := app.Mail.Messages(); len(sent) != 0 {
				t.Errorf("sent %d emails, want none", len(sent))
			}
		})
	}
}

func TestCreateUserRemovesTheUserWhenTheEmailFails(t *testing.T) {
	t.Parallel()

	app, _ := newApp(t, nil)
	cookie, _ := app.Login(t, auth.RoleAdmin)
	app.Mail.Fail(errors.New("provider down"))

	res := app.Do(t, apitest.Request{
		Method: http.MethodPost,
		Path:   createPath,
		Body: createUserBody{
			Name:  luisName,
			Email: luisEmail,
			Role:  string(auth.RoleReader),
		},
		Cookie: cookie,
	})
	if res.Status != http.StatusInternalServerError ||
		res.Message != string(api.ErrorTypeEmailSend) {
		t.Errorf(
			"create user with a failing provider = %d %s, want 500 EMAIL_SEND",
			res.Status,
			res.Message,
		)
	}

	var count int
	if err := app.Server.DB().QueryRowContext(
		t.Context(),
		"SELECT COUNT(*) FROM users WHERE email = '"+luisEmail+"'",
	).Scan(&count); err != nil {
		t.Fatalf("count users: %v", err)
	}

	if count != 0 {
		t.Errorf("users stored after the failed email = %d, want 0", count)
	}
}

func TestCreateUserRequiresASession(t *testing.T) {
	t.Parallel()

	app, _ := newApp(t, nil)

	res := app.Do(t, apitest.Request{
		Method: http.MethodPost,
		Path:   createPath,
		Body: createUserBody{
			Name:  luisName,
			Email: luisEmail,
			Role:  string(auth.RoleReader),
		},
		Cookie: nil,
	})
	if res.Status != http.StatusUnauthorized ||
		res.Message != string(api.ErrorTypeUnauthorized) {
		t.Errorf(
			"create user without a session = %d %s, want 401 UNAUTHORIZED",
			res.Status,
			res.Message,
		)
	}

	if sent := app.Mail.Messages(); len(sent) != 0 {
		t.Errorf("sent %d emails, want none", len(sent))
	}
}
