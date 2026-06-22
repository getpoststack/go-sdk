package poststack

import (
	"context"
	"fmt"
	"net/url"
)

// MailboxesResource exposes /mailboxes endpoints.
type MailboxesResource struct {
	client *Client
}

// MailboxStatus is the lifecycle state of a mailbox.
type MailboxStatus string

const (
	MailboxActive    MailboxStatus = "active"
	MailboxSuspended MailboxStatus = "suspended"
	MailboxDeleted   MailboxStatus = "deleted"
)

// Mailbox is an IMAP/SMTP mailbox record.
type Mailbox struct {
	ID int `json:"id"`
	// PublicID is the stable identifier (`mb_…`) — pass it to
	// Get/Update/Delete/ChangePassword.
	PublicID       string        `json:"publicId"`
	TeamID         int           `json:"teamId"`
	DomainID       int           `json:"domainId"`
	EmailAddress   string        `json:"emailAddress"`
	DisplayName    *string       `json:"displayName"`
	QuotaBytes     int64         `json:"quotaBytes"`
	Status         MailboxStatus `json:"status"`
	WebhookEnabled bool          `json:"webhookEnabled"`
	LastLoginAt    *string       `json:"lastLoginAt"`
	CreatedAt      string        `json:"createdAt"`
	UpdatedAt      string        `json:"updatedAt"`
}

// MailboxAlias is an alias that forwards to a real mailbox.
type MailboxAlias struct {
	ID                   int    `json:"id"`
	TeamID               int    `json:"teamId"`
	DomainID             int    `json:"domainId"`
	AliasAddress         string `json:"aliasAddress"`
	DestinationMailboxID int    `json:"destinationMailboxId"`
	CreatedAt            string `json:"createdAt"`
}

// CreateMailboxInput is the payload for POST /mailboxes.
type CreateMailboxInput struct {
	DomainID       int    `json:"domainId"`
	LocalPart      string `json:"localPart"`
	Password       string `json:"password"`
	DisplayName    string `json:"displayName,omitempty"`
	QuotaBytes     *int64 `json:"quotaBytes,omitempty"`
	WebhookEnabled *bool  `json:"webhookEnabled,omitempty"`
}

// UpdateMailboxInput is the payload for PATCH /mailboxes/:id.
//
// DisplayName uses a double-pointer so callers can distinguish between
// "leave unchanged" (nil) and "explicitly null" (non-nil pointer to nil
// string). For simplicity, we expose a plain *string here — pass an empty
// string to clear the display name.
type UpdateMailboxInput struct {
	DisplayName    *string       `json:"displayName,omitempty"`
	QuotaBytes     *int64        `json:"quotaBytes,omitempty"`
	Status         MailboxStatus `json:"status,omitempty"` // "active" | "suspended"
	WebhookEnabled *bool         `json:"webhookEnabled,omitempty"`
}

// CreateMailboxAliasInput is the payload for POST /mailboxes/aliases.
type CreateMailboxAliasInput struct {
	DomainID             int    `json:"domainId"`
	LocalPart            string `json:"localPart"`
	DestinationMailboxID int    `json:"destinationMailboxId"`
}

// MailboxResponse wraps a single-mailbox result.
type MailboxResponse struct {
	Mailbox Mailbox `json:"mailbox"`
}

// MailboxAliasResponse wraps a single-alias result.
type MailboxAliasResponse struct {
	Alias MailboxAlias `json:"alias"`
}

// MailboxListResponse wraps a paginated mailbox collection.
type MailboxListResponse struct {
	Data []Mailbox      `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

// MailboxAliasListResponse wraps a paginated alias collection.
type MailboxAliasListResponse struct {
	Data []MailboxAlias `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

// Create provisions a new mailbox.
func (r *MailboxesResource) Create(ctx context.Context, input *CreateMailboxInput) (*MailboxResponse, error) {
	out := &MailboxResponse{}
	if err := r.client.post(ctx, "/mailboxes", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// List returns all mailboxes.
func (r *MailboxesResource) List(ctx context.Context, params *ListParams) (*MailboxListResponse, error) {
	out := &MailboxListResponse{}
	if err := r.client.get(ctx, "/mailboxes", listParamsValues(params), out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get fetches a single mailbox by its publicId (e.g. "mb_...").
func (r *MailboxesResource) Get(ctx context.Context, id string) (*MailboxResponse, error) {
	out := &MailboxResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/mailboxes/%s", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Update modifies a mailbox by its publicId.
func (r *MailboxesResource) Update(ctx context.Context, id string, input *UpdateMailboxInput) (*MailboxResponse, error) {
	out := &MailboxResponse{}
	if err := r.client.patch(ctx, fmt.Sprintf("/mailboxes/%s", url.PathEscape(id)), input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Delete removes a mailbox by its publicId.
func (r *MailboxesResource) Delete(ctx context.Context, id string) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.delete(ctx, fmt.Sprintf("/mailboxes/%s", url.PathEscape(id)), out); err != nil {
		return nil, err
	}
	return out, nil
}

// ChangePassword rotates the mailbox password (mailbox addressed by publicId).
func (r *MailboxesResource) ChangePassword(ctx context.Context, id string, password string) (*SuccessResponse, error) {
	body := map[string]string{"password": password}
	out := &SuccessResponse{}
	if err := r.client.post(ctx, fmt.Sprintf("/mailboxes/%s/password", url.PathEscape(id)), body, out); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateAlias creates a forwarding alias.
func (r *MailboxesResource) CreateAlias(ctx context.Context, input *CreateMailboxAliasInput) (*MailboxAliasResponse, error) {
	out := &MailboxAliasResponse{}
	if err := r.client.post(ctx, "/mailboxes/aliases", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListAliases returns all aliases.
func (r *MailboxesResource) ListAliases(ctx context.Context, params *ListParams) (*MailboxAliasListResponse, error) {
	out := &MailboxAliasListResponse{}
	if err := r.client.get(ctx, "/mailboxes/aliases", listParamsValues(params), out); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteAlias removes an alias.
func (r *MailboxesResource) DeleteAlias(ctx context.Context, id int) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.delete(ctx, fmt.Sprintf("/mailboxes/aliases/%d", id), out); err != nil {
		return nil, err
	}
	return out, nil
}
