package idtypes_test

import (
	"net/http"
	"slices"
	"testing"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/idtypes"
)

func TestListFiltersByActiveState(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		query      string
		wantLabels []string
	}{
		{"active by default", "", []string{dni, ce, passport}},
		{"only active", "?active=true", []string{dni, ce, passport}},
		{"inactive", "?active=false", []string{carne}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, idtypes.Router)
			cookie, _ := app.Login(t, auth.RoleReader)
			newInactiveCarne(t, app)

			got := labels(listIDTypes(t, app, cookie, tt.query))
			if !slices.Equal(got, tt.wantLabels) {
				t.Errorf("list%s = %v, want %v", tt.query, got, tt.wantLabels)
			}
		})
	}
}

func TestListAnswersTheIDTypeFields(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, idtypes.Router)
	cookie, _ := app.Login(t, auth.RoleReader)

	got := listIDTypes(t, app, cookie, "")
	want := []idTypeJSON{
		{ID: "", Label: dni, SortOrder: 0, AllowLetters: false, MaxLen: 8},
		{ID: "", Label: ce, SortOrder: 1, AllowLetters: true, MaxLen: 12},
		{ID: "", Label: passport, SortOrder: 2, AllowLetters: true, MaxLen: 12},
	}

	for i := range got {
		got[i].ID = ""
	}

	if !slices.Equal(got, want) {
		t.Errorf("list = %+v, want %+v", got, want)
	}
}

func TestListRejectsAnInvalidActiveFilter(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, idtypes.Router)
	cookie, _ := app.Login(t, auth.RoleReader)

	res := app.Do(t, apitest.Request{
		Method: http.MethodGet,
		Path:   idTypePath + "?active=maybe",
		Body:   nil,
		Cookie: cookie,
	})
	if res.Status != http.StatusBadRequest ||
		res.Message != string(api.ErrorTypeBadRequest) {
		t.Errorf(
			"list?active=maybe = %d %s, want 400 BAD_REQUEST",
			res.Status,
			res.Message,
		)
	}
}
