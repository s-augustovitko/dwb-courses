package registration_test

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
)

func TestAdminGetReturnsTheFullRegistration(t *testing.T) {
	t.Parallel()

	app := newStaffApp(t, newStaffJobs())
	cookie, _ := app.Login(t, auth.RoleReader)
	app.Server.Cfg().Registration.MaxDonationCents = staffMaxDonation
	form := seedStaffForm(t, app.Server.DB())
	orderID := seedStaffOrder(t, app.Server.DB(), form, staffOrder{
		Status:    staffPartiallyPaid,
		Document:  testDocument,
		PaidCents: 4000,
		Pending:   false,
	})

	view := staffDecode(
		t,
		app.Do(
			t,
			apitest.Request{
				Method: http.MethodGet,
				Path:   staffOrderPath(orderID, ""),
				Body:   nil,
				Cookie: cookie,
			},
		),
	)

	want := staffView{
		OrderID: orderID.String(), FormID: form.ID.String(), FormTitle: "Curso",
		Status: staffPartiallyPaid, CurrencyCode: pen,
		TotalCents: staffSessionPEN, PaidCents: 4000, BalanceCents: 6000,
		FirstName: staffFirstName, Email: testEmail, IDTypeLabel: staffDNILabel,
		Document: testDocument, Donation: 0, MaxDonation: staffMaxDonation,
		Sessions: nil, Meals: nil,
		Discounts: nil, Payments: nil, CancelledAt: nil,
	}
	sessions, payments, cancelledAt := view.Sessions, view.Payments, view.CancelledAt
	view.Sessions, view.Meals, view.Discounts = nil, nil, nil
	view.Payments, view.CancelledAt = nil, nil

	if !reflect.DeepEqual(view, want) {
		t.Errorf("GET registration = %+v, want %+v", view, want)
	}

	if len(sessions) != 1 || sessions[0].Name != "Sesión 1" ||
		sessions[0].ItemID != form.Session.String() ||
		len(payments) != 1 || payments[0].Method != staffCash ||
		string(cancelledAt) != "null" {
		t.Errorf("GET registration lines = %+v payments %+v cancelledAt %s, "+
			"want Sesión 1, one CASH payment and no cancel date",
			sessions, payments, cancelledAt)
	}
}

func TestAdminGetRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		path        string
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"an unknown order",
			staffOrderPath(uuid.New(), ""),
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"an invalid id",
			staffPath + "/not-a-uuid",
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, cookie, _ := staffAdmin(t)

			res := app.Do(
				t,
				apitest.Request{
					Method: http.MethodGet,
					Path:   tt.path,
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
