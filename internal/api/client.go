package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/tajchert/suuntool/internal/auth"
)

const DefaultBaseURL = "https://api.sports-tracker.com/apiserver/v1/"

// TimelineBaseURL hosts the 24/7 wellness streams (sleep, activity, recovery, sleepstages).
// It uses STTAuthorization just like the ASKO base URL, but a different response shape
// (gzipped NDJSON, no AskoResponse envelope).
const TimelineBaseURL = "https://247.sports-tracker.com/"

// Client is a thin HTTP client that injects STTAuthorization and maps HTTP
// status codes to typed errors. Construct via NewClient.
type Client struct {
	BaseURL    string
	HTTP       *http.Client
	SessionKey string // empty for unauthenticated calls
}

func NewClient(baseURL, sessionKey string, timeout time.Duration) *Client {
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	if !strings.HasSuffix(baseURL, "/") {
		baseURL += "/"
	}
	return &Client{
		BaseURL:    baseURL,
		SessionKey: sessionKey,
		HTTP:       &http.Client{Timeout: timeout},
	}
}

// NewTimelineClient is a convenience wrapper for endpoints on TimelineBaseURL.
func NewTimelineClient(sessionKey string, timeout time.Duration) *Client {
	return NewClient(TimelineBaseURL, sessionKey, timeout)
}

// newRequest builds an *http.Request with all common headers applied.
func (c *Client) newRequest(ctx context.Context, method, path string, body io.Reader, headers map[string]string) (*http.Request, error) {
	u, err := c.resolve(path)
	if err != nil {
		return nil, &Error{Code: "USAGE", Message: err.Error(), Exit: 2}
	}
	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return nil, &Error{Code: "USAGE", Message: err.Error(), Exit: 2}
	}
	req.Header.Set("User-Agent", auth.UserAgent)
	req.Header.Set("Accept-Language", "en")
	if c.SessionKey != "" {
		req.Header.Set("STTAuthorization", c.SessionKey)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return req, nil
}

// Do executes the request, applies common headers, and maps HTTP errors to *Error.
// On 2xx it returns the raw body. Envelope decoding is the caller's responsibility
// (DecodeAsko for ASKO endpoints).
func (c *Client) Do(ctx context.Context, method, path string, body io.Reader, headers map[string]string) ([]byte, error) {
	req, err := c.newRequest(ctx, method, path, body, headers)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		var nerr net.Error
		if errors.As(err, &nerr) && nerr.Timeout() {
			return nil, &Error{Code: "NETWORK", Message: "timeout: " + err.Error(), Exit: 3}
		}
		return nil, &Error{Code: "NETWORK", Message: err.Error(), Exit: 3}
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		return b, nil
	case resp.StatusCode == 401:
		return nil, &Error{Code: "AUTH_EXPIRED", Message: "session rejected", Hint: "Run: suuntool login", HTTP: 401, Exit: 4}
	case resp.StatusCode == 403:
		return nil, &Error{Code: "FORBIDDEN", Message: serverMessage(b), HTTP: 403, Exit: 7}
	case resp.StatusCode == 404:
		return nil, &Error{Code: "NOT_FOUND", Message: serverMessage(b), HTTP: 404, Exit: 6}
	case resp.StatusCode >= 500:
		return nil, &Error{Code: "SERVER", Message: serverMessage(b), HTTP: resp.StatusCode, Exit: 5}
	default:
		return nil, &Error{Code: "SERVER", Message: fmt.Sprintf("unexpected HTTP %d: %s", resp.StatusCode, serverMessage(b)), HTTP: resp.StatusCode, Exit: 5}
	}
}

func (c *Client) resolve(path string) (string, error) {
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path, nil
	}
	u, err := url.Parse(c.BaseURL + strings.TrimPrefix(path, "/"))
	if err != nil {
		return "", err
	}
	return u.String(), nil
}

// snippet renders a response body for use in an error message.
//
// The cap exists to keep an HTML error page from flooding the terminal, not to
// ration information: at the old 200 bytes a Suunto error envelope was cut off
// mid-description often enough that the message told you nothing you couldn't
// have guessed from the status code. An empty body is reported as such rather
// than producing "SERVER (HTTP 500): ".
func snippet(b []byte) string {
	const max = 2048
	s := strings.TrimSpace(string(b))
	if s == "" {
		return "empty response body"
	}
	if len(s) > max {
		return s[:max] + "… (truncated)"
	}
	return s
}

// serverMessage turns a non-2xx body into the most useful message available:
// the ASKO envelope's own error code and description when the body is one,
// otherwise the body itself.
//
// Suunto reports failures two different ways — an HTTP status, and an error
// object inside a 2xx-shaped envelope — and the envelope is where the readable
// part lives. Digging it out is the difference between "500" and a sentence.
func serverMessage(b []byte) string {
	var env struct {
		Error *struct {
			Code        json.RawMessage `json:"code"`
			Description string          `json:"description"`
		} `json:"error"`
	}
	if err := json.Unmarshal(b, &env); err != nil || env.Error == nil {
		return snippet(b)
	}
	code := strings.Trim(string(env.Error.Code), `"`)
	desc := strings.TrimSpace(env.Error.Description)
	switch {
	case code == "" && desc == "":
		return snippet(b)
	case desc == "":
		return fmt.Sprintf("asko error %s (server sent no description)", code)
	case code == "":
		return desc
	}
	return fmt.Sprintf("asko error %s: %s", code, desc)
}
