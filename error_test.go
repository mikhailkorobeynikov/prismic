package prismic

import (
	"errors"
	"testing"
)

func TestAPIErrorIs(t *testing.T) {
	notFound := &APIError{StatusCode: 404, Message: "no document"}
	if !errors.Is(notFound, ErrNotFound) {
		t.Fatal("404 -> ErrNotFound")
	}
	if errors.Is(notFound, ErrRefExpired) {
		t.Fatal("plain 404 should not be ErrRefExpired")
	}

	gone := &APIError{StatusCode: 410, Message: "Gone"}
	if !errors.Is(gone, ErrRefExpired) {
		t.Fatal("410 -> ErrRefExpired")
	}

	refType := &APIError{StatusCode: 404, Type: "api_notfound_error", Message: "ref missing"}
	if !errors.Is(refType, ErrRefExpired) {
		t.Fatal("api_notfound_error -> ErrRefExpired")
	}
	if errors.Is(refType, ErrNotFound) {
		t.Fatal("ref expired should not also be ErrNotFound")
	}

	refMsg := &APIError{StatusCode: 404, Message: "The ref is invalid or expired"}
	if !errors.Is(refMsg, ErrRefExpired) {
		t.Fatal("ref+expired message")
	}
}

func TestRedactAccessToken(t *testing.T) {
	raw := "https://x.cdn.prismic.io/api/v2/documents/search?access_token=secret&ref=abc"
	got := redactAccessToken(raw)
	if contains(got, "secret") {
		t.Fatalf("token leaked: %s", got)
	}
	if !contains(got, "REDACTED") {
		t.Fatalf("expected REDACTED: %s", got)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
