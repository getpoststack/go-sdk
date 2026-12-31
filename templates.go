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
	// Version is the draft revision; Version != PublishedVersion means the
	// draft has unpublished changes.
	Version int `json:"version"`
	// PublishedVersion is the version every send renders; nil = never published.
	PublishedVersion *int `json:"publishedVersion,omitempty"`
	// Brand is the brand (brd_…) whose kit and images the template designs
	// with; nil = the team's own. Set on single-template responses only.
	Brand     *string `json:"brand,omitempty"`
	CreatedAt string  `json:"createdAt"`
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
	// the block list) when BuilderType is "visual". A "version": 2 document
	// is validated and renders with the brand kit; see the templates docs.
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
	// the block list) when BuilderType is "visual". A "version": 2 document
	// is validated and renders with the brand kit; see the templates docs.
	BuilderBlocks map[string]any `json:"builder_blocks,omitempty"`
	// Publish says whether the edit goes live (as a new version). nil = the
	// default: true when the template is published, false when it is not.
	// Point it at false to save a draft only (opt-in drafts); sends keep the
	// published version until Publish.
	Publish *bool `json:"publish,omitempty"`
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
	// Version picks the content: "draft" (default), "published" (what a send
	// delivers) or a version number (int) from the history.
	Version any `json:"version,omitempty"`
	// ContactID previews the template as this contact (con_…, of the
	// template's brand); Variables override the contact's.
	ContactID string `json:"contact_id,omitempty"`
}

// SendTemplateTestInput is the payload for POST /templates/:id/test.
type SendTemplateTestInput struct {
	// To holds 1–5 addresses.
	To []string `json:"to"`
	// From is a sender on a verified domain of the team.
	From      string            `json:"from"`
	ContactID string            `json:"contact_id,omitempty"`
	Version   any               `json:"version,omitempty"`
	Variables map[string]string `json:"variables,omitempty"`
}

// SendTemplateTestResult says which addresses got a test copy.
type SendTemplateTestResult struct {
	Sent   []string `json:"sent"`
	Failed []struct {
		Email string `json:"email"`
		Error string `json:"error"`
		Code  string `json:"code,omitempty"`
	} `json:"failed"`
}

// TemplateStarter is a visual (builder v2) starter document.
type TemplateStarter struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	Category      string         `json:"category"`
	Description   string         `json:"description"`
	Subject       string         `json:"subject"`
	Variables     []string       `json:"variables"`
	BuilderBlocks map[string]any `json:"builder_blocks"`
}

// UseTemplateStarterInput is the payload for POST /templates/starters/:id/use.
type UseTemplateStarterInput struct {
	// BrandID (brd_…) picks the brand whose kit styles the template.
	BrandID string `json:"brand_id,omitempty"`
	Name    string `json:"name,omitempty"`
}

// TemplateVersionSummary is a row of the version history (content omitted).
type TemplateVersionSummary struct {
	Version     int     `json:"version"`
	Subject     *string `json:"subject"`
	BuilderType string  `json:"builderType"`
	CreatedBy   *int    `json:"createdBy"`
	CreatedAt   string  `json:"createdAt"`
	// Live is true for the version sends use right now.
	Live bool `json:"live"`
}

// TemplateVersionList is the response of ListVersions.
type TemplateVersionList struct {
	Data             []TemplateVersionSummary `json:"data"`
	DraftVersion     int                      `json:"draft_version"`
	PublishedVersion *int                     `json:"published_version"`
}

// TemplateVersion is one version with its content.
type TemplateVersion struct {
	Version       int            `json:"version"`
	Subject       *string        `json:"subject"`
	HTMLBody      *string        `json:"htmlBody"`
	TextBody      *string        `json:"textBody"`
	BuilderType   string         `json:"builderType"`
	BuilderBlocks map[string]any `json:"builderBlocks"`
	CreatedBy     *int           `json:"createdBy"`
	CreatedAt     string         `json:"createdAt"`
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
	// ContactID is set when rendered as a contact.
	ContactID string `json:"contact_id,omitempty"`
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

// Publish snapshots the draft as a new version and makes it the one every
// send renders.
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

// ListVersions lists the template's published versions, newest first.
func (r *TemplatesResource) ListVersions(ctx context.Context, id string) (*TemplateVersionList, error) {
	out := &TemplateVersionList{}
	if err := r.client.get(ctx, fmt.Sprintf("/templates/%s/versions", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetVersion returns one version with its content.
func (r *TemplatesResource) GetVersion(ctx context.Context, id string, version int) (*TemplateVersion, error) {
	out := &struct {
		Version TemplateVersion `json:"version"`
	}{}
	if err := r.client.get(ctx, fmt.Sprintf("/templates/%s/versions/%d", url.PathEscape(id), version), nil, out); err != nil {
		return nil, err
	}
	return &out.Version, nil
}

// RestoreVersion copies a version into the draft. Sends keep using the
// published version until Publish.
func (r *TemplatesResource) RestoreVersion(ctx context.Context, id string, version int) (*Template, error) {
	out := &templateEnvelope{}
	if err := r.client.post(ctx, fmt.Sprintf("/templates/%s/versions/%d/restore", url.PathEscape(id), version), nil, out); err != nil {
		return nil, err
	}
	return &out.Template, nil
}

// SendTest sends a test copy (subject prefixed [Test]) to up to 5 addresses.
// Copies count toward the monthly quota; suppressed addresses are refused.
func (r *TemplatesResource) SendTest(ctx context.Context, id string, input *SendTemplateTestInput) (*SendTemplateTestResult, error) {
	out := &SendTemplateTestResult{}
	if err := r.client.post(ctx, fmt.Sprintf("/templates/%s/test", url.PathEscape(id)), input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListStarters lists the visual starters (they take their look from the brand kit).
func (r *TemplatesResource) ListStarters(ctx context.Context) ([]TemplateStarter, error) {
	out := &struct {
		Data []TemplateStarter `json:"data"`
	}{}
	if err := r.client.get(ctx, "/templates/starters", nil, out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// UseStarter creates an unpublished visual template from a starter.
func (r *TemplatesResource) UseStarter(ctx context.Context, starterID string, input *UseTemplateStarterInput) (*Template, error) {
	if input == nil {
		input = &UseTemplateStarterInput{}
	}
	out := &templateEnvelope{}
	if err := r.client.post(ctx, fmt.Sprintf("/templates/starters/%s/use", url.PathEscape(starterID)), input, out); err != nil {
		return nil, err
	}
	return &out.Template, nil
}
