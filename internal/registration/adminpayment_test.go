package registration_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
)

const staffCash = "CASH"

type staffPaymentBody struct {
	Method            string  `json:"method"`
	AmountCents       int64   `json:"amountCents"`
	Note              *string `json:"note"`
	ProviderReference *string `json:"providerReference"`
	ExpectedPaidCents *int64  `json:"expectedPaidCents"`
}

func TestAdminAddPaymentUpdatesTheBalanceAndStatus(t *testing.T) {
	t.Parallel()

	note, reference := "Pagó en caja, ñandú", "OP-123"

	tests := []struct {
		name        string
		order       staffOrder
		amount      int64
		wantStatus  string
		wantPaid    int64
		wantBalance int64
	}{
		{
			"part of a pending order",
			staffOrder{
				Status:    staffPending,
				Document:  testDocument,
				PaidCents: 0,
				Pending:   false,
			},
			4000,
			staffPartiallyPaid,
			4000,
			6000,
		},
		{
			"exactly the balance",
			staffOrder{
				Status:    staffPartiallyPaid,
				Document:  testDocument,
				PaidCents: 4000,
				Pending:   false,
			},
			6000,
			staffPaid,
			staffSessionPEN,
			0,
		},
		{
			"one cent",
			staffOrder{
				Status:    staffPending,
				Document:  testDocument,
				PaidCents: 0,
				Pending:   false,
			},
			1,
			staffPartiallyPaid,
			1,
			staffSessionPEN - 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newStaffApp(t, newStaffJobs())
			cookie, _ := app.Login(t, auth.RoleWriter)
			form := seedStaffForm(t, app.Server.DB())
			orderID := seedStaffOrder(t, app.Server.DB(), form, tt.order)

			view := staffDecode(
				t,
				app.Do(
					t,
					apitest.Request{
						Method: http.MethodPost,
						Path:   staffOrderPath(orderID, "/payments"),
						Body: staffPaymentBody{
							Method: "YAPE", AmountCents: tt.amount,
							Note: &note, ProviderReference: &reference,
							ExpectedPaidCents: &tt.order.PaidCents,
						},
						Cookie: cookie,
					},
				),
			)

			last := view.Payments[len(view.Payments)-1]
			if view.Status != tt.wantStatus || view.PaidCents != tt.wantPaid ||
				view.BalanceCents != tt.wantBalance ||
				last.Method != "YAPE" || last.AmountCents != tt.amount ||
				last.Note != note {
				t.Errorf("pay %d on %+v = %s paid %d balance %d last %+v, "+
					"want %s paid %d balance %d last YAPE %d %q",
					tt.amount, tt.order, view.Status, view.PaidCents,
					view.BalanceCents, last, tt.wantStatus, tt.wantPaid,
					tt.wantBalance, tt.amount, note)
			}
		})
	}
}

func TestAdminAddPaymentRejects(t *testing.T) {
	t.Parallel()

	pending := staffOrder{
		Status:    staffPending,
		Document:  testDocument,
		PaidCents: 0,
		Pending:   false,
	}

	tests := []struct {
		name        string
		order       staffOrder
		body        any
		wantStatus  int
		wantMessage api.ErrorType
		target      func(seeded uuid.UUID) uuid.UUID
	}{
		{
			"one cent above the balance",
			pending,
			staffPay("CASH", staffSessionPEN+1, 0),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			"a paid order",
			staffOrder{
				Status:    staffPaid,
				Document:  testDocument,
				PaidCents: staffSessionPEN,
				Pending:   false,
			},
			staffPay("CASH", 1, staffSessionPEN),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			"an online method",
			pending,
			staffPay("ONLINE_PAYMENT", 100, 0),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			"a refund method",
			pending,
			staffPay("REFUND", 100, 0),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			"a note with a control character",
			pending,
			staffPaymentBody{
				Method: staffCash, AmountCents: 100,
				Note: new("Pago\x00"), ProviderReference: nil,
				ExpectedPaidCents: new(int64(0)),
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			"a reference with a line break",
			pending,
			staffPaymentBody{
				Method: staffCash, AmountCents: 100,
				Note: nil, ProviderReference: new("OP\n123"),
				ExpectedPaidCents: new(int64(0)),
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			"a stale paid amount",
			pending,
			staffPay("CASH", 100, 4000),
			http.StatusConflict,
			api.ErrorTypeConflict,
			seededOrder,
		},
		{
			"no expected paid amount",
			pending,
			staffPaymentBody{
				Method: staffCash, AmountCents: 100,
				Note: nil, ProviderReference: nil, ExpectedPaidCents: nil,
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			"zero cents",
			pending,
			staffPay("CASH", 0, 0),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			"negative cents",
			pending,
			staffPay("CASH", -1, 0),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			"above the maximum",
			pending,
			staffPay("CASH", 100000001, 0),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			staffCaseMalformed,
			pending,
			`{"method":`,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			staffCaseCancelled,
			staffOrder{
				Status:    staffCancelled,
				Document:  testDocument,
				PaidCents: 0,
				Pending:   false,
			},
			staffPay("CASH", 100, 0),
			http.StatusConflict,
			api.ErrorTypeConflict,
			seededOrder,
		},
		{
			staffCaseDraft,
			staffOrder{
				Status:    staffDraft,
				Document:  testDocument,
				PaidCents: 0,
				Pending:   false,
			},
			staffPay("CASH", 100, 0),
			http.StatusConflict,
			api.ErrorTypeConflict,
			seededOrder,
		},
		{
			staffCasePaying,
			staffOrder{
				Status:    staffPending,
				Document:  testDocument,
				PaidCents: 0,
				Pending:   true,
			},
			staffPay("CASH", 100, 0),
			http.StatusConflict,
			api.ErrorTypeConflict,
			seededOrder,
		},
		{
			staffCaseUnknownOrder,
			staffPendingOrder(),
			staffPay("CASH", 100, 0),
			http.StatusNotFound,
			api.ErrorTypeNotFound,
			unknownOrder,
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
					Path:   staffOrderPath(tt.target(orderID), "/payments"),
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

func staffPay(method string, cents, expectedPaid int64) staffPaymentBody {
	return staffPaymentBody{
		Method: method, AmountCents: cents, Note: nil, ProviderReference: nil,
		ExpectedPaidCents: &expectedPaid,
	}
}

func TestAdminAddPaymentRefusesARepeatedRequest(t *testing.T) {
	t.Parallel()

	app, cookie, form := staffAdmin(t)
	orderID := seedStaffOrder(t, app.Server.DB(), form, staffOrder{
		Status:    staffPending,
		Document:  testDocument,
		PaidCents: 0,
		Pending:   false,
	})
	path := staffOrderPath(orderID, "/payments")
	body := staffPay(staffCash, 1000, 0)

	first := app.Do(
		t,
		apitest.Request{
			Method: http.MethodPost,
			Path:   path,
			Body:   body,
			Cookie: cookie,
		},
	)
	second := app.Do(
		t,
		apitest.Request{
			Method: http.MethodPost,
			Path:   path,
			Body:   body,
			Cookie: cookie,
		},
	)

	if first.Status != http.StatusOK || first.Message != successMessage ||
		second.Status != http.StatusConflict ||
		second.Message != string(api.ErrorTypeConflict) {
		t.Errorf("the same payment twice = %d then %d %s, "+
			"want 200 then 409 CONFLICT",
			first.Status, second.Status, second.Message)
	}
}
