package api

import (
	"github.com/gofiber/fiber/v3"
)

// Response is the standard JSON response envelope.
type Response[T any] struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

// Success writes a successful JSON response.
func Success[T any](c fiber.Ctx, data T) error {
	return c.JSON(Response[T]{Success: true, Message: "Success", Data: data})
}

// AppError is an error that carries an HTTP status code.
type AppError struct {
	Code    int
	Message string
	Err     error
}

// Error is the ErrorType, then the cause when there is one.
func (e AppError) Error() string {
	if e.Err == nil {
		return e.Message
	}

	return e.Message + ": " + e.Err.Error()
}

// Unwrap returns the cause, so errors.Is and errors.As see through an AppError.
func (e AppError) Unwrap() error {
	return e.Err
}

// Send writes the error as a JSON response.
func (e AppError) Send(c fiber.Ctx) error {
	return c.Status(e.Code).JSON(Response[any]{
		Success: false,
		Message: e.Message,
		Data:    nil,
	})
}

// Error builds an AppError for the given type and cause.
func Error(typ ErrorType, err error) AppError {
	return AppError{Code: typ.Code(), Message: string(typ), Err: err}
}
