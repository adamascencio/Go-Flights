package cli

import "fmt"

type Error struct {
	Code      string `json:"code"`
	Field     string `json:"field,omitempty"`
	Message   string `json:"message"`
	Retryable bool   `json:"retryable"`
}

func (e *Error) Error() string { return e.Message }
func invalid(field, format string, args ...any) *Error {
	return &Error{Code: "invalid_argument", Field: field, Message: fmt.Sprintf(format, args...)}
}
