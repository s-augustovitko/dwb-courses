package session_test

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/session"
)

func TestUpdateChangesTheSessionAndItsPrices(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, session.Router)
	cookie, _ := app.Login(t, auth.RoleWriter)
	formID := newForm(t, app)
	id := newSession(t, app, formID, sessionRow{
		name:      morning,
		sortOrder: 1,
		active:    true,
	})
	path := sessionPath(formID) + "/" + id.String()
	body := fieldsBody{
		Name:        "Noche ñandú",
		HintText:    "Cena",
		SessionDate: someDateLima,
		Prices:      prices(0, 200),
	}

	res := app.Do(t, apitest.Request{
		Method: http.MethodPut,
		Path:   path,
		Body:   body,
		Cookie: cookie,
	})
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf(
			"PUT %s %+v = %d %s, want 200 Success",
			path,
			body,
			res.Status,
			res.Message,
		)
	}

	got := listSessions(t, app, cookie, sessionPath(formID))
	want := sessionJSON{
		ID:          id.String(),
		Name:        "Noche ñandú",
		HintText:    "Cena",
		SortOrder:   1,
		SessionDate: someDate,
		IsActive:    true,
		Prices:      prices(0, 200),
	}

	if len(got) != 1 || !reflect.DeepEqual(got[0], want) {
		t.Errorf("sessions after update = %+v, want [%+v]", got, want)
	}
}

func TestUpdateRejects(t *testing.T) {
	t.Parallel()

	valid := fieldsBody{
		Name:        morning,
		HintText:    "",
		SessionDate: someDate,
		Prices:      prices(100, 100),
	}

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
			valid,
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			caseOtherForm,
			otherForm,
			storedID,
			valid,
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"an invalid id",
			sameForm,
			invalidID,
			valid,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a malformed body",
			sameForm,
			storedID,
			`{"name":`,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a missing date",
			sameForm,
			storedID,
			fieldsBody{
				Name:        morning,
				HintText:    "",
				SessionDate: "",
				Prices:      prices(100, 100),
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a missing form currency",
			sameForm,
			storedID,
			fieldsBody{
				Name:        morning,
				HintText:    "",
				SessionDate: someDate,
				Prices:      prices(100, 100)[1:],
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, session.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)
			formID := newForm(t, app)
			id := newSession(t, app, formID, sessionRow{
				name:      existing,
				sortOrder: 1,
				active:    true,
			})

			path := sessionPath(tt.form(t, app, formID)) + "/" + tt.id(id)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPut,
				Path:   path,
				Body:   tt.body,
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"PUT %s %+v = %d %s, want %d %s",
					path, tt.body, res.Status, res.Message,
					tt.wantStatus, tt.wantMessage,
				)
			}

			got := listSessions(t, app, cookie, sessionPath(formID))
			if len(got) != 1 || got[0].Name != existing ||
				!reflect.DeepEqual(got[0].Prices, prices(1000, 1000)) {
				t.Errorf("sessions after a rejected update = %+v", got)
			}
		})
	}
}

func TestUpdateKeepsOnlyTheStoredOldDate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		date       string
		wantStatus int
	}{
		{"the stored old date", oldDate, http.StatusOK},
		{"the stored old date in UTC-5", oldDateLima, http.StatusOK},
		{"a date in the window", someDate, http.StatusOK},
		{"another old date", otherOldDate, http.StatusBadRequest},
		{"a date past the window", tooLate, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, session.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)
			formID := newForm(t, app)
			id := newSession(t, app, formID, sessionRow{
				name:      existing,
				sortOrder: 1,
				active:    true,
			})

			if _, err := app.Server.DB().ExecContext(
				t.Context(),
				"UPDATE sessions SET session_date = unixepoch(?) WHERE id = ?",
				oldDate,
				id[:],
			); err != nil {
				t.Fatalf("store old date: %v", err)
			}

			path := sessionPath(formID) + "/" + id.String()

			res := app.Do(t, apitest.Request{
				Method: http.MethodPut,
				Path:   path,
				Body: fieldsBody{
					Name:        morning,
					HintText:    "",
					SessionDate: tt.date,
					Prices:      prices(100, 100),
				},
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus {
				t.Errorf(
					"PUT %s with date %s = %d %s, want %d",
					path, tt.date, res.Status, res.Message, tt.wantStatus,
				)
			}
		})
	}
}
