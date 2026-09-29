package poststack

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// ContactsResource exposes /contacts endpoints.
type ContactsResource struct {
	client *Client
}

// Contact is a subscriber record.
//
// ID is the numeric internal id. Every contact method takes the PublicID
// (`con_…`); passing the numeric ID returns 404.
type Contact struct {
	ID           int            `json:"id"`
	PublicID     string         `json:"publicId"`
	Email        string         `json:"email"`
	FirstName    string         `json:"firstName,omitempty"`
	LastName     string         `json:"lastName,omitempty"`
	Unsubscribed bool           `json:"unsubscribed"`
	Properties   map[string]any `json:"properties,omitempty"`
	// EngagementSegment is active, at_risk or dormant, recalculated daily.
	EngagementSegment string  `json:"engagementSegment,omitempty"`
	LastEngagedAt     *string `json:"lastEngagedAt,omitempty"`
	CreatedAt         string  `json:"createdAt"`
	UpdatedAt         string  `json:"updatedAt,omitempty"`
}

// CreateContactInput is the payload for POST /contacts.
type CreateContactInput struct {
	Email        string         `json:"email"`
	FirstName    string         `json:"first_name,omitempty"`
	LastName     string         `json:"last_name,omitempty"`
	Unsubscribed *bool          `json:"unsubscribed,omitempty"`
	Properties   map[string]any `json:"properties,omitempty"`
}

// UpdateContactInput is the payload for PATCH /contacts/:id.
type UpdateContactInput struct {
	FirstName    string         `json:"first_name,omitempty"`
	LastName     string         `json:"last_name,omitempty"`
	Unsubscribed *bool          `json:"unsubscribed,omitempty"`
	Properties   map[string]any `json:"properties,omitempty"`
}

// ImportContactInput is one row in a bulk import. Property values are
// strings (at most 4096 characters each).
type ImportContactInput struct {
	Email      string            `json:"email"`
	FirstName  string            `json:"first_name,omitempty"`
	LastName   string            `json:"last_name,omitempty"`
	Properties map[string]string `json:"properties,omitempty"`
}

// ImportContactsInput is the payload for POST /contacts/import (1–10000
// rows).
type ImportContactsInput struct {
	Contacts []ImportContactInput `json:"contacts"`
}

// ImportContactsResult summarizes a contact import. A row whose email
// already exists is skipped, not updated. Errors holds one
// "<email>: <reason>" line per row that failed.
type ImportContactsResult struct {
	Imported int      `json:"imported"`
	Skipped  int      `json:"skipped"`
	Errors   []string `json:"errors"`
}

// ExportContactsParams is the query set for GET /contacts/export.
type ExportContactsParams struct {
	// SegmentID (`seg_…`) restricts the export to one segment's members. An
	// unknown id fails with 404 rather than exporting everyone.
	SegmentID string
}

// ListContactsParams is the query set for GET /contacts.
type ListContactsParams struct {
	Page      *int
	PerPage   *int
	Search    string
	SegmentID string
	// EngagementSegment filters by active, at_risk or dormant.
	EngagementSegment string
	// Unsubscribed filters by subscription state when set.
	Unsubscribed *bool
}

func (p *ListContactsParams) values() url.Values {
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
	if p.Search != "" {
		v.Set("search", p.Search)
	}
	if p.SegmentID != "" {
		v.Set("segment_id", p.SegmentID)
	}
	if p.EngagementSegment != "" {
		v.Set("engagement_segment", p.EngagementSegment)
	}
	if p.Unsubscribed != nil {
		v.Set("unsubscribed", strconv.FormatBool(*p.Unsubscribed))
	}
	return v
}

// ContactListResponse wraps a paginated contact collection.
type ContactListResponse struct {
	Data []Contact      `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

// contactEnvelope unwraps `{ contact: ... }` so the public methods can
// return a bare `*Contact`. The server has always sent the wrapper; the
// previous direct-decode left every Contact field zero-valued.
type contactEnvelope struct {
	Contact Contact `json:"contact"`
}

// Create adds a new contact.
func (r *ContactsResource) Create(ctx context.Context, input *CreateContactInput) (*Contact, error) {
	out := &contactEnvelope{}
	if err := r.client.post(ctx, "/contacts", input, out); err != nil {
		return nil, err
	}
	return &out.Contact, nil
}

// List returns contacts matching the supplied filters.
func (r *ContactsResource) List(ctx context.Context, params *ListContactsParams) (*ContactListResponse, error) {
	out := &ContactListResponse{}
	if err := r.client.get(ctx, "/contacts", params.values(), out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get fetches a single contact by id.
func (r *ContactsResource) Get(ctx context.Context, id string) (*Contact, error) {
	out := &contactEnvelope{}
	if err := r.client.get(ctx, fmt.Sprintf("/contacts/%s", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return &out.Contact, nil
}

// GetByEmail fetches a contact by its email address.
func (r *ContactsResource) GetByEmail(ctx context.Context, email string) (*Contact, error) {
	out := &contactEnvelope{}
	if err := r.client.get(ctx, fmt.Sprintf("/contacts/by-email/%s", url.PathEscape(email)), nil, out); err != nil {
		return nil, err
	}
	return &out.Contact, nil
}

// Update modifies a contact.
func (r *ContactsResource) Update(ctx context.Context, id string, input *UpdateContactInput) (*Contact, error) {
	out := &contactEnvelope{}
	if err := r.client.patch(ctx, fmt.Sprintf("/contacts/%s", url.PathEscape(id)), input, out); err != nil {
		return nil, err
	}
	return &out.Contact, nil
}

// Delete removes a contact.
func (r *ContactsResource) Delete(ctx context.Context, id string) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.delete(ctx, fmt.Sprintf("/contacts/%s", url.PathEscape(id)), out); err != nil {
		return nil, err
	}
	return out, nil
}

// Unsubscribe flags a contact as unsubscribed.
func (r *ContactsResource) Unsubscribe(ctx context.Context, id string) (*Contact, error) {
	out := &contactEnvelope{}
	if err := r.client.post(ctx, fmt.Sprintf("/contacts/%s/unsubscribe", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return &out.Contact, nil
}

// Import bulk-creates contacts.
func (r *ContactsResource) Import(ctx context.Context, input *ImportContactsInput) (*ImportContactsResult, error) {
	out := &ImportContactsResult{}
	if err := r.client.post(ctx, "/contacts/import", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// ExportCSV returns the contact list as CSV text. Pass nil to export every
// contact, or set SegmentID to export one segment.
func (r *ContactsResource) ExportCSV(ctx context.Context, params *ExportContactsParams) (string, error) {
	q := url.Values{}
	if params != nil && params.SegmentID != "" {
		q.Set("segment_id", params.SegmentID)
	}
	// Ask for the raw bytes whatever the Content-Type, so the CSV is never
	// handed to the JSON decoder.
	var out []byte
	if err := r.client.get(ctx, "/contacts/export", q, &out); err != nil {
		return "", err
	}
	return string(out), nil
}
