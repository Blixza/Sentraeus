// Package httperror provides utilities for creating and handling HTTP errors.
package httperror

import (
	"fmt"
	"net/http"

	"github.com/go-playground/validator/v10"
	"gitlab.crja72.ru/11-go/sentraeus/shared/response"
	"gitlab.crja72.ru/11-go/sentraeus/shared/validate"
)

var (
	// Predefined HTTP errors.

	// ErrBadRequest represents a 400 Bad Request error.
	ErrBadRequest = NewHTTPError(http.StatusBadRequest, "Bad request", nil)
	// ErrNotFound represents a 404 Not Found error.
	ErrNotFound = NewHTTPError(http.StatusNotFound, "Not found", nil)
	// ErrInternal represents a 500 Internal Server Error.
	ErrInternal = NewHTTPError(http.StatusInternalServerError, "Internal server error", nil)
	// ErrUnauthorized represents a 401 Unauthorized error.
	ErrUnauthorized = NewHTTPError(http.StatusUnauthorized, "Unauthorized", nil)
	// ErrForbidden represents a 403 Forbidden error.
	ErrForbidden = NewHTTPError(http.StatusForbidden, "Forbidden", nil)
	// ErrConflict represents a 409 Conflict error.
	ErrConflict = NewHTTPError(http.StatusConflict, "Conflict", nil)
)

// HTTPError represents an HTTP error with a status code, message, and optional data.
type HTTPError struct {
	response.Response
}

// NewHTTPError constructs a new HTTPError with the given status, message, and data.
func NewHTTPError(status int, message string, data any) *HTTPError {
	return &HTTPError{
		response.Response{
			Status:  status,
			Success: false,
			Message: message,
			Data:    data,
		},
	}
}

// FieldError represents a validation error for a specific field.
type FieldError struct {
	Field string `json:"field"`
	Value any    `json:"value"`
	Error string `json:"error"`
}

// NewValidationError constructs an HTTPError for validation errors.
func NewValidationError(v *validate.Validator, errs validator.ValidationErrors) *HTTPError {
	fields := make([]FieldError, len(errs))

	for i, ve := range errs {
		fields[i] = FieldError{
			Field: ve.Field(),
			Value: ve.Value(),
			Error: ve.Translate(v.Translator),
		}
	}

	return NewHTTPError(http.StatusBadRequest, "Validation error", fields)
}

// Error implements the error interface for HTTPError.
func (e *HTTPError) Error() string {
	return fmt.Sprintf("%d: %s", e.Status, e.Message)
}
