package poststack

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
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
	// BuilderType is the authoring mode: "html" or "visual". A visual
	// template stores BuilderBlocks and PostStack compiles it to HTML.
	BuilderType string `json:"builder_type,omitempty"`
	// BuilderBlocks is the visual builder's document (an object wrapping
	// the block list) when BuilderType is "visual".
	BuilderBlocks map[string]any `json:"builder_blocks,omitempty"`
}

// UpdateTemplateInput is the payload for PATCH /templates/:id.
type UpdateTemplateInput struct {
	Name      string   `json:"name,omitempty"`
	Subject   string   `json:"subject,omitempty"`
	HTML      string   `json:"html,omitempty"`
	Text      string   `json:"text,omitempty"`
	Variables []string `json:"variables,omitempty"`
	// BuilderType is the authoring mode: "html" or "visual". A visual
	// template stores BuilderBlocks and PostStack compiles it to HTML.
	BuilderType string `json:"builder_type,omitempty"`
	// BuilderBlocks is the visual builder's document (an object wrapping
	// the block list) when BuilderType is "visual".
	BuilderBlocks map[string]any `json:"builder_blocks,omitempty"`
}

// TemplatePreset is a starter template the user can copy with UsePreset.
// ID is a string such as "welcome".
type TemplatePreset struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Subject   string   `json:"subject"`
	HTML      string   `json:"html"`
	Variables []string `json:"variables,omitempty"`
}

// TemplatePresetsResponse wraps the list of presets.
type TemplatePresetsResponse struct {
	Data []TemplatePreset `json:"data"`
}

// RenderTemplateInput is the payload for POST /templates/:id/render.
type RenderTemplateInput struct {
	Variables map[string]string `json:"variables,omitempty"`
}

// RenderedTemplate is a template rendered with variables, without sending.
type RenderedTemplate struct {
	Subject string  `json:"subject"`
	HTML    string  `json:"html"`
	Text    *string `json:"text"`
	// MissingVariables are variables the template uses that were not
	// supplied; TemplateVariables are all the variables it uses.
	MissingVariables  []string `json:"missing_variables"`
	TemplateVariables []string `json:"template_variables"`
}

// TemplateListResponse wraps a paginated template collection.
type TemplateListResponse struct {
	Data []Template     `json:"data"`
	Meta PaginationMeta `json:"meta"`
	// Counts totals published and draft templates matching Search; it
	// ignores the Published filter.
	Counts TemplateCounts `json:"counts"`
}

// TemplateCounts is the published/draft split in TemplateListResponse.
type TemplateCounts struct {
	Published int `json:"published"`
	Draft     int `json:"draft"`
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

// ListTemplatesParams is the query set for GET /templates.
type ListTemplatesParams struct {
	Page    *int
	PerPage *int
	// Search matches a substring of the name.
	Search string
	// Published: true for published templates only, false for drafts only,
	// nil for both.
	Published *bool
}

func (p *ListTemplatesParams) values() url.Values {
	if p == nil {
		return url.Values{}
	}
	v := listParamsValues(&ListParams{Page: p.Page, PerPage: p.PerPage})
	if p.Search != "" {
		v.Set("search", p.Search)
	}
	if p.Published != nil {
		v.Set("published", strconv.FormatBool(*p.Published))
	}
	return v
}

// List returns templates. params may be nil.
func (r *TemplatesResource) List(ctx context.Context, params *ListTemplatesParams) (*TemplateListResponse, error) {
	out := &TemplateListResponse{}
	if err := r.client.get(ctx, "/templates", params.values(), out); err != nil {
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

// UsePreset creates a new template from a preset, by the preset's string id
// (e.g. "welcome", from GetPresets).
func (r *TemplatesResource) UsePreset(ctx context.Context, presetID string) (*Template, error) {
	out := &templateEnvelope{}
	if err := r.client.post(ctx, fmt.Sprintf("/templates/presets/%s/use", url.PathEscape(presetID)), nil, out); err != nil {
		return nil, err
	}
	return &out.Template, nil
}

// Render renders a template with the supplied variables without sending
// anything. input may be nil.
func (r *TemplatesResource) Render(ctx context.Context, id string, input *RenderTemplateInput) (*RenderedTemplate, error) {
	if input == nil {
		input = &RenderTemplateInput{}
	}
	out := &RenderedTemplate{}
	if err := r.client.post(ctx, fmt.Sprintf("/templates/%s/render", url.PathEscape(id)), input, out); err != nil {
		return nil, err
	}
	return out, nil
}
