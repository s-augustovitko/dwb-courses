package api_test

import (
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
	"dwb-courses/internal/dbtest"
)

var errPlain = errors.New("plain failure")

func TestErrorTypeCodeMapsEveryType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		typ  api.ErrorType
		want int
	}{
		{api.ErrorTypeInvalidLogin, http.StatusUnauthorized},
		{api.ErrorTypeUnauthorized, http.StatusUnauthorized},
		{api.ErrorTypePermission, http.StatusForbidden},
		{api.ErrorTypeBadRequest, http.StatusBadRequest},
		{api.ErrorTypeDuplicate, http.StatusBadRequest},
		{api.ErrorTypeLastAdmin, http.StatusBadRequest},
		{api.ErrorTypeNotFound, http.StatusNotFound},
		{api.ErrorTypeConflict, http.StatusConflict},
		{api.ErrorTypeCartChanged, http.StatusConflict},
		{api.ErrorTypeSelectionUnavailable, http.StatusConflict},
		{api.ErrorTypeSelectionChanged, http.StatusConflict},
		{api.ErrorTypeUnexpected, http.StatusInternalServerError},
		{api.ErrorTypeEmailSend, http.StatusInternalServerError},
		{api.ErrorTypeRateLimit, http.StatusTooManyRequests},
		{api.ErrorType("SOMETHING_NEW"), http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(string(tt.typ), func(t *testing.T) {
			t.Parallel()

			if got := tt.typ.Code(); got != tt.want {
				t.Errorf("%s.Code() = %d, want %d", tt.typ, got, tt.want)
			}
		})
	}
}

func TestErrorTypeFromSQLClassifiesDatabaseErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		query string
		want  api.ErrorType
	}{
		{
			"primary key taken",
			"INSERT INTO currencies (code, display_name) VALUES ('PEN', 'Soles')",
			api.ErrorTypeDuplicate,
		},
		{
			"unique value taken",
			"INSERT INTO users (id, name, email, password_hash) " +
				"VALUES (x'01', 'Ana', 'ana@example.com', 'h'), " +
				"(x'02', 'Ana', 'ana@example.com', 'h')",
			api.ErrorTypeDuplicate,
		},
		{
			"unknown referenced id",
			"INSERT INTO form_currencies (form_id, currency_code) " +
				"VALUES (x'01', 'PEN')",
			api.ErrorTypeBadRequest,
		},
		{
			"row still in use",
			"INSERT INTO forms (id, title) VALUES (x'01', 'Curso'); " +
				"INSERT INTO sessions (id, form_id, name, session_date) " +
				"VALUES (x'02', x'01', 'Día 1', 0); " +
				"DELETE FROM forms WHERE id = x'01'",
			api.ErrorTypeBadRequest,
		},
		{
			"check constraint",
			"INSERT INTO currencies (code, display_name) VALUES ('eur', 'Euros')",
			api.ErrorTypeUnexpected,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := dbtest.Open(t).ExecContext(t.Context(), tt.query)
			if err == nil {
				t.Fatalf("%s: no error, want one", tt.query)
			}

			wrapped := fmt.Errorf("context: %w", err)
			if got := api.ErrorTypeFromSQL(wrapped); got != tt.want {
				t.Errorf(
					"ErrorTypeFromSQL(%v) = %s, want %s",
					err,
					got,
					tt.want,
				)
			}
		})
	}
}

func TestErrorTypeFromSQLClassifiesOtherErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want api.ErrorType
	}{
		{"no rows", sql.ErrNoRows, api.ErrorTypeNotFound},
		{
			"wrapped no rows",
			fmt.Errorf("load: %w", sql.ErrNoRows),
			api.ErrorTypeNotFound,
		},
		{"other error", errPlain, api.ErrorTypeUnexpected},
		{"nil", nil, api.ErrorTypeUnexpected},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := api.ErrorTypeFromSQL(tt.err); got != tt.want {
				t.Errorf(
					"ErrorTypeFromSQL(%v) = %s, want %s",
					tt.err,
					got,
					tt.want,
				)
			}
		})
	}
}

func TestErrorHandlerAnswersTheEnvelope(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantType   api.ErrorType
	}{
		{
			"app error",
			api.Error(api.ErrorTypeDuplicate, errPlain),
			http.StatusBadRequest,
			api.ErrorTypeDuplicate,
		},
		{
			"app error without cause",
			api.Error(api.ErrorTypeLastAdmin, nil),
			http.StatusBadRequest,
			api.ErrorTypeLastAdmin,
		},
		{
			"wrapped app error",
			fmt.Errorf("context: %w", api.Error(api.ErrorTypeConflict, nil)),
			http.StatusConflict,
			api.ErrorTypeConflict,
		},
		{
			"fiber not found",
			fiber.ErrNotFound,
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
		{
			"fiber method not allowed",
			fiber.ErrMethodNotAllowed,
			http.StatusMethodNotAllowed,
			api.ErrorTypeNotFound,
		},
		{
			"fiber too many requests",
			fiber.ErrTooManyRequests,
			http.StatusTooManyRequests,
			api.ErrorTypeRateLimit,
		},
		{
			"fiber body too large",
			fiber.ErrRequestEntityTooLarge,
			http.StatusRequestEntityTooLarge,
			api.ErrorTypeBadRequest,
		},
		{
			"fiber unavailable",
			fiber.ErrServiceUnavailable,
			http.StatusServiceUnavailable,
			api.ErrorTypeUnexpected,
		},
		{
			"unclassified error",
			errPlain,
			http.StatusInternalServerError,
			api.ErrorTypeUnexpected,
		},
		{
			"wrapped no rows",
			fmt.Errorf("load: %w", sql.ErrNoRows),
			http.StatusNotFound,
			api.ErrorTypeNotFound,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			//exhaustruct:ignore // Fiber defaults wanted
			app := fiber.New(fiber.Config{ErrorHandler: api.ErrorHandler})
			app.Get("/", func(fiber.Ctx) error { return tt.err })

			status, body := send(t, app, "/")
			want := `{"success":false,"message":"` + string(
				tt.wantType,
			) + `","data":null}`

			if status != tt.wantStatus || body != want {
				t.Errorf(
					"ErrorHandler(%v) = %d %s, want %d %s",
					tt.err, status, body, tt.wantStatus, want,
				)
			}
		})
	}
}

// send makes a GET request to app and returns the status and body.
func send(t *testing.T, app *fiber.App, path string) (int, string) {
	t.Helper()

	req := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodGet,
		path,
		http.NoBody,
	)

	res, err := app.Test(req)
	if err != nil {
		t.Fatalf("GET %s error = %v", path, err)
	}

	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}

	return res.StatusCode, string(body)
}
