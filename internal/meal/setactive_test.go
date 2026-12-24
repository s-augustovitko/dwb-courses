package meal_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/meal"
)

type activeBody struct {
	Active bool `json:"active"`
}

type namedOrder struct {
	name  string
	order int64
}

func namedOrders(meals []mealJSON) []namedOrder {
	out := make([]namedOrder, 0, len(meals))
	for _, d := range meals {
		out = append(out, namedOrder{name: d.Name, order: d.SortOrder})
	}

	return out
}

func TestSetActiveMovesTheMealToTheEndOfItsNewList(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		target       string
		active       bool
		wantActive   []namedOrder
		wantInactive []namedOrder
	}{
		{
			"deactivate",
			first,
			false,
			[]namedOrder{{second, 2}},
			[]namedOrder{{inactive, 1}, {first, 2}},
		},
		{
			"activate",
			inactive,
			true,
			[]namedOrder{{first, 1}, {second, 2}, {inactive, 3}},
			[]namedOrder{},
		},
		{
			"activate an active one",
			first,
			true,
			[]namedOrder{{first, 1}, {second, 2}},
			[]namedOrder{{inactive, 1}},
		},
		{
			"deactivate an inactive one",
			inactive,
			false,
			[]namedOrder{{first, 1}, {second, 2}},
			[]namedOrder{{inactive, 1}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, meal.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)
			formID := newForm(t, app)

			ids := map[string]uuid.UUID{}
			for _, row := range []mealRow{
				{name: first, sortOrder: 1, active: true},
				{name: second, sortOrder: 2, active: true},
				{name: inactive, sortOrder: 1, active: false},
			} {
				ids[row.name] = newMeal(t, app, formID, row)
			}

			path := mealPath(formID) + "/" + ids[tt.target].String() +
				"/active"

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

			base := mealPath(formID)
			gotActive := namedOrders(listMeals(t, app, cookie, base))
			gotInactive := namedOrders(
				listMeals(t, app, cookie, base+"?active=false"),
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
		form        func(t *testing.T, app *apitest.App, formID uuid.UUID) uuid.UUID
		id          func(stored uuid.UUID) string
		body        any
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			caseNotStored,
			sameForm,
			unknownID,
			activeBody{Active: false},
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			caseOtherForm,
			otherForm,
			storedID,
			activeBody{Active: false},
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"an invalid id",
			sameForm,
			invalidID,
			activeBody{Active: false},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a malformed body",
			sameForm,
			storedID,
			`{"active":`,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, meal.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)
			formID := newForm(t, app)
			id := newMeal(t, app, formID, mealRow{
				name:      morning,
				sortOrder: 1,
				active:    true,
			})

			path := mealPath(
				tt.form(t, app, formID),
			) + "/" + tt.id(
				id,
			) + "/active"

			res := app.Do(t, apitest.Request{
				Method: http.MethodPatch,
				Path:   path,
				Body:   tt.body,
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"PATCH %s %v = %d %s, want %d %s",
					path, tt.body, res.Status, res.Message,
					tt.wantStatus, tt.wantMessage,
				)
			}

			got := names(listMeals(t, app, cookie, mealPath(formID)))
			if !slices.Equal(got, []string{morning}) {
				t.Errorf("active meals after a rejected PATCH = %v", got)
			}
		})
	}
}
