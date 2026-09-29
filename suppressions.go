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
