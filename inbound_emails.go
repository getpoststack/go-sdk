package poststack

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// InboundEmailsResource exposes /inbound endpoints.
//
// Inbound email IDs are numeric (e.g. 7), not prefixed strings, and the
// underlying endpoint is /inbound.
type InboundEmailsResource struct {
	client *Client
}

// InboundSpamVerdict is the rspamd-derived classification of an inbound message.
type InboundSpamVerdict string

// InboundEmail is a message received on one of your verified domains.
type InboundEmail struct {
	ID          int     `json:"id"`
	DomainID    *int    `json:"domainId"`
	FromAddress string  `json:"fromAddress"`
	FromName    *string `json:"fromName"`
	ToAddress   string  `json:"toAddress"`
	// ToAddresses is everyone on the message's To header; nil on messages
	// received before the field existed.
	ToAddresses []InboundAddress `json:"toAddresses"`
	// CcAddresses is everyone on the message's Cc header; nil when there was none.
	CcAddresses []InboundAddress  `json:"ccAddresses"`
	MessageID   *string           `json:"messageId"`
	Subject     *string           `json:"subject"`
	HTMLBody    *string           `json:"htmlBody"`
	TextBody    *string           `json:"textBody"`
	Headers     map[string]string `json:"headers"`
	CreatedAt   string            `json:"createdAt"`
	// ReadAt is when it was marked read; nil while unread.
	ReadAt      *string            `json:"readAt"`
	MailboxHash *string            `json:"mailboxHash"`
	SpamScore   *float64           `json:"spamScore"`
	SpamVerdict InboundSpamVerdict `json:"spamVerdict"`
	// StrippedReply is the reply text with quoted history removed; nil when empty.
	StrippedReply *string `json:"strippedReply"`
}

// InboundAddress is one parsed address from an inbound message header.
type InboundAddress struct {
	Address string  `json:"address"`
	Name    *string `json:"name"`
}

// InboundAttachment is attachment metadata for an inbound email.
type InboundAttachment struct {
	ID          int    `json:"id"`
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
	Size        int    `json:"size"`
	CreatedAt   string `json:"createdAt"`
}

// ReplyInboundInput is the payload for POST /inbound/:id/reply.
type ReplyInboundInput struct {
	From string   `json:"from"`
	HTML string   `json:"html,omitempty"`
	Text string   `json:"text,omitempty"`
	CC   []string `json:"cc,omitempty"`
	BCC  []string `json:"bcc,omitempty"`
}

// ForwardInboundInput is the payload for POST /inbound/:id/forward.
type ForwardInboundInput struct {
	From string   `json:"from"`
	To   []string `json:"to"`
	// CC and BCC are optional (up to 50 each). Suppressed addresses are
	// dropped, as for To.
	CC      []string `json:"cc,omitempty"`
	BCC     []string `json:"bcc,omitempty"`
	Message string   `json:"message,omitempty"`
}

// DraftReplyInput is the optional payload for POST /inbound/:id/draft-reply.
type DraftReplyInput struct {
	Tone string `json:"tone,omitempty"` // "formal" | "friendly" | "casual"
}

// InboundEmailResponse wraps a single inbound email ({ "inboundEmail": {...} }).
type InboundEmailResponse struct {
	InboundEmail InboundEmail `json:"inboundEmail"`
}

// InboundEmailListResponse wraps a paginated inbound-email collection.
type InboundEmailListResponse struct {
	Data []InboundEmail `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

// InboundAttachmentsResponse wraps an attachment-metadata list.
type InboundAttachmentsResponse struct {
	Attachments []InboundAttachment `json:"attachments"`
}

// ListInboundParams filters the inbound list; Domain restricts to one verified
// domain by name.
type ListInboundParams struct {
	Page    int
	PerPage int
	Domain  string
	// Read and Replied narrow the list when set: false lists only unread, or
	// only unanswered, mail.
	Read    *bool
	Replied *bool
}

// List returns inbound emails for the current team, most recent first.
func (r *InboundEmailsResource) List(ctx context.Context, params *ListInboundParams) (*InboundEmailListResponse, error) {
	q := url.Values{}
	if params != nil {
		if params.Page > 0 {
			q.Set("page", strconv.Itoa(params.Page))
		}
		if params.PerPage > 0 {
			q.Set("per_page", strconv.Itoa(params.PerPage))
		}
		if params.Domain != "" {
			q.Set("domain", params.Domain)
		}
		if params.Read != nil {
			q.Set("read", strconv.FormatBool(*params.Read))
		}
		if params.Replied != nil {
			q.Set("replied", strconv.FormatBool(*params.Replied))
		}
	}
	out := &InboundEmailListResponse{}
	if err := r.client.get(ctx, "/inbound", q, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get fetches a single inbound email.
func (r *InboundEmailsResource) Get(ctx context.Context, id int) (*InboundEmailResponse, error) {
	out := &InboundEmailResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/inbound/%d", id), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// SetRead marks an inbound email read or unread. Fetching it does not.
func (r *InboundEmailsResource) SetRead(ctx context.Context, id int, read bool) error {
	return r.client.patch(ctx, fmt.Sprintf("/inbound/%d", id), map[string]bool{"read": read}, nil)
}

// Delete removes an inbound email and its attachments. A mailbox copy stays.
func (r *InboundEmailsResource) Delete(ctx context.Context, id int) error {
	return r.client.delete(ctx, fmt.Sprintf("/inbound/%d", id), nil)
}

// ListAttachments returns attachment metadata for an inbound email.
func (r *InboundEmailsResource) ListAttachments(ctx context.Context, id int) (*InboundAttachmentsResponse, error) {
	out := &InboundAttachmentsResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/inbound/%d/attachments", id), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// DownloadAttachment returns a single attachment's raw bytes.
func (r *InboundEmailsResource) DownloadAttachment(ctx context.Context, id, attachmentID int) ([]byte, error) {
	var out []byte
	if err := r.client.get(ctx, fmt.Sprintf("/inbound/%d/attachments/%d", id, attachmentID), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// DraftReply builds a reply-draft skeleton for an inbound email. input may be nil.
func (r *InboundEmailsResource) DraftReply(ctx context.Context, id int, input *DraftReplyInput) (map[string]any, error) {
	out := map[string]any{}
	if err := r.client.post(ctx, fmt.Sprintf("/inbound/%d/draft-reply", id), input, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Reply sends a threaded reply to an inbound email.
func (r *InboundEmailsResource) Reply(ctx context.Context, id int, input *ReplyInboundInput) (*IDResponse, error) {
	out := &IDResponse{}
	if err := r.client.post(ctx, fmt.Sprintf("/inbound/%d/reply", id), input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Forward forwards an inbound email (with attachments) to new recipients.
func (r *InboundEmailsResource) Forward(ctx context.Context, id int, input *ForwardInboundInput) (*IDResponse, error) {
	out := &IDResponse{}
	if err := r.client.post(ctx, fmt.Sprintf("/inbound/%d/forward", id), input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// InboundRecipient is an address mail was received on.
type InboundRecipient struct {
	Address string `json:"address"`
	Count   int    `json:"count"`
}

// ListRecipients returns every address mail was received on.
func (r *InboundEmailsResource) ListRecipients(ctx context.Context) ([]InboundRecipient, error) {
	var out struct {
		Recipients []InboundRecipient `json:"recipients"`
	}
	if err := r.client.get(ctx, "/inbound/recipients", nil, &out); err != nil {
		return nil, err
	}
	return out.Recipients, nil
}
