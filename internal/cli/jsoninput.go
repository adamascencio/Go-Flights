package cli

import (
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"
)

func readRequest(in io.Reader, r *Request) *Error {
	if in == nil {
		return invalid("json_input", "expected one request object on stdin")
	}
	decoder := json.NewDecoder(in)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(r); err != nil {
		field := "json_input"
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) && typeErr.Field != "" {
			field = typeErr.Field
		} else if quoted, ok := strings.CutPrefix(err.Error(), "json: unknown field "); ok {
			if key, err := strconv.Unquote(quoted); err == nil && key != "" {
				field = key
			}
		}
		return invalid(field, "invalid JSON request: %v", err)
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return invalid("json_input", "expected exactly one JSON request")
	}
	return nil
}
