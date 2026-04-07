package utils

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

type CustomValidator struct {
	validator *validator.Validate
}

func NewValidator() *CustomValidator {
	return &CustomValidator{validator: validator.New()}
}

func (cv *CustomValidator) Validate(i interface{}) error {
	if err := cv.validator.Struct(i); err != nil {
		var errs []string
		for _, e := range err.(validator.ValidationErrors) {
			errs = append(errs, formatValidationError(e))
		}
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return nil
}

func formatValidationError(e validator.FieldError) string {
	field := strings.ToLower(e.Field())
	switch e.Tag() {
	case "required":
		return fmt.Sprintf("'%s' is required", field)
	case "email":
		return fmt.Sprintf("'%s' must be a valid email address", field)
	case "min":
		return fmt.Sprintf("'%s' must be at least %s characters", field, e.Param())
	case "max":
		return fmt.Sprintf("'%s' must not exceed %s characters", field, e.Param())
	case "gt":
		return fmt.Sprintf("'%s' must be greater than %s", field, e.Param())
	case "oneof":
		return fmt.Sprintf("'%s' must be one of: %s", field, e.Param())
	default:
		return fmt.Sprintf("'%s' failed validation: %s", field, e.Tag())
	}
}
