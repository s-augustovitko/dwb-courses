package registration_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
	"dwb-courses/internal/auth"
)

type staffListJSON struct {
	Items []struct {
		OrderID        string `json:"orderId"`
		Status         string `json:"status"`
		FormTitle      string `json:"formTitle"`
		DocumentNumber string `json:"documentNumber"`
		TotalCents     int64  `json:"totalCents"`
		PaidCents      int64  `json:"paidCents"`
	} `json:"items"`
	HasMore bool `json:"hasMore"`
}

func TestAdminListFiltersAndPages(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		query       string
		wantDocs    []string
		wantHasMore bool
	}{
		{
			"no filter hides drafts",
			"",
			[]string{"33333333", "22222222", "11111111"},
			false,
		},
		{"one status", "?status=DRAFT", []string{"44444444"}, false},
		{
			"several statuses",
			"?status=PAID&status=CANCELLED",
			[]string{"33333333", "22222222"},
			false,
		},
		{"a document number", "?q=2222", []string{"22222222"}, false},
		{
			"a Unicode name",
			"?q=" + url.QueryEscape("pér"),
			[]string{"33333333", "22222222", "11111111"},
			false,
		},
		{
			"non-ASCII case is folded",
			"?q=" + url.QueryEscape("PÉREZ"),
			[]string{"33333333", "22222222", "11111111"},
			false,
		},
		{
			"a search of ten words",
			"?q=" + strings.TrimSuffix(strings.Repeat("pér+", 10), "+"),
			[]string{"33333333", "22222222", "11111111"},
			false,
		},
		{"no match", "?q=zzz", nil, false},
		{"another form", "?formId=" + uuid.NewString(), nil, false},
		{"the first page", "?limit=2", []string{"33333333", "22222222"}, true},
		{"the last page", "?limit=2&offset=2", []string{"11111111"}, false},
		{
			"the largest page",
			"?limit=100",
			[]string{"33333333", "22222222", "11111111"},
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newStaffApp(t, newStaffJobs())
			cookie, _ := app.Login(t, auth.RoleReader)
			db := app.Server.DB()
			form := seedStaffForm(t, db)
			seedStaffListOrders(t, db, form)

			res := app.Do(
				t,
				apitest.Request{
					Method: http.MethodGet,
					Path:   staffPath + tt.query,
					Body:   nil,
					Cookie: cookie,
				},
			)
			if res.Status != http.StatusOK || res.Message != successMessage {
				t.Fatalf(
					"GET %s = %d %s, want 200",
					tt.query,
					res.Status,
					res.Message,
				)
			}

			var list staffListJSON
			if err := json.Unmarshal(res.Data, &list); err != nil {
				t.Fatalf("decode list %s: %v", res.Data, err)
			}

			docs := make([]string, 0, len(list.Items))
			for _, item := range list.Items {
				docs = append(docs, item.DocumentNumber)
			}

			if !slices.Equal(docs, tt.wantDocs) ||
				list.HasMore != tt.wantHasMore {
				t.Errorf("GET %s = %v hasMore %v, want %v hasMore %v",
					tt.query, docs, list.HasMore, tt.wantDocs, tt.wantHasMore)
			}
		})
	}
}

func TestAdminListRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		query string
	}{
		{"an unknown status", "?status=LOST"},
		{"an empty status in the list", "?status=PAID&status="},
		{"comma-separated statuses", "?status=PAID,CANCELLED"},
		{"a lowercase status", "?status=paid"},
		{"a repeated status", "?status=PAID&status=PAID"},
		{"a zero limit", "?limit=0"},
		{"one past the largest limit", "?limit=101"},
		{"a negative offset", "?offset=-1"},
		{"a search too long", "?q=" + strings.Repeat("a", 101)},
		{
			"a search of eleven words",
			"?q=" + strings.TrimSuffix(strings.Repeat("a+", 11), "+"),
		},
		{"an untrimmed search", "?q=+ana"},
		{"a search with a line break", "?q=ana%0Ab"},
		{
			"eight statuses",
			"?status=DRAFT&status=PENDING&status=PARTIALLY_PAID&status=PAID" +
				"&status=PARTIALLY_REFUNDED&status=REFUNDED&status=CANCELLED" +
				"&status=PAID",
		},
		{"an invalid form id", "?formId=not-a-uuid"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app, cookie, _ := staffAdmin(t)

			res := app.Do(
				t,
				apitest.Request{
					Method: http.MethodGet,
					Path:   staffPath + tt.query,
					Body:   nil,
					Cookie: cookie,
				},
			)
			staffWantError(
				t,
				res,
				staffWant{
					tt.name,
					http.StatusBadRequest,
					api.ErrorTypeBadRequest,
				},
			)
		})
	}
}

// seedStaffListOrders stores orders created one second apart, oldest first:
// PENDING 11111111, PAID 22222222, CANCELLED 33333333 and DRAFT 44444444.
func seedStaffListOrders(t *testing.T, db *sql.DB, form staffForm) {
	t.Helper()

	orders := []staffOrder{
		{
			Status:    staffPending,
			Document:  "11111111",
			PaidCents: 0,
			Pending:   false,
		},
		{
			Status:    staffPaid,
			Document:  "22222222",
			PaidCents: staffSessionPEN,
			Pending:   false,
		},
		{
			Status:    staffCancelled,
			Document:  "33333333",
			PaidCents: 0,
			Pending:   false,
		},
		{
			Status:    staffDraft,
			Document:  "44444444",
			PaidCents: 0,
			Pending:   false,
		},
	}
	for i, order := range orders {
		orderID := seedStaffOrder(t, db, form, order)
		staffExec(t, db, "UPDATE orders SET created_at = ? WHERE id = ?",
			1_700_000_000+i, orderID[:])
	}
}
