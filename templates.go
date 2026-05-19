package poststack

import (
	"context"
	"fmt"
	"net/url"
)

// TemplatesResource exposes /templates endpoints.
type TemplatesResource struct {
	client *Client
}

// Template is a reusable email template.
type Template struct {
	ID        int      `json:"id"`
	PublicID  string   `json:"publicId"`
	Name      string   `json:"name"`
	Subject   string   `json:"subject"`
	HTMLBody  string   `json:"htmlBody,omitempty"`
	TextBody  string   `json:"textBody,omitempty"`
	Variables []string `json:"variables,omitempty"`
	Published bool     `json:"published"`
	Version   int      `json:"version"`
	CreatedAt string   `json:"createdAt"`
}

// CreateTemplateInput is the payload for POST /templates.
type CreateTemplateInput struct {
	Name      string   `json:"name"`
	Subject   string   `json:"subject"`
	HTML      string   `json:"html"`
	Text      string   `json:"text,omitempty"`
	Variables []string `json:"variables,omitempty"`
}

// UpdateTemplateInput is the payload for PATCH /templates/:id.
type UpdateTemplateInput struct {
	Name      string   `json:"name,omitempty"`
	Subject   string   `json:"subject,omitempty"`
	HTML      string   `json:"html,omitempty"`
	Text      string   `json:"text,omitempty"`
	Variables []string `json:"variables,omitempty"`
}

// TemplatePreset is a starter template the user can duplicate.
type TemplatePreset struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Thumbnail   string `json:"thumbnail,omitempty"`
	Subject     string `json:"subject"`
	HTML        string `json:"html"`
	Text        string `json:"text,omitempty"`
}

// TemplatePresetsResponse wraps the list of presets.
type TemplatePresetsResponse struct {
	Presets []TemplatePreset `json:"presets"`
}

// TemplateListResponse wraps a paginated template collection.
type TemplateListResponse struct {
	Data []Template     `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

// templateEnvelope unwraps `{ template: ... }` so the public methods can
// return a bare `*Template`.
type templateEnvelope struct {
	Template Template `json:"template"`
}

// Create adds a new template.
func (r *TemplatesResource) Create(ctx context.Context, input *CreateTemplateInput) (*Template, error) {
	out := &templateEnvelope{}
	if err := r.client.post(ctx, "/templates", input, out); err != nil {
		return nil, err
	}
	return &out.Template, nil
}

// List returns all templates.
func (r *TemplatesResource) List(ctx context.Context, params *ListParams) (*TemplateListResponse, error) {
	out := &TemplateListResponse{}
	if err := r.client.get(ctx, "/templates", listParamsValues(params), out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get fetches a single template.
func (r *TemplatesResource) Get(ctx context.Context, id string) (*Template, error) {
	out := &templateEnvelope{}
	if err := r.client.get(ctx, fmt.Sprintf("/templates/%s", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return &out.Template, nil
}

// Update modifies a template.
func (r *TemplatesResource) Update(ctx context.Context, id string, input *UpdateTemplateInput) (*Template, error) {
	out := &templateEnvelope{}
	if err := r.client.patch(ctx, fmt.Sprintf("/templates/%s", url.PathEscape(id)), input, out); err != nil {
		return nil, err
	}
	return &out.Template, nil
}

// Delete removes a template.
func (r *TemplatesResource) Delete(ctx context.Context, id string) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.delete(ctx, fmt.Sprintf("/templates/%s", url.PathEscape(id)), out); err != nil {
		return nil, err
	}
	return out, nil
}

// Publish marks a template as published.
func (r *TemplatesResource) Publish(ctx context.Context, id string) (*Template, error) {
	out := &templateEnvelope{}
	if err := r.client.post(ctx, fmt.Sprintf("/templates/%s/publish", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return &out.Template, nil
}

// Unpublish reverts a template to draft.
func (r *TemplatesResource) Unpublish(ctx context.Context, id string) (*Template, error) {
	out := &templateEnvelope{}
	if err := r.client.post(ctx, fmt.Sprintf("/templates/%s/unpublish", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return &out.Template, nil
}

// Duplicate creates a copy of an existing template.
func (r *TemplatesResource) Duplicate(ctx context.Context, id string) (*Template, error) {
	out := &templateEnvelope{}
	if err := r.client.post(ctx, fmt.Sprintf("/templates/%s/duplicate", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return &out.Template, nil
}

// GetPresets lists available starter-template presets.
func (r *TemplatesResource) GetPresets(ctx context.Context) (*TemplatePresetsResponse, error) {
	out := &TemplatePresetsResponse{}
	if err := r.client.get(ctx, "/templates/presets", nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// UsePreset instantiates a template from a named preset.
func (r *TemplatesResource) UsePreset(ctx context.Context, presetID string) (*Template, error) {
	out := &Template{}
	if err := r.client.post(ctx, fmt.Sprintf("/templates/presets/%s/use", url.PathEscape(presetID)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}
