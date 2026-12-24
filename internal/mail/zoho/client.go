// Package zoho is a thin client for the Zoho CPaaS (ZeptoMail) email API.
package zoho

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"dwb-courses/internal/mail"
)

const (
	maxResponseBytes = 1 << 20
	authScheme       = "Zoho-enczapikey "
)

// Client sends emails through Zoho CPaaS.
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// New builds a Client that never follows redirects, so the key isn't resent.
func New(baseURL, apiKey string, timeout time.Duration) *Client {
	return &Client{
		baseURL: baseURL,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Transport: nil,
			Jar:       nil,
			Timeout:   timeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

// Send posts one email.
func (c *Client) Send(ctx context.Context, message mail.Message) error {
	requestBody, err := json.Marshal(newEmailBody(message))
	if err != nil {
		return fmt.Errorf("zoho encode email: %w", err)
	}

	status, responseBody, err := c.postEmail(ctx, requestBody)
	if err != nil {
		return fmt.Errorf("zoho send email: %w", err)
	}

	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return failureError(status, responseBody)
	}

	return nil
}

// StatusError is a send Zoho answered with a non-2xx status. It keeps
// Zoho's error code but not its message, which may quote the recipient.
type StatusError struct {
	Status int
	Code   string
}

func (e *StatusError) Error() string {
	if e.Code == "" {
		return fmt.Sprintf("zoho send email: unexpected status %d", e.Status)
	}

	return fmt.Sprintf("zoho send email: status %d, code %s", e.Status, e.Code)
}

func failureError(status int, responseBody []byte) error {
	var failure errorResponse
	if err := json.Unmarshal(responseBody, &failure); err != nil {
		return &StatusError{Status: status, Code: ""}
	}

	return &StatusError{Status: status, Code: failure.Data.ErrorCode}
}

func (c *Client) postEmail(
	ctx context.Context,
	requestBody []byte,
) (int, []byte, error) {
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+"/email",
		bytes.NewReader(requestBody),
	)
	if err != nil {
		return 0, nil, err
	}

	request.Header.Set("Authorization", authScheme+c.apiKey)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return 0, nil, err
	}

	defer func() { _ = response.Body.Close() }()

	responseBody, err := io.ReadAll(
		io.LimitReader(response.Body, maxResponseBytes),
	)
	if err != nil {
		return 0, nil, err
	}

	return response.StatusCode, responseBody, nil
}
