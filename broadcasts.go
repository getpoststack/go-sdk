package poststack

import (
	"context"
	"fmt"
	"net/url"
)

// BroadcastsResource exposes /broadcasts endpoints.
type BroadcastsResource struct {
	client *Client
}

// BroadcastStatus is the lifecycle state of a broadcast.
type BroadcastStatus string

const (
	BroadcastDraft     BroadcastStatus = "draft"
	BroadcastQueued    BroadcastStatus = "queued"
	BroadcastSending   BroadcastStatus = "sending"
	BroadcastSent      BroadcastStatus = "sent"
	BroadcastCancelled BroadcastStatus = "cancelled"
)

// Broadcast is a one-off email blast to a segment.
type Broadcast struct {
	ID              int             `json:"id"`
	PublicID        string          `json:"publicId"`
	Subject         string          `json:"subject"`
	Status          BroadcastStatus `json:"status"`
	TotalRecipients int             `json:"totalRecipients"`
	DeliveredCount  int             `json:"deliveredCount"`
	OpenedCount     int             `json:"openedCount"`
	ClickedCount    int             `json:"clickedCount"`
	BouncedCount    int             `json:"bouncedCount"`
	CreatedAt       string          `json:"createdAt"`
	SentAt          string          `json:"sentAt,omitempty"`
	ScheduledAt     string          `json:"scheduledAt,omitempty"`
}

// CreateBroadcastInput is the payload for POST /broadcasts.
type CreateBroadcastInput struct {
	SegmentID   string `json:"segment_id"`
	From        string `json:"from"`
	Subject     string `json:"subject"`
	HTML        string `json:"html,omitempty"`
	Text        string `json:"text,omitempty"`
	ReplyTo     string `json:"reply_to,omitempty"`
	Name        string `json:"name,omitempty"`
	ScheduledAt string `json:"scheduled_at,omitempty"`
	TopicID     *int   `json:"topic_id,omitempty"`
}

// UpdateBroadcastInput is the payload for PATCH /broadcasts/:id.
type UpdateBroadcastInput struct {
	SegmentID   string `json:"segment_id,omitempty"`
	From        string `json:"from,omitempty"`
	Subject     string `json:"subject,omitempty"`
	HTML        string `json:"html,omitempty"`
	Text        string `json:"text,omitempty"`
	ReplyTo     string `json:"reply_to,omitempty"`
	Name        string `json:"name,omitempty"`
	ScheduledAt string `json:"scheduled_at,omitempty"`
	TopicID     *int   `json:"topic_id,omitempty"`
}

// TestBroadcastInput is the payload for POST /broadcasts/:id/test.
type TestBroadcastInput struct {
	Email string `json:"email"`
}

// BroadcastVariant is a single A/B-test branch on a broadcast.
type BroadcastVariant struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	Subject        string `json:"subject"`
	Weight         int    `json:"weight"`
	DeliveredCount int    `json:"deliveredCount"`
	OpenedCount    int    `json:"openedCount"`
	ClickedCount   int    `json:"clickedCount"`
}

// BroadcastVariantWinner identifies the winning variant of an A/B test.
type BroadcastVariantWinner struct {
	VariantID int    `json:"variantId"`
	Metric    string `json:"metric"`
}

// BroadcastVariantStats wraps variant performance and winner.
type BroadcastVariantStats struct {
	Variants []BroadcastVariant      `json:"variants"`
	Winner   *BroadcastVariantWinner `json:"winner,omitempty"`
}

// BroadcastVariantsResponse wraps GET /broadcasts/:id/variants.
type BroadcastVariantsResponse struct {
	Variants []BroadcastVariant `json:"variants"`
}

// BroadcastResponse wraps the single-broadcast result shape used by the API.
type BroadcastResponse struct {
	Broadcast Broadcast `json:"broadcast"`
}

// BroadcastListResponse wraps a paginated broadcast collection.
type BroadcastListResponse struct {
	Data []Broadcast    `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

// Create drafts a new broadcast.
func (r *BroadcastsResource) Create(ctx context.Context, input *CreateBroadcastInput) (*BroadcastResponse, error) {
	out := &BroadcastResponse{}
	if err := r.client.post(ctx, "/broadcasts", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// List returns all broadcasts.
func (r *BroadcastsResource) List(ctx context.Context, params *ListParams) (*BroadcastListResponse, error) {
	out := &BroadcastListResponse{}
	if err := r.client.get(ctx, "/broadcasts", listParamsValues(params), out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get fetches a single broadcast.
func (r *BroadcastsResource) Get(ctx context.Context, id string) (*BroadcastResponse, error) {
	out := &BroadcastResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/broadcasts/%s", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Update modifies a draft broadcast.
func (r *BroadcastsResource) Update(ctx context.Context, id string, input *UpdateBroadcastInput) (*BroadcastResponse, error) {
	out := &BroadcastResponse{}
	if err := r.client.patch(ctx, fmt.Sprintf("/broadcasts/%s", url.PathEscape(id)), input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Send transmits the broadcast immediately.
func (r *BroadcastsResource) Send(ctx context.Context, id string) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.post(ctx, fmt.Sprintf("/broadcasts/%s/send", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Cancel stops a queued or sending broadcast.
func (r *BroadcastsResource) Cancel(ctx context.Context, id string) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.post(ctx, fmt.Sprintf("/broadcasts/%s/cancel", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// ResendBroadcastInput is the payload for POST /broadcasts/:id/resend. Both
// fields are optional; target defaults to "non_openers" server-side.
type ResendBroadcastInput struct {
	Target  string `json:"target,omitempty"` // "non_openers" | "non_clickers"
	Subject string `json:"subject,omitempty"`
}

// BroadcastResendResult is the response from Broadcasts.Resend.
type BroadcastResendResult struct {
	Broadcast struct {
		ID      string `json:"id"`
		Subject string `json:"subject"`
		Status  string `json:"status"`
	} `json:"broadcast"`
	Segment struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"segment"`
	RecipientCount int `json:"recipientCount"`
}

// Resend re-sends a broadcast to non-openers/non-clickers. input may be nil to
// use server defaults (target = "non_openers", original subject).
func (r *BroadcastsResource) Resend(ctx context.Context, id string, input *ResendBroadcastInput) (*BroadcastResendResult, error) {
	out := &BroadcastResendResult{}
	if err := r.client.post(ctx, fmt.Sprintf("/broadcasts/%s/resend", url.PathEscape(id)), input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// SendTest delivers a single test send of the broadcast.
func (r *BroadcastsResource) SendTest(ctx context.Context, id string, input *TestBroadcastInput) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.post(ctx, fmt.Sprintf("/broadcasts/%s/test", url.PathEscape(id)), input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetVariants lists the A/B-test variants configured on the broadcast.
func (r *BroadcastsResource) GetVariants(ctx context.Context, id string) (*BroadcastVariantsResponse, error) {
	out := &BroadcastVariantsResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/broadcasts/%s/variants", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetVariantStats returns variant performance metrics.
func (r *BroadcastsResource) GetVariantStats(ctx context.Context, id string) (*BroadcastVariantStats, error) {
	out := &BroadcastVariantStats{}
	if err := r.client.get(ctx, fmt.Sprintf("/broadcasts/%s/variant-stats", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}
