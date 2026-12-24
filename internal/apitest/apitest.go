// Package apitest mounts routes for handler tests with the production error
// handler and validator, a migrated database and a fake mailer, no middlewares.
package apitest

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/storage/ristretto/v2"
	"github.com/google/uuid"

	"dwb-courses/internal/api"
	"dwb-courses/internal/auth"
	"dwb-courses/internal/config"
	"dwb-courses/internal/countries"
	"dwb-courses/internal/database"
	"dwb-courses/internal/dbtest"
	"dwb-courses/internal/mail"
	"dwb-courses/internal/validate"
)

const (
	timeout   = 5 * time.Second
	rateLimit = 1000

	paymentPendingWindow = 15 * time.Minute
	day                  = 24 * time.Hour
	reminderInterval     = 14 * day
	givenUpDraftIdle     = 2 * day
	maxReminders         = 25
	maxChargeAttempts    = 5
	maxFormIDs           = 50

	loginPath = "/apitest/login/:id/:role"

	storageCounters    = 1e4
	storageMaxCost     = 1 << 20
	storageBufferItems = 64
)

// App is a Fiber app with the routes under test mounted at /api/v1.
type App struct {
	Fiber  *fiber.App
	Server Server
	Mail   *Sender
}

// New builds the App, applies opts and mounts routes on it, the same way
// cmd/ does.
func New(
	t *testing.T,
	routes func(fiber.Router, api.Server),
	opts ...Option,
) *App {
	t.Helper()

	storage := newStorage(t)

	catalog, err := countries.Load()
	if err != nil {
		t.Fatalf("countries.Load() error = %v", err)
	}

	cfg := newConfig()
	sender := &Sender{mu: sync.Mutex{}, err: nil, sent: nil, onSend: nil}
	srv := Server{
		db:      dbtest.Open(t),
		storage: storage,
		cfg:     cfg,
		mailer:  mail.NewMailer(cfg.MailSettings(), sender),
		locks:   api.NewKeyedLock(),
		catalog: catalog,
		gateway: nil,
		jobs:    nil,
		hasher:  nil,
	}

	for _, opt := range opts {
		opt(&srv)
	}

	//exhaustruct:ignore // large external struct; Fiber defaults wanted
	app := fiber.New(fiber.Config{
		StructValidator: validate.StructValidator{
			Validator: validate.New(srv.cfg),
		},
		ErrorHandler: api.ErrorHandler,
	})
	app.Post(loginPath, func(c fiber.Ctx) error {
		id, err := uuid.Parse(c.Params("id"))
		if err != nil {
			return err
		}

		role := auth.Role(c.Params("role"))
		if err := auth.StartSession(c, srv, id, role); err != nil {
			return err
		}

		return api.Success(c, true)
	})
	routes(app.Group("/api/v1"), srv)

	return &App{Fiber: app, Server: srv, Mail: sender}
}

// newStorage returns an in-memory storage closed when the test ends.
func newStorage(t *testing.T) *ristretto.Storage {
	t.Helper()

	storage := ristretto.New(ristretto.Config{
		NumCounters:      storageCounters,
		MaxCost:          storageMaxCost,
		BufferItems:      storageBufferItems,
		DefaultCost:      1,
		SkipWaitForWrite: false,
	})

	t.Cleanup(func() { _ = storage.Close() })

	return storage
}

func newConfig() *config.Config {
	var cfg config.Config

	cfg.Timeout.Sm = timeout
	cfg.Timeout.Md = timeout
	cfg.Timeout.Lg = timeout
	cfg.Auth.CookieName = "session"
	cfg.Auth.CookieMaxAge = time.Hour
	cfg.Auth.RefreshRate = time.Hour
	cfg.Auth.RotationGrace = time.Minute
	cfg.Email.From = "no-reply@example.test"
	cfg.Email.Reply = "contacto@example.test"
	cfg.Email.Name = "DWB"
	cfg.Email.Link = "https://app.example.test"
	cfg.Registration.PaymentPendingWindow = paymentPendingWindow
	cfg.Registration.ChargeTimeout = timeout
	cfg.Registration.MaxChargeAttempts = maxChargeAttempts
	cfg.Registration.ChargeAttemptWindow = day
	cfg.Jobs.SoftStopTimeout = timeout
	cfg.Jobs.DraftIdle = day
	cfg.Jobs.GivenUpDraftIdle = givenUpDraftIdle
	cfg.Jobs.ReminderInterval = reminderInterval
	cfg.Jobs.MaxReminders = maxReminders
	cfg.Dashboard.CacheTTL = time.Minute
	cfg.Dashboard.MaxFormIDs = maxFormIDs
	cfg.RateLimit.Window = time.Minute
	cfg.RateLimit.AuthIP = rateLimit
	cfg.RateLimit.AuthEmail = rateLimit
	cfg.RateLimit.PublicFormIP = rateLimit
	cfg.RateLimit.PublicRegistrationIP = rateLimit
	cfg.RateLimit.PaymentIP = rateLimit
	cfg.RateLimit.PaymentConfigIP = rateLimit
	cfg.RateLimit.WebhookIP = rateLimit

	return &cfg
}

// Login stores a user with role and returns the cookie of a session for them.
func (a *App) Login(t *testing.T, role auth.Role) (*http.Cookie, uuid.UUID) {
	t.Helper()

	userID := uuid.Must(uuid.NewV7())
	if _, err := database.New(a.Server.db).CreateUser(
		t.Context(),
		database.CreateUserParams{
			ID:           userID[:],
			Name:         "Ana",
			Email:        userID.String() + "@example.test",
			Role:         string(role),
			PasswordHash: "unused",
		},
	); err != nil {
		t.Fatalf("CreateUser(%s) error = %v", role, err)
	}

	res := a.Do(t, Request{
		Method: http.MethodPost,
		Path:   "/apitest/login/" + userID.String() + "/" + string(role),
		Body:   nil,
		Cookie: nil,
	})
	for _, cookie := range res.Cookies {
		if cookie.Name == a.Server.cfg.Auth.CookieName {
			return cookie, userID
		}
	}

	t.Fatalf("login as %s set no session cookie: %+v", role, res)

	return nil, userID
}

// LoginAs is Login for cases with an optional session: it returns the cookie
// for role, or nil when role is empty.
func (a *App) LoginAs(t *testing.T, role auth.Role) *http.Cookie {
	t.Helper()

	if role == "" {
		return nil
	}

	cookie, _ := a.Login(t, role)

	return cookie
}

// Request is one request to the App. A string Body is sent as is; any other
// non-nil Body is sent as JSON.
type Request struct {
	Method string
	Path   string
	Body   any
	Cookie *http.Cookie
}

// Response is the App's answer, with the envelope decoded.
type Response struct {
	Status  int
	Success bool
	Message string
	Data    json.RawMessage
	Cookies []*http.Cookie
}

// Do sends req to the App and decodes the response envelope.
func (a *App) Do(t *testing.T, req Request) Response {
	t.Helper()

	httpReq := httptest.NewRequestWithContext(
		t.Context(),
		req.Method,
		req.Path,
		requestBody(t, req.Body),
	)
	httpReq.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)

	if req.Cookie != nil {
		httpReq.AddCookie(req.Cookie)
	}

	return a.Send(t, httpReq)
}

// Send sends a request built by the test, for what Request can't express,
// such as extra headers, and decodes the response envelope.
func (a *App) Send(t *testing.T, httpReq *http.Request) Response {
	t.Helper()

	res, err := a.Fiber.Test(httpReq, fiber.TestConfig{
		Timeout:       0,
		FailOnTimeout: false,
	})
	if err != nil {
		t.Fatalf("%s %s error = %v", httpReq.Method, httpReq.URL, err)
	}

	defer func() { _ = res.Body.Close() }()

	var envelope api.Response[json.RawMessage]
	if err := json.NewDecoder(res.Body).Decode(&envelope); err != nil {
		t.Fatalf("%s %s: decode envelope: %v", httpReq.Method, httpReq.URL, err)
	}

	return Response{
		Status:  res.StatusCode,
		Success: envelope.Success,
		Message: envelope.Message,
		Data:    envelope.Data,
		Cookies: res.Cookies(),
	}
}

func requestBody(t *testing.T, body any) io.Reader {
	t.Helper()

	switch body := body.(type) {
	case nil:
		return http.NoBody
	case string:
		return bytes.NewBufferString(body)
	}

	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("json.Marshal(%+v) error = %v", body, err)
	}

	return bytes.NewReader(raw)
}
