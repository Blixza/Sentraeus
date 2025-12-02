package validate

import (
	"reflect"
	"strings"

	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	en_translations "github.com/go-playground/validator/v10/translations/en"
)

var Translator ut.Translator

func New() *validator.Validate {
	en := en.New()
	uni := ut.New(en, en)

	Translator, _ = uni.GetTranslator("en")

	customValidator := validator.New(validator.WithRequiredStructEnabled())

	_ = en_translations.RegisterDefaultTranslations(customValidator, Translator)

	customValidator.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "" {
			name = strings.ToLower(fld.Name[:1]) + fld.Name[1:]
		}
		return name
	})

	return customValidator
}
