package registration_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
)

type staffRefundBody struct {
	AmountCents       int64  `json:"amountCents"`
	Note              string `json:"note"`
	ExpectedPaidCents *int64 `json:"expectedPaidCents"`
}

func staffRefund(cents int64, note string, expectedPaid int64) staffRefundBody {
	return staffRefundBody{
		AmountCents: cents, Note: note, ExpectedPaidCents: &expectedPaid,
	}
}

func TestAdminAddRefundRecordsTheRefund(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		order       staffOrder
		amount      int64
		wantStatus  string
		wantPaid    int64
		wantBalance int64
	}{
		{
			"part of a paid order leaves it owing",
			staffOrder{
				Status:    staffPaid,
				Document:  testDocument,
				PaidCents: staffSessionPEN,
				Pending:   false,
			},
			3000,
			staffPartiallyRefunded,
			7000,
			3000,
		},
		{
			"everything paid",
			staffOrder{
				Status:    staffPaid,
				Document:  testDocument,
				PaidCents: staffSessionPEN,
				Pending:   false,
			},
			staffSessionPEN,
			staffRefunded,
			0,
			staffSessionPEN,
		},
		{
			"a cancelled order keeps its status",
			staffOrder{
				Status:    staffCancelled,
				Document:  testDocument,
				PaidCents: 4000,
				Pending:   false,
			},
			4000,
			staffCancelled,
			0,
			staffSessionPEN,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, cookie, form := staffAdmin(t)
			orderID := seedStaffOrder(t, app.Server.DB(), form, tt.order)

			view := staffDecode(
				t,
				app.Do(
					t,
					apitest.Request{
						Method: http.MethodPost,
						Path:   staffOrderPath(orderID, "/refunds"),
						Body: staffRefund(
							tt.amount,
							staffRefundNote,
							tt.order.PaidCents,
						),
						Cookie: cookie,
					},
				),
			)

			last := view.Payments[len(view.Payments)-1]
			if view.Status != tt.wantStatus || view.PaidCents != tt.wantPaid ||
				view.BalanceCents != tt.wantBalance || last.Method != "REFUND" ||
				last.AmountCents != tt.amount || last.Note != staffRefundNote {
				t.Errorf("refund %d on %+v = %s paid %d balance %d last %+v, "+
					"want %s paid %d balance %d last REFUND %d",
					tt.amount, tt.order, view.Status, view.PaidCents,
					view.BalanceCents, last, tt.wantStatus, tt.wantPaid,
					tt.wantBalance, tt.amount)
			}
		})
	}
}

func TestAdminAddRefundRejects(t *testing.T) {
	t.Parallel()

	paid := staffOrder{
		Status:    staffPaid,
		Document:  testDocument,
		PaidCents: staffSessionPEN,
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
			"one cent above the net paid",
			paid,
			staffRefund(staffSessionPEN+1, staffRefundNote, staffSessionPEN),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			"nothing paid",
			staffOrder{
				Status:    staffPending,
				Document:  testDocument,
				PaidCents: 0,
				Pending:   false,
			},
			staffRefund(1, staffRefundNote, 0),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			"a zero refund",
			paid,
			staffRefund(0, staffRefundNote, staffSessionPEN),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			"a note with a trailing space",
			paid,
			staffRefund(1, staffRefundNote+" ", staffSessionPEN),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			"a note with a bidi isolate",
			paid,
			staffRefund(1, "Devolución\u2066", staffSessionPEN),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			"a stale paid amount",
			paid,
			staffRefund(1, staffRefundNote, 4000),
			http.StatusConflict,
			api.ErrorTypeConflict,
			seededOrder,
		},
		{
			"no expected paid amount",
			paid,
			staffRefundBody{
				AmountCents: 1, Note: staffRefundNote, ExpectedPaidCents: nil,
			},
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			"a note too short",
			paid,
			staffRefund(1, "ab", staffSessionPEN),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			"no note",
			paid,
			staffRefund(1, "", staffSessionPEN),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
			seededOrder,
		},
		{
			staffCaseMalformed,
			paid,
			`{"amountCents":`,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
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
			staffRefund(1, staffRefundNote, 0),
			http.StatusConflict,
			api.ErrorTypeConflict,
			seededOrder,
		},
		{
			staffCasePaying,
			staffOrder{
				Status:    staffPaid,
				Document:  testDocument,
				PaidCents: staffSessionPEN,
				Pending:   true,
			},
			staffRefund(1, staffRefundNote, staffSessionPEN),
			http.StatusConflict,
			api.ErrorTypeConflict,
			seededOrder,
		},
		{
			staffCaseUnknownOrder,
			staffPendingOrder(),
			staffRefund(1, staffRefundNote, staffSessionPEN),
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
					Path:   staffOrderPath(tt.target(orderID), "/refunds"),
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

func TestAdminAddRefundRefusesARepeatedRequest(t *testing.T) {
	t.Parallel()

	app, cookie, form := staffAdmin(t)
	orderID := seedStaffOrder(t, app.Server.DB(), form, staffOrder{
		Status:    staffPaid,
		Document:  testDocument,
		PaidCents: staffSessionPEN,
		Pending:   false,
	})
	path := staffOrderPath(orderID, "/refunds")
	body := staffRefund(1000, staffRefundNote, staffSessionPEN)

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
		t.Errorf("the same refund twice = %d then %d %s, "+
			"want 200 then 409 CONFLICT",
			first.Status, second.Status, second.Message)
	}
}
