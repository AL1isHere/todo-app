package validator

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

// NotBlank validates that a string is not empty and not just whitespace
func NotBlank(fl validator.FieldLevel) bool {
	value := fl.Field().String()
	return strings.TrimSpace(value) != ""
}

// RegisterCustomValidators registers custom validation rules
func RegisterCustomValidators(v *validator.Validate) {
	v.RegisterValidation("notblank", NotBlank)
}
