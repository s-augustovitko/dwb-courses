package registration_test

import (
	"net/http"
	"strings"
	"testing"

	"dwb-courses/internal/api"
)

func TestGetReturnsTheCart(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)
	form := app.seedForm(t, formWith(1, 1))
	body := app.validBody(t, form)
	body.MealIDs, body.DietaryPreference = form.meals, vegetarian
	body.DonationCents = 500
	created := app.createDraft(t, body)

	res := app.get(t, publicPath+"/"+created.Token)
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf("GET cart = %d %s, want 200", res.Status, res.Message)
	}

	var got cartJSON
	decode(t, res, &got)

	if got.OrderID != created.Cart.OrderID || got.FormID != form.id.String() ||
		got.TotalCents != sessionPEN+mealPEN+500 || got.DonationCents != 500 ||
		got.MaskedEmail != maskedEmail || !got.OnlinePayable {
		t.Errorf("GET cart = %+v, want order %s of form %s, total %d, "+
			"donation 500, masked email, payable online",
			got, created.Cart.OrderID, form.id, sessionPEN+mealPEN+500)
	}
}

func TestGetRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		token       string
		wantStatus  int
		wantMessage api.ErrorType
	}{
		{
			caseUnknownToken,
			strings.Repeat("A", 43),
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"a token one character short",
			strings.Repeat("A", 42),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
		{
			"a token that is not base64url",
			strings.Repeat("*", 43),
			http.StatusBadRequest,
			api.ErrorTypeBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)

			res := app.get(t, publicPath+"/"+tt.token)
			if res.Status != tt.wantStatus ||
				res.Message != string(tt.wantMessage) {
				t.Errorf("GET %s = %d %s, want %d %s", tt.token,
					res.Status, res.Message, tt.wantStatus, tt.wantMessage)
			}
		})
	}
}
