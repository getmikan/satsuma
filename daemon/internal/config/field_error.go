package config

import "fmt"

// FieldError is a validation failure of one field; Field is the JSON path
// ("guard.locked[2].package") the client sees in data.reason.
type FieldError struct {
	Field  string
	Reason string
}

func (e *FieldError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Reason)
}

func fieldErr(field, format string, args ...any) *FieldError {
	return &FieldError{Field: field, Reason: fmt.Sprintf(format, args...)}
}

func indexed(field string, i int) string {
	return fmt.Sprintf("%s[%d]", field, i)
}
