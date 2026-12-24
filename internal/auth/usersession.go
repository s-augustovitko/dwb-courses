package auth

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/utils/v2"
	"github.com/google/uuid"

	"dwb-courses/internal/api"
)

const (
	sessionKey         = "user_session"
	sessionTokenLength = 64
)

var validRoles = []Role{RoleReader, RoleWriter, RoleAdmin}

// Permission is a single granular access right.
type Permission string

// Known Permission values.
const (
	PermissionRead  Permission = "READ"
	PermissionWrite Permission = "WRITE"
	PermissionAdmin Permission = "ADMIN"
)

// Role is a user's assigned access level.
type Role string

// Known Role values.
const (
	RoleReader Role = "READER"
	RoleWriter Role = "WRITER"
	RoleAdmin  Role = "ADMIN"
)

func (r Role) getPermissions() []Permission {
	switch r {
	case RoleReader:
		return []Permission{PermissionRead}
	case RoleWriter:
		return []Permission{PermissionRead, PermissionWrite}
	case RoleAdmin:
		return []Permission{PermissionRead, PermissionWrite, PermissionAdmin}
	}

	return []Permission{}
}

func (r Role) hasPermission(perm Permission) bool {
	return slices.Contains(r.getPermissions(), perm)
}

func (r Role) isValid() bool {
	return slices.Contains(validRoles, r)
}

// UserSession holds the session data retrieved from cache.
type UserSession struct {
	UserID    uuid.UUID `json:"userId"`
	Role      Role      `json:"role"`
	CreatedAt time.Time `json:"createdAt"`
	UserAgent string    `json:"userAgent"`
	IP        string    `json:"ip"`
	// ReplacedBy is the token a rotation replaced this session with.
	ReplacedBy string `json:"replacedBy"`
}

// GetSessionLocals returns the session stored in fiber locals.
func GetSessionLocals(c fiber.Ctx) (UserSession, bool) {
	session, ok := c.Locals(sessionKey).(UserSession)

	return session, ok
}

// StartSession starts a session for the user under a new cookie token,
// revoking the cookie's old one.
func StartSession(
	c fiber.Ctx,
	srv api.Server,
	userID uuid.UUID,
	role Role,
) error {
	session := UserSession{
		UserID:     userID,
		Role:       role,
		CreatedAt:  api.Now(),
		UserAgent:  c.UserAgent(),
		IP:         c.IP(),
		ReplacedBy: "",
	}

	if err := revokeSession(c, srv); err != nil {
		return fmt.Errorf("revoke old session: %w", err)
	}

	_, err := session.storeWithNewToken(c, srv)

	return err
}

func setSessionLocals(c fiber.Ctx, sess UserSession) {
	c.Locals(sessionKey, sess)
}

// sessionCookie returns the cookie's session token, or "" when it is missing
// or not shaped like one storeWithNewToken generates.
func sessionCookie(c fiber.Ctx, srv api.Server) string {
	token := c.Cookies(srv.Cfg().Auth.CookieName)
	if len(token) != base64.RawURLEncoding.EncodedLen(sessionTokenLength) {
		return ""
	}

	if _, err := base64.RawURLEncoding.DecodeString(token); err != nil {
		return ""
	}

	return strings.Clone(token)
}

func getSessionCookie(c fiber.Ctx, srv api.Server) (UserSession, error) {
	token := sessionCookie(c, srv)
	if token == "" {
		return UserSession{}, fmt.Errorf(
			"%w: missing or malformed session token",
			ErrUnauthorized,
		)
	}

	rawUserData, err := srv.Storage().Get(tokenKey(token))
	if err != nil {
		return UserSession{}, fmt.Errorf("load session: %w", err)
	}

	if rawUserData == nil {
		return UserSession{}, fmt.Errorf(
			"%w: session not found",
			ErrUnauthorized,
		)
	}

	var session UserSession
	if err := json.Unmarshal(rawUserData, &session); err != nil {
		// An unreadable session is not a valid one; the user logs in again.
		return UserSession{}, fmt.Errorf(
			"%w: decode session: %w",
			ErrUnauthorized,
			err,
		)
	}

	return session, nil
}

// isValid checks the IP and user agent, not the session's age.
func (sess UserSession) isValid(c fiber.Ctx) bool {
	if c.UserAgent() != sess.UserAgent {
		return false
	}

	if c.IP() != sess.IP {
		return false
	}

	return sess.Role.hasPermission(PermissionRead)
}

func (sess UserSession) needsRefresh(refreshRate time.Duration) bool {
	return sess.ReplacedBy == "" &&
		api.Now().After(sess.CreatedAt.Add(refreshRate))
}

func (sess UserSession) rotate(c fiber.Ctx, srv api.Server) error {
	oldToken := sessionCookie(c, srv)

	// Concurrent requests with the same cookie must not each mint a token.
	defer srv.SessionLocks().Lock(oldToken)()

	stored, err := getSessionCookie(c, srv)
	if err != nil {
		return fmt.Errorf("reload session: %w", err)
	}

	if stored.ReplacedBy != "" {
		return nil
	}

	newToken, err := sess.storeWithNewToken(c, srv)
	if err != nil {
		return err
	}

	sess.ReplacedBy = newToken

	sessionData, err := json.Marshal(sess)
	if err != nil {
		return fmt.Errorf("encode session: %w", err)
	}

	err = srv.Storage().
		Set(tokenKey(oldToken), sessionData, srv.Cfg().Auth.RotationGrace)
	if err != nil {
		return fmt.Errorf("store rotated session: %w", err)
	}

	return nil
}

// storeWithNewToken stores the session under a new token, set as the cookie.
func (sess UserSession) storeWithNewToken(
	c fiber.Ctx,
	srv api.Server,
) (string, error) {
	name := srv.Cfg().Auth.CookieName
	token := utils.GenerateSecureToken(sessionTokenLength)
	maxAge := srv.Cfg().Auth.CookieMaxAge

	c.Cookie(
		//exhaustruct:ignore // Fiber cookie defaults wanted
		&fiber.Cookie{
			Name:     name,
			Value:    token,
			Path:     "/",
			SameSite: "Strict",
			MaxAge:   int(maxAge.Seconds()),
			Secure:   true,
			HTTPOnly: true,
		})

	sessionData, err := json.Marshal(sess)
	if err != nil {
		return "", fmt.Errorf("encode session: %w", err)
	}

	if err := srv.Storage().
		Set(tokenKey(token), sessionData, maxAge); err != nil {
		return "", fmt.Errorf("store session: %w", err)
	}

	return token, nil
}

// revokeSession clears the session, if any, from cookie, storage and locals.
func revokeSession(c fiber.Ctx, srv api.Server) error {
	name := srv.Cfg().Auth.CookieName
	if c.Cookies(name) == "" {
		return nil
	}

	// A malformed token was never stored; only its cookie is cleared.
	if token := sessionCookie(c, srv); token != "" {
		if err := deleteSession(c, srv, token); err != nil {
			return fmt.Errorf("delete session: %w", err)
		}
	}

	c.Cookie(
		//exhaustruct:ignore // Fiber cookie defaults wanted
		&fiber.Cookie{
			Name:     name,
			Path:     "/",
			SameSite: "Strict",
			MaxAge:   -1,
			Expires:  api.FromUnix(0),
			Secure:   true,
			HTTPOnly: true,
		})
	c.ClearCookie(name)

	return nil
}

// deleteSession deletes the cookie's session and the one that replaced it.
func deleteSession(c fiber.Ctx, srv api.Server, token string) error {
	// Wait for a rotation in progress, or its new session would survive.
	defer srv.SessionLocks().Lock(token)()

	session, err := getSessionCookie(c, srv)
	if err != nil && !errors.Is(err, ErrUnauthorized) {
		return err
	}

	if session.ReplacedBy != "" {
		err := srv.Storage().Delete(tokenKey(session.ReplacedBy))
		if err != nil {
			return fmt.Errorf("delete the new session: %w", err)
		}
	}

	return srv.Storage().Delete(tokenKey(token))
}

func tokenKey(token string) string {
	return sessionKey + ":" + token
}
