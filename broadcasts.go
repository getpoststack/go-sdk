package poststack

import (
	"context"
	"encoding/json"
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
	// SegmentPublicIDs are the include segments (the audience is their
	// union); ExcludeSegmentPublicIDs are left out. Create/Get/Update/Duplicate.
	SegmentPublicIDs        []string `json:"segmentPublicIds,omitempty"`
	ExcludeSegmentPublicIDs []string `json:"excludeSegmentPublicIds,omitempty"`
	// Preheader is the hidden inbox preview text.
	Preheader *string `json:"preheader,omitempty"`
	// TemplatePublicID is the linked template ("tpl_…"); TemplateVersion is
	// the version in the HTML, final once TemplateSnapshotAt is set.
	TemplatePublicID   *string `json:"templatePublicId,omitempty"`
	TemplateVersion    *int    `json:"templateVersion,omitempty"`
	TemplateSnapshotAt *string `json:"templateSnapshotAt,omitempty"`
	// Deprecated: internal numeric id; use SegmentPublicID.
	SegmentID       *int `json:"segmentId"`
	TotalRecipients int  `json:"totalRecipients"`
	DeliveredCount  int  `json:"deliveredCount"`
	OpenedCount     int  `json:"openedCount"`
	ClickedCount    int  `json:"clickedCount"`
	BouncedCount    int  `json:"bouncedCount"`
	// UnsubscribedCount and ComplainedCount are unique messages the recipient
	// unsubscribed from / reported as spam.
	UnsubscribedCount int `json:"unsubscribedCount"`
	ComplainedCount   int `json:"complainedCount"`
	// MachineOpenedCount (Get only) counts messages opened only by a privacy
	// proxy or scanner, never by a person. Not part of OpenedCount.
	MachineOpenedCount int `json:"machineOpenedCount,omitempty"`
	// ABWinnerMetric is what the automatic A/B pick compares ("opens" =
	// human opens only, or "clicks"); WinnerPickedBy is "auto" or "manual".
	ABWinnerMetric string  `json:"abWinnerMetric,omitempty"`
	WinnerPickedBy *string `json:"winnerPickedBy,omitempty"`
	// TrackOpens / TrackClicks override the sending domain (nil = its setting).
	TrackOpens  *bool         `json:"trackOpens,omitempty"`
	TrackClicks *bool         `json:"trackClicks,omitempty"`
	UTM         *BroadcastUTM `json:"utm,omitempty"`
	CreatedAt   string        `json:"createdAt"`
	SentAt      string        `json:"sentAt,omitempty"`
	ScheduledAt string        `json:"scheduledAt,omitempty"`
}

// CreateBroadcastInput is the payload for POST /broadcasts.
type CreateBroadcastInput struct {
	// SegmentID is one include segment; SegmentIDs several (their union).
	// Give one of them. ExcludeSegmentIDs are left out.
	SegmentID         string   `json:"segment_id,omitempty"`
	SegmentIDs        []string `json:"segment_ids,omitempty"`
	ExcludeSegmentIDs []string `json:"exclude_segment_ids,omitempty"`
	From              string   `json:"from"`
	Subject           string   `json:"subject"`
	Preheader         string   `json:"preheader,omitempty"`
	// Content: one of HTML, TemplateID (sends the template's PUBLISHED
	// version, frozen when the send starts) and BuilderBlocks (a builder v2
	// document, compiled with the brand kit).
	HTML          string         `json:"html,omitempty"`
	TemplateID    string         `json:"template_id,omitempty"`
	BuilderBlocks map[string]any `json:"builder_blocks,omitempty"`
	Text          string         `json:"text,omitempty"`
	ReplyTo       string         `json:"reply_to,omitempty"`
	Name          string         `json:"name,omitempty"`
	ScheduledAt   string         `json:"scheduled_at,omitempty"`
	// TopicID is a subscription topic publicId ("top_…"): contacts who
	// opted out of it are skipped at send time.
	TopicID string `json:"topic_id,omitempty"`
	// ABTest splits a test sample across 2–5 subject/body variants and sends
	// the winner to the rest.
	ABTest *BroadcastABTestInput `json:"ab_test,omitempty"`
	// TrackOpens / TrackClicks override the sending domain for this broadcast.
	TrackOpens  *bool         `json:"track_opens,omitempty"`
	TrackClicks *bool         `json:"track_clicks,omitempty"`
	UTM         *BroadcastUTM `json:"utm,omitempty"`
}

// BroadcastUTM are the UTM tags added to every http(s) link at send. Empty
// values default to "poststack", "email" and a slug of the broadcast name.
// Opt-out links, mailto:/tel: and links with data-utm="off" are never
// tagged; a utm_* already on a link is kept.
type BroadcastUTM struct {
	Source   string `json:"source,omitempty"`
	Medium   string `json:"medium,omitempty"`
	Campaign string `json:"campaign,omitempty"`
}

// BroadcastABTestVariantInput is one A/B variant.
type BroadcastABTestVariantInput struct {
	Name    string `json:"name"` // 1–10 chars, e.g. "A"
	Subject string `json:"subject"`
	HTML    string `json:"html,omitempty"`
	Text    string `json:"text,omitempty"`
	// FromName is this variant's sender display name (empty = the broadcast's).
	FromName string `json:"from_name,omitempty"`
	Weight   int    `json:"weight"` // 1–100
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
	// WinnerMetric is "opens" (human opens only; the default) or "clicks".
	WinnerMetric string `json:"winner_metric,omitempty"`
}

// UpdateBroadcastInput is the payload for PATCH /broadcasts/:id.
type UpdateBroadcastInput struct {
	// SegmentID alone replaces the include segments with that one.
	SegmentID  string   `json:"segment_id,omitempty"`
	SegmentIDs []string `json:"segment_ids,omitempty"`
	// ExcludeSegmentIDs replaces the exclusions (ClearExcludeSegments clears them).
	ExcludeSegmentIDs []string       `json:"exclude_segment_ids,omitempty"`
	From              string         `json:"from,omitempty"`
	Subject           string         `json:"subject,omitempty"`
	Preheader         string         `json:"preheader,omitempty"`
	HTML              string         `json:"html,omitempty"`
	TemplateID        string         `json:"template_id,omitempty"`
	BuilderBlocks     map[string]any `json:"builder_blocks,omitempty"`
	Text              string         `json:"text,omitempty"`
	ReplyTo           string         `json:"reply_to,omitempty"`
	Name              string         `json:"name,omitempty"`
	ScheduledAt       string         `json:"scheduled_at,omitempty"`
	// TopicID is a subscription topic publicId ("top_…").
	TopicID string                `json:"topic_id,omitempty"`
	ABTest  *BroadcastABTestInput `json:"ab_test,omitempty"`
	// TrackOpens / TrackClicks override the sending domain; ClearTracking
	// sends null for both (back to the domain's setting).
	TrackOpens  *bool         `json:"track_opens,omitempty"`
	TrackClicks *bool         `json:"track_clicks,omitempty"`
	UTM         *BroadcastUTM `json:"utm,omitempty"`
	// Clear* send null for that field.
	ClearTopic           bool `json:"-"`
	ClearReplyTo         bool `json:"-"`
	ClearScheduledAt     bool `json:"-"`
	ClearName            bool `json:"-"`
	ClearPreheader       bool `json:"-"`
	ClearTemplate        bool `json:"-"`
	ClearABTest          bool `json:"-"`
	ClearExcludeSegments bool `json:"-"`
	ClearTracking        bool `json:"-"`
	ClearUTM             bool `json:"-"`
}

// MarshalJSON sends null for every Clear* field that is set
// (exclude_segment_ids: [] for ClearExcludeSegments).
func (in UpdateBroadcastInput) MarshalJSON() ([]byte, error) {
	type plain UpdateBroadcastInput
	raw, err := marshalWithNulls(plain(in), map[string]bool{
		"topic_id":     in.ClearTopic,
		"reply_to":     in.ClearReplyTo,
		"scheduled_at": in.ClearScheduledAt,
		"name":         in.ClearName,
		"preheader":    in.ClearPreheader,
		"template_id":  in.ClearTemplate,
		"ab_test":      in.ClearABTest,
		"track_opens":  in.ClearTracking,
		"track_clicks": in.ClearTracking,
		"utm":          in.ClearUTM,
	})
	if err != nil || !in.ClearExcludeSegments || len(in.ExcludeSegmentIDs) > 0 {
		return raw, err
	}
	// omitempty drops an empty slice; an explicit [] is what clears them.
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	m["exclude_segment_ids"] = []string{}
	return json.Marshal(m)
}

// BroadcastRecipientCountInput is the payload for POST /broadcasts/recipient-count.
type BroadcastRecipientCountInput struct {
	BrandID           string   `json:"brand_id,omitempty"`
	SegmentIDs        []string `json:"segment_ids"`
	ExcludeSegmentIDs []string `json:"exclude_segment_ids,omitempty"`
	TopicID           string   `json:"topic_id,omitempty"`
}

// BroadcastRecipientCount is how many contacts an audience reaches now.
type BroadcastRecipientCount struct {
	Count int `json:"count"`
}

// TestBroadcastInput is the payload for POST /broadcasts/:id/test.
type TestBroadcastInput struct {
	// To takes up to five addresses; each gets a copy (per variant on an A/B
	// broadcast).
	To []string `json:"to,omitempty"`
	// Email is the original single-address form. Prefer To.
	Email string `json:"email,omitempty"`
	// ContactID merges the test copy as this contact (con_…, of the
	// broadcast's brand). Empty: the brand's contact at each address when
	// there is one, else sample values.
	ContactID string `json:"contact_id,omitempty"`
	// Variant sends only this A/B variant (e.g. "A"). Empty: every variant.
	Variant string `json:"variant,omitempty"`
}

// BroadcastTestCopy is one test copy that went out (Variant empty when the
// broadcast is not an A/B test).
type BroadcastTestCopy struct {
	Email   string  `json:"email"`
	Variant *string `json:"variant"`
}

// BroadcastTestFailure is one test copy that was refused.
type BroadcastTestFailure struct {
	Email   string  `json:"email"`
	Variant *string `json:"variant"`
	Error   string  `json:"error"`
	Code    string  `json:"code,omitempty"`
}

// BroadcastTestResult is the response of POST /broadcasts/:id/test.
type BroadcastTestResult struct {
	Success bool                   `json:"success"`
	Sent    []BroadcastTestCopy    `json:"sent"`
	Failed  []BroadcastTestFailure `json:"failed"`
}

// BroadcastChecklistLink is one link the checklist requested.
type BroadcastChecklistLink struct {
	URL    string  `json:"url"`
	OK     bool    `json:"ok"`
	Status *int    `json:"status"`
	Error  *string `json:"error"`
}

// BroadcastChecklistWarning is one content-lint finding.
type BroadcastChecklistWarning struct {
	Code     string `json:"code"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

// BroadcastChecklistItem is one line of the pre-send checklist. Status is
// pass, warn (advice; never blocks), fail (blocks the send) or skipped.
type BroadcastChecklistItem struct {
	ID       string                      `json:"id"`
	Status   string                      `json:"status"`
	Label    string                      `json:"label"`
	Detail   string                      `json:"detail"`
	Score    *float64                    `json:"score,omitempty"`
	Count    *int                        `json:"count,omitempty"`
	Warnings []BroadcastChecklistWarning `json:"warnings,omitempty"`
	Links    []BroadcastChecklistLink    `json:"links,omitempty"`
}

// BroadcastChecklist is the response of GET /broadcasts/:id/checklist.
// Ready is false while any item fails; Send then refuses (checklist_failed).
type BroadcastChecklist struct {
	Ready bool                     `json:"ready"`
	Items []BroadcastChecklistItem `json:"items"`
}

// BroadcastVariant is a single A/B-test branch on a broadcast.
type BroadcastVariant struct {
	ID             int     `json:"id"`
	Name           string  `json:"name"`
	Subject        string  `json:"subject"`
	FromName       *string `json:"fromName,omitempty"`
	Weight         int     `json:"weight"`
	DeliveredCount int     `json:"deliveredCount"`
	OpenedCount    int     `json:"openedCount"`
	ClickedCount   int     `json:"clickedCount"`
}

// BroadcastVariantStat is one A/B variant's performance.
type BroadcastVariantStat struct {
	ID             int     `json:"id"`
	Name           string  `json:"name"`
	Subject        string  `json:"subject"`
	FromName       *string `json:"fromName,omitempty"`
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
	WinnerMetric    string                 `json:"winnerMetric,omitempty"`
	WinnerPickedBy  *string                `json:"winnerPickedBy,omitempty"`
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

// Unschedule moves a scheduled broadcast back to draft (409 once sending started).
func (r *BroadcastsResource) Unschedule(ctx context.Context, id string) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.post(ctx, fmt.Sprintf("/broadcasts/%s/unschedule", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Duplicate creates a new draft with the broadcast's content, audience and settings.
func (r *BroadcastsResource) Duplicate(ctx context.Context, id string) (*BroadcastResponse, error) {
	out := &BroadcastResponse{}
	if err := r.client.post(ctx, fmt.Sprintf("/broadcasts/%s/duplicate", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Delete removes a draft (or a cancelled broadcast that reached nobody).
func (r *BroadcastsResource) Delete(ctx context.Context, id string) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.delete(ctx, fmt.Sprintf("/broadcasts/%s", url.PathEscape(id)), out); err != nil {
		return nil, err
	}
	return out, nil
}

// CountRecipients says how many contacts an audience reaches now, resolved as a send would.
func (r *BroadcastsResource) CountRecipients(ctx context.Context, input *BroadcastRecipientCountInput) (*BroadcastRecipientCount, error) {
	out := &BroadcastRecipientCount{}
	if err := r.client.post(ctx, "/broadcasts/recipient-count", input, out); err != nil {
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

// SendTest sends test copies to up to 5 addresses (per variant on an A/B
// broadcast).
func (r *BroadcastsResource) SendTest(ctx context.Context, id string, input *TestBroadcastInput) (*BroadcastTestResult, error) {
	out := &BroadcastTestResult{}
	if err := r.client.post(ctx, fmt.Sprintf("/broadcasts/%s/test", url.PathEscape(id)), input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Checklist runs the pre-send checklist. Ready false means Send will refuse.
func (r *BroadcastsResource) Checklist(ctx context.Context, id string) (*BroadcastChecklist, error) {
	out := &BroadcastChecklist{}
	if err := r.client.get(ctx, fmt.Sprintf("/broadcasts/%s/checklist", url.PathEscape(id)), nil, out); err != nil {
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

// PickAbWinnerResult is the result of PickAbWinner.
type PickAbWinnerResult struct {
	Success         bool `json:"success"`
	WinnerVariantID int  `json:"winner_variant_id"`
}

// PickAbWinner picks the A/B winner by hand while the test runs (variantID
// from GetVariantStats). A 409 means a winner was already picked.
func (r *BroadcastsResource) PickAbWinner(ctx context.Context, id string, variantID int) (*PickAbWinnerResult, error) {
	out := &PickAbWinnerResult{}
	body := map[string]int{"variant_id": variantID}
	if err := r.client.post(ctx, fmt.Sprintf("/broadcasts/%s/ab-winner", url.PathEscape(id)), body, out); err != nil {
		return nil, err
	}
	return out, nil
}

// BroadcastPerformanceMetric is the sort key of Broadcasts.ListPerformance.
type BroadcastPerformanceMetric string

const (
	BroadcastMetricOpenRate  BroadcastPerformanceMetric = "open_rate"
	BroadcastMetricClickRate BroadcastPerformanceMetric = "click_rate"
	// BroadcastMetricUnsubscribeRate ranks the worst broadcast first.
	BroadcastMetricUnsubscribeRate BroadcastPerformanceMetric = "unsubscribe_rate"
	BroadcastMetricDelivered       BroadcastPerformanceMetric = "delivered"
	// BroadcastMetricSentAt lists the most recently sent first.
	BroadcastMetricSentAt BroadcastPerformanceMetric = "sent_at"
)

// BroadcastPerformanceRow is the headline numbers of one broadcast. Opened
// and Clicked are unique human opens/clicks. Every rate is 0–1 of Delivered
// (0 while nothing is delivered), except BounceRate, which is of
// TotalRecipients.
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
	Unsubscribed    int     `json:"unsubscribed"`
	Complained      int     `json:"complained"`
	OpenRate        float64 `json:"open_rate"`
	ClickRate       float64 `json:"click_rate"`
	UnsubscribeRate float64 `json:"unsubscribe_rate"`
	ComplaintRate   float64 `json:"complaint_rate"`
	BounceRate      float64 `json:"bounce_rate"`
}

// ListBroadcastPerformanceParams is the query set for GET
// /broadcasts/performance.
type ListBroadcastPerformanceParams struct {
	// Since keeps only broadcasts sent at or after this ISO 8601 time.
	Since string
	// Metric is the sort key; the server default is click_rate.
	Metric BroadcastPerformanceMetric
	// Limit defaults to 20 on the server, max 100.
	Limit *int
	// BrandID ("brd_…", or "none" for the team's own) narrows to one brand.
	BrandID string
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
	// HeldForReview counts messages held until the account is approved to
	// email external recipients; not part of TotalRecipients until released.
	HeldForReview int `json:"held_for_review"`
	// OpenedMachine counts messages opened only by a privacy proxy or
	// scanner, never by a person. Not part of Opened.
	OpenedMachine int `json:"opened_machine"`
}

// BroadcastPerformance is the result of Broadcasts.Performance. Variants is
// nil unless the broadcast is an A/B test.
type BroadcastPerformance struct {
	Broadcast BroadcastPerformanceSummary `json:"broadcast"`
	Variants  *BroadcastVariantStats      `json:"variants"`
}

// BroadcastNonResponder is a contact who received a broadcast (the message
// was delivered) but did not open, or did not click, it. ID is the contact's
// `con_…` public id.
type BroadcastNonResponder struct {
	ID        string  `json:"id"`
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
		if params.BrandID != "" {
			q.Set("brand_id", params.BrandID)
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

// BroadcastLink is one destination URL's human clicks.
type BroadcastLink struct {
	URL string `json:"url"`
	// UniqueClicks counts recipients who clicked it at least once.
	UniqueClicks int `json:"unique_clicks"`
	// TotalClicks counts every human click, repeats included.
	TotalClicks int `json:"total_clicks"`
}

// Links returns human clicks per link, most clicked first. Opt-out links
// (unsubscribe, preferences) are never listed.
func (r *BroadcastsResource) Links(ctx context.Context, id string) ([]BroadcastLink, error) {
	var out struct {
		Links []BroadcastLink `json:"links"`
	}
	if err := r.client.get(ctx, fmt.Sprintf("/broadcasts/%s/links", url.PathEscape(id)), nil, &out); err != nil {
		return nil, err
	}
	return out.Links, nil
}

// BroadcastTimelinePoint is one bucket of a broadcast's timeline. Each
// message counts once per series, in the bucket of its first event.
type BroadcastTimelinePoint struct {
	T            string `json:"t"`
	Opens        int    `json:"opens"`
	Clicks       int    `json:"clicks"`
	MachineOpens int    `json:"machine_opens"`
}

// BroadcastTimeline is the result of Timeline.
type BroadcastTimeline struct {
	Bucket string                   `json:"bucket"`
	Points []BroadcastTimelinePoint `json:"points"`
}

// Timeline returns first human opens/clicks and machine opens per bucket
// ("hour" or "day"; empty means hour) since the send.
func (r *BroadcastsResource) Timeline(ctx context.Context, id string, bucket string) (*BroadcastTimeline, error) {
	q := url.Values{}
	if bucket != "" {
		q.Set("bucket", bucket)
	}
	out := &BroadcastTimeline{}
	if err := r.client.get(ctx, fmt.Sprintf("/broadcasts/%s/timeline", url.PathEscape(id)), q, out); err != nil {
		return nil, err
	}
	return out, nil
}

// BroadcastBreakdown is where and how a broadcast was opened and clicked.
type BroadcastBreakdown struct {
	Countries []struct {
		Country string `json:"country"`
		Opens   int    `json:"opens"`
		Clicks  int    `json:"clicks"`
	} `json:"countries"`
	Devices []struct {
		DeviceType string `json:"deviceType"`
		Opens      int    `json:"opens"`
		Clicks     int    `json:"clicks"`
	} `json:"devices"`
	Clients []struct {
		ClientName string `json:"clientName"`
		Opens      int    `json:"opens"`
	} `json:"clients"`
}

// Breakdown returns the countries, devices and mail clients of the
// broadcast's opens and clicks — human events only unless includeMachine.
func (r *BroadcastsResource) Breakdown(ctx context.Context, id string, includeMachine bool) (*BroadcastBreakdown, error) {
	q := url.Values{}
	if includeMachine {
		q.Set("include_machine", "true")
	}
	var out struct {
		Breakdown BroadcastBreakdown `json:"breakdown"`
	}
	if err := r.client.get(ctx, fmt.Sprintf("/broadcasts/%s/breakdown", url.PathEscape(id)), q, &out); err != nil {
		return nil, err
	}
	return &out.Breakdown, nil
}

// ExportCSV returns one CSV row per recipient: email, status, delivered_at,
// first_open, first_click, clicked_urls, unsubscribed, complained.
func (r *BroadcastsResource) ExportCSV(ctx context.Context, id string) (string, error) {
	var out []byte
	if err := r.client.get(ctx, fmt.Sprintf("/broadcasts/%s/export.csv", url.PathEscape(id)), nil, &out); err != nil {
		return "", err
	}
	return string(out), nil
}
