package api_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
)

const limitedPath = "/api/v1/limited"

func TestRateLimiterAnswersRateLimitPastTheMax(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, func(r fiber.Router, s api.Server) {
		r.Get(
			"/limited",
			api.RateLimiter(s, "test", 2),
			func(c fiber.Ctx) error {
				return api.Success(c, true)
			},
		)
	})

	wantStatuses := []int{
		http.StatusOK,
		http.StatusOK,
		http.StatusTooManyRequests,
	}
	// The requests share one limiter, so they run in order.
	for i, want := range wantStatuses {
		res := app.Do(t, apitest.Request{
			Method: http.MethodGet,
			Path:   limitedPath,
			Body:   nil,
			Cookie: nil,
		})
		if res.Status != want {
			t.Fatalf(
				"request %d = %d %s, want %d",
				i+1,
				res.Status,
				res.Message,
				want,
			)
		}

		if want == http.StatusTooManyRequests &&
			res.Message != string(api.ErrorTypeRateLimit) {
			t.Errorf(
				"request %d message = %s, want RATE_LIMIT",
				i+1,
				res.Message,
			)
		}
	}
}

func TestClientKeyGroupsIPv6ByItsSlash64(t *testing.T) {
	t.Parallel()

	const ipv4 = "203.0.113.7"

	tests := []struct {
		name string
		ip   string
		want string
	}{
		{"IPv4 as is", ipv4, ipv4},
		{"IPv6 by its /64", "2001:db8:1:2:aaaa::1", "2001:db8:1:2::/64"},
		{
			"IPv6 in the same /64",
			"2001:db8:1:2:bbbb:cccc:dddd:2",
			"2001:db8:1:2::/64",
		},
		{"IPv6 in another /64", "2001:db8:1:3::1", "2001:db8:1:3::/64"},
		{"IPv4-mapped IPv6 as IPv4", "::ffff:" + ipv4, ipv4},
		{"IPv6 loopback", "::1", "::/64"},
		{"not an IP as is", "unknown", "unknown"},
		{"empty", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := api.ClientKeyFromIP(tt.ip); got != tt.want {
				t.Errorf(
					"ClientKeyFromIP(%q) = %q, want %q",
					tt.ip,
					got,
					tt.want,
				)
			}
		})
	}
}

func TestKeyedRateLimiterCountsEachKeyApart(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, func(r fiber.Router, s api.Server) {
		limiter := api.KeyedRateLimiter(
			s,
			1,
			func(c fiber.Ctx) string {
				return "test:" + c.Get("X-Key")
			},
		)
		r.Get(
			"/limited",
			limiter,
			func(c fiber.Ctx) error { return api.Success(c, true) },
		)
	})

	tests := []struct {
		key  string
		want int
	}{
		{"ana", http.StatusOK},
		{"luis", http.StatusOK},
		{"ana", http.StatusTooManyRequests},
	}
	// The requests share one limiter, so they run in order.
	for i, tt := range tests {
		req := httptest.NewRequestWithContext(
			t.Context(),
			http.MethodGet,
			limitedPath,
			http.NoBody,
		)
		req.Header.Set("X-Key", tt.key)

		if res := app.Send(t, req); res.Status != tt.want {
			t.Errorf(
				"request %d with key %s = %d %s, want %d",
				i+1,
				tt.key,
				res.Status,
				res.Message,
				tt.want,
			)
		}
	}
}

func TestRateLimiterCountsEachClientApart(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, func(fiber.Router, api.Server) {})
	// The client IP comes from X-Forwarded-For, as behind Caddy.
	//exhaustruct:ignore // large external struct; Fiber defaults wanted
	app.Fiber = fiber.New(fiber.Config{
		ErrorHandler: api.ErrorHandler,
		ProxyHeader:  fiber.HeaderXForwardedFor,
		TrustProxy:   true,
		TrustProxyConfig: fiber.TrustProxyConfig{
			Private:    false,
			Proxies:    []string{"0.0.0.0"},
			LinkLocal:  false,
			Loopback:   false,
			UnixSocket: false,
		},
	})
	app.Fiber.Get(
		limitedPath,
		api.RateLimiter(app.Server, "test", 1),
		func(c fiber.Ctx) error { return api.Success(c, true) },
	)

	steps := []struct {
		name string
		ip   string
		want int
	}{
		{"the first client", "203.0.113.1", http.StatusOK},
		{"another client", "203.0.113.2", http.StatusOK},
		{
			"the first client again",
			"203.0.113.1",
			http.StatusTooManyRequests,
		},
	}
	// The requests share one limiter, so they run in order.
	for _, step := range steps {
		req := httptest.NewRequestWithContext(
			t.Context(),
			http.MethodGet,
			limitedPath,
			http.NoBody,
		)
		req.Header.Set(fiber.HeaderXForwardedFor, step.ip)

		if res := app.Send(t, req); res.Status != step.want {
			t.Errorf(
				"%s (%s) = %d %s, want %d",
				step.name,
				step.ip,
				res.Status,
				res.Message,
				step.want,
			)
		}
	}
}
