package auth

import (
	"errors"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
)

// Errors returned by the auth logic.
var (
	ErrUnauthorized = errors.New("no valid session")
	ErrPermission   = errors.New("missing permission")
	ErrInvalidLogin = errors.New("invalid email or password")
	ErrInvalidUser  = errors.New("invalid user")
	ErrEmailSend    = errors.New("send credentials email")
)

// Router registers auth routes and their access requirements.
func Router(router fiber.Router, srv api.Server) {
	s := server{Server: srv}
	r := router.Group("/auth")

	// Two limits: per IP against password spraying, per email against
	// guessing one account.
	ipLimiter := api.RateLimiter(
		srv, "auth_ip",
		srv.Cfg().RateLimit.AuthIP)
	emailLimiter := api.KeyedRateLimiter(
		srv,
		srv.Cfg().RateLimit.AuthEmail,
		emailRateLimitKey)

	r.Post("/create-user", Guard(s, PermissionAdmin, s.CreateUser))

	r.Get("/validate", Guard(s, PermissionRead, s.Validate))
	r.Post("/login", ipLimiter, emailLimiter, s.LogIn)
	r.Delete("/logout", s.LogOut)
}

type server struct {
	api.Server
}

func emailRateLimitKey(c fiber.Ctx) string {
	var data logInRequest

	// An unparsable or invalid body falls back to the IP, so arbitrary input
	// never becomes a storage key.
	key := api.ClientKey(c)
	if err := c.Bind().Body(&data); err == nil {
		key = data.Email
	}

	return "auth_limit:" + key
}
