package api

import "fmt"

// Error is a typed API error with an exit code, used by cmd/ to set os.Exit.
type Error struct {
	Code    string // stable token: AUTH_EXPIRED, FORBIDDEN, NOT_FOUND, SERVER, NETWORK, BAD_ENVELOPE
	Message string
	Hint    string
	HTTP    int // 0 if not HTTP-derived
	Exit    int // process exit code (cmd.Exit*)
}

// Error renders the code, HTTP status, message, and — when there is one — the
// hint. The hint is the actionable half of an error ("Run: suuntool login"),
// and cmd.Execute prints nothing but Error(), so omitting it here meant the
// CLI never showed a hint at all while the MCP adapter always did.
func (e *Error) Error() string {
	var s string
	if e.HTTP != 0 {
		s = fmt.Sprintf("%s (HTTP %d): %s", e.Code, e.HTTP, e.Message)
	} else {
		s = fmt.Sprintf("%s: %s", e.Code, e.Message)
	}
	if e.Hint != "" {
		s += "\nhint: " + e.Hint
	}
	return s
}

func (e *Error) ExitCode() int { return e.Exit }
