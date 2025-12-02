package httperror

import (
	"fmt"
	"net/http"

	"github.com/go-playground/validator/v10"
	"gitlab.crja72.ru/11-go/sentraeus/internal/response"
	"gitlab.crja72.ru/11-go/sentraeus/internal/validate"
)

var (
	ErrBadRequest   = NewHTTPError(http.StatusBadRequest, "Bad request", nil)
	ErrNotFound     = NewHTTPError(http.StatusNotFound, "Not found", nil)
	ErrInternal     = NewHTTPError(http.StatusInternalServerError, "Internal server error", nil)
	ErrUnauthorized = NewHTTPError(http.StatusUnauthorized, "Unauthorized", nil)
)

type HTTPError struct {
	response.Response
}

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

func (e *HTTPError) Error() string {
	return fmt.Sprintf("%d: %s", e.Status, e.Message)
}

type FieldError struct {
	Field string `json:"field"`
	Value any    `json:"value"`
	Error string `json:"error"`
}

func NewValidationError(errs validator.ValidationErrors) *HTTPError {
	err := make([]FieldError, len(errs))

	for i, validationError := range errs {
		err[i] = FieldError{
			Field: validationError.Field(),
			Value: validationError.Value(),
			Error: validationError.Translate(validate.Translator),
		}
	}

	return NewHTTPError(http.StatusBadRequest, "Validation error", err)
}
