package poststack

import (
	"context"
	"fmt"
)

// APIKeysResource exposes /api-keys endpoints.
type APIKeysResource struct {
	client *Client
}

// APIKeyPermission is the scope of an API key.
type APIKeyPermission string

const (
	APIKeyPermissionFullAccess    APIKeyPermission = "full_access"
	APIKeyPermissionSendingAccess APIKeyPermission = "sending_access"
	// APIKeyPermissionCustom holds exactly the scopes given with it.
	APIKeyPermissionCustom APIKeyPermission = "custom"
)

// APIKeyMode indicates whether an API key is live or test.
type APIKeyMode string

const (
	APIKeyModeLive APIKeyMode = "live"
	APIKeyModeTest APIKeyMode = "test"
)

// APIKey is an API-key record.
//
// Key is the plaintext secret and is only populated on responses from
// Create and Rotate — the server keeps only a peppered hash and cannot
// re-issue. List/Get responses leave Key empty.
type APIKey struct {
	ID         int              `json:"id"`
	Name       string           `json:"name"`
	KeyPrefix  string           `json:"keyPrefix"`
	Permission APIKeyPermission `json:"permission"`
	Scopes     []string         `json:"scopes,omitempty"`
	AllowedIPs []string         `json:"allowedIps,omitempty"`
	Mode       APIKeyMode       `json:"mode"`
	DomainID   *int             `json:"domainId"`
	LastUsedAt *string          `json:"lastUsedAt,omitempty"`
	ExpiresAt  *string          `json:"expiresAt,omitempty"`
	CreatedAt  string           `json:"createdAt"`
	Key        string           `json:"key,omitempty"`
}

// CreateAPIKeyInput is the payload for POST /api-keys.
type CreateAPIKeyInput struct {
	Name       string           `json:"name"`
	Permission APIKeyPermission `json:"permission"`
	// Scopes is required with APIKeyPermissionCustom, and only allowed there.
	Scopes []string `json:"scopes,omitempty"`
	// AllowedIPs are the addresses and CIDR ranges the key works from.
	AllowedIPs []string `json:"allowed_ips,omitempty"`
	// ExpiresAt is the RFC 3339 time the key stops working.
	ExpiresAt string     `json:"expires_at,omitempty"`
	Mode      APIKeyMode `json:"mode,omitempty"`
	DomainID  string     `json:"domain_id,omitempty"`
	// AllowFullAccess must be true to mint a full_access key when the
	// calling key is itself full_access (it guards against runaway
	// delegation). Ignored for dashboard sessions.
	AllowFullAccess bool `json:"allow_full_access,omitempty"`
}

// APIKeyListResponse wraps the list-keys result.
type APIKeyListResponse struct {
	Keys []APIKey `json:"keys"`
}

// Create mints a new API key.
func (r *APIKeysResource) Create(ctx context.Context, input *CreateAPIKeyInput) (*APIKey, error) {
	out := &APIKey{}
	if err := r.client.post(ctx, "/api-keys", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// List returns every API key on the team. The endpoint does not paginate.
func (r *APIKeysResource) List(ctx context.Context) (*APIKeyListResponse, error) {
	out := &APIKeyListResponse{}
	if err := r.client.get(ctx, "/api-keys", nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get fetches a single API-key record.
func (r *APIKeysResource) Get(ctx context.Context, id int) (*APIKey, error) {
	out := &APIKey{}
	if err := r.client.get(ctx, fmt.Sprintf("/api-keys/%d", id), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Revoke deletes / disables an API key.
func (r *APIKeysResource) Revoke(ctx context.Context, id int) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.delete(ctx, fmt.Sprintf("/api-keys/%d", id), out); err != nil {
		return nil, err
	}
	return out, nil
}

// Rotate atomically replaces an API key's secret. The returned APIKey
// carries the new plaintext Key — store it immediately, this is the only
// time it's exposed. Name, permission, mode, and domain are preserved.
func (r *APIKeysResource) Rotate(ctx context.Context, id int) (*APIKey, error) {
	out := &APIKey{}
	if err := r.client.post(ctx, fmt.Sprintf("/api-keys/%d/rotate", id), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}
