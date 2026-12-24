package session_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/session"
)

const maxAmount = 100000000

func TestCreateStoresTheSessionLast(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body fieldsBody
		want sessionJSON
	}{
		{
			"session",
			fieldsBody{
				Name:        afternoon,
				HintText:    "Taller",
				SessionDate: someDate,
				Prices:      prices(5000, 1500),
			},
			sessionJSON{
				ID:          "",
				Name:        afternoon,
				HintText:    "Taller",
				SortOrder:   2,
				SessionDate: someDate,
				IsActive:    true,
				Prices:      prices(5000, 1500),
			},
		},
		{
			"date is answered in UTC",
			fieldsBody{
				Name:        afternoon,
				HintText:    "",
				SessionDate: someDateLima,
				Prices:      prices(1, 1),
			},
			sessionJSON{
				ID:          "",
				Name:        afternoon,
				HintText:    "",
				SortOrder:   2,
				SessionDate: someDate,
				IsActive:    true,
				Prices:      prices(1, 1),
			},
		},
		{
			"free session",
			fieldsBody{
				Name:        afternoon,
				HintText:    "",
				SessionDate: someDate,
				Prices:      prices(0, 0),
			},
			sessionJSON{
				ID:          "",
				Name:        afternoon,
				HintText:    "",
				SortOrder:   2,
				SessionDate: someDate,
				IsActive:    true,
				Prices:      prices(0, 0),
			},
		},
		{
			"unicode texts and amounts at their limits",
			fieldsBody{
				Name:        strings.Repeat("é", 100),
				HintText:    strings.Repeat("ñ", 64),
				SessionDate: someDate,
				Prices:      prices(maxAmount, maxAmount),
			},
			sessionJSON{
				ID:          "",
				Name:        strings.Repeat("é", 100),
				HintText:    strings.Repeat("ñ", 64),
				SortOrder:   2,
				SessionDate: someDate,
				IsActive:    true,
				Prices:      prices(maxAmount, maxAmount),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, session.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)
			formID := newForm(t, app)
			newSession(t, app, formID, sessionRow{
				name:      existing,
				sortOrder: 1,
				active:    true,
			})

			res := app.Do(t, apitest.Request{
				Method: http.MethodPost,
				Path:   sessionPath(formID),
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

			var got sessionJSON
			if err := json.Unmarshal(res.Data, &got); err != nil {
				t.Fatalf("decode session %s: %v", res.Data, err)
			}

			if _, err := uuid.Parse(got.ID); err != nil {
				t.Errorf("create id = %q, want a UUID", got.ID)
			}

			got.ID = ""
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("create %+v = %+v, want %+v", tt.body, got, tt.want)
			}
		})
	}
}

func TestCreateRejects(t *testing.T) {
	t.Parallel()

	valid := func(change func(*fieldsBody)) fieldsBody {
		body := fieldsBody{
			Name:        morning,
			HintText:    "",
			SessionDate: someDate,
			Prices:      prices(100, 100),
		}
		change(&body)

		return body
	}

	tests := []struct {
		name string
		body any
	}{
		{"malformed JSON", `{"name":`},
		{"missing name", valid(func(b *fieldsBody) { b.Name = "" })},
		{
			"name one past the limit",
			valid(func(b *fieldsBody) { b.Name = strings.Repeat("é", 101) }),
		},
		{
			"hint one past the limit",
			valid(func(b *fieldsBody) { b.HintText = strings.Repeat("ñ", 65) }),
		},
		{"missing date", valid(func(b *fieldsBody) { b.SessionDate = "" })},
		{
			"date past the window",
			valid(func(b *fieldsBody) { b.SessionDate = tooLate }),
		},
		{
			"name with a trailing space",
			valid(func(b *fieldsBody) { b.Name = "Mañana " }),
		},
		{
			"hint with a line break",
			valid(func(b *fieldsBody) { b.HintText = "a\nb" }),
		},
		{
			"malformed date",
			valid(func(b *fieldsBody) { b.SessionDate = "2027-03-01" }),
		},
		{
			"negative amount",
			valid(func(b *fieldsBody) { b.Prices = prices(-1, 0) }),
		},
		{
			"amount one past the limit",
			valid(func(b *fieldsBody) { b.Prices = prices(maxAmount+1, 1) }),
		},
		{"no prices", valid(func(b *fieldsBody) { b.Prices = nil })},
		{
			"a currency the form does not offer",
			valid(func(b *fieldsBody) {
				b.Prices = []priceJSON{
					{CurrencyCode: pen, AmountCents: 1},
					{CurrencyCode: eur, AmountCents: 1},
				}
			}),
		},
		{
			"a missing form currency",
			valid(func(b *fieldsBody) { b.Prices = prices(1, 1)[:1] }),
		},
		{
			"duplicate currencies",
			valid(func(b *fieldsBody) {
				b.Prices = []priceJSON{
					{CurrencyCode: pen, AmountCents: 1},
					{CurrencyCode: pen, AmountCents: 2},
				}
			}),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, session.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)
			formID := newForm(t, app)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPost,
				Path:   sessionPath(formID),
				Body:   tt.body,
				Cookie: cookie,
			})
			if res.Status != http.StatusBadRequest ||
				res.Message != string(api.ErrorTypeBadRequest) {
				t.Errorf(
					"create %+v = %d %s, want 400 BAD_REQUEST",
					tt.body,
					res.Status,
					res.Message,
				)
			}

			got := listSessions(t, app, cookie, sessionPath(formID))
			if len(got) != 0 {
				t.Errorf(
					"sessions after a rejected create = %+v, want none",
					got,
				)
			}
		})
	}
}

func TestCreateRejectsAnUnknownForm(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		path        string
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"a form not stored",
			sessionPath(uuid.New()),
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"an invalid form id",
			"/api/v1/form/not-a-uuid/session",
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, session.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)

			res := app.Do(t, apitest.Request{
				Method: http.MethodPost,
				Path:   tt.path,
				Body: fieldsBody{
					Name:        morning,
					HintText:    "",
					SessionDate: someDate,
					Prices:      prices(1, 1),
				},
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf(
					"POST %s = %d %s, want %d %s",
					tt.path,
					res.Status,
					res.Message,
					tt.wantStatus,
					tt.wantMessage,
				)
			}
		})
	}
}
