package appvalidator

import (
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/platform/apperr"
)

func ParseFieldErrors(err error) []apperr.FieldError {
	var validationErrs validator.ValidationErrors
	var fieldErrors []apperr.FieldError

	if errors.As(err, &validationErrs) {
		for _, fieldErr := range validationErrs {
			fieldErrors = append(fieldErrors, apperr.FieldError{
				Field:   fieldErr.Field(),
				Message: formatErrorMessage(fieldErr),
			})
		}
	}

	if len(fieldErrors) > 0 {
		return fieldErrors
	}
	return nil
}

func formatErrorMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "Este campo é obrigatório"
	case "email":
		return "Formato de e-mail inválido"
	case "min":
		return fmt.Sprintf("Deve ter no mínimo %s caracteres", fe.Param())
	case "max":
		return fmt.Sprintf("Deve ter no máximo %s caracteres", fe.Param())
	case "len":
		return fmt.Sprintf("Deve ter exatamente %s caracteres", fe.Param())
	case "hexcolor":
		return "Formato de cor hexadecimal inválido (ex: #000000)"
	case "eqfield":
		return "As senhas não conferem"
	default:
		return fmt.Sprintf("Valor inválido para a regra '%s'", fe.Tag())
	}
}
