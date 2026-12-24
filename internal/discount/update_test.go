package discount_test

import (
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/discount"
)

func TestUpdateChangesTheDiscountAndItsPrices(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body fieldsBody
		want discountJSON
	}{
		{
			"into an early bird",
			fieldsBody{
				DiscountType: typeEarlyBird,
				Name:         "Preventa ñandú",
				HintText:     "Hasta marzo",
				Prices:       prices(300, 200),
				CutoffDate:   cutoff,
			},
			discountJSON{
				ID:           "",
				DiscountType: typeEarlyBird,
				Name:         "Preventa ñandú",
				HintText:     "Hasta marzo",
				SortOrder:    1,
				CutoffDate:   cutoff,
				IsActive:     true,
				Prices:       prices(300, 200),
			},
		},
		{
			"into meals included",
			fieldsBody{
				DiscountType: typeMealsIncluded,
				Name:         comidas,
				HintText:     "",
				Prices:       prices(300, 200),
				CutoffDate:   "",
			},
			discountJSON{
				ID:           "",
				DiscountType: typeMealsIncluded,
				Name:         comidas,
				HintText:     "",
				SortOrder:    1,
				CutoffDate:   "",
				IsActive:     true,
				Prices:       prices(0, 0),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, discount.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)
			formID := newForm(t, app)
			id := newDiscount(t, app, formID, discountRow{
				name:      beca,
				sortOrder: 1,
				active:    true,
			})
			path := discountPath(formID) + "/" + id.String()

			res := app.Do(t, apitest.Request{
				Method: http.MethodPut,
				Path:   path,
				Body:   tt.body,
				Cookie: cookie,
			})
			if res.Status != http.StatusOK || res.Message != successMessage {
				t.Fatalf(
					"PUT %s %+v = %d %s, want 200 Success",
					path,
					tt.body,
					res.Status,
					res.Message,
				)
			}

			got := listDiscounts(t, app, cookie, discountPath(formID))
			tt.want.ID = id.String()

			if len(got) != 1 || !reflect.DeepEqual(got[0], tt.want) {
				t.Errorf(
					"discounts after update = %+v, want [%+v]",
					got,
					tt.want,
				)
			}
		})
	}
}

func TestUpdateRejects(t *testing.T) {
	t.Parallel()

	valid := fieldsBody{
		DiscountType: typeOther,
		Name:         beca,
		HintText:     "",
		Prices:       prices(100, 100),
		CutoffDate:   "",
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
			"a zero amount",
			sameForm,
			storedID,
			fieldsBody{
				DiscountType: typeOther,
				Name:         beca,
				HintText:     "",
				Prices:       prices(100, 0),
				CutoffDate:   "",
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a missing form currency",
			sameForm,
			storedID,
			fieldsBody{
				DiscountType: typeOther,
				Name:         beca,
				HintText:     "",
				Prices:       prices(100, 100)[1:],
				CutoffDate:   "",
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
			id := newDiscount(t, app, formID, discountRow{
				name:      existing,
				sortOrder: 1,
				active:    true,
			})

			path := discountPath(tt.form(t, app, formID)) + "/" + tt.id(id)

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

			got := listDiscounts(t, app, cookie, discountPath(formID))
			if len(got) != 1 || got[0].Name != existing ||
				!reflect.DeepEqual(got[0].Prices, prices(1000, 1000)) {
				t.Errorf("discounts after a rejected update = %+v", got)
			}
		})
	}
}

func TestUpdateKeepsOnlyTheStoredPastCutoff(t *testing.T) {
	t.Parallel()

	earlyBird := func(cutoffDate string) fieldsBody {
		return fieldsBody{
			DiscountType: typeEarlyBird,
			Name:         beca,
			HintText:     "",
			Prices:       prices(100, 100),
			CutoffDate:   cutoffDate,
		}
	}

	tests := []struct {
		name       string
		stored     time.Time
		body       fieldsBody
		wantStatus int
	}{
		{
			"the stored past cutoff",
			yesterday,
			earlyBird(yesterday.Format(time.RFC3339)),
			http.StatusOK,
		},
		{
			"the stored cutoff of over a year ago",
			longAgo,
			earlyBird(longAgo.Format(time.RFC3339)),
			http.StatusOK,
		},
		{"a future cutoff", yesterday, earlyBird(cutoff), http.StatusOK},
		{
			"another past cutoff",
			yesterday,
			earlyBird(yesterday.Add(-time.Hour).Format(time.RFC3339)),
			http.StatusBadRequest,
		},
		{
			"a cutoff past the window",
			longAgo,
			earlyBird(tooLate),
			http.StatusBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, discount.Router)
			cookie, _ := app.Login(t, auth.RoleWriter)
			formID := newForm(t, app)
			id := newDiscount(t, app, formID, discountRow{
				name:      existing,
				sortOrder: 1,
				active:    true,
			})

			if _, err := app.Server.DB().ExecContext(
				t.Context(),
				"UPDATE discounts SET discount_type = 'EARLY_BIRD', "+
					"cutoff_date = ? WHERE id = ?",
				tt.stored.Unix(), id[:],
			); err != nil {
				t.Fatalf("store past cutoff: %v", err)
			}

			path := discountPath(formID) + "/" + id.String()

			res := app.Do(t, apitest.Request{
				Method: http.MethodPut,
				Path:   path,
				Body:   tt.body,
				Cookie: cookie,
			})
			if res.Status != tt.wantStatus {
				t.Errorf(
					"PUT %s with cutoff %s = %d %s, want %d",
					path,
					tt.body.CutoffDate,
					res.Status,
					res.Message,
					tt.wantStatus,
				)
			}
		})
	}
}
