package api

import (
	"fmt"
	"log/slog"
	"runtime/debug"
	"slices"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

const loggerKey = "logger"

// Logger returns the request's logger, set by RequestLogger, or base outside
// a logged request.
func Logger(c fiber.Ctx, base *slog.Logger) *slog.Logger {
	if logger, ok := c.Locals(loggerKey).(*slog.Logger); ok {
		return logger
	}

	return base
}

// PanicLogger logs a recovered panic with its stack on the request's logger.
func PanicLogger(base *slog.Logger) func(c fiber.Ctx, r any) {
	return func(c fiber.Ctx, r any) {
		Logger(c, base).Error(
			"recovered panic",
			slog.String("panic", fmt.Sprint(r)),
			slog.String("stack", string(debug.Stack())),
		)
	}
}

// RequestLogger gives each request a logger derived from base and logs the
// request with its response, except for the paths in skipPaths.
func RequestLogger(base *slog.Logger, skipPaths []string) fiber.Handler {
	return func(c fiber.Ctx) error {
		if slices.Contains(skipPaths, c.Path()) {
			return c.Next()
		}

		start := time.Now() //nolint:forbidigo // latency only; keeps monotonic clock

		ctxLogger := base.With(slog.Group(
			"request",
			slog.String("id", requestid.FromContext(c)),
			slog.String("method", c.Method()),
			slog.String("host", c.Host()),
			slog.String("ip", c.IP()),
			slog.String("userAgent", c.UserAgent()),
		))
		c.Locals(loggerKey, ctxLogger)

		err := c.Next()

		latency := slog.Duration("latency", time.Since(start))
		if err != nil {
			logRequestError(ctxLogger, c, err, latency)

			return err
		}

		// Error bodies are written after this middleware returns, so only
		// success lines know the size.
		ctxLogger.Info(
			"HTTP request processed",
			slog.String("route", c.Route().Path),
			slog.Group(
				"response",
				latency,
				slog.Int("status", c.Response().StatusCode()),
				slog.Int("responseSize", c.Response().Header.ContentLength()),
			),
		)

		return nil
	}
}

// logRequestError logs a failed request with the status the error handler,
// which runs after this middleware returns, will send.
func logRequestError(
	logger *slog.Logger,
	c fiber.Ctx,
	err error,
	latency slog.Attr,
) {
	status := toAppError(err).Code
	// A flood would log a line per rejected request and drown every other log.
	if status == fiber.StatusTooManyRequests {
		return
	}

	level := slog.LevelWarn
	if status >= fiber.StatusInternalServerError {
		level = slog.LevelError
	}

	logger.LogAttrs(
		c,
		level,
		"error processing HTTP request",
		slog.String("route", c.Route().Path),
		slog.Any("error", err),
		slog.Group("response", latency, slog.Int("status", status)),
	)
}
