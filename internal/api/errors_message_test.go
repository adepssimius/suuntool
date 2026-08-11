package api

import (
	"strings"
	"testing"
)

func TestSnippet_ReportsEmptyBody(t *testing.T) {
	if got := snippet(nil); got != "empty response body" {
		t.Fatalf("empty body should say so, got %q", got)
	}
	if got := snippet([]byte("   \n")); got != "empty response body" {
		t.Fatalf("whitespace-only body should say so, got %q", got)
	}
}

// The old 200-byte cap cut Suunto's error envelopes off mid-description.
func TestSnippet_KeepsEnvelopeSizedBodies(t *testing.T) {
	body := `{"error":{"code":"500","description":"` + strings.Repeat("x", 400) + `"}}`
	got := snippet([]byte(body))
	if strings.Contains(got, "truncated") {
		t.Fatalf("a 400-char description should survive intact, got %q", got)
	}
	if got != body {
		t.Fatalf("body should be returned verbatim, got %q", got)
	}
}

func TestSnippet_StillCapsRunawayBodies(t *testing.T) {
	got := snippet([]byte(strings.Repeat("x", 5000)))
	if !strings.HasSuffix(got, "… (truncated)") {
		t.Fatalf("expected truncation marker, got %q", got[len(got)-20:])
	}
	if len(got) > 2100 {
		t.Fatalf("truncated message is still too long: %d bytes", len(got))
	}
}

// The observed extensions failure is literally {"error":{"code":"500"}} — a
// string code and no description. It must not render as an unexplained blob.
func TestServerMessage_ExtractsAskoErrorWithStringCode(t *testing.T) {
	got := serverMessage([]byte(`{"error":{"code":"500"}}`))
	if !strings.Contains(got, "asko error 500") {
		t.Fatalf("expected the asko code surfaced, got %q", got)
	}
	if !strings.Contains(got, "no description") {
		t.Fatalf("expected the missing description called out, got %q", got)
	}
}

func TestServerMessage_ExtractsAskoErrorWithNumericCode(t *testing.T) {
	got := serverMessage([]byte(`{"error":{"code":404,"description":"workout not found"}}`))
	want := "asko error 404: workout not found"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestServerMessage_FallsBackToBody(t *testing.T) {
	if got := serverMessage([]byte(`<html>gateway timeout</html>`)); !strings.Contains(got, "gateway timeout") {
		t.Fatalf("non-JSON body should pass through, got %q", got)
	}
	if got := serverMessage([]byte(`{"error":null,"payload":{}}`)); !strings.Contains(got, "payload") {
		t.Fatalf("envelope without an error should fall back to the body, got %q", got)
	}
}
