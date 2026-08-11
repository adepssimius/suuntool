package api

import (
	"encoding/json"
	"fmt"
	"strings"
)

// AskoResponse is the standard envelope returned by /apiserver/* endpoints.
// `error == nil` means success.
type AskoResponse[T any] struct {
	Error    *AskoError      `json:"error"`
	Metadata json.RawMessage `json:"metadata"`
	Payload  T               `json:"payload"`
}

type AskoError struct {
	Code        AskoCode `json:"code"`
	Description string   `json:"description"`
}

// AskoCode is a Suunto error code.
//
// It is quoted on some routes and bare on others — fetching a nonexistent
// workout returns {"error":{"code":"520","description":"Database error"}} with
// a string — so an int field failed to unmarshal and the caller got a Go type
// error instead of the server's own explanation. Accept either and render as a
// string.
type AskoCode string

// UnmarshalJSON accepts a JSON string, number, or null.
func (c *AskoCode) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "null" {
		return nil
	}
	if strings.HasPrefix(s, `"`) {
		var v string
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		*c = AskoCode(v)
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(b, &n); err != nil {
		return err
	}
	*c = AskoCode(n.String())
	return nil
}

// DecodeAsko parses body into an AskoResponse[T] and surfaces server errors as *Error.
func DecodeAsko[T any](body []byte) (T, error) {
	v, _, err := DecodeAskoWithMeta[T](body)
	return v, err
}

// DecodeAskoWithMeta parses the envelope and returns payload + raw metadata.
// The raw metadata can be further unmarshalled by the caller (e.g. to extract
// pagination cursors). If parsing fails a *Error is returned; metadata may be
// nil even on success when the server omits it.
func DecodeAskoWithMeta[T any](body []byte) (T, json.RawMessage, error) {
	var resp AskoResponse[T]
	var zero T
	if err := json.Unmarshal(body, &resp); err != nil {
		return zero, nil, &Error{Code: "BAD_ENVELOPE", Message: err.Error(), Exit: 5}
	}
	if resp.Error != nil {
		return zero, nil, &Error{
			Code:    "SERVER",
			Message: askoErrorMessage(resp.Error),
			Exit:    5,
		}
	}
	return resp.Payload, resp.Metadata, nil
}

// askoErrorMessage renders an envelope-level error. A code with no description
// still names the code rather than trailing off after the colon.
func askoErrorMessage(e *AskoError) string {
	code := string(e.Code)
	desc := strings.TrimSpace(e.Description)
	switch {
	case code == "" && desc == "":
		return "server reported an error with no code or description"
	case desc == "":
		return fmt.Sprintf("asko error %s (server sent no description)", code)
	case code == "":
		return desc
	}
	return fmt.Sprintf("asko error %s: %s", code, desc)
}
