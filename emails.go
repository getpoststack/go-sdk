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
	EmailStatusQueued  EmailStatus = "queued"
	EmailStatusSending EmailStatus = "sending"
	// EmailStatusDeferred: accepted by our MTA, temporarily refused by the
	// recipient's server (4xx); delivery is still being retried.
	EmailStatusDeferred   EmailStatus = "deferred"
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
	EmailEventDeferred     EmailEventType = "deferred"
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
	// ContentID makes the attachment an inline image: reference it from the
	// HTML as <img src="cid:ContentID">. No angle brackets.
	ContentID string `json:"content_id,omitempty"`
}

// SendEmailTracking lets callers override per-send the domain-level
// open/click tracking defaults.
type SendEmailTracking struct {
	Opens  *bool `json:"opens,omitempty"`
	Clicks *bool `json:"clicks,omitempty"`
}

// SendEmailInput is the payload for POST /emails.
type SendEmailInput struct {
	From           string            `json:"from"`
	To             []string          `json:"to"`
	Cc             []string          `json:"cc,omitempty"`
	Bcc            []string          `json:"bcc,omitempty"`
	ReplyTo        string            `json:"reply_to,omitempty"`
	Subject        string            `json:"subject,omitempty"`
	Html           string            `json:"html,omitempty"`
	Text           string            `json:"text,omitempty"`
	Headers        map[string]string `json:"headers,omitempty"`
	Tags           []string          `json:"tags,omitempty"`
	Attachments    []Attachment      `json:"attachments,omitempty"`
	IdempotencyKey string            `json:"idempotency_key,omitempty"`
	ScheduledAt    string            `json:"scheduled_at,omitempty"`
	TemplateID     string            `json:"template_id,omitempty"`
	Variables      map[string]string `json:"variables,omitempty"`
	// Append a one-click List-Unsubscribe header.
	Unsubscribe *bool `json:"unsubscribe,omitempty"`
	// Signature controls whether the sending mailbox's stored signature is
	// appended: "auto" (the default when empty) appends it when From resolves
	// to a mailbox on the account that has one, and changes nothing otherwise;
	// "none" suppresses it. Place it yourself with a {{signature}} tag in the
	// body or template and it is substituted there instead of appended.
	Signature string `json:"signature,omitempty"` // "auto" | "none"
	// Per-send override of the domain-level open/click tracking defaults.
	Tracking *SendEmailTracking `json:"tracking,omitempty"`
	// Deprecated: accepted but ignored. An IdempotencyKey is honoured for as
	// long as the original email survives the team's log retention (14–90
	// days, or indefinitely), not for a fixed window.
	IdempotencyWindowHours *int `json:"idempotency_window_hours,omitempty"`
}

// BatchSendInput is the payload for POST /emails/batch.
type BatchSendInput struct {
	Emails []SendEmailInput `json:"emails"`
}

// SendEmailResponse is the result of Emails.Send.
type SendEmailResponse struct {
	ID string `json:"id"`
	// Replayed is true when the request's idempotency key matched an earlier
	// send. Nothing was sent this time; ID is the original email's.
	Replayed bool `json:"replayed,omitempty"`
	// TestMode is true when the request was authenticated by a test-mode
	// (sk_test_) key: the email was recorded but never handed to an MTA.
	TestMode bool `json:"test_mode,omitempty"`
}

// BatchSendResult is one element of a batch send, in request order. Exactly
// one of ID and Error is set.
type BatchSendResult struct {
	ID    string `json:"id,omitempty"`
	Error string `json:"error,omitempty"`
	// Code is the machine-readable reason an element was refused, when the
	// API gives one (e.g. "daily_limit_exceeded").
	Code string `json:"code,omitempty"`
	// Replayed has the same meaning as SendEmailResponse.Replayed.
	Replayed bool `json:"replayed,omitempty"`
}

// BatchSendResponse wraps the batch send result.
type BatchSendResponse struct {
	Data []BatchSendResult `json:"data"`
}

// EmailEvent is a single entry in an email's event history.
type EmailEvent struct {
	ID           int            `json:"id"`
	EmailID      int            `json:"emailId"`
	EventType    EmailEventType `json:"eventType"`
	Metadata     map[string]any `json:"metadata"`
	GeoCountry   *string        `json:"geoCountry"`
	GeoRegion    *string        `json:"geoRegion"`
	GeoCity      *string        `json:"geoCity"`
	UAClientName *string        `json:"uaClientName"`
	UAClientType *string        `json:"uaClientType"`
	UAOS         *string        `json:"uaOs"`
	UADeviceType *string        `json:"uaDeviceType"`
	IsPrefetch   bool           `json:"isPrefetch"`
	CreatedAt    string         `json:"createdAt"`
}

// EmailAttachmentInfo is attachment metadata on a stored email; the content
// itself is never returned.
type EmailAttachmentInfo struct {
	Filename    string  `json:"filename"`
	ContentType *string `json:"content_type"`
	Size        int     `json:"size"`
}

// Email is a sent-email record returned by the API.
//
// ID is the numeric internal id. Every email method takes the PublicID
// (`em_…`); passing the numeric ID returns 404.
type Email struct {
	ID                 int                   `json:"id"`
	PublicID           string                `json:"publicId"`
	FromAddress        string                `json:"fromAddress"`
	FromName           *string               `json:"fromName"`
	ToAddresses        []string              `json:"toAddresses"`
	CcAddresses        []string              `json:"ccAddresses"`
	BccAddresses       []string              `json:"bccAddresses"`
	ReplyTo            []string              `json:"replyTo"`
	Subject            string                `json:"subject"`
	HTMLBody           *string               `json:"htmlBody,omitempty"`
	TextBody           *string               `json:"textBody,omitempty"`
	Headers            map[string]string     `json:"headers"`
	Tags               []string              `json:"tags"`
	Attachments        []EmailAttachmentInfo `json:"attachments,omitempty"`
	Status             EmailStatus           `json:"status"`
	TestMode           bool                  `json:"testMode"`
	RecipientProvider  *string               `json:"recipientProvider"`
	UnsubscribeEnabled bool                  `json:"unsubscribeEnabled"`
	SpamScore          *string               `json:"spamScore"`
	// SpamWarnings are the spam-check rules that scored at send time.
	SpamWarnings []SpamSymbol `json:"spamWarnings"`
	// Events is set by Emails.Get only.
	Events      []EmailEvent `json:"events,omitempty"`
	ScheduledAt *string      `json:"scheduledAt"`
	SentAt      *string      `json:"sentAt"`
	CreatedAt   string       `json:"createdAt"`
}

// EmailInsightWarning is a potential deliverability problem found in an
// email's content or sending setup.
type EmailInsightWarning struct {
	// Code is stable, e.g. missing_text_body, html_too_large,
	// noreply_sender, link_domain_mismatch, missing_dmarc.
	Code     string `json:"code"`
	Message  string `json:"message"`
	Severity string `json:"severity"` // warning | info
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
	// From and Subject filter by sender address and subject text.
	From    string
	Subject string
	// Provider (e.g. gmail), Country (ISO code) and Device filter on the
	// recipient's mailbox provider and on where/how the email was opened.
	Provider string
	Country  string
	Device   string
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
	for k, val := range map[string]string{
		"from": p.From, "subject": p.Subject, "provider": p.Provider,
		"country": p.Country, "device": p.Device,
	} {
		if val != "" {
			v.Set(k, val)
		}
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
//
// Reusing an IdempotencyKey with the same input returns the original email
// with Replayed set. Reusing it with different input fails with a 422
// *Error, since that would otherwise report a send that never happened.
func (r *EmailsResource) Send(ctx context.Context, input *SendEmailInput) (*SendEmailResponse, error) {
	out := &SendEmailResponse{}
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

// RefusedEmail is a send that got an error instead of an email id.
type RefusedEmail struct {
	ID int `json:"id"`
	// Source is "api" or "smtp".
	Source string `json:"source"`
	// APIKeyID is nil for a mailbox login or a deleted key.
	APIKeyID    *int     `json:"apiKeyId"`
	DomainID    *int     `json:"domainId"`
	FromAddress string   `json:"fromAddress"`
	ToAddresses []string `json:"toAddresses"`
	Subject     string   `json:"subject"`
	// Status is the HTTP status of the refusal.
	Status   int     `json:"status"`
	Code     *string `json:"code"`
	Error    string  `json:"error"`
	TestMode bool    `json:"testMode"`
	// Count is how many times it was refused that day.
	Count     int    `json:"count"`
	CreatedAt string `json:"createdAt"`
	LastAt    string `json:"lastAt"`
}

// RefusedEmailListResponse is a page of refused sends.
type RefusedEmailListResponse struct {
	Data []RefusedEmail `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

// ListRefused pages through sends that got an error instead of an email id,
// over the API or SMTP. Kept 30 days. Zero page or perPage uses the default.
func (r *EmailsResource) ListRefused(ctx context.Context, page, perPage int) (*RefusedEmailListResponse, error) {
	v := url.Values{}
	if page > 0 {
		v.Set("page", strconv.Itoa(page))
	}
	if perPage > 0 {
		v.Set("per_page", strconv.Itoa(perPage))
	}
	out := &RefusedEmailListResponse{}
	if err := r.client.get(ctx, "/emails/refused", v, out); err != nil {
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

// SpamSymbol is one rspamd rule that added to a spam score. Only rules with a
// positive score are returned, highest first.
type SpamSymbol struct {
	Name        string  `json:"name"`
	Score       float64 `json:"score"`
	Description string  `json:"description,omitempty"`
}

// SpamCheckResult is the rspamd verdict for a message.
type SpamCheckResult struct {
	Score float64 `json:"score"`
	// Action is rspamd's verdict: no_action | greylist | add_header |
	// rewrite_subject | soft_reject | reject.
	Action  string       `json:"action"`
	Symbols []SpamSymbol `json:"symbols"`
	// Skipped is true when the spam checker was unreachable and a clean
	// default was returned instead of a real verdict.
	Skipped bool `json:"skipped"`
}

// SpamPreviewInput is the payload for POST /emails/spam-preview.
type SpamPreviewInput struct {
	From    string   `json:"from"`
	To      []string `json:"to"` // 1–5 addresses
	Subject string   `json:"subject"`
	Html    string   `json:"html,omitempty"`
	Text    string   `json:"text,omitempty"`
}

// PreviewEmailInput is the payload for POST /emails/preview. Either a Subject
// plus Html/Text, or a TemplateID (with Variables) that supplies them.
type PreviewEmailInput struct {
	From       string            `json:"from"`
	To         []string          `json:"to"` // 1–5 addresses
	Subject    string            `json:"subject,omitempty"`
	Html       string            `json:"html,omitempty"`
	Text       string            `json:"text,omitempty"`
	TemplateID string            `json:"template_id,omitempty"`
	Variables  map[string]string `json:"variables,omitempty"`
}

// EmailPreviewSize is the rendered body size in bytes.
type EmailPreviewSize struct {
	HTMLBytes int `json:"html_bytes"`
	TextBytes int `json:"text_bytes"`
}

// EmailPreview is the result of Emails.Preview: the rendered message, its
// size, the spam verdict and deliverability warnings. Nothing is sent or
// stored.
type EmailPreview struct {
	RenderedSubject string                `json:"rendered_subject"`
	RenderedHTML    *string               `json:"rendered_html"`
	RenderedText    *string               `json:"rendered_text"`
	Size            EmailPreviewSize      `json:"size"`
	Spam            SpamCheckResult       `json:"spam"`
	Warnings        []EmailInsightWarning `json:"warnings"`
}

// Preview renders an email (or a template with variables), measures it, runs
// the spam check and returns deliverability warnings, without sending
// anything.
func (r *EmailsResource) Preview(ctx context.Context, input *PreviewEmailInput) (*EmailPreview, error) {
	out := &EmailPreview{}
	if err := r.client.post(ctx, "/emails/preview", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// SpamPreview runs the spam check on a message without sending it.
func (r *EmailsResource) SpamPreview(ctx context.Context, input *SpamPreviewInput) (*SpamCheckResult, error) {
	out := &SpamCheckResult{}
	if err := r.client.post(ctx, "/emails/spam-preview", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetConversation returns the conversation (thread) a sent email belongs to.
func (r *EmailsResource) GetConversation(ctx context.Context, id string) (map[string]any, error) {
	var out struct {
		Conversation map[string]any `json:"conversation"`
	}
	if err := r.client.get(ctx, fmt.Sprintf("/emails/%s/conversation", url.PathEscape(id)), nil, &out); err != nil {
		return nil, err
	}
	return out.Conversation, nil
}

// DownloadAttachment returns the bytes of attachment index (0-based) of a
// sent email.
func (r *EmailsResource) DownloadAttachment(ctx context.Context, id string, index int) ([]byte, error) {
	var out []byte
	if err := r.client.get(ctx, fmt.Sprintf("/emails/%s/attachments/%d", url.PathEscape(id), index), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}
