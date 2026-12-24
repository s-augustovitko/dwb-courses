package auth_test

import (
	"errors"
	"testing"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
)

var errProvider = errors.New("provider down")

func TestCreateInitialAdmin(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		existingRole auth.Role
		email        string
		sendErr      error
		wantErr      error
		wantAdmins   int
		wantSent     int
	}{
		{"creates the first admin", "", anaEmail, nil, nil, 1, 1},
		{"keeps an existing admin", auth.RoleAdmin, anaEmail, nil, nil, 1, 0},
		{
			"ignores non-admin users",
			auth.RoleWriter,
			luisEmail,
			nil,
			nil,
			1,
			1,
		},
		{
			"fails on an invalid email",
			"",
			"ANA@example.com",
			nil,
			auth.ErrInvalidUser,
			0,
			0,
		},
		{
			"removes the admin when the email fails",
			"",
			anaEmail,
			errProvider,
			auth.ErrEmailSend,
			0,
			0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(
				t,
				func(fiber.Router, api.Server) {},
				apitest.WithHasher(auth.NewTestHasher(t)),
			)
			app.LoginAs(t, tt.existingRole)
			app.Mail.Fail(tt.sendErr)

			app.Server.Cfg().DefaultUser.Name = anaName
			app.Server.Cfg().DefaultUser.Email = tt.email

			err := auth.CreateInitialAdmin(
				app.Server,
				app.Server.BaseLogger(),
			)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf(
					"CreateInitialAdmin() error = %v, want %v",
					err,
					tt.wantErr,
				)
			}

			var admins int
			if err := app.Server.DB().QueryRowContext(
				t.Context(),
				"SELECT COUNT(*) FROM users WHERE role = 'ADMIN'",
			).Scan(&admins); err != nil {
				t.Fatalf("count admins: %v", err)
			}

			if sent := len(
				app.Mail.Messages(),
			); admins != tt.wantAdmins ||
				sent != tt.wantSent {
				t.Errorf(
					"admins = %d, sent = %d; want %d, %d",
					admins,
					sent,
					tt.wantAdmins,
					tt.wantSent,
				)
			}
		})
	}
}
