package registration_test

import (
	"database/sql"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
)

type staffCancelBody struct {
	ConfirmReceivedMoney bool `json:"confirmReceivedMoney"`
}

func TestAdminCancelCancelsAndFreesTheDocument(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		order     staffOrder
		confirm   bool
		wantPaid  int64
		wantTotal int64
	}{
		{
			"pending without money",
			staffOrder{
				Status:    staffPending,
				Document:  testDocument,
				PaidCents: 0,
				Pending:   false,
			},
			false,
			0,
			staffSessionPEN,
		},
		{
			"partially paid with confirmation",
			staffOrder{
				Status:    staffPartiallyPaid,
				Document:  testDocument,
				PaidCents: 4000,
				Pending:   false,
			},
			true,
			4000,
			staffSessionPEN,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, cookie, form := staffAdmin(t)
			db := app.Server.DB()
			orderID := seedStaffOrder(t, db, form, tt.order)
			staffExec(t, db, "UPDATE orders SET access_token_hash = 'hash' "+
				"WHERE id = ?", orderID[:])

			view := staffDecode(
				t,
				app.Do(
					t,
					apitest.Request{
						Method: http.MethodPost,
						Path:   staffOrderPath(orderID, "/cancel"),
						Body: staffCancelBody{
							ConfirmReceivedMoney: tt.confirm,
						},
						Cookie: cookie,
					},
				),
			)

			if view.Status != staffCancelled || view.PaidCents != tt.wantPaid ||
				view.TotalCents != tt.wantTotal || string(view.CancelledAt) == "null" {
				t.Errorf(
					"cancel %+v = status %s paid %d total %d cancelledAt %s, "+
						"want CANCELLED paid %d total %d and a cancel date",
					tt.order,
					view.Status,
					view.PaidCents,
					view.TotalCents,
					view.CancelledAt,
					tt.wantPaid,
					tt.wantTotal,
				)
			}

			var tokenHash sql.NullString
			if err := db.QueryRowContext(t.Context(),
				"SELECT access_token_hash FROM orders WHERE id = ?", orderID[:],
			).Scan(&tokenHash); err != nil {
				t.Fatalf("load token hash: %v", err)
			}

			if tokenHash.Valid {
				t.Errorf(
					"token hash after cancel = %q, want NULL",
					tokenHash.String,
				)
			}

			// The freed document can be registered again on the same form.
			seedStaffOrder(t, db, form, tt.order)
		})
	}
}

func TestAdminCancelRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		order       staffOrder
		body        any
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"money received without confirmation",
			staffOrder{
				Status:    staffPaid,
				Document:  testDocument,
				PaidCents: staffSessionPEN,
				Pending:   false,
			},
			staffCancelBody{ConfirmReceivedMoney: false},
			http.StatusConflict,
			api.ErrorTypeConflict,
		},
		{
			"an order already cancelled",
			staffOrder{
				Status:    staffCancelled,
				Document:  testDocument,
				PaidCents: 0,
				Pending:   false,
			},
			staffCancelBody{ConfirmReceivedMoney: true},
			http.StatusConflict,
			api.ErrorTypeConflict,
		},
		{
			staffCaseDraft,
			staffOrder{
				Status:    staffDraft,
				Document:  testDocument,
				PaidCents: 0,
				Pending:   false,
			},
			staffCancelBody{ConfirmReceivedMoney: true},
			http.StatusConflict,
			api.ErrorTypeConflict,
		},
		{
			staffCasePaying,
			staffOrder{
				Status:    staffPending,
				Document:  testDocument,
				PaidCents: 0,
				Pending:   true,
			},
			staffCancelBody{ConfirmReceivedMoney: true},
			http.StatusConflict,
			api.ErrorTypeConflict,
		},
		{
			staffCaseMalformed,
			staffOrder{
				Status:    staffPending,
				Document:  testDocument,
				PaidCents: 0,
				Pending:   false,
			},
			`{"confirmReceivedMoney":`,
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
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
					Path:   staffOrderPath(orderID, "/cancel"),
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

func TestAdminCancelRejectsUnknownOrInvalidIDs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		path        string
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"an unknown order",
			staffOrderPath(uuid.New(), "/cancel"),
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"an invalid id",
			staffPath + "/not-a-uuid/cancel",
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
					Method: http.MethodPost,
					Path:   tt.path,
					Body:   staffCancelBody{ConfirmReceivedMoney: true},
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
