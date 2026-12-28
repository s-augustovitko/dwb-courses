package main

import (
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/config"
)

func TestClientIPComesFromCaddyOnLoopback(t *testing.T) {
	t.Parallel()

	//exhaustruct:ignore // only the fields Fiber reads are set below
	cfg := &config.Config{}
	cfg.Service.Name = "test"
	cfg.Service.BodyLimit = 1 << 20
	cfg.Service.IdleTimeout = time.Minute
	cfg.Service.Concurrency = 10
	cfg.Cors.Methods = []string{http.MethodGet}
	cfg.Timeout.Md = time.Second
	cfg.Timeout.Lg = time.Second

	app := fiber.New(newFiberConfig(cfg))
	app.Get("/ip", func(c fiber.Ctx) error { return c.SendString(c.IP()) })

	var listenConfig net.ListenConfig

	listener, err := listenConfig.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	go func() { _ = app.Listener(listener) }()

	t.Cleanup(func() { _ = app.Shutdown() })

	const ipv4Client = "203.0.113.9"

	tests := []struct {
		name      string
		forwarded string
		want      string
	}{
		{"an IPv4 client", ipv4Client, ipv4Client},
		{"an IPv6 client", "2001:db8::1", "2001:db8::1"},
		{
			"a chain with another trusted proxy",
			ipv4Client + ", 10.0.0.1",
			ipv4Client,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			request, err := http.NewRequestWithContext(
				t.Context(),
				http.MethodGet,
				"http://"+listener.Addr().String()+"/ip",
				http.NoBody,
			)
			if err != nil {
				t.Fatalf("build request: %v", err)
			}

			request.Header.Set(fiber.HeaderXForwardedFor, tt.forwarded)

			//exhaustruct:ignore // library defaults wanted
			client := &http.Client{Timeout: 5 * time.Second}

			response, err := client.Do(request)
			if err != nil {
				t.Fatalf("send request: %v", err)
			}

			defer func() { _ = response.Body.Close() }()

			body, err := io.ReadAll(response.Body)
			if err != nil {
				t.Fatalf("read response: %v", err)
			}

			if got := string(body); got != tt.want {
				t.Errorf(
					"IP for X-Forwarded-For %q = %q, want %q",
					tt.forwarded,
					got,
					tt.want,
				)
			}
		})
	}
}
