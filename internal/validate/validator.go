package validate

import (
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

func New() *validator.Validate {
	customValidator := validator.New(validator.WithRequiredStructEnabled())

	customValidator.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "" {
			name = strings.ToLower(fld.Name[:1]) + fld.Name[1:]
		}
		return name
	})

	return customValidator
}
