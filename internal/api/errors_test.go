package api

import (
	"strings"
	"testing"
)

// cmd.Execute prints nothing but Error(), so a hint that Error() drops is a
// hint the CLI user never sees.
func TestError_IncludesHint(t *testing.T) {
	e := &Error{Code: "AUTH_EXPIRED", Message: "session rejected", Hint: "Run: suuntool login", HTTP: 401, Exit: 4}
	got := e.Error()
	if !strings.Contains(got, "AUTH_EXPIRED (HTTP 401): session rejected") {
		t.Fatalf("lost the original rendering: %q", got)
	}
	if !strings.Contains(got, "hint: Run: suuntool login") {
		t.Fatalf("hint missing from CLI error output: %q", got)
	}
}

func TestError_IncludesHintWithoutHTTPStatus(t *testing.T) {
	e := &Error{Code: "USAGE", Message: "missing --set", Hint: "Pass --set field=value", Exit: 2}
	if got := e.Error(); !strings.Contains(got, "hint: Pass --set field=value") {
		t.Fatalf("hint missing on non-HTTP error: %q", got)
	}
}

func TestError_OmitsEmptyHint(t *testing.T) {
	e := &Error{Code: "SERVER", Message: "boom", HTTP: 500, Exit: 5}
	if got := e.Error(); got != "SERVER (HTTP 500): boom" {
		t.Fatalf("hintless errors should be unchanged, got %q", got)
	}
}
