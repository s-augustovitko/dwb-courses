package discount_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/discount"
)

type orderBody struct {
	Items []orderItem `json:"items"`
}

type orderItem struct {
	ID    string `json:"id"`
	Order int64  `json:"order"`
}

// orderFixture stores the active discounts A, B and C, the inactive one Z
// and the discount X of another form, and returns their ids by name.
func orderFixture(
	t *testing.T,
	app *apitest.App,
	formID uuid.UUID,
) map[string]string {
	t.Helper()

	ids := map[string]string{}
	for _, row := range []discountRow{
		{name: "A", sortOrder: 1, active: true},
		{name: "B", sortOrder: 2, active: true},
		{name: "C", sortOrder: 3, active: true},
		{name: "Z", sortOrder: 1, active: false},
	} {
		ids[row.name] = newDiscount(t, app, formID, row).String()
	}

	ids["X"] = newDiscount(t, app, newForm(t, app), discountRow{
		name:      "X",
		sortOrder: 1,
		active:    true,
	}).String()

	return ids
}

func TestUpdateOrderReordersTheActiveDiscounts(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, discount.Router)
	cookie, _ := app.Login(t, auth.RoleWriter)
	formID := newForm(t, app)
	ids := orderFixture(t, app, formID)

	res := app.Do(t, apitest.Request{
		Method: http.MethodPatch,
		Path:   discountPath(formID) + "/order",
		Body: orderBody{Items: []orderItem{
			{ID: ids["C"], Order: 1},
			{ID: ids["A"], Order: 2},
			{ID: ids["B"], Order: 1000000},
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

	got := names(listDiscounts(t, app, cookie, discountPath(formID)))
	if want := []string{"C", "A", "B"}; !slices.Equal(got, want) {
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
			"a list missing an active discount",
			func(ids map[string]string) []orderItem {
				return []orderItem{{ids["A"], 1}, {ids["B"], 2}}
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"an inactive discount",
			func(ids map[string]string) []orderItem {
				return []orderItem{{ids["B"], 1}, {ids["A"], 2}, {ids["Z"], 3}}
			},
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			caseOtherForm,
			func(ids map[string]string) []orderItem {
				return []orderItem{{ids["B"], 1}, {ids["A"], 2}, {ids["X"], 3}}
			},
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			caseNotStored,
			func(ids map[string]string) []orderItem {
				return []orderItem{
					{ids["B"], 1}, {ids["A"], 2}, {uuid.NewString(), 3},
				}
			},
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"a single item",
			func(ids map[string]string) []orderItem {
				return []orderItem{{ids["A"], 1}}
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"duplicate ids",
			func(ids map[string]string) []orderItem {
				return []orderItem{{ids["A"], 1}, {ids["A"], 2}, {ids["B"], 3}}
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"duplicate orders",
			func(ids map[string]string) []orderItem {
				return []orderItem{{ids["A"], 1}, {ids["B"], 1}, {ids["C"], 2}}
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"order zero",
			func(ids map[string]string) []orderItem {
				return []orderItem{{ids["A"], 0}, {ids["B"], 1}, {ids["C"], 2}}
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"order one past the limit",
			func(ids map[string]string) []orderItem {
				return []orderItem{
					{ids["A"], 1}, {ids["B"], 2}, {ids["C"], 1000001},
				}
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, discount.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)
			formID := newForm(t, app)
			items := tt.items(orderFixture(t, app, formID))

			res := app.Do(t, apitest.Request{
				Method: http.MethodPatch,
				Path:   discountPath(formID) + "/order",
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

			got := names(listDiscounts(t, app, cookie, discountPath(formID)))
			if want := []string{"A", "B", "C"}; !slices.Equal(got, want) {
				t.Errorf(
					"order after a rejected update = %v, want %v",
					got,
					want,
				)
			}
		})
	}
}
