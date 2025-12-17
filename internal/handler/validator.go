package handler

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

func ValidateStruct(v *validator.Validate, s interface{}) map[string]string {
	errors := make(map[string]string)

	if err := v.Struct(s); err != nil {
		for _, e := range err.(validator.ValidationErrors) {
			field := strings.ToLower(e.Field())
			errors[field] = validationMessage(e)
		}
	}

	return errors
}

func validationMessage(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "is required"
	case "min":
		return "is too short"
	case "max":
		return "is too long"
	case "datetime":
		return "must be in YYYY-MM-DD format"
	default:
		return "is invalid"
	}
}
