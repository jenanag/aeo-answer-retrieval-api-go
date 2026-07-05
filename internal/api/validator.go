package api

import (
	"fmt"
	"regexp"
	"strings"

	"aeo-answer-retrieval-api-go/internal/domain"

	"github.com/go-playground/validator/v10"
)

var iso639Re = regexp.MustCompile(`^[a-z]{2}$`)

type RequestValidator struct {
	validator *validator.Validate
}

func NewRequestValidator() (*RequestValidator, error) {
	v := validator.New(validator.WithRequiredStructEnabled())
	if err := v.RegisterValidation("iso639_1_basic", func(fl validator.FieldLevel) bool {
		return iso639Re.MatchString(fl.Field().String())
	}); err != nil {
		return nil, err
	}
	return &RequestValidator{validator: v}, nil
}

func (rv *RequestValidator) Validate(req RetrieveAnswerRequestDTO) []domain.FieldError {
	var fields []domain.FieldError
	if err := rv.validator.Struct(req); err != nil {
		for _, fieldErr := range err.(validator.ValidationErrors) {
			field := jsonFieldName(fieldErr.StructField())
			fields = append(fields, domain.FieldError{Field: field, Message: validationFieldMessage(field, fieldErr)})
		}
	}
	if strings.TrimSpace(req.Query) == "" {
		fields = append(fields, domain.FieldError{Field: "query", Message: "query is required"})
	}
	return fields
}

func jsonFieldName(structField string) string {
	switch structField {
	case "APIKey":
		return "api_key"
	default:
		var b strings.Builder
		for i, r := range structField {
			if i > 0 && r >= 'A' && r <= 'Z' {
				b.WriteByte('_')
			}
			b.WriteRune(r)
		}
		return strings.ToLower(b.String())
	}
}

func validationFieldMessage(field string, err validator.FieldError) string {
	switch err.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", field, err.Param())
	case "iso639_1_basic":
		return fmt.Sprintf("%s must be ISO 639-1", field)
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}
