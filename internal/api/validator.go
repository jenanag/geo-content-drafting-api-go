package api

import (
	"fmt"
	"regexp"
	"strings"

	"geo-content-drafting-api-go/internal/domain"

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

func (rv *RequestValidator) Validate(req DraftContentRequestDTO) []domain.FieldError {
	if strings.TrimSpace(req.Provider) == "" {
		return []domain.FieldError{{Field: "provider", Message: "provider is required"}}
	}
	if strings.TrimSpace(req.Model) == "" {
		return []domain.FieldError{{Field: "model", Message: "model is required"}}
	}
	if strings.TrimSpace(req.APIKey) == "" {
		return []domain.FieldError{{Field: "api_key", Message: "api_key is required"}}
	}
	if strings.TrimSpace(req.Entity) == "" {
		return []domain.FieldError{{Field: "entity", Message: "entity is required"}}
	}
	if len(req.Recommendations) == 0 {
		return []domain.FieldError{{Field: "recommendations", Message: "recommendations is required"}}
	}
	for i, recommendation := range req.Recommendations {
		if strings.TrimSpace(recommendation) == "" {
			return []domain.FieldError{{Field: "recommendations", Message: fmt.Sprintf("recommendations[%d] is required", i)}}
		}
	}
	if req.ExistingContent != nil && strings.TrimSpace(*req.ExistingContent) == "" {
		return []domain.FieldError{{Field: "existing_content", Message: "existing_content must be non-empty when provided"}}
	}
	if req.Language != nil && strings.TrimSpace(*req.Language) == "" {
		return []domain.FieldError{{Field: "language", Message: "language must be non-empty when provided"}}
	}
	if err := rv.validator.Struct(req); err != nil {
		var fields []domain.FieldError
		for _, fieldErr := range err.(validator.ValidationErrors) {
			field := jsonFieldName(fieldErr.StructField())
			fields = append(fields, domain.FieldError{Field: field, Message: validationFieldMessage(field, fieldErr)})
		}
		return fields
	}
	return nil
}

func jsonFieldName(structField string) string {
	switch structField {
	case "APIKey":
		return "api_key"
	case "ExistingContent":
		return "existing_content"
	case "SummaryOfChanges":
		return "summary_of_changes"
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
	case "min":
		return fmt.Sprintf("%s must contain at least %s item(s)", field, err.Param())
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", field, err.Param())
	case "iso639_1_basic":
		return fmt.Sprintf("%s must be ISO 639-1", field)
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}
