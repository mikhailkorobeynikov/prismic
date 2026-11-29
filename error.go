package prismic

import (
	"errors"
	"fmt"
	"net/http"
)

// Sentinel errors for common API conditions.
//
// ErrNotFound is returned by GetFirst / GetByUID when the search succeeds but
// yields no results. HTTP 404 responses are *APIError; use errors.As to inspect
// them. errors.Is(apiErr, ErrNotFound) is true only for HTTP 404 that are not
// classified as ErrRefExpired.
//
// ErrRefExpired matches expired/missing content refs (HTTP 410, or API types
// indicating a bad ref).
var (
	ErrNotFound   = errors.New("prismic: document not found")
	ErrRefExpired = errors.New("prismic: ref expired")
	ErrNilDocument = errors.New("prismic: nil document")
)

// APIError is returned when the Prismic API responds with a non-2xx status.
// URL never includes a raw access_token (redacted).
type APIError struct {
	StatusCode int
	Type       string
	Message    string
	URL        string
}

func (e *APIError) Error() string {
	if e.Type != "" {
		return fmt.Sprintf("prismic: HTTP %d %s: %s", e.StatusCode, e.Type, e.Message)
	}
	return fmt.Sprintf("prismic: HTTP %d: %s", e.StatusCode, e.Message)
}

// Is reports whether target matches a known sentinel based on status/type.
func (e *APIError) Is(target error) bool {
	switch {
	case errors.Is(target, ErrRefExpired):
		return isRefExpired(e)
	case errors.Is(target, ErrNotFound):
		return e.StatusCode == http.StatusNotFound && !isRefExpired(e)
	default:
		return false
	}
}

func isRefExpired(e *APIError) bool {
	if e.StatusCode == http.StatusGone { // 410
		return true
	}
	switch e.Type {
	case "api_notfound_error", "api_ref_error", "api_preview_ref_error":
		return true
	}
	// Narrow message heuristic: both "ref" and "expired"/"invalid" cues.
	if e.StatusCode == http.StatusNotFound || e.StatusCode == http.StatusBadRequest {
		msg := e.Message
		if containsFold(msg, "ref") && (containsFold(msg, "expired") ||
			containsFold(msg, "invalid") || containsFold(msg, "unknown")) {
			return true
		}
	}
	return false
}

func containsFold(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		indexFold(s, substr) >= 0)
}

func indexFold(s, substr string) int {
	n := len(substr)
	if n == 0 {
		return 0
	}
	for i := 0; i+n <= len(s); i++ {
		if equalFoldASCII(s[i:i+n], substr) {
			return i
		}
	}
	return -1
}

func equalFoldASCII(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}
