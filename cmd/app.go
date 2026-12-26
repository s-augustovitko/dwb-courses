package main

import (
	"context"
	"log/slog"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/config"
	"dwb-courses/internal/validate"
)

func newApp(srv server) *fiber.App {
	app := fiber.New(newFiberConfig(srv.cfg))

	setupMiddlewares(app, srv)

	group := app.Group("/api/v1")
	registerRoutes(group, srv)

	app.Use(func(_ fiber.Ctx) error {
		return api.Error(api.ErrorTypeNotFound, nil)
	})

	return app
}

// newFiberConfig is Fiber's configuration. Caddy reaches the api over
// loopback in production and over the private Compose network locally, so
// both are trusted proxies; the api publishes nowhere else.
func newFiberConfig(cfg *config.Config) fiber.Config {
	//exhaustruct:ignore // large external struct; Fiber defaults wanted
	return fiber.Config{
		AppName:        cfg.Service.Name,
		RequestMethods: cfg.Cors.Methods,

		ReadTimeout:  cfg.Timeout.Md,
		WriteTimeout: cfg.Timeout.Lg,
		IdleTimeout:  cfg.Service.IdleTimeout,
		BodyLimit:    cfg.Service.BodyLimit,

		Concurrency: cfg.Service.Concurrency,

		StructValidator: validate.StructValidator{Validator: validate.New(cfg)},

		ErrorHandler: api.ErrorHandler,

		ProxyHeader: fiber.HeaderXForwardedFor,
		TrustProxy:  true,
		TrustProxyConfig: fiber.TrustProxyConfig{
			Private:    true,
			Proxies:    []string{},
			LinkLocal:  false,
			Loopback:   true,
			UnixSocket: false,
		},
		EnableIPValidation: true,
	}
}

// serve runs the Fiber app and blocks until shutdown or a listen failure.
func serve(app *fiber.App, srv server) error {
	errChan := make(chan error, 1)

	go func() {
		srv.logger.Info("starting server...")

		err := app.Listen(srv.cfg.Service.Host + ":" + srv.cfg.Service.Port)
		if err != nil {
			errChan <- err
		}
	}()

	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	var err error

	select {
	case <-ctx.Done():
		srv.logger.Info("interrupting server...")
	case err = <-errChan:
		srv.logger.Error("server listen error", slog.Any("error", err))
	}

	srv.logger.Info("shutting down server...")

	return err
}
