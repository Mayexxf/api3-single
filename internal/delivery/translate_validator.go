package delivery

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"

	"github.com/go-playground/locales/ru"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	rutranslations "github.com/go-playground/validator/v10/translations/ru"
	"github.com/labstack/echo/v4"
)

type TranslateValidator struct {
	validate *validator.Validate
	trans    ut.Translator
}

func NewTranslateValidator() *TranslateValidator {
	validate := validator.New()

	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("form"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	ruTranslator := ru.New()
	uni := ut.New(ruTranslator, ruTranslator)
	trans, _ := uni.GetTranslator("ru")

	_ = rutranslations.RegisterDefaultTranslations(validate, trans)

	return &TranslateValidator{
		validate: validate,
		trans:    trans,
	}
}

func (cv *TranslateValidator) Validate(i interface{}) error {
	if err := cv.validate.Struct(i); err != nil {
		var errs validator.ValidationErrors
		if errors.As(err, &errs) {
			var sb strings.Builder
			for _, e := range errs {
				sb.WriteString(fmt.Sprintf("%s\n", e.Translate(cv.trans)))
			}
			return echo.NewHTTPError(http.StatusUnprocessableEntity, sb.String())
		}
		return echo.NewHTTPError(http.StatusUnprocessableEntity, err.Error())
	}
	return nil
}
