package registration_test

import (
	"net/http"
	"strings"
	"testing"

	"dwb-courses/internal/api"
)

func TestQRAnswersTheStaffURL(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)
	form := app.seedForm(t, formWith(1, 0))
	created := app.createDraft(t, app.validBody(t, form))
	app.submitDraft(t, created.Token)

	res := app.get(t, publicPath+"/"+created.Token+"/qr")
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf("GET qr = %d %s, want 200", res.Status, res.Message)
	}

	var got submitJSON
	decode(t, res, &got)

	orderID := created.Cart.OrderID
	if got.OrderID != orderID || got.QRURL != staffURL+orderID {
		t.Errorf("GET qr = %+v, want order %s with URL %s",
			got, orderID, staffURL+orderID)
	}
}

func TestQRRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		token       func(created createJSON) string
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			"a draft",
			func(created createJSON) string { return created.Token },
			http.StatusConflict,
			api.ErrorTypeConflict,
		},
		{
			caseUnknownToken,
			func(createJSON) string { return strings.Repeat("A", 43) },
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"a malformed token",
			func(createJSON) string { return "short" },
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			form := app.seedForm(t, formWith(1, 0))
			created := app.createDraft(t, app.validBody(t, form))

			res := app.get(t, publicPath+"/"+tt.token(created)+"/qr")
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf("GET qr = %d %s, want %d %s",
					res.Status, res.Message, tt.wantStatus, tt.wantMessage)
			}
		})
	}
}
