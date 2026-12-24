package main

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/healthcheck"
	"github.com/gofiber/fiber/v3/middleware/helmet"
	"github.com/gofiber/fiber/v3/middleware/hostauthorization"
	rcvr "github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/registration"
)

var logSkipPaths = []string{
	"/api/v1" + healthcheck.ReadinessEndpoint,
	"/api/v1" + healthcheck.LivenessEndpoint,
}

const (
	hstsMaxAgeSeconds     = 365 * 24 * 60 * 60
	contentSecurityPolicy = "default-src 'self'; frame-ancestors 'none'; " +
		"object-src 'none'; base-uri 'self'"
)

func setupMiddlewares(app *fiber.App, srv server) {
	cfg := srv.cfg
	app.Use(
		requestid.New(),
		api.RequestLogger(srv.logger, logSkipPaths),
		rcvr.New(rcvr.Config{
			EnableStackTrace:  true,
			Next:              nil,
			PanicHandler:      rcvr.DefaultPanicHandler,
			StackTraceHandler: api.PanicLogger(srv.logger),
		}),
		helmet.New(
			//exhaustruct:ignore // helmet defaults wanted for the other headers
			helmet.Config{
				XFrameOptions:         "DENY",
				ContentSecurityPolicy: contentSecurityPolicy,
				HSTSMaxAge:            hstsMaxAgeSeconds,
			}),
		cors.New(cors.Config{
			AllowMethods: cfg.Cors.Methods,
			AllowOrigins: cfg.Cors.Origins,
			AllowHeaders: cfg.Cors.Headers,

			AllowCredentials:      true,
			Next:                  nil,
			AllowOriginsFunc:      nil,
			ExposeHeaders:         []string{},
			MaxAge:                0,
			DisableValueRedaction: false,
			AllowPrivateNetwork:   false,
		}),
		api.KeyedRateLimiter(
			srv,
			cfg.RateLimit.GlobalIP,
			func(c fiber.Ctx) string {
				return "global_limit:" + api.ClientKey(c)
			},
		),
		hostauthorization.New(hostauthorization.Config{
			AllowedHosts:     cfg.Service.Hosts,
			Next:             nil,
			AllowedHostsFunc: nil,
			ErrorHandler: func(_ fiber.Ctx, err error) error {
				return api.Error(api.ErrorTypeBadRequest, err)
			},
		}),
		// Culqi doesn't document the content type of its webhook.
		api.RequireJSON("/api/v1"+registration.WebhookPath),
	)
}
