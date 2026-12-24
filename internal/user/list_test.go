package user_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/user"
)

type userJSON struct {
	ID    string    `json:"id"`
	Name  string    `json:"name"`
	Email string    `json:"email"`
	Role  auth.Role `json:"role"`
}

func TestListReturnsEveryUserWithoutTheirPassword(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, user.Router)
	cookie, adminID := app.Login(t, auth.RoleAdmin)
	_, readerID := app.Login(t, auth.RoleReader)

	res := app.Do(t, apitest.Request{
		Method: http.MethodGet,
		Path:   userPath,
		Body:   nil,
		Cookie: cookie,
	})
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf(
			"list users = %d %s, want 200 Success",
			res.Status,
			res.Message,
		)
	}

	if strings.Contains(strings.ToLower(string(res.Data)), "password") {
		t.Errorf("list users data = %s, want no password field", res.Data)
	}

	var users []userJSON
	if err := json.Unmarshal(res.Data, &users); err != nil {
		t.Fatalf("decode users %s: %v", res.Data, err)
	}

	want := map[string]auth.Role{
		adminID.String():  auth.RoleAdmin,
		readerID.String(): auth.RoleReader,
	}
	if len(users) != len(want) {
		t.Fatalf("list users = %+v, want %d users", users, len(want))
	}

	for _, u := range users {
		if want[u.ID] != u.Role || u.Email != u.ID+"@example.test" {
			t.Errorf("listed user %+v, want role %s", u, want[u.ID])
		}
	}
}
