package registration_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
)

func TestAdminRemoveDiscountRemovesAManualLine(t *testing.T) {
	t.Parallel()

	app, cookie, form := staffAdmin(t)
	orderID := seedStaffOrder(t, app.Server.DB(), form, staffPendingOrder())

	added := staffDecode(
		t,
		app.Do(
			t,
			apitest.Request{
				Method: http.MethodPost,
				Path:   staffOrderPath(orderID, "/discounts"),
				Body: staffDiscountBody{
					DiscountID:  form.Other,
					AmountCents: nil,
				},
				Cookie: cookie,
			},
		),
	)

	view := staffDecode(
		t,
		app.Do(
			t,
			apitest.Request{
				Method: http.MethodDelete,
				Path: staffOrderPath(
					orderID,
					"/discounts/"+added.Discounts[0].LineID,
				),
				Body:   nil,
				Cookie: cookie,
			},
		),
	)

	if len(view.Discounts) != 0 || view.TotalCents != staffSessionPEN {
		t.Errorf("after removing the line: %+v total %d, want none and %d",
			view.Discounts, view.TotalCents, staffSessionPEN)
	}
}

func TestAdminRemoveDiscountRejects(t *testing.T) {
	t.Parallel()

	automaticLine := uuid.Must(uuid.NewV7())
	cancelled := staffOrder{
		Status:    staffCancelled,
		Document:  testDocument,
		PaidCents: 0,
		Pending:   false,
	}

	tests := []struct {
		name        string
		line        string
		order       staffOrder
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"an automatic line",
			automaticLine.String(),
			staffPendingOrder(),
			http.StatusConflict,
			api.ErrorTypeConflict,
		},
		{
			"an unknown line",
			uuid.NewString(),
			staffPendingOrder(),
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"an invalid line id",
			"not-a-uuid",
			staffPendingOrder(),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			staffCaseCancelled,
			automaticLine.String(),
			cancelled,
			http.StatusConflict,
			api.ErrorTypeConflict,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, cookie, form := staffAdmin(t)
			db := app.Server.DB()
			orderID := seedStaffOrder(t, db, form, tt.order)
			staffExec(t, db, "INSERT INTO order_discount_items (id, order_id, "+
				"discount_id, name_snapshot, amount_cents) "+
				"VALUES (?, ?, ?, 'Todas', 100)",
				automaticLine[:], orderID[:], form.AllSession[:])

			res := app.Do(
				t,
				apitest.Request{
					Method: http.MethodDelete,
					Path:   staffOrderPath(orderID, "/discounts/"+tt.line),
					Body:   nil,
					Cookie: cookie,
				},
			)
			staffWantError(
				t,
				res,
				staffWant{tt.name, tt.wantStatus, tt.wantMessage},
			)
		})
	}
}
