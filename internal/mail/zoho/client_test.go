package zoho_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"dwb-courses/internal/mail"
	"dwb-courses/internal/mail/zoho"
)

const (
	recipient   = "ana.perez@example.com"
	apiKey      = "test-key"
	testTimeout = 5 * time.Second
)

// fakeZoho answers every request with status and body and records the last one.
type fakeZoho struct {
	mu       sync.Mutex
	requests int
	header   http.Header
	body     []byte
}

func newFakeZoho(t *testing.T, status int, body string) (*fakeZoho, string) {
	t.Helper()

	fake := &fakeZoho{mu: sync.Mutex{}, requests: 0, header: nil, body: nil}
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			requestBody, _ := io.ReadAll(r.Body)

			fake.mu.Lock()
			fake.requests++
			fake.header = r.Header.Clone()
			fake.body = requestBody
			fake.mu.Unlock()

			if status == http.StatusFound {
				w.Header().Set("Location", "/elsewhere")
			}

			w.WriteHeader(status)
			_, _ = io.WriteString(w, body)
		},
	))
	t.Cleanup(server.Close)

	return fake, server.URL
}

func (f *fakeZoho) last() (int, http.Header, []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.requests, f.header, f.body
}

func message() mail.Message {
	return mail.Message{
		From:    "no-reply@example.test",
		To:      recipient,
		Subject: "Confirmación",
		HTML:    "<p>Hola</p>",
		InlineImages: []mail.InlineImage{{
			CID:      "qr",
			Name:     "qr.png",
			MimeType: "image/png",
			Content:  []byte("png"),
		}},
	}
}

func TestSendPostsTheEmail(t *testing.T) {
	t.Parallel()

	fake, url := newFakeZoho(t, http.StatusCreated, `{"data":[]}`)

	err := zoho.New(url, apiKey, testTimeout).Send(t.Context(), message())
	if err != nil {
		t.Fatalf("Send() error = %v, want nil", err)
	}

	_, header, body := fake.last()

	wantAuth := "Zoho-enczapikey " + apiKey
	if got := header.Get("Authorization"); got != wantAuth {
		t.Errorf("Authorization = %q, want %q", got, wantAuth)
	}

	var got map[string]any
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("request body %q is not JSON: %v", body, err)
	}

	want := map[string]any{
		"from": map[string]any{"address": "no-reply@example.test"},
		"to": []any{
			map[string]any{
				"email_address": map[string]any{"address": recipient},
			},
		},
		"subject":  "Confirmación",
		"htmlbody": "<p>Hola</p>",
		"inline_images": []any{
			map[string]any{
				"cid":       "qr",
				"name":      "qr.png",
				"mime_type": "image/png",
				"content":   "cG5n",
			},
		},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("request body = %v, want %v", got, want)
	}
}

func TestSendErrorsKeepTheStatusAndNeverTheRecipient(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
		want zoho.StatusError
	}{
		{
			"error code and message quoting the recipient",
			`{"data":{"error_code":"TM_3201","message":"Invalid address ` + recipient + `"}}`,
			zoho.StatusError{Status: http.StatusBadRequest, Code: "TM_3201"},
		},
		{
			"body that is not JSON",
			"oops " + recipient,
			zoho.StatusError{Status: http.StatusInternalServerError, Code: ""},
		},
		{
			"redirect is not followed",
			"",
			zoho.StatusError{Status: http.StatusFound, Code: ""},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fake, url := newFakeZoho(t, tt.want.Status, tt.body)

			err := zoho.New(url, apiKey, testTimeout).
				Send(t.Context(), message())

			got, ok := errors.AsType[*zoho.StatusError](err)
			if !ok || *got != tt.want {
				t.Errorf("Send() error = %v, want %+v", err, tt.want)
			}

			if strings.Contains(err.Error(), "ana.perez") {
				t.Errorf("Send() error %q contains the recipient", err)
			}

			if requests, _, _ := fake.last(); requests != 1 {
				t.Errorf("server got %d requests, want 1", requests)
			}
		})
	}
}
