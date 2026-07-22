// Package validator provides shared struct-tag validation, used by both
// the Gateway's OpenAPI-generated types and internal domain input
// (06-monorepo-structure.md §3.4).
package validator

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

var instance = validator.New(validator.WithRequiredStructEnabled())

// FieldError is one field-level validation failure.
type FieldError struct {
	Field   string
	Message string
}

// Struct validates v against its `validate:"..."` tags, returning a nil
// slice when v is valid.
func Struct(v any) []FieldError {
	err := instance.Struct(v)
	if err == nil {
		return nil
	}
	valErrs, ok := err.(validator.ValidationErrors)
	if !ok {
		return []FieldError{{Field: "_", Message: err.Error()}}
	}
	out := make([]FieldError, 0, len(valErrs))
	for _, fe := range valErrs {
		out = append(out, FieldError{
			Field:   strings.ToLower(fe.Field()),
			Message: fmt.Sprintf("failed on %q validation", fe.Tag()),
		})
	}
	return out
}
