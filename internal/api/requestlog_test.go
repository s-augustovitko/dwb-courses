package api_test

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
	rcvr "github.com/gofiber/fiber/v3/middleware/recover"

	"dwb-courses/internal/api"
)

type logLine struct {
	Level   string `json:"level"`
	Message string `json:"msg"`
	Route   string `json:"route"`
	Panic   string `json:"panic"`
	Request struct {
		Method string `json:"method"`
	} `json:"request"`
	Response struct {
		Status int `json:"status"`
	} `json:"response"`
	Error string `json:"error"`
}

func logLines(t *testing.T, buf *bytes.Buffer) []logLine {
	t.Helper()

	var lines []logLine

	decoder := json.NewDecoder(buf)
	for decoder.More() {
		var line logLine
		if err := decoder.Decode(&line); err != nil {
			t.Fatalf("decode log %s: %v", buf.String(), err)
		}

		lines = append(lines, line)
	}

	return lines
}

// succeed and failWith are the handlers under the logger: one answers success
// and the other returns err.
func succeed(c fiber.Ctx) error { return api.Success(c, true) }

func failWith(err error) fiber.Handler {
	return func(fiber.Ctx) error { return err }
}

func TestRequestLoggerLogsTheOutcome(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		handler    fiber.Handler
		wantLevel  string
		wantStatus int
		wantError  string
	}{
		{"success", succeed, "INFO", http.StatusOK, ""},
		{
			"client error",
			failWith(api.Error(api.ErrorTypeBadRequest, errPlain)),
			"WARN",
			http.StatusBadRequest,
			"BAD_REQUEST: plain failure",
		},
		{
			"missing row",
			failWith(fmt.Errorf("load: %w", sql.ErrNoRows)),
			"WARN",
			http.StatusNotFound,
			"load: sql: no rows in result set",
		},
		{
			"server error",
			failWith(errPlain),
			"ERROR",
			http.StatusInternalServerError,
			"plain failure",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var buf bytes.Buffer

			//exhaustruct:ignore // Fiber defaults wanted
			app := fiber.New(fiber.Config{ErrorHandler: api.ErrorHandler})
			app.Use(
				api.RequestLogger(
					slog.New(slog.NewJSONHandler(&buf, nil)),
					nil,
				),
			)
			app.Get("/items", tt.handler)

			if status, _ := send(t, app, "/items"); status != tt.wantStatus {
				t.Fatalf("GET /items = %d, want %d", status, tt.wantStatus)
			}

			lines := logLines(t, &buf)
			if len(lines) != 1 {
				t.Fatalf("log lines = %+v, want one", lines)
			}

			got := lines[0]
			if got.Level != tt.wantLevel ||
				got.Response.Status != tt.wantStatus ||
				got.Error != tt.wantError ||
				got.Route != "/items" ||
				got.Request.Method != http.MethodGet {
				t.Errorf(
					"log line = %+v, want level %s, status %d, error %q",
					got, tt.wantLevel, tt.wantStatus, tt.wantError,
				)
			}
		})
	}
}

func TestRequestLoggerSkipsRateLimitedRequests(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		err       error
		wantLines int
	}{
		{"rate limited", api.Error(api.ErrorTypeRateLimit, nil), 0},
		{
			"wrapped rate limit",
			fmt.Errorf("limit: %w", api.Error(api.ErrorTypeRateLimit, nil)),
			0,
		},
		{"other client error", api.Error(api.ErrorTypePermission, nil), 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var buf bytes.Buffer

			//exhaustruct:ignore // Fiber defaults wanted
			app := fiber.New(fiber.Config{ErrorHandler: api.ErrorHandler})
			app.Use(
				api.RequestLogger(
					slog.New(slog.NewJSONHandler(&buf, nil)),
					nil,
				),
			)
			app.Get("/items", func(fiber.Ctx) error { return tt.err })

			send(t, app, "/items")

			if lines := logLines(t, &buf); len(lines) != tt.wantLines {
				t.Errorf("log lines = %+v, want %d", lines, tt.wantLines)
			}
		})
	}
}

func TestRequestLoggerSkipsTheGivenPaths(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	app := fiber.New()
	app.Use(
		api.RequestLogger(
			slog.New(slog.NewJSONHandler(&buf, nil)),
			[]string{"/health"},
		),
	)
	app.Get("/health", func(c fiber.Ctx) error { return api.Success(c, true) })

	send(t, app, "/health")

	if lines := logLines(t, &buf); len(lines) != 0 {
		t.Errorf("log lines for a skipped path = %+v, want none", lines)
	}
}

func TestLoggerReturnsTheRequestLogger(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	app := fiber.New()
	app.Use(api.RequestLogger(slog.New(slog.NewJSONHandler(&buf, nil)), nil))
	app.Get("/items", func(c fiber.Ctx) error {
		api.Logger(c, slog.New(slog.DiscardHandler)).Info("from the handler")

		return api.Success(c, true)
	})

	send(t, app, "/items")

	lines := logLines(t, &buf)
	if len(lines) != 2 || lines[0].Message != "from the handler" ||
		lines[0].Request.Method != http.MethodGet {
		t.Errorf(
			"log lines = %+v, want the handler line with the request first",
			lines,
		)
	}
}

func TestLoggerFallsBackToBaseOutsideALoggedRequest(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	base := slog.New(slog.NewJSONHandler(&buf, nil))
	app := fiber.New()
	app.Use(api.RequestLogger(base, []string{"/health"}))
	app.Get("/health", func(c fiber.Ctx) error {
		api.Logger(c, base).Info("from the handler")

		return api.Success(c, true)
	})

	send(t, app, "/health")

	lines := logLines(t, &buf)
	if len(lines) != 1 || lines[0].Message != "from the handler" ||
		lines[0].Request.Method != "" {
		t.Errorf("log lines = %+v, want one base line without request", lines)
	}
}

func TestPanicLoggerLogsTheRecoveredPanic(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	//exhaustruct:ignore // Fiber defaults wanted
	app := fiber.New(fiber.Config{ErrorHandler: api.ErrorHandler})
	app.Use(api.RequestLogger(slog.New(slog.NewJSONHandler(&buf, nil)), nil))
	//exhaustruct:ignore // recover defaults wanted
	app.Use(rcvr.New(rcvr.Config{
		EnableStackTrace:  true,
		StackTraceHandler: api.PanicLogger(slog.New(slog.DiscardHandler)),
	}))
	app.Get("/items", func(fiber.Ctx) error {
		panic("boom") //nolint:forbidigo // the panic under test
	})

	if status, _ := send(
		t,
		app,
		"/items",
	); status != http.StatusInternalServerError {
		t.Fatalf("GET /items = %d, want 500", status)
	}

	lines := logLines(t, &buf)
	if len(lines) != 2 || lines[0].Message != "recovered panic" ||
		lines[0].Panic != "boom" {
		t.Errorf("log lines = %+v, want the recovered panic first", lines)
	}
}
