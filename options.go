package poststack

import (
	"net/http"
	"time"
)

// ClientOption configures a *Client at construction time.
type ClientOption func(*clientConfig)

// clientConfig holds pre-construction client options.
type clientConfig struct {
	baseURL    string
	httpClient *http.Client
	timeout    time.Duration
	userAgent  string
	maxRetries int
}

// WithBaseURL overrides the default base URL (https://api.poststack.dev).
// The trailing slash, if any, is trimmed.
func WithBaseURL(baseURL string) ClientOption {
	return func(c *clientConfig) {
		c.baseURL = baseURL
	}
}

// WithHTTPClient overrides the underlying *http.Client. Useful for plugging
// in retry transports, tracing middleware, or a pre-configured
// timeout/transport pair.
//
// If set, WithTimeout is ignored — callers should configure timeouts on their
// supplied client.
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *clientConfig) {
		c.httpClient = httpClient
	}
}

// WithTimeout overrides the default per-request timeout (30 seconds). Has no
// effect if WithHTTPClient is also provided.
func WithTimeout(d time.Duration) ClientOption {
	return func(c *clientConfig) {
		c.timeout = d
	}
}

// WithUserAgent overrides the default User-Agent header.
func WithUserAgent(ua string) ClientOption {
	return func(c *clientConfig) {
		c.userAgent = ua
	}
}

// WithMaxRetries overrides the default retry count (3) for transient
// failures: network errors, HTTP 408, 5xx, and 429 rate limits (a 429 that
// carries Retry-After; quota 429s are never retried). The total number of
// requests is maxRetries + 1. Set to 0 to disable retries.
func WithMaxRetries(n int) ClientOption {
	return func(c *clientConfig) {
		if n < 0 {
			n = 0
		}
		c.maxRetries = n
	}
}
