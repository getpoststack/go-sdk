package poststack

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// EmailsResource exposes /emails endpoints.
type EmailsResource struct {
	client *Client
}

// EmailStatus is the delivery state of an email.
type EmailStatus string

const (
	EmailStatusQueued     EmailStatus = "queued"
	EmailStatusSending    EmailStatus = "sending"
	EmailStatusDelivered  EmailStatus = "delivered"
	EmailStatusBounced    EmailStatus = "bounced"
	EmailStatusComplained EmailStatus = "complained"
	EmailStatusFailed     EmailStatus = "failed"
)

// EmailEventType enumerates the recorded lifecycle events for an email.
type EmailEventType string

const (
	EmailEventQueued       EmailEventType = "queued"
	EmailEventSent         EmailEventType = "sent"
	EmailEventDelivered    EmailEventType = "delivered"
	EmailEventBounced      EmailEventType = "bounced"
	EmailEventSoftBounced  EmailEventType = "soft_bounced"
	EmailEventOpened       EmailEventType = "opened"
	EmailEventClicked      EmailEventType = "clicked"
	EmailEventComplained   EmailEventType = "complained"
	EmailEventUnsubscribed EmailEventType = "unsubscribed"
	EmailEventFailed       EmailEventType = "failed"
)

// Attachment represents an email attachment (base64-encoded content).
type Attachment struct {
	Filename    string `json:"filename"`
	Content     string `json:"content"`
	ContentType string `json:"content_type,omitempty"`
}

// SendEmailTracking lets callers override per-send the domain-level
// open/click tracking defaults.
type SendEmailTracking struct {
	Opens  *bool `json:"opens,omitempty"`
	Clicks *bool `json:"clicks,omitempty"`
}

// SendEmailInput is the payload for POST /emails.
type SendEmailInput struct {
	From           string             `json:"from"`
	To             []string           `json:"to"`
	Cc             []string           `json:"cc,omitempty"`
	Bcc            []string           `json:"bcc,omitempty"`
	ReplyTo        string             `json:"reply_to,omitempty"`
	Subject        string             `json:"subject,omitempty"`
	Html           string             `json:"html,omitempty"`
	Text           string             `json:"text,omitempty"`
	Headers        map[string]string  `json:"headers,omitempty"`
	Tags           []string           `json:"tags,omitempty"`
	Attachments    []Attachment       `json:"attachments,omitempty"`
	IdempotencyKey string             `json:"idempotency_key,omitempty"`
	ScheduledAt    string             `json:"scheduled_at,omitempty"`
	TemplateID     string             `json:"template_id,omitempty"`
	Variables      map[string]string  `json:"variables,omitempty"`
	// Append a one-click List-Unsubscribe header.
	Unsubscribe *bool `json:"unsubscribe,omitempty"`
	// Per-send override of the domain-level open/click tracking defaults.
	Tracking *SendEmailTracking `json:"tracking,omitempty"`
	// Coalescing window for IdempotencyKey in hours (1–72). Defaults to
	// the server-side window (24h) when unset.
	IdempotencyWindowHours *int `json:"idempotency_window_hours,omitempty"`
}

// BatchSendInput is the payload for POST /emails/batch.
type BatchSendInput struct {
	Emails []SendEmailInput `json:"emails"`
}

// BatchSendResponse wraps the batch send result.
type BatchSendResponse struct {
	Data []IDResponse `json:"data"`
}

// EmailEvent is a single entry in an email's event history.
type EmailEvent struct {
	Type      EmailEventType `json:"type"`
	Timestamp string         `json:"timestamp"`
}

// Email is a sent-email record returned by the API.
type Email struct {
	ID        string       `json:"id"`
	PublicID  string       `json:"publicId"`
	From      string       `json:"from"`
	To        []string     `json:"to"`
	Subject   string       `json:"subject"`
	Status    EmailStatus  `json:"status"`
	CreatedAt string       `json:"createdAt"`
	SentAt    string       `json:"sentAt,omitempty"`
	Events    []EmailEvent `json:"events,omitempty"`
}

// EmailInsightWarning is a potential deliverability warning surfaced for an
// email.
type EmailInsightWarning struct {
	Type     string `json:"type"`
	Message  string `json:"message"`
	Severity string `json:"severity"` // low | medium | high
}

// ListEmailsParams is the query set for GET /emails.
type ListEmailsParams struct {
	Page     *int
	PerPage  *int
	Status   EmailStatus
	DomainID *int
	DateFrom string
	DateTo   string
	To       string
	Tag      string
}

func (p *ListEmailsParams) values() url.Values {
	v := url.Values{}
	if p == nil {
		return v
	}
	if p.Page != nil {
		v.Set("page", strconv.Itoa(*p.Page))
	}
	if p.PerPage != nil {
		v.Set("per_page", strconv.Itoa(*p.PerPage))
	}
	if p.Status != "" {
		v.Set("status", string(p.Status))
	}
	if p.DomainID != nil {
		v.Set("domain_id", strconv.Itoa(*p.DomainID))
	}
	if p.DateFrom != "" {
		v.Set("date_from", p.DateFrom)
	}
	if p.DateTo != "" {
		v.Set("date_to", p.DateTo)
	}
	if p.To != "" {
		v.Set("to", p.To)
	}
	if p.Tag != "" {
		v.Set("tag", p.Tag)
	}
	return v
}

// EmailListResponse wraps a paginated email collection.
type EmailListResponse struct {
	Data []Email        `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

// EmailEventsResponse wraps the list returned by GET /emails/:id/events.
type EmailEventsResponse struct {
	Events []EmailEvent `json:"events"`
}

// EmailInsightsResponse wraps the list returned by GET /emails/:id/insights.
type EmailInsightsResponse struct {
	Warnings []EmailInsightWarning `json:"warnings"`
}

// Send dispatches a single transactional email.
func (r *EmailsResource) Send(ctx context.Context, input *SendEmailInput) (*IDResponse, error) {
	out := &IDResponse{}
	if err := r.client.post(ctx, "/emails", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Batch dispatches up to N emails in a single request.
func (r *EmailsResource) Batch(ctx context.Context, input *BatchSendInput) (*BatchSendResponse, error) {
	out := &BatchSendResponse{}
	if err := r.client.post(ctx, "/emails/batch", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get fetches a single email by its public id.
func (r *EmailsResource) Get(ctx context.Context, id string) (*Email, error) {
	out := &struct {
		Email Email `json:"email"`
	}{}
	if err := r.client.get(ctx, fmt.Sprintf("/emails/%s", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return &out.Email, nil
}

// List returns emails matching the supplied filters.
func (r *EmailsResource) List(ctx context.Context, params *ListEmailsParams) (*EmailListResponse, error) {
	out := &EmailListResponse{}
	if err := r.client.get(ctx, "/emails", params.values(), out); err != nil {
		return nil, err
	}
	return out, nil
}

// Reschedule updates the scheduled_at for a queued email.
func (r *EmailsResource) Reschedule(ctx context.Context, id string, scheduledAt string) (*SuccessResponse, error) {
	body := map[string]string{"scheduled_at": scheduledAt}
	out := &SuccessResponse{}
	if err := r.client.patch(ctx, fmt.Sprintf("/emails/%s", url.PathEscape(id)), body, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Cancel aborts a queued/scheduled email.
func (r *EmailsResource) Cancel(ctx context.Context, id string) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.post(ctx, fmt.Sprintf("/emails/%s/cancel", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetEvents returns the event history for an email.
func (r *EmailsResource) GetEvents(ctx context.Context, id string) (*EmailEventsResponse, error) {
	out := &EmailEventsResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/emails/%s/events", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetInsights returns deliverability warnings for an email.
func (r *EmailsResource) GetInsights(ctx context.Context, id string) (*EmailInsightsResponse, error) {
	out := &EmailInsightsResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/emails/%s/insights", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}
