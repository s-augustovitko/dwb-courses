package api_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/apitest"
)

const (
	jsonPath   = "/api/v1/json"
	exemptPath = "/api/v1/exempt"
)

// contentType is the header of a request of the given type.
func contentType(value string) http.Header {
	return http.Header{fiber.HeaderContentType: []string{value}}
}

func TestRequireJSONRejectsWritesThatAreNotJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		method     string
		header     http.Header
		body       string
		wantStatus int
	}{
		{
			"JSON post",
			http.MethodPost,
			contentType("application/json"),
			`{}`,
			http.StatusOK,
		},
		{
			"JSON with charset",
			http.MethodPut,
			contentType("application/json; charset=utf-8"),
			`{}`,
			http.StatusOK,
		},
		{
			"JSON in capitals",
			http.MethodPatch,
			contentType("Application/JSON"),
			`{}`,
			http.StatusOK,
		},
		{
			"JSON delete without body",
			http.MethodDelete,
			contentType("application/json"),
			"",
			http.StatusOK,
		},
		{"get without type", http.MethodGet, http.Header{}, "", http.StatusOK},
		{
			"head without type",
			http.MethodHead,
			http.Header{},
			"",
			http.StatusOK,
		},
		{
			"options without type",
			http.MethodOptions,
			http.Header{},
			"",
			http.StatusOK,
		},
		{
			"form post",
			http.MethodPost,
			contentType("application/x-www-form-urlencoded"),
			"a=1",
			http.StatusBadRequest,
		},
		{
			"multipart post",
			http.MethodPost,
			contentType("multipart/form-data; boundary=x"),
			"--x--",
			http.StatusBadRequest,
		},
		{
			"text post",
			http.MethodPost,
			contentType("text/plain"),
			`{}`,
			http.StatusBadRequest,
		},
		{
			"post without type",
			http.MethodPost,
			http.Header{},
			"",
			http.StatusBadRequest,
		},
		{
			"delete without type",
			http.MethodDelete,
			http.Header{},
			"",
			http.StatusBadRequest,
		},
		{
			"JSON-like type",
			http.MethodPost,
			contentType("application/jsonp"),
			`{}`,
			http.StatusBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, func(r fiber.Router, _ api.Server) {
				r.Use(api.RequireJSON(exemptPath))
				r.All("/json", func(c fiber.Ctx) error {
					return api.Success(c, true)
				})
			})

			req := httptest.NewRequestWithContext(
				t.Context(),
				tt.method,
				jsonPath,
				strings.NewReader(tt.body),
			)
			req.Header = tt.header

			res, err := app.Fiber.Test(req)
			if err != nil {
				t.Fatalf("%s %v error = %v", tt.method, tt.header, err)
			}

			_ = res.Body.Close()

			if res.StatusCode != tt.wantStatus {
				t.Errorf(
					"%s with header %v = %d, want %d",
					tt.method, tt.header, res.StatusCode, tt.wantStatus,
				)
			}
		})
	}
}

func TestRequireJSONAnswersBadRequest(t *testing.T) {
	t.Parallel()

	app := apitest.New(t, func(r fiber.Router, _ api.Server) {
		r.Use(api.RequireJSON(exemptPath))
		r.Post("/json", func(c fiber.Ctx) error { return api.Success(c, true) })
	})

	req := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodPost,
		jsonPath,
		strings.NewReader("a=1"),
	)
	req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationForm)

	res := app.Send(t, req)
	if res.Status != http.StatusBadRequest ||
		res.Message != string(api.ErrorTypeBadRequest) {
		t.Errorf(
			"form post = %d %s, want %d %s",
			res.Status, res.Message,
			http.StatusBadRequest, api.ErrorTypeBadRequest,
		)
	}
}

func TestRequireJSONSkipsTheExemptPath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		path        string
		contentType string
		wantStatus  int
	}{
		{"form post", exemptPath, fiber.MIMEApplicationForm, http.StatusOK},
		{"post without type", exemptPath, "", http.StatusOK},
		{
			"another path",
			exemptPath + "/more",
			fiber.MIMEApplicationForm,
			http.StatusBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := apitest.New(t, func(r fiber.Router, _ api.Server) {
				r.Use(api.RequireJSON(exemptPath))
				r.Post("/*", func(c fiber.Ctx) error {
					return api.Success(c, true)
				})
			})

			req := httptest.NewRequestWithContext(
				t.Context(),
				http.MethodPost,
				tt.path,
				strings.NewReader("{}"),
			)
			req.Header.Set(fiber.HeaderContentType, tt.contentType)

			if res := app.Send(t, req); res.Status != tt.wantStatus {
				t.Errorf(
					"POST %s with type %q = %d %s, want %d",
					tt.path, tt.contentType,
					res.Status, res.Message, tt.wantStatus,
				)
			}
		})
	}
}
