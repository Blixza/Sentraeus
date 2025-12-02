// Package validate provides utilities for validating structs and fields.
package validate

import (
	"reflect"
	"strings"

	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	en_translations "github.com/go-playground/validator/v10/translations/en"
)

// Validator wraps the validator and translator instances.
type Validator struct {
	V          *validator.Validate
	Translator ut.Translator
}

// New creates and returns a new validator instance with custom settings.
func New() *Validator {
	locale := en.New()
	uni := ut.New(locale, locale)

	tr, _ := uni.GetTranslator("en")

	v := validator.New(validator.WithRequiredStructEnabled())
	_ = en_translations.RegisterDefaultTranslations(v, tr)

	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		//nolint:mnd
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "" {
			name = strings.ToLower(fld.Name[:1]) + fld.Name[1:]
		}

		return name
	})

	return &Validator{
		V:          v,
		Translator: tr,
	}
}
