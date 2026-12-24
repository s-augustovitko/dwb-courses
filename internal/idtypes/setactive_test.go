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

type activeBody struct {
	Active bool `json:"active"`
}

type labelOrder struct {
	label string
	order int64
}

func labelOrders(idTypes []idTypeJSON) []labelOrder {
	out := make([]labelOrder, 0, len(idTypes))
	for _, idType := range idTypes {
		out = append(out, labelOrder{idType.Label, idType.SortOrder})
	}

	return out
}

func TestSetActiveMovesTheIDTypeToTheEndOfItsNewList(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		target       string
		active       bool
		wantActive   []labelOrder
		wantInactive []labelOrder
	}{
		{
			"deactivate",
			ce,
			false,
			[]labelOrder{{dni, 0}, {passport, 2}},
			[]labelOrder{{carne, 1}, {ce, 2}},
		},
		{
			"activate",
			carne,
			true,
			[]labelOrder{{dni, 0}, {ce, 1}, {passport, 2}, {carne, 3}},
			[]labelOrder{},
		},
		{
			"activate an active one",
			dni,
			true,
			[]labelOrder{{dni, 0}, {ce, 1}, {passport, 2}},
			[]labelOrder{{carne, 1}},
		},
		{
			"deactivate an inactive one",
			carne,
			false,
			[]labelOrder{{dni, 0}, {ce, 1}, {passport, 2}},
			[]labelOrder{{carne, 1}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, idtypes.Router)
			cookie, _ := app.Login(t, auth.RoleAdmin)
			ids := activeIDs(t, app, cookie)
			ids[carne] = newInactiveCarne(t, app).String()
			path := idTypePath + "/" + ids[tt.target] + "/active"

			res := app.Do(t, apitest.Request{
				Method: http.MethodPatch,
				Path:   path,
				Body:   activeBody{Active: tt.active},
				Cookie: cookie,
			})
			if res.Status != http.StatusOK || res.Message != successMessage {
				t.Fatalf(
					"PATCH %s = %d %s, want 200 Success",
					path,
					res.Status,
					res.Message,
				)
			}

			gotActive := labelOrders(listIDTypes(t, app, cookie, ""))
			gotInactive := labelOrders(
				listIDTypes(t, app, cookie, "?active=false"),
			)

			if !slices.Equal(gotActive, tt.wantActive) ||
				!slices.Equal(gotInactive, tt.wantInactive) {
				t.Errorf(
					"after setting %s active=%v: active %v, inactive %v; "+
						"want %v, %v",
					tt.target, tt.active, gotActive, gotInactive,
					tt.wantActive, tt.wantInactive,
				)
			}
		})
	}
}

func TestSetActiveRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		path        string
		body        any
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			caseNotStored,
			idTypePath + "/" + uuid.NewString() + "/active",
			activeBody{Active: false},
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			caseInvalidID,
			idTypePath + "/not-a-uuid/active",
			activeBody{Active: false},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a malformed body",
			idTypePath + "/" + uuid.NewString() + "/active",
			`{"active":`,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, idtypes.Router)
			cookie, _ := app.Login(t, auth.RoleAdmin)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPatch,
				Path:   tt.path,
				Body:   tt.body,
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"PATCH %s %v = %d %s, want %d %s",
					tt.path, tt.body, res.Status, res.Message,
					tt.wantStatus, tt.wantMessage,
				)
			}
		})
	}
}
