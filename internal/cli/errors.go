package cli

import (
	"errors"
	"fmt"

	gf "github.com/adamascencio/Go-Flights/internal/googleflights"
)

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

func classify(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	e = &Error{Code: "internal", Message: err.Error()}
	switch {
	case errors.Is(err, gf.ErrRouteNotFound):
		e.Code = "route_not_found"
	case errors.Is(err, gf.ErrBlocked):
		e.Code = "blocked"
		e.Retryable = true
	case errors.Is(err, gf.ErrUpstream):
		e.Code = "upstream_error"
		e.Retryable = true
	case errors.Is(err, gf.ErrUnrecognizedPage):
		e.Code = "parse_error"
	}
	return e
}

func (e *Error) exit() int {
	switch e.Code {
	case "invalid_argument":
		return 2
	case "route_not_found":
		return 3
	case "blocked":
		return 4
	case "upstream_error":
		return 5
	case "parse_error":
		return 6
	default:
		return 1
	}
}
