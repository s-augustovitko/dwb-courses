package registration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
)

type payResult struct {
	status  int
	message string
	err     error
}

func requestPayment(
	ctx context.Context,
	app testApp,
	token string,
) payResult {
	body, err := json.Marshal(validPay)
	if err != nil {
		return payResult{status: 0, message: "", err: err}
	}

	request := httptest.NewRequestWithContext(
		ctx,
		http.MethodPost,
		payPath(token),
		bytes.NewReader(body),
	)
	request.Header.Set("Content-Type", "application/json")

	response, err := app.Fiber.Test(request, fiber.TestConfig{
		Timeout:       0,
		FailOnTimeout: false,
	})
	if err != nil {
		return payResult{status: 0, message: "", err: err}
	}

	defer func() { _ = response.Body.Close() }()

	var envelope struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}

	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		return payResult{status: 0, message: "", err: err}
	}

	return payResult{
		status:  response.StatusCode,
		message: envelope.Message,
		err:     nil,
	}
}

func TestConcurrentPaymentsChargeOnce(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		requests int
	}{
		{"two payments", 2},
		{"three payments", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newTestApp(t)
			created := payableDraft(t, app)
			app.gateway.result.AmountCents = sessionPEN

			start := make(chan struct{})
			results := make(chan payResult, tt.requests)

			for range tt.requests {
				go func() {
					<-start

					results <- requestPayment(t.Context(), app, created.Token)
				}()
			}

			close(start)

			statuses := map[int]int{}
			messages := map[string]int{}

			for range tt.requests {
				result := <-results
				if result.err != nil {
					t.Fatalf("payment request: %v", result.err)
				}

				statuses[result.status]++
				messages[result.message]++
			}

			if statuses[http.StatusOK] != 1 ||
				statuses[http.StatusConflict] != tt.requests-1 ||
				messages[successMessage] != 1 ||
				messages[string(api.ErrorTypeConflict)] != tt.requests-1 ||
				len(app.gateway.chargeRequests()) != 1 {
				t.Errorf(
					"%s = %v %v, %d charges; want one 200 %s, %d 409 %s, "+
						"1 charge",
					tt.name,
					statuses,
					messages,
					len(app.gateway.chargeRequests()),
					successMessage,
					tt.requests-1,
					api.ErrorTypeConflict,
				)
			}
		})
	}
}
