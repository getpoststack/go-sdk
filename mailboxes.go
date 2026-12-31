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

// MailboxForwardMode is how an auto-forwarded message is rebuilt.
type MailboxForwardMode string

const (
	// MailboxForwardRelay reproduces the original: same subject, same bodies,
	// same attachments, tracking suppressed — only the envelope changes. This
	// is the default, and the mode that matters when something downstream
	// reads the mail with a machine (a helpdesk rule matching on subject or
	// body text stops matching the moment a Fwd: prefix appears).
	MailboxForwardRelay MailboxForwardMode = "relay"
	// MailboxForwardWrapped is the familiar mail-client behaviour: a Fwd:
	// subject and a quoted "Forwarded message" header block above the body.
	MailboxForwardWrapped MailboxForwardMode = "wrapped"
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
	// ForwardTo is the auto-forward destination list, comma-separated. nil or
	// empty means forwarding is off — there is deliberately no separate
	// enabled flag that could disagree with it.
	ForwardTo *string `json:"forwardTo"`
	// ForwardMode is how a forwarded message is rebuilt (relay by default).
	ForwardMode MailboxForwardMode `json:"forwardMode"`
	// ForwardKeepCopy also delivers to this mailbox while forwarding, so it
	// stays an archive of what passed through. True by default.
	ForwardKeepCopy bool `json:"forwardKeepCopy"`
	// SignatureHTML is the sign-off appended to outgoing HTML bodies, or nil.
	// Sanitised server-side on write, so what is read back can carry less
	// markup than was sent.
	SignatureHTML *string `json:"signatureHtml"`
	// SignatureText is the plain-text half, for the text part of a multipart
	// message. The "-- " delimiter is added on send and is not stored here.
	SignatureText *string `json:"signatureText"`
	LastLoginAt   *string `json:"lastLoginAt"`
	CreatedAt     string  `json:"createdAt"`
	UpdatedAt     string  `json:"updatedAt"`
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
	// ForwardTo turns auto-forwarding on: 1–10 comma-separated addresses,
	// every one of which is validated server-side, so a typo in the fifth is
	// a rejected request rather than a recipient silently dropped at send
	// time. Point it at an empty string (poststack.StringPtr("")) to turn
	// forwarding off; nil leaves it unchanged.
	ForwardTo *string `json:"forwardTo,omitempty"`
	// ForwardMode selects how the forwarded message is rebuilt — see
	// MailboxForwardRelay / MailboxForwardWrapped. Empty leaves it unchanged.
	ForwardMode MailboxForwardMode `json:"forwardMode,omitempty"`
	// ForwardKeepCopy also delivers to this mailbox while forwarding. Leave
	// it on unless you really want the mailbox emptied: a forward that
	// silently drains the inbox it forwards from destroys the archive, and
	// nobody notices until they go looking for a message that was never kept.
	ForwardKeepCopy *bool `json:"forwardKeepCopy,omitempty"`
	// SignatureHTML sets the mailbox's sign-off, appended to every message it
	// sends so the identity lives in one place instead of being retyped into
	// each message, where it drifts. Inline CSS only — a <style> block is
	// stripped, and mail clients ignore it anyway. Do not build a signature
	// out of only a logo: most clients block remote images until the recipient
	// allows them, so it arrives as an empty box where a text wordmark would
	// still read. Point it at an empty string to clear it; nil leaves it
	// unchanged.
	SignatureHTML *string `json:"signatureHtml,omitempty"`
	// SignatureText is the plain-text half. Set it — when it is absent the
	// send path falls back to a text rendering of the HTML, which beats an
	// unsigned text part but loses every URL that was hiding behind link
	// text. Omit the "-- " delimiter; it is added on send.
	SignatureText *string `json:"signatureText,omitempty"`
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

// BulkMailboxRow is one row of POST /mailboxes/bulk. Give Password or
// InviteEmail (a set-password link is emailed there), not both.
type BulkMailboxRow struct {
	// Address is the full address, e.g. "anna@acme.dk"; its domain picks the domain.
	Address     string `json:"address"`
	DisplayName string `json:"displayName,omitempty"`
	QuotaBytes  int64  `json:"quotaBytes,omitempty"`
	// Quota is the quota as written ("5", "5 GB", "500 MB"; a bare number is
	// GB). Ignored when QuotaBytes is set.
	Quota string `json:"quota,omitempty"`
	// Aliases are full addresses, or local parts on the mailbox's own domain.
	Aliases     []string `json:"aliases,omitempty"`
	Password    string   `json:"password,omitempty"`
	InviteEmail string   `json:"inviteEmail,omitempty"`
	// Line is your own row number (e.g. a CSV line), echoed back.
	Line int `json:"line,omitempty"`
}

// BulkCreateMailboxesInput is the payload for POST /mailboxes/bulk: Rows
// (up to 200) or CSV, not both.
type BulkCreateMailboxesInput struct {
	Rows   []BulkMailboxRow `json:"rows,omitempty"`
	CSV    string           `json:"csv,omitempty"`
	DryRun bool             `json:"dryRun,omitempty"`
}

// BulkMailboxRowResult is the outcome of one row. Status is "created",
// "ready" (would be created, dry run), "exists" (left alone) or "error".
type BulkMailboxRowResult struct {
	Index      int      `json:"index"`
	Line       *int     `json:"line"`
	Address    string   `json:"address"`
	Status     string   `json:"status"`
	Error      *string  `json:"error"`
	MailboxID  *string  `json:"mailboxId"`
	Aliases    []string `json:"aliases"`
	QuotaBytes *int64   `json:"quotaBytes"`
	Invite     *string  `json:"invite"`
}

// BulkCreateMailboxesResult is the response of POST /mailboxes/bulk.
type BulkCreateMailboxesResult struct {
	DryRun  bool `json:"dryRun"`
	Summary struct {
		Total       int `json:"total"`
		Created     int `json:"created"`
		Ready       int `json:"ready"`
		Exists      int `json:"exists"`
		Failed      int `json:"failed"`
		InvitesSent int `json:"invitesSent"`
	} `json:"summary"`
	Rows []BulkMailboxRowResult `json:"rows"`
}

// BulkCreate provisions many mailboxes at once. One bad row never stops the
// others; read each row's Status. An address that already has a mailbox on
// the team comes back "exists", so re-sending a fixed file is safe.
func (r *MailboxesResource) BulkCreate(ctx context.Context, input *BulkCreateMailboxesInput) (*BulkCreateMailboxesResult, error) {
	out := &BulkCreateMailboxesResult{}
	if err := r.client.post(ctx, "/mailboxes/bulk", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// MailboxInviteResponse is the response of POST /mailboxes/{id}/invite.
type MailboxInviteResponse struct {
	Sent      bool   `json:"sent"`
	ExpiresAt string `json:"expiresAt"`
}

// SendInvite emails a one-time link (valid 7 days) to email with which the
// person chooses the mailbox password and is signed in to webmail.
func (r *MailboxesResource) SendInvite(ctx context.Context, id string, email string) (*MailboxInviteResponse, error) {
	out := &MailboxInviteResponse{}
	body := map[string]string{"email": email}
	if err := r.client.post(ctx, "/mailboxes/"+url.PathEscape(id)+"/invite", body, out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListMailboxesParams is the query set for GET /mailboxes.
type ListMailboxesParams struct {
	Page    *int
	PerPage *int
	// DomainID scopes the list to one domain: its "dom_…" publicId or its
	// numeric id as a string.
	DomainID string
}

func (p *ListMailboxesParams) values() url.Values {
	if p == nil {
		return url.Values{}
	}
	v := listParamsValues(&ListParams{Page: p.Page, PerPage: p.PerPage})
	if p.DomainID != "" {
		v.Set("domain_id", p.DomainID)
	}
	return v
}

// List returns mailboxes, optionally scoped to one domain. params may be nil.
func (r *MailboxesResource) List(ctx context.Context, params *ListMailboxesParams) (*MailboxListResponse, error) {
	out := &MailboxListResponse{}
	if err := r.client.get(ctx, "/mailboxes", params.values(), out); err != nil {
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

// DeletedMailbox is a deleted mailbox that can still be restored.
type DeletedMailbox struct {
	ID              string  `json:"id"`
	EmailAddress    string  `json:"emailAddress"`
	DisplayName     *string `json:"displayName"`
	QuotaBytes      int64   `json:"quotaBytes"`
	DeletedAt       string  `json:"deletedAt"`
	RestorableUntil string  `json:"restorableUntil"`
}

// DeletedMailboxListResponse wraps the deleted mailboxes, newest first.
type DeletedMailboxListResponse struct {
	Data []DeletedMailbox `json:"data"`
}

// ListDeleted lists the deleted mailboxes that can still be restored (30 days).
func (r *MailboxesResource) ListDeleted(ctx context.Context) (*DeletedMailboxListResponse, error) {
	out := &DeletedMailboxListResponse{}
	if err := r.client.get(ctx, "/mailboxes/deleted", nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Restore brings a deleted mailbox back, with its mail and its old password.
func (r *MailboxesResource) Restore(ctx context.Context, id string) (*MailboxResponse, error) {
	out := &MailboxResponse{}
	if err := r.client.post(ctx, fmt.Sprintf("/mailboxes/%s/restore", url.PathEscape(id)), nil, out); err != nil {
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

// MailboxFilterRule is one server-side mail filter (a Sieve rule).
//
// Field is one of from, to, cc, subject, any_recipient. Operator is one of
// contains, not_contains, is, is_not. Action is fileinto (move to the folder
// in ActionArg), addflag (set the IMAP flag in ActionArg, e.g. `\Seen`),
// discard (delete silently) or stop (run no later rules).
type MailboxFilterRule struct {
	PublicID  string  `json:"publicId,omitempty"`
	Position  int     `json:"position,omitempty"`
	Name      string  `json:"name"`
	Field     string  `json:"field"`
	Operator  string  `json:"operator"`
	Value     string  `json:"value"`
	Action    string  `json:"action"`
	ActionArg *string `json:"actionArg,omitempty"`
	// Enabled defaults to true when nil on write.
	Enabled   *bool  `json:"enabled,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

// MailboxFiltersResponse wraps a mailbox's filter set, in run order.
type MailboxFiltersResponse struct {
	Rules []MailboxFilterRule `json:"rules"`
}

// MailboxSignature is a mailbox's sign-off. A nil half means none.
type MailboxSignature struct {
	SignatureHTML *string `json:"signatureHtml"`
	SignatureText *string `json:"signatureText"`
}

// ListFilters returns the mailbox's server-side mail filters, in run order.
func (r *MailboxesResource) ListFilters(ctx context.Context, id string) (*MailboxFiltersResponse, error) {
	out := &MailboxFiltersResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/mailboxes/%s/filters", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// SetFilters REPLACES every filter on the mailbox (max 50). Slice order is run
// order, and an empty slice removes them all — read with ListFilters first.
func (r *MailboxesResource) SetFilters(ctx context.Context, id string, rules []MailboxFilterRule) (*MailboxFiltersResponse, error) {
	if rules == nil {
		rules = []MailboxFilterRule{}
	}
	body := map[string]any{"rules": rules}
	out := &MailboxFiltersResponse{}
	if err := r.client.put(ctx, fmt.Sprintf("/mailboxes/%s/filters", url.PathEscape(id)), body, out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetSignature returns the signature appended to mail the mailbox sends.
func (r *MailboxesResource) GetSignature(ctx context.Context, id string) (*MailboxSignature, error) {
	out := &MailboxSignature{}
	if err := r.client.get(ctx, fmt.Sprintf("/webmail/%s/signature", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// SetSignature replaces both halves of the signature; a nil half clears it.
func (r *MailboxesResource) SetSignature(ctx context.Context, id string, signature *MailboxSignature) (*MailboxSignature, error) {
	out := &MailboxSignature{}
	if err := r.client.put(ctx, fmt.Sprintf("/webmail/%s/signature", url.PathEscape(id)), signature, out); err != nil {
		return nil, err
	}
	return out, nil
}

// MailboxShareAccess is the level of access a mailbox share grants.
type MailboxShareAccess string

const (
	MailboxShareRead  MailboxShareAccess = "read"
	MailboxShareWrite MailboxShareAccess = "write"
	MailboxShareAdmin MailboxShareAccess = "admin"
)

// MailboxShare is one grant on a mailbox, as ListShares returns it.
type MailboxShare struct {
	ID int `json:"id"`
	// SharedWithMailboxID is the internal (numeric) id of the grantee mailbox.
	SharedWithMailboxID int                `json:"sharedWithMailboxId"`
	SharedWithEmail     string             `json:"sharedWithEmail"`
	Access              MailboxShareAccess `json:"access"`
	CreatedAt           string             `json:"createdAt"`
}

// MailboxSharesResponse wraps GET /mailboxes/:id/shares.
type MailboxSharesResponse struct {
	Shares []MailboxShare `json:"shares"`
}

// GrantMailboxShareInput is the payload for POST /mailboxes/:id/shares.
type GrantMailboxShareInput struct {
	// SharedWithMailboxID is the grantee mailbox's publicId ("mb_…").
	SharedWithMailboxID string `json:"sharedWithMailboxId"`
	// Access defaults to read when empty.
	Access MailboxShareAccess `json:"access,omitempty"`
}

// MailboxShareGrant is the stored share row GrantShare creates. Mailbox ids
// here are internal (numeric) ids.
type MailboxShareGrant struct {
	ID                  int                `json:"id"`
	MailboxID           int                `json:"mailboxId"`
	SharedWithMailboxID int                `json:"sharedWithMailboxId"`
	Access              MailboxShareAccess `json:"access"`
	CreatedAt           string             `json:"createdAt"`
	UpdatedAt           string             `json:"updatedAt"`
}

// MailboxShareGrantResponse wraps POST /mailboxes/:id/shares.
type MailboxShareGrantResponse struct {
	Share MailboxShareGrant `json:"share"`
}

// MailboxUnreadItem is one mailbox's cached INBOX unread count.
type MailboxUnreadItem struct {
	MailboxID       int    `json:"mailboxId"`
	MailboxPublicID string `json:"mailboxPublicId"`
	// InboxUnread is nil when the count could not be read.
	InboxUnread *int `json:"inboxUnread"`
}

// MailboxUnreadSummary is the result of Mailboxes.UnreadSummary.
type MailboxUnreadSummary struct {
	Items []MailboxUnreadItem `json:"items"`
}

// ListShares returns who a mailbox (publicId) is shared with.
func (r *MailboxesResource) ListShares(ctx context.Context, id string) (*MailboxSharesResponse, error) {
	out := &MailboxSharesResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/mailboxes/%s/shares", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// GrantShare shares a mailbox (publicId) with another mailbox on the team.
// Sharing with the same mailbox twice is a 409 *Error.
func (r *MailboxesResource) GrantShare(ctx context.Context, id string, input *GrantMailboxShareInput) (*MailboxShareGrantResponse, error) {
	out := &MailboxShareGrantResponse{}
	if err := r.client.post(ctx, fmt.Sprintf("/mailboxes/%s/shares", url.PathEscape(id)), input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// RevokeShare removes the share of mailbox id with targetID (both publicIds).
// Idempotent: revoking a share that does not exist still succeeds.
func (r *MailboxesResource) RevokeShare(ctx context.Context, id, targetID string) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	path := fmt.Sprintf("/mailboxes/%s/shares/%s", url.PathEscape(id), url.PathEscape(targetID))
	if err := r.client.delete(ctx, path, out); err != nil {
		return nil, err
	}
	return out, nil
}

// UnreadSummary returns the cached INBOX unread count of every mailbox on
// the team.
func (r *MailboxesResource) UnreadSummary(ctx context.Context) (*MailboxUnreadSummary, error) {
	out := &MailboxUnreadSummary{}
	if err := r.client.get(ctx, "/mailboxes/unread-summary", nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetSecurity returns the mailbox reader's sign-in security: two-step
// state, passkeys and app passwords.
func (r *MailboxesResource) GetSecurity(ctx context.Context, id string) (map[string]any, error) {
	out := map[string]any{}
	if err := r.client.get(ctx, fmt.Sprintf("/mailboxes/%s/security", url.PathEscape(id)), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ResetTwoFactor turns two-step verification off for the mailbox reader.
func (r *MailboxesResource) ResetTwoFactor(ctx context.Context, id string) (map[string]any, error) {
	out := map[string]any{}
	if err := r.client.post(ctx, fmt.Sprintf("/mailboxes/%s/security/reset-two-factor", url.PathEscape(id)), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// RevokeAppPassword revokes one app password (`map_…`).
func (r *MailboxesResource) RevokeAppPassword(ctx context.Context, id, appPasswordID string) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.delete(ctx, fmt.Sprintf("/mailboxes/%s/app-passwords/%s", url.PathEscape(id), url.PathEscape(appPasswordID)), out); err != nil {
		return nil, err
	}
	return out, nil
}

// RevokeAllAppPasswords revokes every app password of the mailbox.
func (r *MailboxesResource) RevokeAllAppPasswords(ctx context.Context, id string) (int, error) {
	var out struct {
		Revoked int `json:"revoked"`
	}
	if err := r.client.delete(ctx, fmt.Sprintf("/mailboxes/%s/app-passwords", url.PathEscape(id)), &out); err != nil {
		return 0, err
	}
	return out.Revoked, nil
}

// ListSenderRules returns the mailbox's per-sender rules.
func (r *MailboxesResource) ListSenderRules(ctx context.Context, id string) (map[string]any, error) {
	out := map[string]any{}
	if err := r.client.get(ctx, fmt.Sprintf("/mailboxes/%s/sender-rules", url.PathEscape(id)), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// AddSenderRule adds a per-sender rule.
func (r *MailboxesResource) AddSenderRule(ctx context.Context, id string, rule map[string]any) (map[string]any, error) {
	out := map[string]any{}
	if err := r.client.post(ctx, fmt.Sprintf("/mailboxes/%s/sender-rules", url.PathEscape(id)), rule, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// RemoveSenderRule removes a per-sender rule.
func (r *MailboxesResource) RemoveSenderRule(ctx context.Context, id, ruleID string) (map[string]any, error) {
	out := map[string]any{}
	if err := r.client.delete(ctx, fmt.Sprintf("/mailboxes/%s/sender-rules/%s", url.PathEscape(id), url.PathEscape(ruleID)), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// SetCategories turns inbox categories on or off.
func (r *MailboxesResource) SetCategories(ctx context.Context, id string, enabled bool) (map[string]any, error) {
	out := map[string]any{}
	body := map[string]any{"enabled": enabled}
	if err := r.client.put(ctx, fmt.Sprintf("/mailboxes/%s/categories", url.PathEscape(id)), body, &out); err != nil {
		return nil, err
	}
	return out, nil
}
