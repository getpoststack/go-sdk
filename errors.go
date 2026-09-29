package poststack

import (
	"fmt"
	"net/http"
	"time"
)

// Error represents an error response from the PostStack API.
//
// Use errors.As to recover a *Error from the error returned by any resource
// method:
//
//	var apiErr *poststack.Error
//	if errors.As(err, &apiErr) {
//	    log.Printf("status=%d code=%s request_id=%s", apiErr.StatusCode, apiErr.Code, apiErr.RequestID)
//	}
type Error struct {
	// StatusCode is the HTTP status code returned by the API.
	StatusCode int
	// Message is the human-readable error message from the API
	// (the "error" field in the JSON body), or an HTTP status text fallback.
	Message string
	// Code is the machine-readable error code from the API (e.g.
	// "invalid_request", "not_found", "rate_limit_exceeded"). Branch on this,
	// not on Message.
	Code string
	// RequestID is the value of the X-Request-Id response header, useful when
	// opening a support ticket.
	RequestID string
	// RetryAfter is the parsed Retry-After response header, or 0 when the
	// response had none. The API sends it on a 429 from the request rate
	// limiter; a 429 without it is a plan quota (monthly limit, daily
	// external-send cap) that waiting will not clear.
	RetryAfter time.Duration
	// Headers holds every response header, e.g. X-RateLimit-Limit,
	// X-RateLimit-Remaining and X-RateLimit-Reset.
	Headers http.Header
}

// IsRateLimited reports whether this is a 429 that clears with time: the
// request rate limit, which carries Retry-After.
func (e *Error) IsRateLimited() bool {
	return e.StatusCode == http.StatusTooManyRequests && shouldRetry429(e)
}

// IsQuotaExceeded reports whether this is a 429 that waiting will not clear:
// the monthly email limit or the daily cap on sends to external recipients.
func (e *Error) IsQuotaExceeded() bool {
	return e.StatusCode == http.StatusTooManyRequests && !shouldRetry429(e)
}

// Error implements the error interface.
func (e *Error) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("poststack: %d %s (code=%s)", e.StatusCode, e.Message, e.Code)
	}
	return fmt.Sprintf("poststack: %d %s", e.StatusCode, e.Message)
}
