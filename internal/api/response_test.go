package api_test

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"

	"dwb-courses/internal/api"
)

func TestSuccessAnswersTheEnvelope(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		data any
		want string
	}{
		{"boolean", true, `{"success":true,"message":"Success","data":true}`},
		{
			"object",
			map[string]int{"total": 3},
			`{"success":true,"message":"Success","data":{"total":3}}`,
		},
		{
			"empty list",
			[]string{},
			`{"success":true,"message":"Success","data":[]}`,
		},
		{
			"unicode",
			"Dólares",
			`{"success":true,"message":"Success","data":"Dólares"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := fiber.New()
			app.Get(
				"/",
				func(c fiber.Ctx) error { return api.Success(c, tt.data) },
			)

			status, body := send(t, app, "/")
			if status != http.StatusOK || body != tt.want {
				t.Errorf(
					"Success(%v) = %d %s, want 200 %s",
					tt.data,
					status,
					body,
					tt.want,
				)
			}
		})
	}
}

func TestAppErrorTextNamesTheTypeAndCause(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  api.AppError
		want string
	}{
		{"without cause", api.Error(api.ErrorTypeNotFound, nil), "NOT_FOUND"},
		{
			"with cause",
			api.Error(api.ErrorTypeDuplicate, errPlain),
			"DUPLICATE: plain failure",
		},
		{
			"with a wrapped cause",
			api.Error(
				api.ErrorTypeNotFound,
				fmt.Errorf("load: %w", sql.ErrNoRows),
			),
			"NOT_FOUND: load: sql: no rows in result set",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() of %#v = %q, want %q", tt.err, got, tt.want)
			}
		})
	}
}

func TestAppErrorUnwrapsItsCause(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		err   error
		cause error
		want  bool
	}{
		{
			"the cause",
			api.Error(api.ErrorTypeNotFound, sql.ErrNoRows),
			sql.ErrNoRows,
			true,
		},
		{
			"a wrapped cause",
			fmt.Errorf(
				"load: %w",
				api.Error(
					api.ErrorTypeNotFound,
					fmt.Errorf("row: %w", sql.ErrNoRows),
				),
			),
			sql.ErrNoRows,
			true,
		},
		{
			"another error",
			api.Error(api.ErrorTypeNotFound, sql.ErrNoRows),
			sql.ErrConnDone,
			false,
		},
		{
			"no cause",
			api.Error(api.ErrorTypeNotFound, nil),
			sql.ErrNoRows,
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := errors.Is(tt.err, tt.cause); got != tt.want {
				t.Errorf("errors.Is(%v, %v) = %v, want %v",
					tt.err, tt.cause, got, tt.want)
			}
		})
	}
}
