package culqi_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"dwb-courses/internal/payments/culqi"
)

const (
	testKey      = "sk_live_secreto-de-prueba"
	testTokenID  = "tkn_live_0123456789abcdef"
	testChargeID = "chr_live_0123456789ab"
	testEmail    = "ana.perez@example.com"
	pen          = "PEN"
	testTimeout  = 5 * time.Second
)

// received is one request the fake Culqi got.
type received struct {
	method        string
	path          string
	authorization string
	contentType   string
	body          string
}

// fakeCulqi answers every request with status and body and records it.
type fakeCulqi struct {
	url      string
	mu       sync.Mutex
	requests []received
}

func (f *fakeCulqi) recorded() []received {
	f.mu.Lock()
	defer f.mu.Unlock()

	return append([]received(nil), f.requests...)
}

// newFakeCulqi starts a server that answers status and body, and a Client
// that talks to it.
func newFakeCulqi(
	t *testing.T,
	status int,
	body string,
) (*culqi.Client, *fakeCulqi) {
	t.Helper()

	fake := &fakeCulqi{url: "", mu: sync.Mutex{}, requests: nil}
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			raw, _ := io.ReadAll(r.Body)

			fake.mu.Lock()
			fake.requests = append(fake.requests, received{
				method:        r.Method,
				path:          r.URL.Path,
				authorization: r.Header.Get("Authorization"),
				contentType:   r.Header.Get("Content-Type"),
				body:          string(raw),
			})
			fake.mu.Unlock()

			w.WriteHeader(status)
			_, _ = io.WriteString(w, body)
		},
	))
	t.Cleanup(server.Close)
	fake.url = server.URL

	return culqi.New(server.URL, testKey, testTimeout), fake
}

// assertNoSecrets fails when err's text holds the secret key or payer data.
func assertNoSecrets(t *testing.T, err error, payerData ...string) {
	t.Helper()

	if err == nil {
		return
	}

	for _, secret := range append([]string{testKey}, payerData...) {
		if strings.Contains(err.Error(), secret) {
			t.Errorf("error %q contains %q", err, secret)
		}
	}
}

func TestProviderIsCulqi(t *testing.T) {
	t.Parallel()

	if got := culqi.New("", testKey, testTimeout).
		Provider(); got != "culqi" {
		t.Errorf("Provider() = %q, want %q", got, "culqi")
	}
}

func TestValidTokenID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		id   string
		want bool
	}{
		{"a live token", testTokenID, true},
		{"one character short", "tkn_live_0123456789abcde", false},
		{"one character long", testTokenID + "f", false},
		{"a test token", "tkn_test_0123456789abcdef", false},
		{"a charge id", testChargeID, false},
		{"a non-ASCII character", "tkn_live_0123456789abcdé", false},
		{"a path separator", "tkn_live_0123456789abc/ef", false},
		{"empty", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := culqi.New("", testKey, testTimeout).
				ValidTokenID(tt.id); got != tt.want {
				t.Errorf("ValidTokenID(%q) = %v, want %v", tt.id, got, tt.want)
			}
		})
	}
}

func TestValidChargeID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		id   string
		want bool
	}{
		{"the shortest id", "chr_live_" + strings.Repeat("a", 8), true},
		{"one shorter", "chr_live_" + strings.Repeat("a", 7), false},
		{"the longest id", "chr_live_" + strings.Repeat("a", 32), true},
		{"one longer", "chr_live_" + strings.Repeat("a", 33), false},
		{"a test charge", "chr_test_0123456789ab", false},
		{"a token id", testTokenID, false},
		{"a non-ASCII character", "chr_live_0123456789añ", false},
		{"empty", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := culqi.New("", testKey, testTimeout).
				ValidChargeID(tt.id); got != tt.want {
				t.Errorf("ValidChargeID(%q) = %v, want %v", tt.id, got, tt.want)
			}
		})
	}
}
