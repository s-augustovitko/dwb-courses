package idtypes_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/idtypes"
)

func TestCreateStoresTheIDTypeLast(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body fieldsBody
	}{
		{
			"digits only at the shortest length",
			fieldsBody{Label: "RUC", MaxLen: 1, AllowLetters: false},
		},
		{
			"letters at the shortest lettered length",
			fieldsBody{Label: "Carnet", MaxLen: 6, AllowLetters: true},
		},
		{
			"letters at the longest length",
			fieldsBody{Label: "Carnet", MaxLen: 32, AllowLetters: true},
		},
		{
			"unicode label at the 100 character limit",
			fieldsBody{
				Label:        strings.Repeat("é", 100),
				MaxLen:       12,
				AllowLetters: false,
			},
		},
		{
			"label that only differs from a stored one in a non-ASCII case",
			fieldsBody{Label: "CARNÉ", MaxLen: 10, AllowLetters: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, idtypes.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)
			newInactiveCarne(t, app)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPost,
				Path:   idTypePath,
				Body:   tt.body,
				Cookie: cookie,
			})
			if res.Status != http.StatusOK || res.Message != successMessage {
				t.Fatalf(
					"create %+v = %d %s, want 200 Success",
					tt.body,
					res.Status,
					res.Message,
				)
			}

			var got idTypeJSON
			if err := json.Unmarshal(res.Data, &got); err != nil {
				t.Fatalf("decode id type %s: %v", res.Data, err)
			}

			if _, err := uuid.Parse(got.ID); err != nil {
				t.Errorf("create id = %q, want a UUID", got.ID)
			}

			want := idTypeJSON{
				ID:           got.ID,
				Label:        tt.body.Label,
				SortOrder:    3,
				AllowLetters: tt.body.AllowLetters,
				MaxLen:       tt.body.MaxLen,
			}
			if got != want {
				t.Errorf("create %+v = %+v, want %+v", tt.body, got, want)
			}
		})
	}
}

func TestCreateRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		body        any
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"malformed JSON",
			`{"label":`,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"missing label",
			fieldsBody{Label: "", MaxLen: 8, AllowLetters: false},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"label one past the limit",
			fieldsBody{
				Label:        strings.Repeat("é", 101),
				MaxLen:       8,
				AllowLetters: false,
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"label with a leading space",
			fieldsBody{Label: " DNI", MaxLen: 8, AllowLetters: false},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"label with a line separator",
			fieldsBody{Label: "D\u2028NI", MaxLen: 8, AllowLetters: false},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"zero length",
			fieldsBody{Label: carne, MaxLen: 0, AllowLetters: false},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"length one past the limit",
			fieldsBody{Label: carne, MaxLen: 33, AllowLetters: true},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"letters with a length below the shortest lettered document",
			fieldsBody{Label: carne, MaxLen: 5, AllowLetters: true},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a stored label",
			fieldsBody{Label: dni, MaxLen: 8, AllowLetters: false},
			http.StatusBadRequest,
			api.ErrorTypeDuplicate,
		},
		{
			"a stored label in another ASCII case",
			fieldsBody{Label: "pasaporte", MaxLen: 8, AllowLetters: true},
			http.StatusBadRequest,
			api.ErrorTypeDuplicate,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, idtypes.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPost,
				Path:   idTypePath,
				Body:   tt.body,
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"create %+v = %d %s, want %d %s",
					tt.body, res.Status, res.Message,
					tt.wantStatus, tt.wantMessage,
				)
			}

			if got := listIDTypes(t, app, cookie, ""); len(got) != 3 {
				t.Errorf("id types after a rejected create = %+v, want 3", got)
			}
		})
	}
}
