package poststack

import (
	"context"
	"fmt"
	"net/url"
)

// SuppressionsResource exposes /suppressions endpoints.
type SuppressionsResource struct {
	client *Client
}

// SuppressionReason identifies why an address was suppressed.
type SuppressionReason string

const (
	SuppressionHardBounce  SuppressionReason = "hard_bounce"
	SuppressionComplaint   SuppressionReason = "complaint"
	SuppressionManual      SuppressionReason = "manual"
	SuppressionUnsubscribe SuppressionReason = "unsubscribe"
	// Set by PostStack only: repeated soft bounces, and a sunset policy with
	// action "unsubscribe" (marketing mail only).
	SuppressionRepeatedSoftBounce SuppressionReason = "repeated_soft_bounce"
	SuppressionInactive           SuppressionReason = "inactive"
)

// Suppression is a suppressed recipient record.
type Suppression struct {
	ID        int               `json:"id"`
	Email     string            `json:"email"`
	Reason    SuppressionReason `json:"reason"`
	CreatedAt string            `json:"createdAt"`
}

// AddSuppressionInput is the payload for POST /suppressions. Reason is
// required by the API (hard_bounce, complaint, unsubscribe or manual).
type AddSuppressionInput struct {
	Email  string            `json:"email"`
	Reason SuppressionReason `json:"reason"`
}

// SuppressionListResponse wraps a paginated suppression collection.
type SuppressionListResponse struct {
	Data []Suppression  `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

// List returns all suppressions.
func (r *SuppressionsResource) List(ctx context.Context, params *ListParams) (*SuppressionListResponse, error) {
	out := &SuppressionListResponse{}
	if err := r.client.get(ctx, "/suppressions", listParamsValues(params), out); err != nil {
		return nil, err
	}
	return out, nil
}

// Add suppresses an email address.
func (r *SuppressionsResource) Add(ctx context.Context, input *AddSuppressionInput) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.post(ctx, "/suppressions", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Remove lifts a suppression for the given email.
func (r *SuppressionsResource) Remove(ctx context.Context, email string) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.delete(ctx, fmt.Sprintf("/suppressions/%s", url.PathEscape(email)), out); err != nil {
		return nil, err
	}
	return out, nil
}

// SuppressionStats counts the list by reason.
type SuppressionStats struct {
	HardBounce         int `json:"hard_bounce"`
	Complaint          int `json:"complaint"`
	Manual             int `json:"manual"`
	Unsubscribe        int `json:"unsubscribe"`
	RepeatedSoftBounce int `json:"repeated_soft_bounce"`
	Inactive           int `json:"inactive"`
	Total              int `json:"total"`
}

// Stats returns the suppression list's counts by reason.
func (r *SuppressionsResource) Stats(ctx context.Context) (*SuppressionStats, error) {
	var out struct {
		Stats SuppressionStats `json:"stats"`
	}
	if err := r.client.get(ctx, "/suppressions/stats", nil, &out); err != nil {
		return nil, err
	}
	return &out.Stats, nil
}

// SuppressionImportEntry is one address to suppress.
type SuppressionImportEntry struct {
	Email  string            `json:"email"`
	Reason SuppressionReason `json:"reason"`
}

// SuppressionImportResult says what Import did.
type SuppressionImportResult struct {
	Added   int      `json:"added"`
	Skipped int      `json:"skipped"`
	Invalid []string `json:"invalid"`
}

// Import suppresses up to 10,000 addresses; already-listed ones are skipped.
func (r *SuppressionsResource) Import(ctx context.Context, entries []SuppressionImportEntry) (*SuppressionImportResult, error) {
	out := &SuppressionImportResult{}
	body := map[string]any{"entries": entries}
	if err := r.client.post(ctx, "/suppressions/import", body, out); err != nil {
		return nil, err
	}
	return out, nil
}

// ExportCSV returns the whole list as CSV.
func (r *SuppressionsResource) ExportCSV(ctx context.Context) ([]byte, error) {
	var out []byte
	if err := r.client.get(ctx, "/suppressions/export", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}
