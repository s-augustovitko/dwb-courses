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

func TestListFiltersByFormAndActiveState(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		query     string
		wantNames []string
	}{
		{"active by default", "", []string{first, second}},
		{"only active", "?active=true", []string{first, second}},
		{"inactive", "?active=false", []string{inactive}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, meal.Router)
			cookie, _ := app.Login(t, auth.RoleReader)
			formID := newForm(t, app)

			for _, row := range []mealRow{
				{name: second, sortOrder: 2, active: true},
				{name: first, sortOrder: 1, active: true},
				{name: inactive, sortOrder: 1, active: false},
			} {
				newMeal(t, app, formID, row)
			}

			newMeal(t, app, newForm(t, app), mealRow{
				name:      "Otro formulario",
				sortOrder: 1,
				active:    true,
			})

			got := names(
				listMeals(t, app, cookie, mealPath(formID)+tt.query),
			)
			if !slices.Equal(got, tt.wantNames) {
				t.Errorf("list%s = %v, want %v", tt.query, got, tt.wantNames)
			}
		})
	}
}

func TestListAnswersNothingForAnUnknownForm(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, meal.Router)
	cookie, _ := app.Login(t, auth.RoleReader)

	got := listMeals(t, app, cookie, mealPath(uuid.New()))
	if got == nil || len(got) != 0 {
		t.Errorf("list of an unknown form = %#v, want []", got)
	}
}

func TestListRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		path string
	}{
		{
			"an invalid active filter",
			mealPath(uuid.New()) + "?active=maybe",
		},
		{"an invalid form id", "/api/v1/form/not-a-uuid/meal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, meal.Router)
			cookie, _ := app.Login(t, auth.RoleReader)

			res := app.Do(t, apitest.Request{
				Method: http.MethodGet,
				Path:   tt.path,
				Body:   nil,
				Cookie: cookie,
			})
			if res.Status != http.StatusBadRequest ||
				res.Message != string(api.ErrorTypeBadRequest) {
				t.Errorf(
					"GET %s = %d %s, want 400 BAD_REQUEST",
					tt.path,
					res.Status,
					res.Message,
				)
			}
		})
	}
}
