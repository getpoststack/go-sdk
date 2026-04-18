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

// CreateSegmentInput is the payload for POST /segments.
type CreateSegmentInput struct {
	Name string `json:"name"`
}

// UpdateSegmentInput is the payload for PATCH /segments/:id.
type UpdateSegmentInput struct {
	Name string `json:"name"`
}

// AddContactsInput is the payload for POST /segments/:id/contacts.
type AddContactsInput struct {
	ContactIDs []string `json:"contact_ids"`
}

// SegmentRule is one condition in a segment rule preview request.
type SegmentRule struct {
	Field    string `json:"field"`
	Operator string `json:"operator"`
	Value    any    `json:"value"`
}

// SegmentPreviewInput is the payload for POST /segments/preview.
type SegmentPreviewInput struct {
	Rules []SegmentRule `json:"rules"`
	Logic string        `json:"logic,omitempty"` // "and" | "or"
}

// SegmentPreviewResult is the response for segment rule preview.
type SegmentPreviewResult struct {
	Count  int       `json:"count"`
	Sample []Contact `json:"sample"`
}

// SegmentListResponse wraps a paginated segment collection.
type SegmentListResponse struct {
	Data []Segment      `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

// Create adds a new segment.
func (r *SegmentsResource) Create(ctx context.Context, input *CreateSegmentInput) (*Segment, error) {
	out := &Segment{}
	if err := r.client.post(ctx, "/segments", input, out); err != nil {
		return nil, err
	}
	return out, nil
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
	out := &Segment{}
	if err := r.client.get(ctx, fmt.Sprintf("/segments/%s", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Update renames a segment.
func (r *SegmentsResource) Update(ctx context.Context, id string, input *UpdateSegmentInput) (*Segment, error) {
	out := &Segment{}
	if err := r.client.patch(ctx, fmt.Sprintf("/segments/%s", url.PathEscape(id)), input, out); err != nil {
		return nil, err
	}
	return out, nil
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
