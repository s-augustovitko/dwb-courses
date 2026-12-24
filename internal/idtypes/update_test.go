package idtypes_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/idtypes"
)

func TestUpdateChangesTheIDType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body fieldsBody
	}{
		{
			"new label and rules",
			fieldsBody{
				Label:        "Carné de extranjería",
				MaxLen:       9,
				AllowLetters: true,
			},
		},
		{
			"same label in another case",
			fieldsBody{Label: "ce", MaxLen: 12, AllowLetters: false},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, idtypes.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)
			id := activeIDs(t, app, cookie)[ce]

			res := app.Do(t, apitest.Request{
				Method: http.MethodPut,
				Path:   idTypePath + "/" + id,
				Body:   tt.body,
				Cookie: cookie,
			})
			if res.Status != http.StatusOK || res.Message != successMessage {
				t.Fatalf(
					"update %+v = %d %s, want 200 Success",
					tt.body,
					res.Status,
					res.Message,
				)
			}

			got := listIDTypes(t, app, cookie, "")
			want := idTypeJSON{
				ID:           id,
				Label:        tt.body.Label,
				SortOrder:    1,
				AllowLetters: tt.body.AllowLetters,
				MaxLen:       tt.body.MaxLen,
			}

			if !slices.Contains(got, want) {
				t.Errorf(
					"id types after update = %+v, want %+v in it",
					got,
					want,
				)
			}
		})
	}
}

// storedID, unknownID and invalidID pick the id a Rejects case sends: the
// stored id type's, one that does not exist or one that is not a UUID.
func storedID(id string) string { return id }

func unknownID(string) string { return uuid.NewString() }

func invalidID(string) string { return "not-a-uuid" }

func TestUpdateRejects(t *testing.T) {
	t.Parallel()

	valid := fieldsBody{Label: ce, MaxLen: 12, AllowLetters: true}

	tests := []struct {
		name        string
		id          func(stored string) string
		body        any
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			caseNotStored,
			unknownID,
			valid,
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			caseInvalidID,
			invalidID,
			valid,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a malformed body",
			storedID,
			`{"label":`,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"letters with a length below the shortest lettered document",
			storedID,
			fieldsBody{Label: ce, MaxLen: 5, AllowLetters: true},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"the label of another id type",
			storedID,
			fieldsBody{Label: dni, MaxLen: 12, AllowLetters: true},
			http.StatusBadRequest,
			api.ErrorTypeDuplicate,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, idtypes.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)

			id := tt.id(activeIDs(t, app, cookie)[ce])

			res := app.Do(t, apitest.Request{
				Method: http.MethodPut,
				Path:   idTypePath + "/" + id,
				Body:   tt.body,
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"update %s %+v = %d %s, want %d %s",
					id, tt.body, res.Status, res.Message,
					tt.wantStatus, tt.wantMessage,
				)
			}

			got := labels(listIDTypes(t, app, cookie, ""))
			if want := []string{dni, ce, passport}; !slices.Equal(got, want) {
				t.Errorf(
					"id types after a rejected update = %v, want %v",
					got,
					want,
				)
			}
		})
	}
}
