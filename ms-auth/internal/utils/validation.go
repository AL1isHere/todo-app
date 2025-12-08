package utils

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

// FormatValidationError formats Gin validation errors into simple, user-friendly messages
func FormatValidationError(err error) map[string]interface{} {
	validationErrors := err.(validator.ValidationErrors)
	errorMessages := make(map[string]string)

	for _, e := range validationErrors {
		field := strings.ToLower(e.Field())
		
		switch e.Tag() {
		case "required":
			errorMessages[field] = field + " is required"
		case "email":
			errorMessages[field] = field + " must be a valid email address"
		case "min":
			errorMessages[field] = field + " must be at least " + e.Param() + " characters"
		case "max":
			errorMessages[field] = field + " must be at most " + e.Param() + " characters"
		case "oneof":
			errorMessages[field] = field + " must be one of: " + e.Param()
		case "gte":
			errorMessages[field] = field + " must be greater than or equal to " + e.Param()
		case "lte":
			errorMessages[field] = field + " must be less than or equal to " + e.Param()
		default:
			errorMessages[field] = field + " is invalid"
		}
	}

	return map[string]interface{}{
		"error":   "validation failed",
		"message": "please check your input",
		"fields":  errorMessages,
	}
}

// GetFirstValidationError returns just the first validation error message (simple version)
func GetFirstValidationError(err error) string {
	validationErrors := err.(validator.ValidationErrors)
	
	if len(validationErrors) > 0 {
		e := validationErrors[0]
		field := strings.ToLower(e.Field())
		
		switch e.Tag() {
		case "required":
			return field + " is required"
		case "email":
			return field + " must be a valid email address"
		case "min":
			return field + " must be at least " + e.Param() + " characters"
		case "max":
			return field + " must be at most " + e.Param() + " characters"
		case "oneof":
			return field + " must be one of: " + e.Param()
		default:
			return field + " is invalid"
		}
	}
	
	return "invalid input"
}
