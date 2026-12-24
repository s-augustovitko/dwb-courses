package auth_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
)

func TestValidateAnswersThePermissionsOfTheRole(t *testing.T) {
	t.Parallel()

	tests := []struct {
		role auth.Role
		want []auth.Permission
	}{
		{auth.RoleReader, []auth.Permission{auth.PermissionRead}},
		{
			auth.RoleWriter,
			[]auth.Permission{auth.PermissionRead, auth.PermissionWrite},
		},
		{
			auth.RoleAdmin,
			[]auth.Permission{
				auth.PermissionRead,
				auth.PermissionWrite,
				auth.PermissionAdmin,
			},
		},
	}
	for _, tt := range tests {
		t.Run(string(tt.role), func(t *testing.T) {
			t.Parallel()

			app, _ := newApp(t, nil)
			cookie, userID := app.Login(t, tt.role)

			res := app.Do(t, apitest.Request{
				Method: http.MethodGet,
				Path:   validatePath,
				Body:   nil,
				Cookie: cookie,
			})
			if res.Status != http.StatusOK || res.Message != successMessage {
				t.Fatalf(
					"validate as %s = %d %s, want 200",
					tt.role,
					res.Status,
					res.Message,
				)
			}

			var got struct {
				ID          string            `json:"id"`
				Permissions []auth.Permission `json:"permissions"`
			}
			if err := json.Unmarshal(res.Data, &got); err != nil {
				t.Fatalf("decode %s: %v", res.Data, err)
			}

			if got.ID != userID.String() ||
				!slices.Equal(got.Permissions, tt.want) {
				t.Errorf(
					"validate as %s = %+v, want id %s and %v",
					tt.role, got, userID, tt.want,
				)
			}
		})
	}
}
