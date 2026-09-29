package poststack

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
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
	ID       int             `json:"id"`
	PublicID string          `json:"publicId"`
	Name     *string         `json:"name"`
	Subject  string          `json:"subject"`
	Status   BroadcastStatus `json:"status"`
	// SegmentPublicID is the target segment ("seg_…").
	SegmentPublicID *string `json:"segmentPublicId"`
	// TopicPublicID is the subscription topic ("top_…") when topic-scoped.
	TopicPublicID *string `json:"topicPublicId"`
	// Deprecated: internal numeric id; use SegmentPublicID.
	SegmentID       *int   `json:"segmentId"`
	TotalRecipients int    `json:"totalRecipients"`
	DeliveredCount  int    `json:"deliveredCount"`
	OpenedCount     int    `json:"openedCount"`
	ClickedCount    int    `json:"clickedCount"`
	BouncedCount    int    `json:"bouncedCount"`
	CreatedAt       string `json:"createdAt"`
	SentAt          string `json:"sentAt,omitempty"`
	ScheduledAt     string `json:"scheduledAt,omitempty"`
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
	// TopicID is a subscription topic publicId ("top_…"): contacts who
	// opted out of it are skipped at send time.
	TopicID string `json:"topic_id,omitempty"`
	// ABTest splits a test sample across 2–5 subject/body variants and sends
	// the winner to the rest.
	ABTest *BroadcastABTestInput `json:"ab_test,omitempty"`
}

// BroadcastABTestVariantInput is one A/B variant.
type BroadcastABTestVariantInput struct {
	Name    string `json:"name"` // 1–10 chars, e.g. "A"
	Subject string `json:"subject"`
	HTML    string `json:"html,omitempty"`
	Text    string `json:"text,omitempty"`
	Weight  int    `json:"weight"` // 1–100
}

// BroadcastABTestInput configures an A/B test on a broadcast.
type BroadcastABTestInput struct {
	Variants []BroadcastABTestVariantInput `json:"variants"` // 2–5
	// TestSampleSize is the percentage of the audience in the test, 5–50
	// (server default 20).
	TestSampleSize *int `json:"test_sample_size,omitempty"`
	// TestDurationMinutes is how long to collect opens before picking the
	// winner, 30–1440 (server default 120).
	TestDurationMinutes *int `json:"test_duration_minutes,omitempty"`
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
	// TopicID is a subscription topic publicId ("top_…").
	TopicID string                `json:"topic_id,omitempty"`
	ABTest  *BroadcastABTestInput `json:"ab_test,omitempty"`
	// ClearTopic detaches the topic (sends topic_id: null).
	ClearTopic bool `json:"-"`
}

// MarshalJSON sends topic_id: null when ClearTopic is set.
func (in UpdateBroadcastInput) MarshalJSON() ([]byte, error) {
	type plain UpdateBroadcastInput
	return marshalWithNulls(plain(in), map[string]bool{"topic_id": in.ClearTopic})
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

// BroadcastVariantStat is one A/B variant's performance.
type BroadcastVariantStat struct {
	ID             int     `json:"id"`
	Name           string  `json:"name"`
	Subject        string  `json:"subject"`
	Weight         int     `json:"weight"`
	RecipientCount int     `json:"recipientCount"`
	DeliveredCount int     `json:"deliveredCount"`
	OpenedCount    int     `json:"openedCount"`
	ClickedCount   int     `json:"clickedCount"`
	BouncedCount   int     `json:"bouncedCount"`
	OpenRate       float64 `json:"openRate"`  // 0–1
	ClickRate      float64 `json:"clickRate"` // 0–1
}

// BroadcastVariantStats is the result of GetVariantStats. WinnerVariantID is
// nil until a winner has been picked.
type BroadcastVariantStats struct {
	Variants        []BroadcastVariantStat `json:"variants"`
	WinnerVariantID *int                   `json:"winnerVariantId"`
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

// ListBroadcastsParams is the query set for GET /broadcasts.
type ListBroadcastsParams struct {
	Page    *int
	PerPage *int
	// Search matches a substring of the subject (case-insensitive).
	Search string
	Status BroadcastStatus
}

func (p *ListBroadcastsParams) values() url.Values {
	if p == nil {
		return url.Values{}
	}
	v := listParamsValues(&ListParams{Page: p.Page, PerPage: p.PerPage})
	if p.Search != "" {
		v.Set("search", p.Search)
	}
	if p.Status != "" {
		v.Set("status", string(p.Status))
	}
	return v
}

// List returns broadcasts, newest first. params may be nil.
func (r *BroadcastsResource) List(ctx context.Context, params *ListBroadcastsParams) (*BroadcastListResponse, error) {
	out := &BroadcastListResponse{}
	if err := r.client.get(ctx, "/broadcasts", params.values(), out); err != nil {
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

// EndAbTest ends a running A/B test now: the leading variant is picked as
// the winner and sent to the rest of the audience.
func (r *BroadcastsResource) EndAbTest(ctx context.Context, id string) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.post(ctx, fmt.Sprintf("/broadcasts/%s/end-ab-test", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// BroadcastPerformanceMetric is the sort key of Broadcasts.ListPerformance.
type BroadcastPerformanceMetric string

const (
	BroadcastMetricOpenRate  BroadcastPerformanceMetric = "open_rate"
	BroadcastMetricClickRate BroadcastPerformanceMetric = "click_rate"
	BroadcastMetricDelivered BroadcastPerformanceMetric = "delivered"
)

// BroadcastPerformanceRow is the headline numbers of one broadcast. Rates
// are 0–1 of TotalRecipients.
type BroadcastPerformanceRow struct {
	ID              string  `json:"id"` // publicId
	Subject         string  `json:"subject"`
	Status          string  `json:"status"`
	SentAt          *string `json:"sent_at"`
	TotalRecipients int     `json:"total_recipients"`
	Delivered       int     `json:"delivered"`
	Opened          int     `json:"opened"`
	Clicked         int     `json:"clicked"`
	Bounced         int     `json:"bounced"`
	OpenRate        float64 `json:"open_rate"`
	ClickRate       float64 `json:"click_rate"`
}

// ListBroadcastPerformanceParams is the query set for GET
// /broadcasts/performance.
type ListBroadcastPerformanceParams struct {
	// Since keeps only broadcasts created at or after this ISO 8601 time.
	Since string
	// Metric is the sort key; the server default is click_rate.
	Metric BroadcastPerformanceMetric
	// Limit defaults to 20 on the server, max 100.
	Limit *int
}

// BroadcastPerformanceLeaderboard is the result of ListPerformance: sent and
// sending broadcasts ranked by Metric, best first.
type BroadcastPerformanceLeaderboard struct {
	Metric     BroadcastPerformanceMetric `json:"metric"`
	Since      *string                    `json:"since"`
	Broadcasts []BroadcastPerformanceRow  `json:"broadcasts"`
}

// BroadcastPerformanceSummary is one broadcast's numbers in Performance.
type BroadcastPerformanceSummary struct {
	BroadcastPerformanceRow
	// InProgress counts messages still being retried against the recipient's
	// server, so Delivered + Bounced < TotalRecipients is not lost mail.
	InProgress int `json:"in_progress"`
}

// BroadcastPerformance is the result of Broadcasts.Performance. Variants is
// nil unless the broadcast is an A/B test.
type BroadcastPerformance struct {
	Broadcast BroadcastPerformanceSummary `json:"broadcast"`
	Variants  *BroadcastVariantStats      `json:"variants"`
}

// BroadcastNonResponder is a contact who received a broadcast (the message
// was delivered) but did not open, or did not click, it. ID is the contact's
// internal numeric id.
type BroadcastNonResponder struct {
	ID        int     `json:"id"`
	Email     string  `json:"email"`
	FirstName *string `json:"first_name"`
	LastName  *string `json:"last_name"`
}

// BroadcastNonResponders is the result of NonOpeners and NonClickers.
type BroadcastNonResponders struct {
	Broadcast struct {
		ID      string `json:"id"` // publicId
		Subject string `json:"subject"`
	} `json:"broadcast"`
	Count    int                     `json:"count"`
	Contacts []BroadcastNonResponder `json:"contacts"`
}

// NonRespondersParams limits NonOpeners/NonClickers. Limit defaults to 500
// on the server, max 5000.
type NonRespondersParams struct {
	Limit *int
}

func (p *NonRespondersParams) values() url.Values {
	v := url.Values{}
	if p != nil && p.Limit != nil {
		v.Set("limit", strconv.Itoa(*p.Limit))
	}
	return v
}

// ListPerformance ranks the team's sent broadcasts by a metric. params may
// be nil.
func (r *BroadcastsResource) ListPerformance(ctx context.Context, params *ListBroadcastPerformanceParams) (*BroadcastPerformanceLeaderboard, error) {
	q := url.Values{}
	if params != nil {
		if params.Since != "" {
			q.Set("since", params.Since)
		}
		if params.Metric != "" {
			q.Set("metric", string(params.Metric))
		}
		if params.Limit != nil {
			q.Set("limit", strconv.Itoa(*params.Limit))
		}
	}
	out := &BroadcastPerformanceLeaderboard{}
	if err := r.client.get(ctx, "/broadcasts/performance", q, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Performance returns one broadcast's headline numbers, plus A/B variant
// stats when it is an A/B test.
func (r *BroadcastsResource) Performance(ctx context.Context, id string) (*BroadcastPerformance, error) {
	out := &BroadcastPerformance{}
	if err := r.client.get(ctx, fmt.Sprintf("/broadcasts/%s/performance", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// NonOpeners returns the recipients whose message was delivered but never
// opened. params may be nil.
func (r *BroadcastsResource) NonOpeners(ctx context.Context, id string, params *NonRespondersParams) (*BroadcastNonResponders, error) {
	out := &BroadcastNonResponders{}
	if err := r.client.get(ctx, fmt.Sprintf("/broadcasts/%s/non-openers", url.PathEscape(id)), params.values(), out); err != nil {
		return nil, err
	}
	return out, nil
}

// NonClickers returns the recipients whose message was delivered but who
// clicked no tracked link. params may be nil.
func (r *BroadcastsResource) NonClickers(ctx context.Context, id string, params *NonRespondersParams) (*BroadcastNonResponders, error) {
	out := &BroadcastNonResponders{}
	if err := r.client.get(ctx, fmt.Sprintf("/broadcasts/%s/non-clickers", url.PathEscape(id)), params.values(), out); err != nil {
		return nil, err
	}
	return out, nil
}
