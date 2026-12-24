package idtypes_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/idtypes"
)

func TestGetByIDAnswersTheIDType(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, idtypes.Router)
	cookie, _ := app.Login(t, auth.RoleReader)
	id := newInactiveCarne(t, app)

	res := app.Do(t, apitest.Request{
		Method: http.MethodGet,
		Path:   idTypePath + "/" + id.String(),
		Body:   nil,
		Cookie: cookie,
	})
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf(
			"get %s = %d %s, want 200 Success",
			id,
			res.Status,
			res.Message,
		)
	}

	var got idTypeJSON
	if err := json.Unmarshal(res.Data, &got); err != nil {
		t.Fatalf("decode id type %s: %v", res.Data, err)
	}

	want := idTypeJSON{
		ID:           id.String(),
		Label:        carne,
		SortOrder:    1,
		AllowLetters: true,
		MaxLen:       10,
	}
	if got != want {
		t.Errorf("get %s = %+v, want %+v", id, got, want)
	}
}

func TestGetByIDRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		id          string
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			caseNotStored,
			uuid.NewString(),
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			caseInvalidID,
			"not-a-uuid",
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, idtypes.Router)
			cookie, _ := app.Login(t, auth.RoleReader)

			res := app.Do(t, apitest.Request{
				Method: http.MethodGet,
				Path:   idTypePath + "/" + tt.id,
				Body:   nil,
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"get %s = %d %s, want %d %s",
					tt.id, res.Status, res.Message,
					tt.wantStatus, tt.wantMessage,
				)
			}
		})
	}
}
