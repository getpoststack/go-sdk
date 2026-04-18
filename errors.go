package poststack

import "fmt"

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
	// Code is the optional machine-readable error code, when supplied by the
	// API (e.g. "invalid_request", "rate_limited").
	Code string
	// RequestID is the value of the X-Request-Id response header, useful when
	// opening a support ticket.
	RequestID string
}

// Error implements the error interface.
func (e *Error) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("poststack: %d %s (code=%s)", e.StatusCode, e.Message, e.Code)
	}
	return fmt.Sprintf("poststack: %d %s", e.StatusCode, e.Message)
}
