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
type Contact struct {
	ID           string                 `json:"id"`
	Email        string                 `json:"email"`
	FirstName    string                 `json:"firstName,omitempty"`
	LastName     string                 `json:"lastName,omitempty"`
	Unsubscribed bool                   `json:"unsubscribed"`
	Properties   map[string]any         `json:"properties,omitempty"`
	CreatedAt    string                 `json:"createdAt"`
}

// CreateContactInput is the payload for POST /contacts.
type CreateContactInput struct {
	Email        string                 `json:"email"`
	FirstName    string                 `json:"first_name,omitempty"`
	LastName     string                 `json:"last_name,omitempty"`
	Unsubscribed *bool                  `json:"unsubscribed,omitempty"`
	Properties   map[string]any         `json:"properties,omitempty"`
}

// UpdateContactInput is the payload for PATCH /contacts/:id.
type UpdateContactInput struct {
	FirstName    string                 `json:"first_name,omitempty"`
	LastName     string                 `json:"last_name,omitempty"`
	Unsubscribed *bool                  `json:"unsubscribed,omitempty"`
	Properties   map[string]any         `json:"properties,omitempty"`
}

// ImportContactInput is one row in a bulk import.
type ImportContactInput struct {
	Email        string                 `json:"email"`
	FirstName    string                 `json:"first_name,omitempty"`
	LastName     string                 `json:"last_name,omitempty"`
	Unsubscribed *bool                  `json:"unsubscribed,omitempty"`
	Properties   map[string]any         `json:"properties,omitempty"`
}

// ImportContactsInput is the payload for POST /contacts/import.
type ImportContactsInput struct {
	Contacts       []ImportContactInput `json:"contacts"`
	UpdateExisting *bool                `json:"update_existing,omitempty"`
}

// ImportError reports a row-level import failure.
type ImportError struct {
	Email string `json:"email"`
	Error string `json:"error"`
}

// ImportContactsResult summarizes a contact import.
type ImportContactsResult struct {
	Imported int           `json:"imported"`
	Updated  int           `json:"updated"`
	Skipped  int           `json:"skipped"`
	Errors   []ImportError `json:"errors"`
}

// ListContactsParams is the query set for GET /contacts.
type ListContactsParams struct {
	Page      *int
	PerPage   *int
	Search    string
	SegmentID string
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

// ExportCSV streams the full contact list as a CSV string.
func (r *ContactsResource) ExportCSV(ctx context.Context) (string, error) {
	var out string
	if err := r.client.get(ctx, "/contacts/export", nil, &out); err != nil {
		return "", err
	}
	return out, nil
}
