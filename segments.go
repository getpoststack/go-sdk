package poststack

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// SegmentsResource exposes /segments endpoints.
type SegmentsResource struct {
	client *Client
}

// Segment is a contact list / segment.
//
// ID is the numeric internal id. Every segment method takes the PublicID
// (`seg_…`); passing the numeric ID returns 404.
type Segment struct {
	ID           int           `json:"id"`
	PublicID     string        `json:"publicId"`
	Name         string        `json:"name"`
	Rules        *SegmentRules `json:"rules"`
	ContactCount int           `json:"contactCount"`
	// CountUnavailable is set when the member count could not be computed
	// (a dynamic segment whose rules will not run); ContactCount is then 0
	// and means nothing.
	CountUnavailable bool   `json:"countUnavailable,omitempty"`
	CreatedAt        string `json:"createdAt"`
	UpdatedAt        string `json:"updatedAt"`
	// Contacts is the first page (up to 100) of members, inlined by Get only.
	Contacts []Contact `json:"contacts,omitempty"`
}

// SegmentComparator is one of the server-supported leaf comparators.
type SegmentComparator string

const (
	// Text.
	SegmentEquals     SegmentComparator = "equals"
	SegmentNotEquals  SegmentComparator = "not_equals"
	SegmentContains   SegmentComparator = "contains"
	SegmentStartsWith SegmentComparator = "starts_with"
	SegmentEndsWith   SegmentComparator = "ends_with"
	// Numeric / date range.
	SegmentGreaterThan        SegmentComparator = "greater_than"
	SegmentLessThan           SegmentComparator = "less_than"
	SegmentGreaterThanOrEqual SegmentComparator = "greater_than_or_equal"
	SegmentLessThanOrEqual    SegmentComparator = "less_than_or_equal"
	SegmentBefore             SegmentComparator = "before" // value is YYYY-MM-DD
	SegmentAfter              SegmentComparator = "after"  // value is YYYY-MM-DD
	SegmentInLastDays         SegmentComparator = "in_last_days"
	// Existence (no value).
	SegmentIsSet    SegmentComparator = "is_set"
	SegmentIsNotSet SegmentComparator = "is_not_set"
)

// SegmentOperator is the boolean connective on a rules tree.
type SegmentOperator string

const (
	SegmentOperatorAnd SegmentOperator = "and"
	SegmentOperatorOr  SegmentOperator = "or"
)

// SegmentCondition is one entry in a segment rules tree: a leaf condition
// (Field, Comparator, Value) or, with Operator and Conditions set instead, a
// nested group — build one with SegmentGroup. Groups nest at most 3 levels
// deep (the root SegmentRules included), with at most 50 leaf conditions in
// the whole tree; a flat list is a one-level tree.
//
// The leaf field is `Comparator`, not `Operator` — `Operator` is the boolean
// connective of a group.
//
// Field is one of email, firstName, lastName, unsubscribed,
// engagementSegment, createdAt, lastEngagedAt, properties.<name>, or a
// behavioural field (emailsOpened, emailsClicked). A behavioural field counts
// events over the last WindowDays days (default 30, 1–365), takes a
// whole-number Value and only the equals/not_equals/greater_than/less_than
// (and _or_equal) comparators.
//
// tag takes a tag name (equals / not_equals) or is_set / is_not_set.
// segment (seg_…), topic (top_…), broadcastReceived / broadcastOpened /
// broadcastClicked (bc_…) and workflow (wf_…, a running or completed run)
// take an id in the segment's brand with equals (yes) / not_equals (no);
// opens and clicks are human events only. clickedUrl takes contains /
// not_equals and part of a URL, with an optional WindowDays.
type SegmentCondition struct {
	Field      string            `json:"field,omitempty"`
	Comparator SegmentComparator `json:"comparator,omitempty"`
	Value      string            `json:"value,omitempty"`
	WindowDays *int              `json:"windowDays,omitempty"`
	// Operator and Conditions make this entry a nested group.
	Operator   SegmentOperator    `json:"operator,omitempty"`
	Conditions []SegmentCondition `json:"conditions,omitempty"`
}

// SegmentGroup is a nested group of conditions for a SegmentRules tree.
func SegmentGroup(op SegmentOperator, conditions ...SegmentCondition) SegmentCondition {
	return SegmentCondition{Operator: op, Conditions: conditions}
}

// SegmentRules is the rule tree for a dynamic segment.
type SegmentRules struct {
	Operator   SegmentOperator    `json:"operator"`
	Conditions []SegmentCondition `json:"conditions"`
}

// CreateSegmentInput is the payload for POST /segments.
type CreateSegmentInput struct {
	Name string `json:"name"`
	// Omit (nil) for a manual segment, set for a dynamic segment.
	Rules *SegmentRules `json:"rules,omitempty"`
}

// UpdateSegmentInput is the payload for PATCH /segments/:id.
//
// Send only what changes: an empty Name keeps the current name, and nil Rules
// keeps the current rules.
type UpdateSegmentInput struct {
	Name  string        `json:"name,omitempty"`
	Rules *SegmentRules `json:"rules,omitempty"`
}

// AddContactsInput is the payload for POST /segments/:id/contacts.
// ContactIDs are contact public ids (`con_…`), 1–1000 per call.
type AddContactsInput struct {
	ContactIDs []string `json:"contact_ids"`
}

// AddContactsResult is the result of Segments.AddContacts: how many of the
// supplied contacts were newly added.
type AddContactsResult struct {
	Added int `json:"added"`
}

// SegmentMembersResponse is a page of a segment's members.
type SegmentMembersResponse struct {
	Data []Contact      `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

// SegmentGrowthPoint is the cumulative membership of a segment on one day.
type SegmentGrowthPoint struct {
	Date    string `json:"date"`
	Members int    `json:"members"`
}

// SegmentGrowth is the membership history of a manual segment. Available is
// false (and Daily empty) for a dynamic segment.
type SegmentGrowth struct {
	Available bool                 `json:"available"`
	Daily     []SegmentGrowthPoint `json:"daily"`
}

// SegmentBroadcast is a broadcast that targeted a segment.
type SegmentBroadcast struct {
	ID        int     `json:"id"`
	PublicID  string  `json:"publicId"`
	Subject   string  `json:"subject"`
	Status    string  `json:"status"`
	SentAt    *string `json:"sentAt"`
	CreatedAt string  `json:"createdAt"`
}

// SegmentBroadcastsResponse wraps Segments.Broadcasts.
type SegmentBroadcastsResponse struct {
	Broadcasts []SegmentBroadcast `json:"broadcasts"`
}

// SegmentPreviewInput is the payload for POST /segments/preview.
type SegmentPreviewInput struct {
	Rules SegmentRules `json:"rules"`
}

// SegmentPreviewResult is the response for segment rule preview.
// Note: server returns count only — no sample list.
type SegmentPreviewResult struct {
	Count int `json:"count"`
}

// SegmentListResponse is the result of GET /segments: every segment on the
// team, unpaginated.
type SegmentListResponse struct {
	Segments []Segment `json:"segments"`
}

// segmentEnvelope unwraps the server's `{ segment: ... }` response shape
// so the public methods can return the bare `*Segment` their signatures
// promise.
type segmentEnvelope struct {
	Segment Segment `json:"segment"`
}

// Create adds a new segment.
func (r *SegmentsResource) Create(ctx context.Context, input *CreateSegmentInput) (*Segment, error) {
	out := &segmentEnvelope{}
	if err := r.client.post(ctx, "/segments", input, out); err != nil {
		return nil, err
	}
	return &out.Segment, nil
}

// List returns every segment on the team. The endpoint does not paginate.
func (r *SegmentsResource) List(ctx context.Context) (*SegmentListResponse, error) {
	out := &SegmentListResponse{}
	if err := r.client.get(ctx, "/segments", nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get fetches a single segment.
func (r *SegmentsResource) Get(ctx context.Context, id string) (*Segment, error) {
	out := &segmentEnvelope{}
	if err := r.client.get(ctx, fmt.Sprintf("/segments/%s", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return &out.Segment, nil
}

// Update modifies a segment.
func (r *SegmentsResource) Update(ctx context.Context, id string, input *UpdateSegmentInput) (*Segment, error) {
	out := &segmentEnvelope{}
	if err := r.client.patch(ctx, fmt.Sprintf("/segments/%s", url.PathEscape(id)), input, out); err != nil {
		return nil, err
	}
	return &out.Segment, nil
}

// Delete removes a segment.
func (r *SegmentsResource) Delete(ctx context.Context, id string) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.delete(ctx, fmt.Sprintf("/segments/%s", url.PathEscape(id)), out); err != nil {
		return nil, err
	}
	return out, nil
}

// AddContacts appends contacts to a manual segment.
func (r *SegmentsResource) AddContacts(ctx context.Context, id string, input *AddContactsInput) (*AddContactsResult, error) {
	out := &AddContactsResult{}
	if err := r.client.post(ctx, fmt.Sprintf("/segments/%s/contacts", url.PathEscape(id)), input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// RemoveContact removes a single contact from a segment.
func (r *SegmentsResource) RemoveContact(ctx context.Context, id, contactID string) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	path := fmt.Sprintf("/segments/%s/contacts/%s", url.PathEscape(id), url.PathEscape(contactID))
	if err := r.client.delete(ctx, path, out); err != nil {
		return nil, err
	}
	return out, nil
}

// PreviewRules returns how many contacts a rule set matches, without saving.
func (r *SegmentsResource) PreviewRules(ctx context.Context, input *SegmentPreviewInput) (*SegmentPreviewResult, error) {
	out := &SegmentPreviewResult{}
	if err := r.client.post(ctx, "/segments/preview", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Members returns a page of the segment's members (default 50 per page,
// maximum 100).
func (r *SegmentsResource) Members(ctx context.Context, id string, params *ListParams) (*SegmentMembersResponse, error) {
	out := &SegmentMembersResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/segments/%s/members", url.PathEscape(id)), listParamsValues(params), out); err != nil {
		return nil, err
	}
	return out, nil
}

// Growth returns the cumulative membership of a manual segment for each of
// the last `days` days. Pass 0 for the server default (30).
func (r *SegmentsResource) Growth(ctx context.Context, id string, days int) (*SegmentGrowth, error) {
	q := url.Values{}
	if days > 0 {
		q.Set("days", strconv.Itoa(days))
	}
	out := &SegmentGrowth{}
	if err := r.client.get(ctx, fmt.Sprintf("/segments/%s/growth", url.PathEscape(id)), q, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Broadcasts lists the broadcasts that targeted the segment, newest first.
func (r *SegmentsResource) Broadcasts(ctx context.Context, id string) (*SegmentBroadcastsResponse, error) {
	out := &SegmentBroadcastsResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/segments/%s/broadcasts", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}
