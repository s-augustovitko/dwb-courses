package api

import (
	"net/netip"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
)

const ipv6ClientPrefixBits = 64

// RateLimiter limits requests per client IP for the named public route group.
func RateLimiter(s Server, name string, maxRequests int) fiber.Handler {
	return KeyedRateLimiter(s, maxRequests, func(c fiber.Ctx) string {
		return "public:" + name + ":" + ClientKey(c)
	})
}

// KeyedRateLimiter limits requests per rate_limit.window by key.
func KeyedRateLimiter(
	s Server,
	maxRequests int,
	key func(fiber.Ctx) string,
) fiber.Handler {
	return limiter.New(limiterConfig(s, maxRequests, key))
}

// ClientKey identifies the client for rate limits: its IPv4 address, or the
// /64 of its IPv6 address, since one IPv6 client usually holds a whole /64.
func ClientKey(c fiber.Ctx) string {
	return clientKey(c.IP())
}

func clientKey(ip string) string {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}

	addr = addr.Unmap()
	if addr.Is4() {
		return addr.String()
	}

	prefix, err := addr.Prefix(ipv6ClientPrefixBits)
	if err != nil {
		return ip
	}

	return prefix.String()
}

func limiterConfig(
	s Server,
	maxRequests int,
	key func(fiber.Ctx) string,
) limiter.Config {
	//exhaustruct:ignore // library defaults wanted
	return limiter.Config{
		Storage:    s.Storage(),
		Max:        maxRequests,
		Expiration: s.Cfg().RateLimit.Window,
		LimitReached: func(_ fiber.Ctx) error {
			return Error(ErrorTypeRateLimit, nil)
		},
		KeyGenerator: key,
	}
}
