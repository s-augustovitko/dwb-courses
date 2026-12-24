package forms_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/forms"
)

// listItemJSON is a form as GET /form answers it.
type listItemJSON struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	IsEnabled bool   `json:"isEnabled"`

	SessionCount    int    `json:"sessionCount"`
	MealCount       int    `json:"mealCount"`
	CurrenciesCount int    `json:"currenciesCount"`
	MainCurrency    string `json:"mainCurrency"`

	UpdatedAt time.Time `json:"updatedAt"`
}

func listForms(
	t *testing.T,
	app *apitest.App,
	cookie *http.Cookie,
	query string,
) []listItemJSON {
	t.Helper()

	res := app.Do(t, apitest.Request{
		Method: http.MethodGet,
		Path:   formPath + query,
		Body:   nil,
		Cookie: cookie,
	})
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf(
			"GET /form%s = %d %s, want 200",
			query,
			res.Status,
			res.Message,
		)
	}

	var items []listItemJSON
	if err := json.Unmarshal(res.Data, &items); err != nil {
		t.Fatalf("decode forms %s: %v", res.Data, err)
	}

	return items
}

func TestListFiltersByEnabledNewestFirst(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		query string
		want  []int // indexes into the stored forms, oldest first
	}{
		{"enabled by default", "", []int{2, 0}},
		{"only enabled", "?enabled=true", []int{2, 0}},
		{"disabled", "?enabled=false", []int{1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, forms.Router)
			cookie, _ := app.Login(t, auth.RoleReader)

			stored := []string{
				insertForm(t, app, true, pen).String(),
				insertForm(t, app, false, pen).String(),
				insertForm(t, app, true, pen).String(),
			}

			var ids, want []string
			for _, item := range listForms(t, app, cookie, tt.query) {
				ids = append(ids, item.ID)
			}

			for _, i := range tt.want {
				want = append(want, stored[i])
			}

			if !slices.Equal(ids, want) {
				t.Errorf("list%s ids = %v, want %v", tt.query, ids, want)
			}
		})
	}
}

func TestListAnswersTheCounts(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		codes    []string
		sessions int
		meals    int
		wantMain string
	}{
		{"nothing attached", nil, 0, 0, ""},
		{
			"main currency is the first by sort order",
			[]string{usd, pen},
			2,
			1,
			soles,
		},
		{"only dollars", []string{usd}, 0, 3, "Dólares"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, forms.Router)
			cookie, _ := app.Login(t, auth.RoleReader)
			formID := insertForm(t, app, true, tt.codes...)
			db := app.Server.DB()

			for range tt.sessions {
				id := uuid.New()
				if _, err := db.ExecContext(
					t.Context(),
					"INSERT INTO sessions (id, form_id, name, session_date) VALUES (?, ?, 'S', 0)",
					id[:],
					formID[:],
				); err != nil {
					t.Fatalf("insert session: %v", err)
				}
			}

			for range tt.meals {
				id := uuid.New()
				if _, err := db.ExecContext(
					t.Context(),
					"INSERT INTO meals (id, form_id, name, meal_date) VALUES (?, ?, 'M', 0)",
					id[:],
					formID[:],
				); err != nil {
					t.Fatalf("insert meal: %v", err)
				}
			}

			items := listForms(t, app, cookie, "")
			want := []listItemJSON{{
				ID:              formID.String(),
				Title:           "Curso",
				IsEnabled:       true,
				SessionCount:    tt.sessions,
				MealCount:       tt.meals,
				CurrenciesCount: len(tt.codes),
				MainCurrency:    tt.wantMain,
				UpdatedAt:       api.FromUnix(firstCreatedAt),
			}}

			if !slices.Equal(items, want) {
				t.Errorf("list = %+v, want %+v", items, want)
			}
		})
	}
}

func TestListRejectsAnInvalidEnabledFilter(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, forms.Router)
	cookie, _ := app.Login(t, auth.RoleReader)

	res := app.Do(t, apitest.Request{
		Method: http.MethodGet,
		Path:   formPath + "?enabled=maybe",
		Body:   nil,
		Cookie: cookie,
	})
	if res.Status != http.StatusBadRequest ||
		res.Message != string(api.ErrorTypeBadRequest) {
		t.Errorf(
			"list?enabled=maybe = %d %s, want 400 BAD_REQUEST",
			res.Status,
			res.Message,
		)
	}
}
