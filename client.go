// Package prismic is a typed, stdlib-only client for the Prismic Content API v2.
//
// Construct a Client with New, query with Get / GetAll / GetByUID and related
// helpers, and decode document data with Decode or AsMap. Supporting packages
// provide filters, field types, rich text rendering, slices, and webhooks.
package prismic

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultUserAgent = "prismic-go/0.1"
	searchPath       = "documents/search"
	maxResponseBody  = 64 << 20 // 64 MiB
)

// Client talks to the Prismic Content API v2.
// It is safe for concurrent use. Master ref is cached after the first Repository lookup.
type Client struct {
	endpoint   string
	token      string
	http       *http.Client
	userAgent  string
	maxRetries int

	refMu     sync.Mutex
	masterRef string
}

// New creates a Client for the given repository name (the subdomain before .cdn.prismic.io).
func New(repo string, opts ...Option) (*Client, error) {
	repo = strings.TrimSpace(repo)
	if repo == "" {
		return nil, fmt.Errorf("prismic: repository name is required")
	}
	if strings.ContainsAny(repo, "/\\ ?#") || strings.Contains(repo, "..") {
		return nil, fmt.Errorf("prismic: invalid repository name %q", repo)
	}

	ep := url.URL{
		Scheme: "https",
		Host:   fmt.Sprintf("%s.cdn.prismic.io", repo),
		Path:   "/api/v2",
	}

	c := &Client{
		endpoint:   strings.TrimRight(ep.String(), "/"),
		http:       &http.Client{Timeout: 30 * time.Second},
		userAgent:  defaultUserAgent,
		maxRetries: 2,
	}

	for _, opt := range opts {
		opt(c)
	}

	if c.http == nil {
		c.http = &http.Client{Timeout: 30 * time.Second}
	}
	if c.userAgent == "" {
		c.userAgent = defaultUserAgent
	}

	return c, nil
}

func (c *Client) makeReq(ctx context.Context, path string, q Query) ([]byte, error) {
	values, err := q.Values()
	if err != nil {
		return nil, err
	}
	values = withAccessToken(values, c.token)

	u, err := joinAPI(c.endpoint, path)
	if err != nil {
		return nil, err
	}
	u.RawQuery = values.Encode()

	var lastErr error
	attempts := 1 + c.maxRetries
	for i := 0; i < attempts; i++ {
		body, status, retryAfter, err := c.doOnce(ctx, u.String())
		if err != nil {
			return nil, err
		}
		if status == http.StatusOK {
			return body, nil
		}
		apiErr := parseAPIError(status, u.String(), body)
		if status == http.StatusTooManyRequests && i+1 < attempts {
			lastErr = apiErr
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(retryDelay(retryAfter, i)):
			}
			continue
		}
		return nil, apiErr
	}
	return nil, lastErr
}

func (c *Client) doOnce(ctx context.Context, rawURL string) ([]byte, int, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, 0, "", err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, "", err
	}
	defer resp.Body.Close()

	retryAfter := resp.Header.Get("Retry-After")
	limited := io.LimitReader(resp.Body, maxResponseBody+1)
	body, err := io.ReadAll(limited)
	if err != nil {
		return nil, resp.StatusCode, retryAfter, fmt.Errorf("prismic: read body: %w", err)
	}
	if len(body) > maxResponseBody {
		return nil, resp.StatusCode, retryAfter, fmt.Errorf("prismic: response body exceeds %d bytes", maxResponseBody)
	}
	return body, resp.StatusCode, retryAfter, nil
}

func parseAPIError(status int, rawURL string, body []byte) *APIError {
	ae := &APIError{
		StatusCode: status,
		URL:        redactAccessToken(rawURL),
		Message:    strings.TrimSpace(string(body)),
	}
	var parsed struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &parsed) == nil {
		if parsed.Type != "" {
			ae.Type = parsed.Type
		}
		if parsed.Message != "" {
			ae.Message = parsed.Message
		}
	}
	if ae.Message == "" {
		ae.Message = http.StatusText(status)
	}
	return ae
}

// redactAccessToken removes access_token from a URL for safe logging/errors.
func redactAccessToken(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	q := u.Query()
	if !q.Has("access_token") {
		return raw
	}
	q.Set("access_token", "REDACTED")
	u.RawQuery = q.Encode()
	return u.String()
}

func retryDelay(retryAfter string, attempt int) time.Duration {
	if retryAfter != "" {
		if secs, err := strconv.Atoi(retryAfter); err == nil && secs > 0 {
			return time.Duration(secs) * time.Second
		}
		if t, err := http.ParseTime(retryAfter); err == nil {
			if d := time.Until(t); d > 0 {
				return d
			}
		}
	}
	return time.Duration(attempt+1) * 200 * time.Millisecond
}

func joinAPI(endpoint, path string) (*url.URL, error) {
	base, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("prismic: invalid endpoint: %w", err)
	}
	if path == "" {
		return base, nil
	}
	joined, err := url.JoinPath(endpoint, path)
	if err != nil {
		return nil, err
	}
	return url.Parse(joined)
}

// resolveRef returns the ref to use for a query: explicit Ref, then Release label, then master.
// Master ref is cached on the client; call InvalidateRef to force a refresh.
func (c *Client) resolveRef(ctx context.Context, q Query) (string, error) {
	if q.Ref != "" {
		return q.Ref, nil
	}

	if q.Release != "" {
		repo, err := c.fetchRepository(ctx)
		if err != nil {
			return "", err
		}
		for _, r := range repo.Refs {
			if r.Label == q.Release {
				return r.Ref, nil
			}
		}
		return "", fmt.Errorf("prismic: release %q not found", q.Release)
	}

	c.refMu.Lock()
	cached := c.masterRef
	c.refMu.Unlock()
	if cached != "" {
		return cached, nil
	}

	repo, err := c.fetchRepository(ctx)
	if err != nil {
		return "", err
	}
	for _, r := range repo.Refs {
		if r.IsMasterRef {
			c.refMu.Lock()
			c.masterRef = r.Ref
			c.refMu.Unlock()
			return r.Ref, nil
		}
	}
	return "", fmt.Errorf("prismic: no master ref found")
}

// InvalidateRef clears the cached master ref so the next query re-fetches Repository.
func (c *Client) InvalidateRef() {
	c.refMu.Lock()
	c.masterRef = ""
	c.refMu.Unlock()
}
