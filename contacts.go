package poststack

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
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
	// SunsetExcludedAt is set while a sunset policy (action "exclude") holds
	// the contact back from broadcasts; it stays subscribed.
	SunsetExcludedAt *string `json:"sunsetExcludedAt,omitempty"`
	// Tags are the contact's tags (List and Get).
	Tags []ContactTagRef `json:"tags,omitempty"`
	// PendingConfirmation: a double opt-in request is waiting for its link
	// to be clicked — not subscribed yet, but not an unsubscribe either.
	PendingConfirmation bool   `json:"pendingConfirmation,omitempty"`
	CreatedAt           string `json:"createdAt"`
	UpdatedAt           string `json:"updatedAt,omitempty"`
}

// CreateContactInput is the payload for POST /contacts.
type CreateContactInput struct {
	// BrandID (`brd_…`) puts the contact in that brand; empty = the team's own.
	BrandID      string         `json:"brand_id,omitempty"`
	Email        string         `json:"email"`
	FirstName    string         `json:"first_name,omitempty"`
	LastName     string         `json:"last_name,omitempty"`
	Unsubscribed *bool          `json:"unsubscribed,omitempty"`
	Properties   map[string]any `json:"properties,omitempty"`
	// Consent says how you got the person's consent; it is stored as a
	// consent record (GetConsent).
	Consent *ConsentStatement `json:"consent,omitempty"`
}

// ConsentStatement is how a contact's consent was obtained.
type ConsentStatement struct {
	// Source is where in your system, e.g. "checkout". Default "api".
	Source string `json:"source,omitempty"`
	// ObtainedAt is ISO 8601 with offset; default now.
	ObtainedAt string `json:"obtained_at,omitempty"`
	// Text is the wording the person agreed to.
	Text string `json:"text,omitempty"`
	IP   string `json:"ip,omitempty"`
}

// ConsentRecord is one entry of a contact's consent trail.
type ConsentRecord struct {
	Source       string  `json:"source"`
	Status       string  `json:"status"`
	Email        *string `json:"email"`
	IP           *string `json:"ip"`
	UserAgent    *string `json:"user_agent"`
	Text         *string `json:"text"`
	ObtainedAt   string  `json:"obtained_at"`
	ConfirmedAt  *string `json:"confirmed_at"`
	CreatedAt    string  `json:"created_at"`
	SignupFormID *string `json:"signup_form_id"`
	ImportID     *string `json:"import_id"`
	TopicID      *string `json:"topic_id"`
}

// ContactErasureResult is what POST /contacts/:id/erase reports.
type ContactErasureResult struct {
	Erased                   bool   `json:"erased"`
	ContactID                string `json:"contact_id"`
	ErasedAt                 string `json:"erased_at"`
	EmailsRedacted           int    `json:"emails_redacted"`
	ConsentRecordsAnonymised int    `json:"consent_records_anonymised"`
}

// GetConsent returns the contact's consent records, newest first.
func (r *ContactsResource) GetConsent(ctx context.Context, id string) ([]ConsentRecord, error) {
	out := &struct {
		Consent []ConsentRecord `json:"consent"`
	}{}
	if err := r.client.get(ctx, fmt.Sprintf("/contacts/%s/consent", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out.Consent, nil
}

// ExportData returns everything held about the contact (GDPR access), as
// the API's JSON document.
func (r *ContactsResource) ExportData(ctx context.Context, id string) (map[string]any, error) {
	out := map[string]any{}
	if err := r.client.get(ctx, fmt.Sprintf("/contacts/%s/export", url.PathEscape(id)), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Erase deletes the contact, redacts its address from sent mail and
// anonymises its consent records (GDPR erasure). Irreversible.
func (r *ContactsResource) Erase(ctx context.Context, id string) (*ContactErasureResult, error) {
	out := &ContactErasureResult{}
	if err := r.client.post(ctx, fmt.Sprintf("/contacts/%s/erase", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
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
	// Tags are tag names; new ones are created in the import's brand.
	Tags []string `json:"tags,omitempty"`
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
	// BrandID (`brd_…`, or "none" for the team's own) restricts it to one brand.
	BrandID string
}

// UpsertContactResult is what PUT /contacts returns.
type UpsertContactResult struct {
	Contact Contact `json:"contact"`
	// Created is true when no contact had the address and one was created.
	Created bool `json:"created"`
}

// Upsert creates the contact with this email (and brand), or updates it with
// the fields given; Properties is merged into the stored ones.
func (r *ContactsResource) Upsert(ctx context.Context, input *CreateContactInput) (*UpsertContactResult, error) {
	out := &UpsertContactResult{}
	if err := r.client.put(ctx, "/contacts", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListContactsParams is the query set for GET /contacts.
type ListContactsParams struct {
	Page      *int
	PerPage   *int
	Search    string
	SegmentID string
	// TagID (`tag_…`) lists only contacts carrying the tag.
	TagID string
	// EngagementSegment filters by active, at_risk or dormant.
	EngagementSegment string
	// Unsubscribed filters by subscription state when set.
	Unsubscribed *bool
	// PendingConfirmation, when set: only (true) or no (false) contacts whose
	// double opt-in is unconfirmed.
	PendingConfirmation *bool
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
	if p.TagID != "" {
		v.Set("tag_id", p.TagID)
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
	if p.PendingConfirmation != nil {
		v.Set("pending_confirmation", strconv.FormatBool(*p.PendingConfirmation))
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
	if params != nil && params.BrandID != "" {
		q.Set("brand_id", params.BrandID)
	}
	// Ask for the raw bytes whatever the Content-Type, so the CSV is never
	// handed to the JSON decoder.
	var out []byte
	if err := r.client.get(ctx, "/contacts/export", q, &out); err != nil {
		return "", err
	}
	return string(out), nil
}

// ContactImport is a background CSV import (POST /contacts/imports).
type ContactImport struct {
	ID             string            `json:"id"`
	Status         string            `json:"status"` // queued, processing, completed, failed
	Mode           string            `json:"mode"`   // skip or update
	FileName       string            `json:"file_name"`
	SizeBytes      int64             `json:"size_bytes"`
	BrandID        *string           `json:"brand_id"`
	SegmentID      *string           `json:"segment_id"`
	TopicIDs       []string          `json:"topic_ids"`
	SourcePreset   *string           `json:"source_preset"`
	DefaultStatus  string            `json:"default_status"`
	ColumnMapping  map[string]string `json:"column_mapping"`
	ProcessedRows  int               `json:"processed_rows"`
	Created        int               `json:"created"`
	Updated        int               `json:"updated"`
	Skipped        int               `json:"skipped"`
	Failed         int               `json:"failed"`
	HasErrorReport bool              `json:"has_error_report"`
	Message        *string           `json:"message"`
	AttestedAt     string            `json:"attested_at"`
	AttestedBy     string            `json:"attested_by"`
	CreatedAt      string            `json:"created_at"`
	StartedAt      *string           `json:"started_at"`
	CompletedAt    *string           `json:"completed_at"`
}

// CreateContactImportInput is an upload for POST /contacts/imports.
type CreateContactImportInput struct {
	// File is the CSV (at most 30 MB); its first line names the columns.
	File []byte
	// FileName is shown in the import history and hints the status
	// ("unsubscribed_….csv"). Defaults to contacts.csv.
	FileName string
	// PermissionAttested must be true: you have these people's permission
	// to email them.
	PermissionAttested bool
	// Mode is "skip" (default) or "update".
	Mode string
	// Mapping maps header → email, first_name, last_name, status,
	// property:<name> or ignore. Nil: proposed from the headers.
	Mapping map[string]string
	// CreateProperties are property names to define (as text) first.
	CreateProperties []string
	// Preset is mailchimp, kit, brevo or mailerlite (detected when empty).
	Preset string
	// DefaultStatus is the status of rows without a status column.
	DefaultStatus string
	BrandID       string
	// SegmentID is a manual segment every row joins.
	SegmentID string
	// TopicIDs are topics every imported subscriber is opted into.
	TopicIDs []string
}

// ContactImportListResponse wraps a page of imports.
type ContactImportListResponse struct {
	Data []ContactImport `json:"data"`
	Meta PaginationMeta  `json:"meta"`
}

type contactImportEnvelope struct {
	Import ContactImport `json:"import"`
}

// CreateImport uploads a CSV file and imports it in the background. Poll
// GetImport for progress.
func (r *ContactsResource) CreateImport(ctx context.Context, input *CreateContactImportInput) (*ContactImport, error) {
	if input == nil || !input.PermissionAttested {
		return nil, fmt.Errorf("poststack: PermissionAttested must be true: confirm you have permission to email these contacts")
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fields := map[string]string{"permission_attested": "true"}
	if input.Mode != "" {
		fields["mode"] = input.Mode
	}
	if input.Preset != "" {
		fields["preset"] = input.Preset
	}
	if input.DefaultStatus != "" {
		fields["default_status"] = input.DefaultStatus
	}
	if input.BrandID != "" {
		fields["brand_id"] = input.BrandID
	}
	if input.SegmentID != "" {
		fields["segment_id"] = input.SegmentID
	}
	for name, value := range map[string]any{
		"mapping":           input.Mapping,
		"create_properties": input.CreateProperties,
		"topic_ids":         input.TopicIDs,
	} {
		if reflectNil(value) {
			continue
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			return nil, fmt.Errorf("poststack: encode %s: %w", name, err)
		}
		fields[name] = string(encoded)
	}
	for name, value := range fields {
		if err := w.WriteField(name, value); err != nil {
			return nil, err
		}
	}
	fileName := input.FileName
	if fileName == "" {
		fileName = "contacts.csv"
	}
	part, err := w.CreateFormFile("file", fileName)
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(input.File); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	out := &contactImportEnvelope{}
	body := &rawRequestBody{data: buf.Bytes(), contentType: w.FormDataContentType()}
	if err := r.client.doRequest(ctx, "POST", "/contacts/imports", nil, body, out); err != nil {
		return nil, err
	}
	return &out.Import, nil
}

// reflectNil reports whether a map or slice value carried in an any is nil.
func reflectNil(v any) bool {
	switch t := v.(type) {
	case map[string]string:
		return t == nil
	case []string:
		return t == nil
	}
	return v == nil
}

// GetImport returns an import's status, progress and counts.
func (r *ContactsResource) GetImport(ctx context.Context, id string) (*ContactImport, error) {
	out := &contactImportEnvelope{}
	if err := r.client.get(ctx, fmt.Sprintf("/contacts/imports/%s", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return &out.Import, nil
}

// ListImports returns the team's imports, newest first.
func (r *ContactsResource) ListImports(ctx context.Context, page, perPage int) (*ContactImportListResponse, error) {
	q := url.Values{}
	if page > 0 {
		q.Set("page", strconv.Itoa(page))
	}
	if perPage > 0 {
		q.Set("per_page", strconv.Itoa(perPage))
	}
	out := &ContactImportListResponse{}
	if err := r.client.get(ctx, "/contacts/imports", q, out); err != nil {
		return nil, err
	}
	return out, nil
}

// AudienceGrowthDay is one UTC day of audience growth.
type AudienceGrowthDay struct {
	Date         string `json:"date"` // YYYY-MM-DD
	Created      int    `json:"created"`
	Unsubscribed int    `json:"unsubscribed"`
	Complained   int    `json:"complained"`
	// Net is Created − Unsubscribed − Complained.
	Net int `json:"net"`
}

// AudienceGrowth is the result of Contacts.Growth.
type AudienceGrowth struct {
	Days   int                 `json:"days"`
	Daily  []AudienceGrowthDay `json:"daily"`
	Totals struct {
		Created      int `json:"created"`
		Unsubscribed int `json:"unsubscribed"`
		Complained   int `json:"complained"`
		Net          int `json:"net"`
	} `json:"totals"`
}

// AudienceGrowthParams narrows Contacts.Growth. Days defaults to 30 on the
// server (1–365); BrandID is "brd_…" or "none".
type AudienceGrowthParams struct {
	Days    int
	BrandID string
}

// Growth returns daily contacts created, unsubscribed and complained, and
// the net, for the last Days days (today included). params may be nil.
func (r *ContactsResource) Growth(ctx context.Context, params *AudienceGrowthParams) (*AudienceGrowth, error) {
	q := url.Values{}
	if params != nil {
		if params.Days > 0 {
			q.Set("days", strconv.Itoa(params.Days))
		}
		if params.BrandID != "" {
			q.Set("brand_id", params.BrandID)
		}
	}
	out := &AudienceGrowth{}
	if err := r.client.get(ctx, "/contacts/growth", q, out); err != nil {
		return nil, err
	}
	return out, nil
}

// ImportErrors returns the rows an import refused, as CSV (line,email,reason).
func (r *ContactsResource) ImportErrors(ctx context.Context, id string) (string, error) {
	var out []byte
	if err := r.client.get(ctx, fmt.Sprintf("/contacts/imports/%s/errors.csv", url.PathEscape(id)), nil, &out); err != nil {
		return "", err
	}
	return string(out), nil
}

// ContactJourneyEmail is the email a journey step sent.
type ContactJourneyEmail struct {
	ID      string `json:"id"`
	Subject string `json:"subject"`
	Status  string `json:"status"`
}

// ContactJourneyStep is one executed step of a contact's workflow run.
type ContactJourneyStep struct {
	NodeID      *string              `json:"node_id"`
	Type        *string              `json:"type"`
	Status      string               `json:"status"`
	StartedAt   string               `json:"started_at"`
	CompletedAt *string              `json:"completed_at"`
	Error       *string              `json:"error"`
	Email       *ContactJourneyEmail `json:"email"`
}

// ContactJourneyWorkflow names the workflow of a journey run.
type ContactJourneyWorkflow struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ContactJourneyRun is one of the contact's workflow runs.
type ContactJourneyRun struct {
	ID            int                    `json:"id"`
	Workflow      ContactJourneyWorkflow `json:"workflow"`
	Status        string                 `json:"status"`
	ExitReason    *string                `json:"exit_reason"`
	CurrentNodeID *string                `json:"current_node_id"`
	StartedAt     string                 `json:"started_at"`
	CompletedAt   *string                `json:"completed_at"`
	Steps         []ContactJourneyStep   `json:"steps"`
}

// ContactWorkflowRunsResponse is the result of Contacts.GetWorkflowRuns.
type ContactWorkflowRunsResponse struct {
	ContactID string              `json:"contact_id"`
	Data      []ContactJourneyRun `json:"data"`
}

// GetWorkflowRuns returns the contact's journey through workflows (newest 50 runs).
func (r *ContactsResource) GetWorkflowRuns(ctx context.Context, id string) (*ContactWorkflowRunsResponse, error) {
	out := &ContactWorkflowRunsResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/contacts/%s/workflow-runs", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// ContactEngagement is a contact's lifetime counters and engagement tier.
type ContactEngagement struct {
	Segment                string  `json:"segment"`
	LastEngagedAt          *string `json:"last_engaged_at"`
	EngagementCalculatedAt *string `json:"engagement_calculated_at"`
	LifetimeSent           int     `json:"lifetime_sent"`
	LifetimeDelivered      int     `json:"lifetime_delivered"`
	LifetimeOpened         int     `json:"lifetime_opened"`
	LifetimeClicked        int     `json:"lifetime_clicked"`
	OpenRate               float64 `json:"open_rate"`
	ClickRate              float64 `json:"click_rate"`
	LastOpen               *string `json:"last_open"`
	LastClick              *string `json:"last_click"`
	TopTags                []struct {
		Tag   string `json:"tag"`
		Count int    `json:"count"`
	} `json:"top_tags"`
}

// Engagement returns a contact's lifetime counters and engagement tier.
func (r *ContactsResource) Engagement(ctx context.Context, id string) (*ContactEngagement, error) {
	out := &ContactEngagement{}
	if err := r.client.get(ctx, fmt.Sprintf("/contacts/%s/engagement", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// ContactActivity is a contact's email events grouped by type (sent,
// delivered, opened, clicked, bounced, complained, failed, other).
type ContactActivity struct {
	ContactID string                      `json:"contact_id"`
	Email     string                      `json:"email"`
	Total     int                         `json:"total"`
	Events    map[string][]map[string]any `json:"events"`
}

// Activity returns a contact's email events. limit 0 and since "" use the
// server defaults.
func (r *ContactsResource) Activity(ctx context.Context, id string, limit int, since string) (*ContactActivity, error) {
	q := url.Values{}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	if since != "" {
		q.Set("since", since)
	}
	out := &ContactActivity{}
	if err := r.client.get(ctx, fmt.Sprintf("/contacts/%s/activity", url.PathEscape(id)), q, out); err != nil {
		return nil, err
	}
	return out, nil
}
