package api

import (
	"strings"
	"testing"
)

// Suunto reports most failures as HTTP 200 plus an envelope-level error, and
// quotes the code on at least some routes. An int field could not unmarshal
// that, so the caller saw a Go type error instead of the server's explanation.
func TestDecodeAsko_StringErrorCode(t *testing.T) {
	body := []byte(`{"error":{"code":"520","description":"Database error"},"payload":null,"metadata":null}`)
	_, err := DecodeAsko[map[string]any](body)
	if err == nil {
		t.Fatal("expected an error")
	}
	got := err.Error()
	if strings.Contains(got, "cannot unmarshal") {
		t.Fatalf("envelope error leaked a Go type error: %q", got)
	}
	if !strings.Contains(got, "asko error 520: Database error") {
		t.Fatalf("expected the server's own code and description, got %q", got)
	}
	var apiErr *Error
	if !errorAs(err, &apiErr) || apiErr.Exit != 5 {
		t.Fatalf("expected a *Error with exit 5, got %#v", err)
	}
}

func TestDecodeAsko_NumericErrorCode(t *testing.T) {
	body := []byte(`{"error":{"code":404,"description":"not found"},"payload":null}`)
	_, err := DecodeAsko[map[string]any](body)
	if err == nil || !strings.Contains(err.Error(), "asko error 404: not found") {
		t.Fatalf("bare numeric codes must still work, got %v", err)
	}
}

func TestDecodeAsko_ErrorCodeWithoutDescription(t *testing.T) {
	body := []byte(`{"error":{"code":"500"},"payload":null}`)
	_, err := DecodeAsko[map[string]any](body)
	if err == nil || !strings.Contains(err.Error(), "asko error 500") {
		t.Fatalf("expected the code named, got %v", err)
	}
	if err != nil && strings.HasSuffix(strings.TrimSpace(err.Error()), ":") {
		t.Fatalf("message should not trail off after a colon: %q", err.Error())
	}
}

func TestDecodeAsko_SuccessUnaffected(t *testing.T) {
	body := []byte(`{"error":null,"payload":{"a":1},"metadata":null}`)
	v, err := DecodeAsko[map[string]any](body)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v["a"] != float64(1) {
		t.Fatalf("payload lost: %v", v)
	}
}

// errorAs is a local stand-in so this file needs no extra import.
func errorAs(err error, target **Error) bool {
	if e, ok := err.(*Error); ok {
		*target = e
		return true
	}
	return false
}
