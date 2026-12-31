package poststack

import (
	"context"
	"net/url"
)

// MailArchiveResource exposes /mail-archive: retention policies and legal
// holds for hosted mailboxes.
//
// A policy (the team default, or one domain's) keeps a copy of every message
// into and out of the covered mailboxes for RetentionYears, whatever is
// deleted in the mailboxes. A legal hold keeps what it covers past any
// retention, archives its mailboxes even without a policy, and stops its
// mailboxes and domains from being deleted. Needs the mail-archive:manage
// scope (a full-access key not restricted to a domain or brand). Every call
// is written to the team's audit log.
type MailArchiveResource struct {
	client *Client
}

// MailArchiveDomainRef names a domain.
type MailArchiveDomainRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// MailArchivePolicy is one retention policy.
type MailArchivePolicy struct {
	ID string `json:"id"`
	// Domain is nil for the team's default policy.
	Domain *MailArchiveDomainRef `json:"domain"`
	// RetentionYears is nil for "forever".
	RetentionYears *int `json:"retentionYears"`
	// Locked: the policy can be made longer but never shorter, nor removed.
	Locked    bool    `json:"locked"`
	LockedAt  *string `json:"lockedAt"`
	CreatedAt string  `json:"createdAt"`
	UpdatedAt string  `json:"updatedAt"`
}

// MailArchiveHold is a legal hold.
type MailArchiveHold struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Reason *string `json:"reason"`
	// Scope is "team", "domain" or "mailbox".
	Scope  string `json:"scope"`
	Domain *struct {
		ID   *string `json:"id"`
		Name string  `json:"name"`
	} `json:"domain"`
	Mailbox     *string `json:"mailbox"`
	Active      bool    `json:"active"`
	CreatedAt   string  `json:"createdAt"`
	ReleasedAt  *string `json:"releasedAt"`
	ReleaseNote *string `json:"releaseNote"`
}

// MailArchiveMessage is one archived message's index entry.
type MailArchiveMessage struct {
	ID         string   `json:"id"`
	MessageID  *string  `json:"messageId"`
	Subject    *string  `json:"subject"`
	From       *string  `json:"from"`
	Recipients []string `json:"recipients"`
	SentAt     *string  `json:"sentAt"`
	ArchivedAt string   `json:"archivedAt"`
	SizeBytes  int64    `json:"sizeBytes"`
	Mailboxes  []struct {
		Address string `json:"address"`
		// Source is "received" / "sent" (copied as the mail went in or out)
		// or "mailbox" (found in the mailbox).
		Source     string  `json:"source"`
		Folder     *string `json:"folder"`
		ReceivedAt string  `json:"receivedAt"`
	} `json:"mailboxes"`
	Held bool `json:"held"`
}

// MailArchiveOverview is GET /mail-archive.
type MailArchiveOverview struct {
	Eligible bool                `json:"eligible"`
	Enabled  bool                `json:"enabled"`
	Policies []MailArchivePolicy `json:"policies"`
	Holds    []MailArchiveHold   `json:"holds"`
	Totals   struct {
		Messages    int64 `json:"messages"`
		Bytes       int64 `json:"bytes"`
		StoredBytes int64 `json:"storedBytes"`
	} `json:"totals"`
	Mailboxes []struct {
		Address        string  `json:"address"`
		RetentionYears *int    `json:"retentionYears"`
		Held           bool    `json:"held"`
		BackfilledAt   *string `json:"backfilledAt"`
		LastSweptAt    *string `json:"lastSweptAt"`
		Sweeping       bool    `json:"sweeping"`
		LastError      *string `json:"lastError"`
	} `json:"mailboxes"`
}

// SetMailArchivePolicyInput is the body of SetPolicy. RetentionYears nil =
// forever. DomainID empty = the team default. Lock is permanent.
type SetMailArchivePolicyInput struct {
	DomainID       string `json:"domainId,omitempty"`
	RetentionYears *int   `json:"retentionYears"`
	Lock           bool   `json:"lock,omitempty"`
}

// PlaceMailArchiveHoldInput is the body of PlaceHold.
type PlaceMailArchiveHoldInput struct {
	Name   string `json:"name"`
	Reason string `json:"reason,omitempty"`
	// Scope is "team", "domain" (with DomainID) or "mailbox" (with Mailbox).
	Scope    string `json:"scope"`
	DomainID string `json:"domainId,omitempty"`
	Mailbox  string `json:"mailbox,omitempty"`
}

// MailArchiveSearch filters a search or an export.
type MailArchiveSearch struct {
	Q, Mailbox, From, To string
	// After and Before are YYYY-MM-DD.
	After, Before string
	Cursor        string
	Limit         int
}

func (s *MailArchiveSearch) values(paging bool) url.Values {
	q := url.Values{}
	if s == nil {
		return q
	}
	set := func(k, v string) {
		if v != "" {
			q.Set(k, v)
		}
	}
	set("q", s.Q)
	set("mailbox", s.Mailbox)
	set("from", s.From)
	set("to", s.To)
	set("after", s.After)
	set("before", s.Before)
	if paging {
		set("cursor", s.Cursor)
		if s.Limit > 0 {
			q.Set("limit", itoa(s.Limit))
		}
	}
	return q
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// Get returns the policies, holds, totals and covered mailboxes.
func (r *MailArchiveResource) Get(ctx context.Context) (*MailArchiveOverview, error) {
	out := &MailArchiveOverview{}
	if err := r.client.get(ctx, "/mail-archive", nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// SetPolicy creates or changes the team default or one domain's policy.
func (r *MailArchiveResource) SetPolicy(ctx context.Context, input *SetMailArchivePolicyInput) (*MailArchivePolicy, error) {
	out := &struct {
		Policy MailArchivePolicy `json:"policy"`
	}{}
	if err := r.client.put(ctx, "/mail-archive/policies", input, out); err != nil {
		return nil, err
	}
	return &out.Policy, nil
}

// DeletePolicy removes an unlocked policy.
func (r *MailArchiveResource) DeletePolicy(ctx context.Context, id string) error {
	return r.client.delete(ctx, "/mail-archive/policies/"+url.PathEscape(id), nil)
}

// PlaceHold places a legal hold.
func (r *MailArchiveResource) PlaceHold(ctx context.Context, input *PlaceMailArchiveHoldInput) (*MailArchiveHold, error) {
	out := &struct {
		Hold MailArchiveHold `json:"hold"`
	}{}
	if err := r.client.post(ctx, "/mail-archive/holds", input, out); err != nil {
		return nil, err
	}
	return &out.Hold, nil
}

// ReleaseHold releases a legal hold; it stays on record.
func (r *MailArchiveResource) ReleaseHold(ctx context.Context, id, note string) (*MailArchiveHold, error) {
	out := &struct {
		Hold MailArchiveHold `json:"hold"`
	}{}
	body := map[string]string{}
	if note != "" {
		body["note"] = note
	}
	if err := r.client.post(ctx, "/mail-archive/holds/"+url.PathEscape(id)+"/release", body, out); err != nil {
		return nil, err
	}
	return &out.Hold, nil
}

// Sweep archives the covered mailboxes' current mail now (or one mailbox's,
// by address or id). It returns how many mailboxes were queued.
func (r *MailArchiveResource) Sweep(ctx context.Context, mailbox string) (int, error) {
	out := &struct {
		Queued int `json:"queued"`
	}{}
	body := map[string]string{}
	if mailbox != "" {
		body["mailbox"] = mailbox
	}
	if err := r.client.post(ctx, "/mail-archive/sweep", body, out); err != nil {
		return 0, err
	}
	return out.Queued, nil
}

// MailArchiveSearchResult is one page of a search.
type MailArchiveSearchResult struct {
	Messages   []MailArchiveMessage `json:"messages"`
	NextCursor *string              `json:"nextCursor"`
}

// Search searches the archive, newest first.
func (r *MailArchiveResource) Search(ctx context.Context, s *MailArchiveSearch) (*MailArchiveSearchResult, error) {
	out := &MailArchiveSearchResult{}
	if err := r.client.get(ctx, "/mail-archive/messages", s.values(true), out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetMessage returns one archived message's index entry.
func (r *MailArchiveResource) GetMessage(ctx context.Context, id string) (*MailArchiveMessage, error) {
	out := &struct {
		Message MailArchiveMessage `json:"message"`
	}{}
	if err := r.client.get(ctx, "/mail-archive/messages/"+url.PathEscape(id), nil, out); err != nil {
		return nil, err
	}
	return &out.Message, nil
}

// DownloadMessage returns the message exactly as archived (.eml bytes).
func (r *MailArchiveResource) DownloadMessage(ctx context.Context, id string) ([]byte, error) {
	var out []byte
	if err := r.client.get(ctx, "/mail-archive/messages/"+url.PathEscape(id)+"/raw", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Export returns everything the search matches as one mbox file (at most
// 50 000 messages). The body is held in memory; for very large exports use
// the HTTP endpoint directly and stream it to disk.
func (r *MailArchiveResource) Export(ctx context.Context, s *MailArchiveSearch) ([]byte, error) {
	var out []byte
	if err := r.client.get(ctx, "/mail-archive/export", s.values(false), &out); err != nil {
		return nil, err
	}
	return out, nil
}
