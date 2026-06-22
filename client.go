package poststack

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	mrand "math/rand/v2"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// SDKVersion is embedded in the default User-Agent. The SDKs version
// independently (TS, Python, and Go each have their own release cadence); this
// constant is bumped on Go-SDK releases and surfaces in `User-Agent`-based
// attribution in server logs.
const SDKVersion = "0.5.0"

const (
	defaultBaseURL    = "https://api.poststack.dev"
	defaultTimeout    = 30 * time.Second
	defaultUserAgent  = "PostStack-Go-SDK/" + SDKVersion
	defaultMaxRetries = 3
	baseRetryDelay    = 250 * time.Millisecond
)

// Client is the PostStack API client. Instances are safe for concurrent use.
//
// Create one with NewClient and access resources through exported fields:
//
//	c := poststack.NewClient("sk_live_...")
//	c.Emails.Send(ctx, &poststack.SendEmailInput{...})
type Client struct {
	// HTTPClient is the underlying HTTP client. Callers may replace it (e.g.
	// to attach retries) before making requests. Prefer WithHTTPClient at
	// construction time to avoid data races.
	HTTPClient *http.Client

	baseURL    string
	apiKey     string
	userAgent  string
	maxRetries int

	// Resources
	Emails             *EmailsResource
	Domains            *DomainsResource
	Contacts           *ContactsResource
	ContactProperties  *ContactPropertiesResource
	Segments           *SegmentsResource
	Templates          *TemplatesResource
	Webhooks           *WebhooksResource
	Broadcasts         *BroadcastsResource
	Suppressions       *SuppressionsResource
	APIKeys            *APIKeysResource
	Mailboxes          *MailboxesResource
	InboundEmails      *InboundEmailsResource
	SubscriptionTopics *SubscriptionTopicsResource
	Workflows          *WorkflowsResource
	SignupForms        *SignupFormsResource
	EmailValidations   *EmailValidationsResource
}

// NewClient constructs a *Client with the supplied API key and options.
//
// The API key is sent as an Authorization: Bearer header on every request.
// The default base URL is https://api.poststack.dev and the default
// per-request timeout is 30 seconds; both are overridable via options.
func NewClient(apiKey string, opts ...ClientOption) *Client {
	cfg := &clientConfig{
		baseURL:    defaultBaseURL,
		timeout:    defaultTimeout,
		userAgent:  defaultUserAgent,
		maxRetries: defaultMaxRetries,
	}
	for _, opt := range opts {
		opt(cfg)
	}

	hc := cfg.httpClient
	if hc == nil {
		hc = &http.Client{Timeout: cfg.timeout}
	}

	c := &Client{
		HTTPClient: hc,
		baseURL:    strings.TrimRight(cfg.baseURL, "/"),
		apiKey:     apiKey,
		userAgent:  cfg.userAgent,
		maxRetries: cfg.maxRetries,
	}
	c.attachResources()
	return c
}

// isRetryableStatus reports whether a given HTTP status should trigger a
// retry (network-ish server-side failures that a replay could plausibly
// resolve).
func isRetryableStatus(status int) bool {
	return status == http.StatusRequestTimeout ||
		status == http.StatusTooManyRequests ||
		(status >= 500 && status < 600)
}

// generateIdempotencyKey returns a 128-bit random key, hex-encoded. Used so
// that POSTs can be safely retried — the server coalesces identical keys
// within its idempotency window.
func generateIdempotencyKey() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// Fall back to a timestamp-based key; vanishingly rare but avoids a
		// panic in exchange for a weaker uniqueness guarantee.
		return fmt.Sprintf("ps-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}

// retryDelay returns a full-jitter exponential backoff delay for the given
// attempt (0-indexed): uniformly random in [0, baseRetryDelay * 2^attempt).
func retryDelay(attempt int) time.Duration {
	// Guard against attempt being large enough to overflow; 2^30 * 250ms is
	// already ~9 days, so clamp earlier.
	if attempt > 20 {
		attempt = 20
	}
	maxDelay := baseRetryDelay * (1 << uint(attempt))
	return time.Duration(mrand.Int64N(int64(maxDelay)))
}

// doRequest performs an HTTP request against the API and decodes the JSON
// response into out. If out is nil, the response body is discarded.
//
// Transient failures (network errors, 408, 429, 5xx) are retried with
// exponential backoff up to the client's configured maxRetries. POST
// requests auto-include an Idempotency-Key header so a retry after the
// server already processed the request is coalesced rather than duplicating
// the side-effect.
//
// A non-2xx response is translated to a *Error preserving the status code,
// error message, machine-readable code, and X-Request-Id header.
func (c *Client) doRequest(
	ctx context.Context,
	method, path string,
	query url.Values,
	body any,
	out any,
) error {
	endpoint := c.baseURL + path
	if len(query) > 0 {
		endpoint = endpoint + "?" + query.Encode()
	}

	// Serialize the body once; every retry re-reads from the same slice so
	// we don't need to re-marshal.
	var bodyBytes []byte
	if body != nil {
		var err error
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return fmt.Errorf("poststack: marshal request body: %w", err)
		}
	}

	// Cache the idempotency key so retries of the same POST share one key.
	idempotencyKey := ""
	if method == http.MethodPost {
		idempotencyKey = generateIdempotencyKey()
	}

	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		// Stop early if the caller's context is already done.
		if err := ctx.Err(); err != nil {
			return err
		}

		var reqBody io.Reader
		if bodyBytes != nil {
			reqBody = bytes.NewReader(bodyBytes)
		}

		req, err := http.NewRequestWithContext(ctx, method, endpoint, reqBody)
		if err != nil {
			return fmt.Errorf("poststack: build request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", c.userAgent)
		if bodyBytes != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if idempotencyKey != "" {
			req.Header.Set("Idempotency-Key", idempotencyKey)
		}

		resp, err := c.HTTPClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("poststack: http request: %w", err)
			if attempt < c.maxRetries {
				sleepCtx(ctx, retryDelay(attempt))
				continue
			}
			return lastErr
		}

		respBody, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			lastErr = fmt.Errorf("poststack: read response body: %w", readErr)
			if attempt < c.maxRetries {
				sleepCtx(ctx, retryDelay(attempt))
				continue
			}
			return lastErr
		}

		if resp.StatusCode >= 400 {
			if isRetryableStatus(resp.StatusCode) && attempt < c.maxRetries {
				sleepCtx(ctx, retryDelay(attempt))
				continue
			}
			return parseAPIError(resp, respBody)
		}

		if out == nil || len(respBody) == 0 {
			return nil
		}

		// Allow the caller to receive raw bytes (e.g. inbound attachment
		// downloads) by passing a *[]byte, regardless of content type.
		if bp, ok := out.(*[]byte); ok {
			*bp = respBody
			return nil
		}

		// Some endpoints (e.g. /contacts/export) return CSV/text, not JSON.
		ct := resp.Header.Get("Content-Type")
		if !strings.Contains(ct, "application/json") {
			// Allow the caller to receive the raw string payload by passing a
			// *string.
			if sp, ok := out.(*string); ok {
				*sp = string(respBody)
				return nil
			}
		}

		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("poststack: decode response: %w", err)
		}
		return nil
	}

	if lastErr != nil {
		return lastErr
	}
	return fmt.Errorf("poststack: request failed after %d attempts", c.maxRetries+1)
}

// sleepCtx sleeps for d, unless the context is cancelled first.
func sleepCtx(ctx context.Context, d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}

// parseAPIError constructs a *Error from a non-2xx response.
func parseAPIError(resp *http.Response, body []byte) error {
	var payload struct {
		ErrorMsg string `json:"error"`
		Code     string `json:"code"`
	}
	// Ignore JSON decode errors; we'll fall back to status text.
	_ = json.Unmarshal(body, &payload)

	message := payload.ErrorMsg
	if message == "" {
		message = http.StatusText(resp.StatusCode)
	}
	if message == "" {
		message = "unknown error"
	}

	return &Error{
		StatusCode: resp.StatusCode,
		Message:    message,
		Code:       payload.Code,
		RequestID:  resp.Header.Get("X-Request-Id"),
	}
}

// Helper wrappers — keep resource files compact.

func (c *Client) get(ctx context.Context, path string, q url.Values, out any) error {
	return c.doRequest(ctx, http.MethodGet, path, q, nil, out)
}

func (c *Client) post(ctx context.Context, path string, body any, out any) error {
	return c.doRequest(ctx, http.MethodPost, path, nil, body, out)
}

func (c *Client) patch(ctx context.Context, path string, body any, out any) error {
	return c.doRequest(ctx, http.MethodPatch, path, nil, body, out)
}

func (c *Client) put(ctx context.Context, path string, body any, out any) error {
	return c.doRequest(ctx, http.MethodPut, path, nil, body, out)
}

func (c *Client) delete(ctx context.Context, path string, out any) error {
	return c.doRequest(ctx, http.MethodDelete, path, nil, nil, out)
}
