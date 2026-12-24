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

type orderBody struct {
	Items []orderItem `json:"items"`
}

type orderItem struct {
	ID    string `json:"id"`
	Order int64  `json:"order"`
}

func TestUpdateOrderReordersTheActiveIDTypes(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, idtypes.Router)
	cookie, _ := app.Login(t, auth.RoleWriter)
	ids := activeIDs(t, app, cookie)

	res := app.Do(t, apitest.Request{
		Method: http.MethodPatch,
		Path:   idTypePath + "/order",
		Body: orderBody{Items: []orderItem{
			{ID: ids[passport], Order: 1},
			{ID: ids[dni], Order: 2},
			{ID: ids[ce], Order: 1000000},
		}},
		Cookie: cookie,
	})
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf(
			"update order = %d %s, want 200 Success",
			res.Status,
			res.Message,
		)
	}

	got := labels(listIDTypes(t, app, cookie, ""))
	if want := []string{passport, dni, ce}; !slices.Equal(got, want) {
		t.Errorf("order after update = %v, want %v", got, want)
	}
}

func TestUpdateOrderRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		items       func(ids map[string]string) []orderItem
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"a list missing an active id type",
			func(ids map[string]string) []orderItem {
				return []orderItem{{ids[ce], 1}, {ids[dni], 2}}
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"an inactive id type",
			func(ids map[string]string) []orderItem {
				return []orderItem{
					{ids[ce], 1}, {ids[dni], 2}, {ids[carne], 3},
				}
			},
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			caseNotStored,
			func(ids map[string]string) []orderItem {
				return []orderItem{
					{ids[ce], 1}, {ids[dni], 2}, {uuid.NewString(), 3},
				}
			},
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"a single item",
			func(ids map[string]string) []orderItem {
				return []orderItem{{ids[ce], 1}}
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"duplicate ids",
			func(ids map[string]string) []orderItem {
				return []orderItem{{ids[ce], 1}, {ids[ce], 2}, {ids[dni], 3}}
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"duplicate orders",
			func(ids map[string]string) []orderItem {
				return []orderItem{
					{ids[ce], 1}, {ids[dni], 1}, {ids[passport], 2},
				}
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"order zero",
			func(ids map[string]string) []orderItem {
				return []orderItem{
					{ids[ce], 0}, {ids[dni], 1}, {ids[passport], 2},
				}
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"order one past the limit",
			func(ids map[string]string) []orderItem {
				return []orderItem{
					{ids[ce], 1}, {ids[dni], 2}, {ids[passport], 1000001},
				}
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, idtypes.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)
			ids := activeIDs(t, app, cookie)
			ids[carne] = newInactiveCarne(t, app).String()
			items := tt.items(ids)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPatch,
				Path:   idTypePath + "/order",
				Body:   orderBody{Items: items},
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"update order %v = %d %s, want %d %s",
					items, res.Status, res.Message,
					tt.wantStatus, tt.wantMessage,
				)
			}

			got := labels(listIDTypes(t, app, cookie, ""))
			if want := []string{dni, ce, passport}; !slices.Equal(got, want) {
				t.Errorf(
					"order after a rejected update = %v, want %v",
					got,
					want,
				)
			}
		})
	}
}
