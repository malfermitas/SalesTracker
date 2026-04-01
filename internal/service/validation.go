package service

import (
	"errors"
	"fmt"
	"strings"

	validation "github.com/go-playground/validator/v10"
)

var serviceValidator = validation.New()

func init() {
	serviceValidator.RegisterStructValidation(validateListItemsInputStruct, ListItemsInput{})
	serviceValidator.RegisterStructValidation(validateAnalyticsInputStruct, GetAnalyticsInput{})
	serviceValidator.RegisterStructValidation(validateGroupedAnalyticsInputStruct, GetGroupedAnalyticsInput{})
}

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type inputValidationError struct {
	errors []ValidationError
}

func (e inputValidationError) Error() string {
	parts := make([]string, 0, len(e.errors))
	for _, validationErr := range e.errors {
		parts = append(parts, validationErr.Message)
	}

	return fmt.Sprintf("invalid input: %s", strings.Join(parts, "; "))
}

func (e inputValidationError) Unwrap() error {
	return ErrInvalidInput
}

func validateInput(input any) error {
	if err := serviceValidator.Struct(input); err != nil {
		validationErrors := TranslateValidationErrors(err)
		if len(validationErrors) > 0 {
			return inputValidationError{errors: validationErrors}
		}

		return ErrInvalidInput
	}

	return nil
}

func TranslateValidationErrors(err error) []ValidationError {
	var validationErrors validation.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return nil
	}

	errList := make([]ValidationError, 0, len(validationErrors))
	for _, validationErr := range validationErrors {
		errList = append(errList, translateError(validationErr))
	}

	return errList
}

func translateError(fe validation.FieldError) ValidationError {
	field := strings.ToLower(fe.Field())

	messages := map[string]string{
		"required": fmt.Sprintf("%s is required", field),
		"min":      fmt.Sprintf("%s must be at least %s characters", field, fe.Param()),
		"max":      fmt.Sprintf("%s must not exceed %s characters", field, fe.Param()),
		"gte":      fmt.Sprintf("%s must be greater than or equal to %s", field, fe.Param()),
		"lte":      fmt.Sprintf("%s must be less than or equal to %s", field, fe.Param()),
		"gt":       fmt.Sprintf("%s must be greater than %s", field, fe.Param()),
		"gtefield": fmt.Sprintf("%s must be greater than or equal to %s", field, fe.Param()),
		"oneof":    fmt.Sprintf("%s must be one of: %s", field, fe.Param()),
	}

	if message, ok := messages[fe.Tag()]; ok {
		return ValidationError{Field: field, Message: message}
	}

	return ValidationError{Field: field, Message: fmt.Sprintf("%s failed validation on %s", field, fe.Tag())}
}

func validateListItemsInputStruct(sl validation.StructLevel) {
	input, ok := sl.Current().Interface().(ListItemsInput)
	if !ok {
		return
	}

	if input.MinAmount != nil && *input.MinAmount < 0 {
		sl.ReportError(input.MinAmount, "MinAmount", "min_amount", "gte", "0")
	}
	if input.MaxAmount != nil && *input.MaxAmount < 0 {
		sl.ReportError(input.MaxAmount, "MaxAmount", "max_amount", "gte", "0")
	}
	if input.MinAmount != nil && input.MaxAmount != nil && *input.MinAmount > *input.MaxAmount {
		sl.ReportError(input.MaxAmount, "MaxAmount", "max_amount", "gtefield", "min_amount")
	}
	if input.From != nil && input.To != nil && input.From.After(*input.To) {
		sl.ReportError(input.To, "To", "to", "gtefield", "from")
	}
}

func validateAnalyticsInputStruct(sl validation.StructLevel) {
	input, ok := sl.Current().Interface().(GetAnalyticsInput)
	if !ok {
		return
	}

	if input.From != nil && input.To != nil && input.From.After(*input.To) {
		sl.ReportError(input.To, "To", "to", "gtefield", "from")
	}
}

func validateGroupedAnalyticsInputStruct(sl validation.StructLevel) {
	input, ok := sl.Current().Interface().(GetGroupedAnalyticsInput)
	if !ok {
		return
	}

	if input.From != nil && input.To != nil && input.From.After(*input.To) {
		sl.ReportError(input.To, "To", "to", "gtefield", "from")
	}
}
