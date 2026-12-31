package poststack

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// ── Automatic replies ───────────────────────────────────────────────

// MailboxVacation is a mailbox's automatic reply (out of office). Replies come
// from the address the mail was written to, once per sender per IntervalDays,
// and never to lists, bulk mail, other automatic replies, no-reply senders or spam.
type MailboxVacation struct {
	Enabled          bool    `json:"enabled"`
	Active           bool    `json:"active,omitempty"`
	StartsAt         *string `json:"startsAt"`
	EndsAt           *string `json:"endsAt"`
	Subject          string  `json:"subject"`
	BodyHTML         *string `json:"bodyHtml"`
	BodyText         string  `json:"bodyText"`
	Audience         string  `json:"audience,omitempty"`
	ExternalEnabled  bool    `json:"externalEnabled"`
	ExternalSubject  *string `json:"externalSubject"`
	ExternalBodyHTML *string `json:"externalBodyHtml"`
	ExternalBodyText *string `json:"externalBodyText"`
	IntervalDays     int     `json:"intervalDays,omitempty"`
	UpdatedAt        *string `json:"updatedAt,omitempty"`
}

type mailboxVacationResponse struct {
	Vacation MailboxVacation `json:"vacation"`
}

// GetVacation returns the mailbox's automatic reply (off when never set).
func (r *MailboxesResource) GetVacation(ctx context.Context, id string) (*MailboxVacation, error) {
	out := &mailboxVacationResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/mailboxes/%s/vacation", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return &out.Vacation, nil
}

// SetVacation REPLACES the automatic reply. Saving forgets who was already answered.
func (r *MailboxesResource) SetVacation(ctx context.Context, id string, vacation *MailboxVacation) (*MailboxVacation, error) {
	out := &mailboxVacationResponse{}
	if err := r.client.put(ctx, fmt.Sprintf("/mailboxes/%s/vacation", url.PathEscape(id)), vacation, out); err != nil {
		return nil, err
	}
	return &out.Vacation, nil
}

// MailboxIdentity is an address a mailbox may send as.
type MailboxIdentity struct {
	Address       string  `json:"address"`
	DisplayName   *string `json:"displayName"`
	Kind          string  `json:"kind"`
	SendVia       string  `json:"sendVia"`
	GroupName     string  `json:"groupName,omitempty"`
	SignatureHTML *string `json:"signatureHtml"`
	SignatureText *string `json:"signatureText"`
}

// ListIdentities returns every From address the mailbox may use.
func (r *MailboxesResource) ListIdentities(ctx context.Context, id string) ([]MailboxIdentity, error) {
	out := &struct {
		Identities []MailboxIdentity `json:"identities"`
	}{}
	if err := r.client.get(ctx, fmt.Sprintf("/webmail/%s/identities", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out.Identities, nil
}

// MailboxGroupMembership is a group seen from one of its member mailboxes.
type MailboxGroupMembership struct {
	ID          string  `json:"id"`
	Address     string  `json:"address"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	PostPolicy  string  `json:"postPolicy"`
	Role        string  `json:"role"`
	CanSendAs   bool    `json:"canSendAs"`
	MemberCount int     `json:"memberCount"`
}

// ListGroups returns the groups the mailbox belongs to.
func (r *MailboxesResource) ListGroups(ctx context.Context, id string) ([]MailboxGroupMembership, error) {
	out := &struct {
		Groups []MailboxGroupMembership `json:"groups"`
	}{}
	if err := r.client.get(ctx, fmt.Sprintf("/webmail/%s/groups", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out.Groups, nil
}

// ── Groups ──────────────────────────────────────────────────────────

// MailGroupsResource exposes /mail-groups: one address on your domain that
// delivers to team mailboxes and outside addresses.
type MailGroupsResource struct {
	client *Client
}

// MailGroupMember is a team mailbox (MailboxID set) or an outside address.
type MailGroupMember struct {
	ID          int     `json:"id,omitempty"`
	Kind        string  `json:"kind,omitempty"`
	Address     string  `json:"address,omitempty"`
	MailboxID   *string `json:"mailboxId,omitempty"`
	DisplayName *string `json:"displayName,omitempty"`
	Role        string  `json:"role,omitempty"`
	CanSendAs   bool    `json:"canSendAs"`
}

// MailGroup is a group address; Members is filled by Get and the mutations.
type MailGroup struct {
	ID               string            `json:"id"`
	Address          string            `json:"address"`
	Name             string            `json:"name"`
	Description      *string           `json:"description"`
	DomainID         string            `json:"domainId"`
	PostPolicy       string            `json:"postPolicy"`
	ReplyTo          string            `json:"replyTo"`
	SubjectPrefix    *string           `json:"subjectPrefix"`
	ArchiveMailboxID *string           `json:"archiveMailboxId"`
	MemberCount      int               `json:"memberCount"`
	CreatedAt        string            `json:"createdAt"`
	UpdatedAt        string            `json:"updatedAt"`
	Members          []MailGroupMember `json:"members,omitempty"`
}

// MailGroupListResponse is a page of groups.
type MailGroupListResponse struct {
	Data []MailGroup     `json:"data"`
	Meta *PaginationMeta `json:"meta"`
}

// CreateMailGroupInput creates a group on a verified domain with inbound mail on.
type CreateMailGroupInput struct {
	DomainID         string            `json:"domainId"`
	LocalPart        string            `json:"localPart"`
	Name             string            `json:"name"`
	Description      *string           `json:"description,omitempty"`
	PostPolicy       string            `json:"postPolicy,omitempty"`
	ReplyTo          string            `json:"replyTo,omitempty"`
	SubjectPrefix    *string           `json:"subjectPrefix,omitempty"`
	ArchiveMailboxID *string           `json:"archiveMailboxId,omitempty"`
	Members          []MailGroupMember `json:"members,omitempty"`
}

// UpdateMailGroupInput changes a group; nil fields are left alone.
type UpdateMailGroupInput struct {
	Name             *string `json:"name,omitempty"`
	Description      *string `json:"description,omitempty"`
	PostPolicy       *string `json:"postPolicy,omitempty"`
	ReplyTo          *string `json:"replyTo,omitempty"`
	SubjectPrefix    *string `json:"subjectPrefix,omitempty"`
	ArchiveMailboxID *string `json:"archiveMailboxId,omitempty"`
}

type mailGroupResponse struct {
	Group MailGroup `json:"group"`
}

func groupPath(id string, rest string) string {
	return fmt.Sprintf("/mail-groups/%s%s", url.PathEscape(id), rest)
}

// List returns a page of groups.
func (r *MailGroupsResource) List(ctx context.Context, params *ListParams) (*MailGroupListResponse, error) {
	q := url.Values{}
	if params != nil {
		if params.Page != nil {
			q.Set("page", strconv.Itoa(*params.Page))
		}
		if params.PerPage != nil {
			q.Set("per_page", strconv.Itoa(*params.PerPage))
		}
	}
	out := &MailGroupListResponse{}
	if err := r.client.get(ctx, "/mail-groups", q, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *MailGroupsResource) one(err error, out *mailGroupResponse) (*MailGroup, error) {
	if err != nil {
		return nil, err
	}
	return &out.Group, nil
}

// Get returns a group and its members.
func (r *MailGroupsResource) Get(ctx context.Context, id string) (*MailGroup, error) {
	out := &mailGroupResponse{}
	return r.one(r.client.get(ctx, groupPath(id, ""), nil, out), out)
}

// Create creates a group.
func (r *MailGroupsResource) Create(ctx context.Context, input *CreateMailGroupInput) (*MailGroup, error) {
	out := &mailGroupResponse{}
	return r.one(r.client.post(ctx, "/mail-groups", input, out), out)
}

// Update changes a group's settings.
func (r *MailGroupsResource) Update(ctx context.Context, id string, input *UpdateMailGroupInput) (*MailGroup, error) {
	out := &mailGroupResponse{}
	return r.one(r.client.patch(ctx, groupPath(id, ""), input, out), out)
}

// Delete deletes a group; its address stops receiving mail.
func (r *MailGroupsResource) Delete(ctx context.Context, id string) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.delete(ctx, groupPath(id, ""), out); err != nil {
		return nil, err
	}
	return out, nil
}

// AddMembers adds team mailboxes (MailboxID) or outside addresses (Address).
func (r *MailGroupsResource) AddMembers(ctx context.Context, id string, members []MailGroupMember) (*MailGroup, error) {
	out := &mailGroupResponse{}
	return r.one(r.client.post(ctx, groupPath(id, "/members"), map[string]any{"members": members}, out), out)
}

// UpdateMember changes a member's role and/or send-as permission.
func (r *MailGroupsResource) UpdateMember(ctx context.Context, id string, memberID int, role *string, canSendAs *bool) (*MailGroup, error) {
	body := map[string]any{}
	if role != nil {
		body["role"] = *role
	}
	if canSendAs != nil {
		body["canSendAs"] = *canSendAs
	}
	out := &mailGroupResponse{}
	return r.one(r.client.patch(ctx, groupPath(id, "/members/"+strconv.Itoa(memberID)), body, out), out)
}

// RemoveMember removes a member.
func (r *MailGroupsResource) RemoveMember(ctx context.Context, id string, memberID int) (*MailGroup, error) {
	out := &mailGroupResponse{}
	return r.one(r.client.delete(ctx, groupPath(id, "/members/"+strconv.Itoa(memberID)), out), out)
}
