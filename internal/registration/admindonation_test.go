package registration_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
)

const staffMaxDonation = 5000

type staffDonationBody struct {
	DonationCents int64 `json:"donationCents"`
}

func TestAdminEditDonationReplacesTheDonation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		first        int64
		second       int64
		wantDonation int64
		wantStatus   string
	}{
		{"add a donation", 0, 1500, 1500, staffPending},
		{"the maximum", 0, staffMaxDonation, staffMaxDonation, staffPending},
		{"replace a donation", 1500, 700, 700, staffPending},
		{"zero removes it", 1500, 0, 0, staffPending},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, cookie, form := staffAdmin(t)
			app.Server.Cfg().Registration.MaxDonationCents = staffMaxDonation
			orderID := seedStaffOrder(t, app.Server.DB(), form, staffOrder{
				Status:    staffPending,
				Document:  testDocument,
				PaidCents: 0,
				Pending:   false,
			})
			path := staffOrderPath(orderID, "/donation")

			staffDecode(
				t,
				app.Do(
					t,
					apitest.Request{
						Method: http.MethodPut,
						Path:   path,
						Body:   staffDonationBody{DonationCents: tt.first},
						Cookie: cookie,
					},
				),
			)
			view := staffDecode(
				t,
				app.Do(
					t,
					apitest.Request{
						Method: http.MethodPut,
						Path:   path,
						Body:   staffDonationBody{DonationCents: tt.second},
						Cookie: cookie,
					},
				),
			)

			if view.Donation != tt.wantDonation ||
				view.TotalCents != staffSessionPEN+tt.wantDonation ||
				view.Status != tt.wantStatus {
				t.Errorf(
					"donation %d then %d = %d total %d %s, want %d total %d %s",
					tt.first,
					tt.second,
					view.Donation,
					view.TotalCents,
					view.Status,
					tt.wantDonation,
					staffSessionPEN+tt.wantDonation,
					tt.wantStatus,
				)
			}
		})
	}
}

func TestAdminEditDonationReopensAPaidOrder(t *testing.T) {
	t.Parallel()

	app, cookie, form := staffAdmin(t)
	app.Server.Cfg().Registration.MaxDonationCents = staffMaxDonation
	orderID := seedStaffOrder(t, app.Server.DB(), form, staffOrder{
		Status:    staffPaid,
		Document:  testDocument,
		PaidCents: staffSessionPEN,
		Pending:   false,
	})

	view := staffDecode(
		t,
		app.Do(
			t,
			apitest.Request{
				Method: http.MethodPut,
				Path:   staffOrderPath(orderID, "/donation"),
				Body:   staffDonationBody{DonationCents: 1000},
				Cookie: cookie,
			},
		),
	)

	if view.Status != staffPartiallyPaid || view.BalanceCents != 1000 {
		t.Errorf("donate 1000 on a paid order = %s balance %d, "+
			"want PARTIALLY_PAID balance 1000", view.Status, view.BalanceCents)
	}
}

func TestAdminEditDonationRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		disabled    bool
		order       staffOrder
		body        any
		wantStatus  int
		wantMessage api.ErrorType
		target      func(seeded uuid.UUID) uuid.UUID
	}{
		{
			"one cent above the configured maximum",
			false,
			staffPendingOrder(),
			staffDonationBody{DonationCents: staffMaxDonation + 1},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			"a form without donations",
			true,
			staffPendingOrder(),
			staffDonationBody{DonationCents: 100},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			"negative cents",
			false,
			staffPendingOrder(),
			staffDonationBody{DonationCents: -1},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			"above the request maximum",
			false,
			staffPendingOrder(),
			staffDonationBody{DonationCents: 100000001},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			staffCaseMalformed,
			false,
			staffPendingOrder(),
			`{"donationCents":`,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			staffCaseCancelled,
			false,
			staffOrder{
				Status:    staffCancelled,
				Document:  testDocument,
				PaidCents: 0,
				Pending:   false,
			},
			staffDonationBody{DonationCents: 100},
			http.StatusConflict,
			api.ErrorTypeConflict,
			seededOrder,
		},
		{
			staffCaseUnknownOrder,
			false,
			staffPendingOrder(),
			staffDonationBody{DonationCents: 0},
			http.StatusNotFound,
			api.ErrorTypeNotFound,
			unknownOrder,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, cookie, form := staffAdmin(t)
			app.Server.Cfg().Registration.MaxDonationCents = staffMaxDonation
			db := app.Server.DB()
			staffExec(
				t,
				db,
				"UPDATE forms SET disable_donation = ? WHERE id = ?",
				tt.disabled,
				form.ID[:],
			)
			orderID := seedStaffOrder(t, db, form, tt.order)

			res := app.Do(
				t,
				apitest.Request{
					Method: http.MethodPut,
					Path:   staffOrderPath(tt.target(orderID), "/donation"),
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
