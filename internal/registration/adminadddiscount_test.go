package registration_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
)

type staffDiscountBody struct {
	DiscountID  uuid.UUID `json:"discountId"`
	AmountCents *int64    `json:"amountCents"`
}

func TestAdminAddDiscountAddsAManualLine(t *testing.T) {
	t.Parallel()

	override, all := int64(300), int64(staffSessionPEN)

	tests := []struct {
		name       string
		amount     *int64
		wantAmount int64
	}{
		{"the form's price", nil, staffOtherPEN},
		{"an overridden amount", &override, override},
		{"the whole subtotal", &all, staffSessionPEN},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, cookie, form := staffAdmin(t)
			orderID := seedStaffOrder(
				t,
				app.Server.DB(),
				form,
				staffPendingOrder(),
			)

			view := staffDecode(
				t,
				app.Do(
					t,
					apitest.Request{
						Method: http.MethodPost,
						Path:   staffOrderPath(orderID, "/discounts"),
						Body: staffDiscountBody{
							DiscountID:  form.Other,
							AmountCents: tt.amount,
						},
						Cookie: cookie,
					},
				),
			)

			if len(view.Discounts) != 1 || !view.Discounts[0].Manual ||
				view.Discounts[0].ItemID != form.Other.String() ||
				view.Discounts[0].AmountCents != tt.wantAmount ||
				view.TotalCents != staffSessionPEN-tt.wantAmount {
				t.Errorf("add discount %v = %+v total %d, want one manual %s "+
					"line of %d and total %d", tt.amount, view.Discounts,
					view.TotalCents, form.Other, tt.wantAmount,
					staffSessionPEN-tt.wantAmount)
			}
		})
	}
}

func TestAdminAddDiscountRejects(t *testing.T) {
	t.Parallel()

	above := int64(staffSessionPEN + 1)
	cancelled := staffOrder{
		Status:    staffCancelled,
		Document:  testDocument,
		PaidCents: 0,
		Pending:   false,
	}

	tests := []struct {
		name        string
		discount    func(staffForm) uuid.UUID
		amount      *int64
		order       staffOrder
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"an inactive discount",
			func(f staffForm) uuid.UUID { return f.Inactive },
			nil,
			staffPendingOrder(),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"an automatic discount",
			func(f staffForm) uuid.UUID { return f.AllSession },
			nil,
			staffPendingOrder(),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"an unknown discount",
			func(staffForm) uuid.UUID { return uuid.New() },
			nil,
			staffPendingOrder(),
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"one cent above the subtotal",
			func(f staffForm) uuid.UUID { return f.Other },
			&above,
			staffPendingOrder(),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			staffCaseCancelled,
			func(f staffForm) uuid.UUID { return f.Other },
			nil,
			cancelled,
			http.StatusConflict,
			api.ErrorTypeConflict,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, cookie, form := staffAdmin(t)
			orderID := seedStaffOrder(t, app.Server.DB(), form, tt.order)

			res := app.Do(
				t,
				apitest.Request{
					Method: http.MethodPost,
					Path:   staffOrderPath(orderID, "/discounts"),
					Body: staffDiscountBody{
						DiscountID:  tt.discount(form),
						AmountCents: tt.amount,
					},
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

func TestAdminAddDiscountRejectsBadInput(t *testing.T) {
	t.Parallel()

	zero, tooMuch := int64(0), int64(100000001)

	tests := []struct {
		name        string
		body        any
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"a zero amount",
			staffDiscountBody{DiscountID: uuid.New(), AmountCents: &zero},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"above the maximum",
			staffDiscountBody{DiscountID: uuid.New(), AmountCents: &tooMuch},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"no discount",
			staffDiscountBody{DiscountID: uuid.Nil, AmountCents: nil},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			staffCaseMalformed,
			`{"discountId":`,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, cookie, form := staffAdmin(t)
			orderID := seedStaffOrder(
				t,
				app.Server.DB(),
				form,
				staffPendingOrder(),
			)

			res := app.Do(
				t,
				apitest.Request{
					Method: http.MethodPost,
					Path:   staffOrderPath(orderID, "/discounts"),
					Body:   tt.body,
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

func TestAdminAddDiscountRejectsAnotherFormsDiscount(t *testing.T) {
	t.Parallel()

	app, cookie, form := staffAdmin(t)
	other := seedStaffForm(t, app.Server.DB())
	orderID := seedStaffOrder(t, app.Server.DB(), form, staffPendingOrder())

	res := app.Do(
		t,
		apitest.Request{
			Method: http.MethodPost,
			Path:   staffOrderPath(orderID, "/discounts"),
			Body: staffDiscountBody{
				DiscountID:  other.Other,
				AmountCents: nil,
			},
			Cookie: cookie,
		},
	)
	staffWantError(
		t,
		res,
		staffWant{
			"add another form's discount",
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	)
}

func TestAdminAddDiscountRejectsTheSameDiscountTwice(t *testing.T) {
	t.Parallel()

	app, cookie, form := staffAdmin(t)
	orderID := seedStaffOrder(t, app.Server.DB(), form, staffPendingOrder())
	path := staffOrderPath(orderID, "/discounts")
	body := staffDiscountBody{DiscountID: form.Other, AmountCents: nil}

	staffDecode(
		t,
		app.Do(
			t,
			apitest.Request{
				Method: http.MethodPost,
				Path:   path,
				Body:   body,
				Cookie: cookie,
			},
		),
	)

	res := app.Do(
		t,
		apitest.Request{
			Method: http.MethodPost,
			Path:   path,
			Body:   body,
			Cookie: cookie,
		},
	)
	staffWantError(
		t,
		res,
		staffWant{
			"add a discount twice",
			http.StatusBadRequest,
			api.ErrorTypeDuplicate,
		},
	)
}
