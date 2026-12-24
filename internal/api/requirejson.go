package api

import (
	"errors"

	"github.com/gofiber/fiber/v3"
)

var errNotJSON = errors.New("request body is not application/json")

// RequireJSON rejects writes not sent as application/json, except to
// exemptPath. Browsers can't send that type cross-site without a preflight,
// which stops CSRF.
func RequireJSON(exemptPath string) fiber.Handler {
	return func(c fiber.Ctx) error {
		switch c.Method() {
		case fiber.MethodGet, fiber.MethodHead, fiber.MethodOptions:
			return c.Next()
		}

		if c.Path() != exemptPath && !c.Is("json") {
			return Error(ErrorTypeBadRequest, errNotJSON)
		}

		return c.Next()
	}
}
