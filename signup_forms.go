package poststack

import (
	"context"
	"fmt"
	"net/url"
)

// SignupFormsResource exposes /signup-forms endpoints.
type SignupFormsResource struct {
	client *Client
}

// SignupFormFieldType enumerates supported signup form field types.
type SignupFormFieldType string

const (
	SignupFieldEmail    SignupFormFieldType = "email"
	SignupFieldText     SignupFormFieldType = "text"
	SignupFieldSelect   SignupFormFieldType = "select"
	SignupFieldCheckbox SignupFormFieldType = "checkbox"
)

// SignupFormField is one field on a signup form.
type SignupFormField struct {
	Name     string              `json:"name"`
	Type     SignupFormFieldType `json:"type"`
	Label    string              `json:"label"`
	Required *bool               `json:"required,omitempty"`
	Options  []string            `json:"options,omitempty"`
}

// SignupForm is a hosted contact-capture form.
type SignupForm struct {
	ID              int               `json:"id"`
	PublicID        string            `json:"publicId"`
	Name            string            `json:"name"`
	SegmentID       *int              `json:"segmentId,omitempty"`
	TopicID         *int              `json:"topicId,omitempty"`
	Fields          []SignupFormField `json:"fields"`
	SuccessMessage  *string           `json:"successMessage,omitempty"`
	RedirectURL     *string           `json:"redirectUrl,omitempty"`
	Active          bool              `json:"active"`
	SubmissionCount int               `json:"submissionCount"`
	CreatedAt       string            `json:"createdAt"`
	UpdatedAt       string            `json:"updatedAt"`
}

// CreateSignupFormInput is the payload for POST /signup-forms.
type CreateSignupFormInput struct {
	Name           string            `json:"name"`
	SegmentID      *int              `json:"segment_id,omitempty"`
	TopicID        *int              `json:"topic_id,omitempty"`
	Fields         []SignupFormField `json:"fields,omitempty"`
	SuccessMessage string            `json:"success_message,omitempty"`
	RedirectURL    string            `json:"redirect_url,omitempty"`
}

// UpdateSignupFormInput is the payload for PATCH /signup-forms/:id.
type UpdateSignupFormInput struct {
	Name           string            `json:"name,omitempty"`
	SegmentID      *int              `json:"segment_id,omitempty"`
	TopicID        *int              `json:"topic_id,omitempty"`
	Fields         []SignupFormField `json:"fields,omitempty"`
	SuccessMessage string            `json:"success_message,omitempty"`
	RedirectURL    *string           `json:"redirect_url,omitempty"`
	Active         *bool             `json:"active,omitempty"`
}

// SubmitSignupFormInput is the payload for POST /signup-forms/:id/submit.
//
// Extra user-defined fields beyond email/first_name/last_name go into Extra,
// which is merged into the JSON body at marshal time.
type SubmitSignupFormInput struct {
	Email     string         `json:"email"`
	FirstName string         `json:"first_name,omitempty"`
	LastName  string         `json:"last_name,omitempty"`
	Extra     map[string]any `json:"-"`
}

// SignupFormListResponse wraps a paginated collection of signup forms.
type SignupFormListResponse struct {
	Data []SignupForm   `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

// List returns all signup forms.
func (r *SignupFormsResource) List(ctx context.Context, params *ListParams) (*SignupFormListResponse, error) {
	out := &SignupFormListResponse{}
	if err := r.client.get(ctx, "/signup-forms", listParamsValues(params), out); err != nil {
		return nil, err
	}
	return out, nil
}

// Create drafts a new signup form.
func (r *SignupFormsResource) Create(ctx context.Context, input *CreateSignupFormInput) (*SignupForm, error) {
	out := &SignupForm{}
	if err := r.client.post(ctx, "/signup-forms", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get fetches a single signup form.
func (r *SignupFormsResource) Get(ctx context.Context, id string) (*SignupForm, error) {
	out := &SignupForm{}
	if err := r.client.get(ctx, fmt.Sprintf("/signup-forms/%s", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Update modifies a signup form.
func (r *SignupFormsResource) Update(ctx context.Context, id string, input *UpdateSignupFormInput) (*SignupForm, error) {
	out := &SignupForm{}
	if err := r.client.patch(ctx, fmt.Sprintf("/signup-forms/%s", url.PathEscape(id)), input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Delete removes a signup form.
func (r *SignupFormsResource) Delete(ctx context.Context, id string) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.delete(ctx, fmt.Sprintf("/signup-forms/%s", url.PathEscape(id)), out); err != nil {
		return nil, err
	}
	return out, nil
}

// Submit submits a form programmatically (typically for testing).
func (r *SignupFormsResource) Submit(ctx context.Context, id string, input *SubmitSignupFormInput) (*SuccessResponse, error) {
	body := map[string]any{"email": input.Email}
	if input.FirstName != "" {
		body["first_name"] = input.FirstName
	}
	if input.LastName != "" {
		body["last_name"] = input.LastName
	}
	for k, v := range input.Extra {
		body[k] = v
	}
	out := &SuccessResponse{}
	if err := r.client.post(ctx, fmt.Sprintf("/signup-forms/%s/submit", url.PathEscape(id)), body, out); err != nil {
		return nil, err
	}
	return out, nil
}
