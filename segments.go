package poststack

import (
	"context"
	"fmt"
	"net/url"
)

// SegmentsResource exposes /segments endpoints.
type SegmentsResource struct {
	client *Client
}

// Segment is a contact list / segment.
type Segment struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	ContactCount int    `json:"contactCount"`
	CreatedAt    string `json:"createdAt"`
}

// SegmentComparator is one of the server-supported leaf comparators.
type SegmentComparator string

const (
	SegmentEquals     SegmentComparator = "equals"
	SegmentNotEquals  SegmentComparator = "not_equals"
	SegmentContains   SegmentComparator = "contains"
	SegmentStartsWith SegmentComparator = "starts_with"
	SegmentEndsWith   SegmentComparator = "ends_with"
)

// SegmentOperator is the boolean connective on a rules tree.
type SegmentOperator string

const (
	SegmentOperatorAnd SegmentOperator = "and"
	SegmentOperatorOr  SegmentOperator = "or"
)

// SegmentCondition is one leaf in a segment rules tree.
//
// The field is `Comparator`, not `Operator` — `Operator` is reserved for
// the boolean connective on SegmentRules.
type SegmentCondition struct {
	Field      string            `json:"field"`
	Comparator SegmentComparator `json:"comparator"`
	Value      string            `json:"value"`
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
type UpdateSegmentInput struct {
	Name  string        `json:"name"`
	Rules *SegmentRules `json:"rules,omitempty"`
}

// AddContactsInput is the payload for POST /segments/:id/contacts.
type AddContactsInput struct {
	ContactIDs []string `json:"contact_ids"`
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

// SegmentListResponse wraps a paginated segment collection.
type SegmentListResponse struct {
	Data []Segment      `json:"data"`
	Meta PaginationMeta `json:"meta"`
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

// List returns all segments.
func (r *SegmentsResource) List(ctx context.Context, params *ListParams) (*SegmentListResponse, error) {
	out := &SegmentListResponse{}
	if err := r.client.get(ctx, "/segments", listParamsValues(params), out); err != nil {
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

// AddContacts appends contacts to a segment.
func (r *SegmentsResource) AddContacts(ctx context.Context, id string, input *AddContactsInput) (*SuccessResponse, error) {
	out := &SuccessResponse{}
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

// PreviewRules returns the count and a sample of contacts matching a rule set.
func (r *SegmentsResource) PreviewRules(ctx context.Context, input *SegmentPreviewInput) (*SegmentPreviewResult, error) {
	out := &SegmentPreviewResult{}
	if err := r.client.post(ctx, "/segments/preview", input, out); err != nil {
		return nil, err
	}
	return out, nil
}
