package poststack

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// DomainsResource exposes /domains endpoints.
type DomainsResource struct {
	client *Client
}

// DomainStatus is the verification state of a domain.
type DomainStatus string

const (
	DomainStatusPending  DomainStatus = "pending"
	DomainStatusVerified DomainStatus = "verified"
	DomainStatusFailed   DomainStatus = "failed"
)

// TLSMode controls outbound TLS posture for a domain.
type TLSMode string

const (
	TLSModeOpportunistic TLSMode = "opportunistic"
	TLSModeEnforced      TLSMode = "enforced"
)

// Region is a PostStack sending region.
type Region string

const (
	RegionEUWest1      Region = "eu-west-1"
	RegionUSEast1      Region = "us-east-1"
	RegionSAEast1      Region = "sa-east-1"
	RegionAPNortheast1 Region = "ap-northeast-1"
)

// DNSRecordType is the DNS record type exposed by the domain verification API.
type DNSRecordType string

const (
	DNSRecordTXT   DNSRecordType = "TXT"
	DNSRecordCNAME DNSRecordType = "CNAME"
	DNSRecordMX    DNSRecordType = "MX"
	DNSRecordSRV   DNSRecordType = "SRV"
)

// DNSPurpose indicates which verification role a DNS record serves.
type DNSPurpose string

const (
	DNSPurposeSPF        DNSPurpose = "spf"
	DNSPurposeDKIM       DNSPurpose = "dkim"
	DNSPurposeDMARC      DNSPurpose = "dmarc"
	DNSPurposeReturnPath DNSPurpose = "return_path"
	DNSPurposeMX         DNSPurpose = "mx"
	DNSPurposeIMAP       DNSPurpose = "imap"
	// DNSPurposeWebmail is the CNAME that points the domain's own webmail
	// address (WebmailHost) at webmail.poststack.dev.
	DNSPurposeWebmail DNSPurpose = "webmail"
)

// DNSRecord is a single DNS entry required for domain verification.
type DNSRecord struct {
	Type     DNSRecordType `json:"type"`
	Name     string        `json:"name"`
	Value    string        `json:"value"`
	Purpose  DNSPurpose    `json:"purpose"`
	Verified bool          `json:"verified"`
}

// Domain is a sending-domain record.
type Domain struct {
	ID            int          `json:"id"`
	PublicID      string       `json:"publicId"`
	Name          string       `json:"name"`
	Status        DomainStatus `json:"status"`
	Region        Region       `json:"region"`
	DNSRecords    []DNSRecord  `json:"dnsRecords"`
	OpenTracking  bool         `json:"openTracking"`
	ClickTracking bool         `json:"clickTracking"`
	CatchAll      bool         `json:"catchAll"`
	TLSMode       TLSMode      `json:"tlsMode"`
	// TrackingDomain is the custom open/click tracking host, if any.
	TrackingDomain *string `json:"trackingDomain"`
	// WebmailHost is the domain's own webmail address (e.g.
	// mail.example.com), if any.
	WebmailHost *string `json:"webmailHost"`
	// WebmailHostReadyAt is when WebmailHost first answered over HTTPS; nil
	// until it is live.
	WebmailHostReadyAt *string `json:"webmailHostReadyAt"`
	InboundEnabled     bool    `json:"inboundEnabled"`
	// StreamPreference: any | transactional | marketing | notification.
	StreamPreference string  `json:"streamPreference"`
	BimiLogoURL      *string `json:"bimiLogoUrl"`
	VerifiedAt       string  `json:"verifiedAt,omitempty"`
	CreatedAt        string  `json:"createdAt"`
}

// CreateDomainInput is the payload for POST /domains.
type CreateDomainInput struct {
	Name             string  `json:"name"`
	Region           Region  `json:"region,omitempty"`
	CustomReturnPath string  `json:"custom_return_path,omitempty"`
	OpenTracking     *bool   `json:"open_tracking,omitempty"`
	ClickTracking    *bool   `json:"click_tracking,omitempty"`
	TLSMode          TLSMode `json:"tls_mode,omitempty"`
}

// UpdateDomainInput is the payload for PATCH /domains/:id.
type UpdateDomainInput struct {
	OpenTracking  *bool   `json:"open_tracking,omitempty"`
	ClickTracking *bool   `json:"click_tracking,omitempty"`
	TLSMode       TLSMode `json:"tls_mode,omitempty"`
	// TrackingDomain is a custom host for open/click tracking links.
	TrackingDomain string `json:"tracking_domain,omitempty"`
	// WebmailHost is the domain's own webmail address, a hostname under the
	// domain (e.g. mail.example.com). Only accepted on a verified domain;
	// publish the "webmail" CNAME it adds to DNSRecords.
	WebmailHost    string `json:"webmail_host,omitempty"`
	InboundEnabled *bool  `json:"inbound_enabled,omitempty"`
	CatchAll       *bool  `json:"catch_all,omitempty"`
	// CatchAllMailboxID is the internal (numeric) id of the mailbox that
	// receives catch-all mail; it must be an active mailbox on this domain.
	CatchAllMailboxID *int `json:"catch_all_mailbox_id,omitempty"`
	// StreamPreference: any | transactional | marketing | notification.
	StreamPreference string `json:"stream_preference,omitempty"`
	// BimiLogoURL is an https URL of the BIMI SVG logo.
	BimiLogoURL string `json:"bimi_logo_url,omitempty"`
	// Clear* send null, removing the tracking domain, webmail address,
	// catch-all mailbox or BIMI logo.
	ClearTrackingDomain    bool `json:"-"`
	ClearWebmailHost       bool `json:"-"`
	ClearCatchAllMailboxID bool `json:"-"`
	ClearBimiLogoURL       bool `json:"-"`
}

// MarshalJSON sends null for the Clear flags.
func (in UpdateDomainInput) MarshalJSON() ([]byte, error) {
	type plain UpdateDomainInput
	return marshalWithNulls(plain(in), map[string]bool{
		"tracking_domain":      in.ClearTrackingDomain,
		"webmail_host":         in.ClearWebmailHost,
		"catch_all_mailbox_id": in.ClearCatchAllMailboxID,
		"bimi_logo_url":        in.ClearBimiLogoURL,
	})
}

// DomainListResponse is the result of GET /domains: every domain on the
// team, unpaginated.
type DomainListResponse struct {
	Domains []Domain `json:"domains"`
}

// domainEnvelope unwraps the API's `{ "domain": ... }` response shape.
type domainEnvelope struct {
	Domain Domain `json:"domain"`
}

// DmarcReport is a single received DMARC aggregate report.
type DmarcReport struct {
	ID              int            `json:"id"`
	ReportID        string         `json:"reportId"`
	OrgName         string         `json:"orgName"`
	Email           *string        `json:"email"`
	DateRangeStart  *string        `json:"dateRangeStart"`
	DateRangeEnd    *string        `json:"dateRangeEnd"`
	Domain          string         `json:"domain"`
	PolicyPublished map[string]any `json:"policyPublished"`
	Status          string         `json:"status"`
	CreatedAt       string         `json:"createdAt"`
}

// DmarcTotals are the message counts over a DMARC stats window.
type DmarcTotals struct {
	TotalMessages int `json:"totalMessages"`
	Passed        int `json:"passed"`
	SPFPassed     int `json:"spfPassed"`
	DKIMPassed    int `json:"dkimPassed"`
}

// DmarcDailyStat is a per-day DMARC pass/fail count.
type DmarcDailyStat struct {
	Date   string `json:"date"`
	Total  int    `json:"total"`
	Passed int    `json:"passed"`
	Failed int    `json:"failed"`
}

// DmarcStats aggregates DMARC counts over a time window.
type DmarcStats struct {
	Totals DmarcTotals      `json:"totals"`
	Daily  []DmarcDailyStat `json:"daily"`
}

// DmarcSource summarizes DMARC results per sending source IP.
type DmarcSource struct {
	SourceIP string `json:"sourceIp"`
	// ServerName is the server's own name, when it leads back to the same address.
	ServerName *string `json:"serverName"`
	Total      int     `json:"total"`
	Passed     int     `json:"passed"`
	Failed     int     `json:"failed"`
}

// DmarcReportListResponse is a page of DMARC reports. Note the keys:
// `reports` and `pagination`, not `data` and `meta`.
type DmarcReportListResponse struct {
	Reports    []DmarcReport  `json:"reports"`
	Pagination PaginationMeta `json:"pagination"`
}

// DmarcSourcesResponse wraps the list of DMARC sources.
type DmarcSourcesResponse struct {
	Sources []DmarcSource `json:"sources"`
}

func listParamsValues(p *ListParams) url.Values {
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
	return v
}

// Create registers a new sending domain.
func (r *DomainsResource) Create(ctx context.Context, input *CreateDomainInput) (*Domain, error) {
	out := &domainEnvelope{}
	if err := r.client.post(ctx, "/domains", input, out); err != nil {
		return nil, err
	}
	return &out.Domain, nil
}

// List returns every domain on the team. The endpoint does not paginate.
func (r *DomainsResource) List(ctx context.Context) (*DomainListResponse, error) {
	out := &DomainListResponse{}
	if err := r.client.get(ctx, "/domains", nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get fetches a single domain.
func (r *DomainsResource) Get(ctx context.Context, id int) (*Domain, error) {
	out := &domainEnvelope{}
	if err := r.client.get(ctx, fmt.Sprintf("/domains/%d", id), nil, out); err != nil {
		return nil, err
	}
	return &out.Domain, nil
}

// Verify queues a DNS verification check against the domain and returns the
// domain as it stands; poll Get for the outcome.
func (r *DomainsResource) Verify(ctx context.Context, id int) (*Domain, error) {
	out := &domainEnvelope{}
	if err := r.client.post(ctx, fmt.Sprintf("/domains/%d/verify", id), nil, out); err != nil {
		return nil, err
	}
	return &out.Domain, nil
}

// Update modifies a domain's settings.
func (r *DomainsResource) Update(ctx context.Context, id int, input *UpdateDomainInput) (*Domain, error) {
	out := &domainEnvelope{}
	if err := r.client.patch(ctx, fmt.Sprintf("/domains/%d", id), input, out); err != nil {
		return nil, err
	}
	return &out.Domain, nil
}

// Delete removes a domain.
func (r *DomainsResource) Delete(ctx context.Context, id int) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.delete(ctx, fmt.Sprintf("/domains/%d", id), out); err != nil {
		return nil, err
	}
	return out, nil
}

// AssignIP binds a dedicated IP to the domain.
func (r *DomainsResource) AssignIP(ctx context.Context, id int, ipAddressID int) (*SuccessResponse, error) {
	body := map[string]int{"ipAddressId": ipAddressID}
	out := &SuccessResponse{}
	if err := r.client.post(ctx, fmt.Sprintf("/domains/%d/ip", id), body, out); err != nil {
		return nil, err
	}
	return out, nil
}

// UnassignIP removes any dedicated IP binding from the domain.
func (r *DomainsResource) UnassignIP(ctx context.Context, id int) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.delete(ctx, fmt.Sprintf("/domains/%d/ip", id), out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetDmarcReports lists DMARC aggregate reports for the domain, newest
// first. This endpoint reads its page size from `perPage` (not `per_page`).
func (r *DomainsResource) GetDmarcReports(ctx context.Context, id int, params *ListParams) (*DmarcReportListResponse, error) {
	q := url.Values{}
	if params != nil {
		if params.Page != nil {
			q.Set("page", strconv.Itoa(*params.Page))
		}
		if params.PerPage != nil {
			q.Set("perPage", strconv.Itoa(*params.PerPage))
		}
	}
	out := &DmarcReportListResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/domains/%d/dmarc/reports", id), q, out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetDmarcStats returns DMARC aggregate statistics for the domain.
// Pass nil for days to omit the query parameter.
func (r *DomainsResource) GetDmarcStats(ctx context.Context, id int, days *int) (*DmarcStats, error) {
	q := url.Values{}
	if days != nil {
		q.Set("days", strconv.Itoa(*days))
	}
	out := &DmarcStats{}
	if err := r.client.get(ctx, fmt.Sprintf("/domains/%d/dmarc/stats", id), q, out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetDmarcSources returns the DMARC sending-source breakdown.
func (r *DomainsResource) GetDmarcSources(ctx context.Context, id int, days *int) (*DmarcSourcesResponse, error) {
	q := url.Values{}
	if days != nil {
		q.Set("days", strconv.Itoa(*days))
	}
	out := &DmarcSourcesResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/domains/%d/dmarc/sources", id), q, out); err != nil {
		return nil, err
	}
	return out, nil
}

// DkimRotationState is where a DKIM key rotation stands.
type DkimRotationState string

const (
	DkimRotationIdle       DkimRotationState = "idle"
	DkimRotationPendingDNS DkimRotationState = "pending_dns"
	DkimRotationReady      DkimRotationState = "ready"
	DkimRotationRetiring   DkimRotationState = "retiring"
)

// DkimRotation is a domain's DKIM key-rotation status. Rotation runs in
// three phases under a NEW selector: stage the key (publish
// PendingRecordName/PendingRecordValue as a TXT record), cut over once the
// record is seen, then keep the old record published until RetireAfter.
type DkimRotation struct {
	DomainID int               `json:"domainId"`
	State    DkimRotationState `json:"state"`
	// ActiveSelector is the selector currently signing outbound mail.
	ActiveSelector   *string `json:"activeSelector"`
	PendingSelector  *string `json:"pendingSelector"`
	PendingPublicKey *string `json:"pendingPublicKey"`
	// PendingRecordType is "TXT", or "CNAME" on hosted DKIM.
	PendingRecordType  *string `json:"pendingRecordType"`
	PendingRecordName  *string `json:"pendingRecordName"`
	PendingRecordValue *string `json:"pendingRecordValue"`
	StartedAt          *string `json:"startedAt"`
	// PublishedAt is when the new record was first observed published.
	PublishedAt *string `json:"publishedAt"`
	// ActivatesAfter is the earliest automatic cutover; nil until the
	// record has been seen.
	ActivatesAfter  *string `json:"activatesAfter"`
	RetiredSelector *string `json:"retiredSelector"`
	// RetireAfter: keep the outgoing record published until this time.
	RetireAfter *string `json:"retireAfter"`
	// Hosted is true once the domain uses CNAMEs to keys PostStack hosts.
	Hosted bool `json:"hosted"`
}

type dkimRotationEnvelope struct {
	Rotation DkimRotation `json:"rotation"`
}

// ActivateDkimRotationParams tunes ActivateDkimRotation.
type ActivateDkimRotationParams struct {
	// Force skips the propagation dwell only. The DNS check that the new key
	// is actually published is never skipped.
	Force bool
}

// EnableDkimCname switches the domain to DKIM by CNAME: two short records
// pointing at keys PostStack hosts and rotates. Read them with Get. A verified
// domain keeps signing with its current key until the first CNAME is live.
func (r *DomainsResource) EnableDkimCname(ctx context.Context, id int) (*DkimRotation, error) {
	out := &dkimRotationEnvelope{}
	if err := r.client.post(ctx, fmt.Sprintf("/domains/%d/dkim/cname", id), nil, out); err != nil {
		return nil, err
	}
	return &out.Rotation, nil
}

// StartDkimRotation stages a new DKIM key under a new selector and returns
// the TXT record to publish. Signing keeps using the current key until the
// rotation is activated.
func (r *DomainsResource) StartDkimRotation(ctx context.Context, id int) (*DkimRotation, error) {
	out := &dkimRotationEnvelope{}
	if err := r.client.post(ctx, fmt.Sprintf("/domains/%d/dkim/rotate", id), nil, out); err != nil {
		return nil, err
	}
	return &out.Rotation, nil
}

// ActivateDkimRotation cuts signing over to the staged key once its record
// is published. params may be nil.
func (r *DomainsResource) ActivateDkimRotation(ctx context.Context, id int, params *ActivateDkimRotationParams) (*DkimRotation, error) {
	path := fmt.Sprintf("/domains/%d/dkim/rotate/activate", id)
	if params != nil && params.Force {
		path += "?force=true"
	}
	out := &dkimRotationEnvelope{}
	if err := r.client.post(ctx, path, nil, out); err != nil {
		return nil, err
	}
	return &out.Rotation, nil
}

// CancelDkimRotation discards a staged key that has not been activated.
func (r *DomainsResource) CancelDkimRotation(ctx context.Context, id int) (*DkimRotation, error) {
	out := &dkimRotationEnvelope{}
	if err := r.client.delete(ctx, fmt.Sprintf("/domains/%d/dkim/rotate", id), out); err != nil {
		return nil, err
	}
	return &out.Rotation, nil
}

// InboxPlacementTotals is the domain-wide delivery outcome over the window.
type InboxPlacementTotals struct {
	Sent       int `json:"sent"`
	Accepted   int `json:"accepted"`
	Deferred   int `json:"deferred"`
	Bounced    int `json:"bounced"`
	Complained int `json:"complained"`
	// Rates are 0–1, nil when nothing was sent.
	AcceptanceRate *float64 `json:"acceptanceRate"`
	ComplaintRate  *float64 `json:"complaintRate"`
	AvgSpamScore   *float64 `json:"avgSpamScore"`
}

// InboxPlacementSignal is one recurring failure shape: what receivers said,
// grouped by provider and reason.
type InboxPlacementSignal struct {
	// Bucket: throttled | reputation_block | authentication | content |
	// policy | recipient | infrastructure | unknown.
	Bucket string `json:"bucket"`
	// Ownership: sender | recipient | unknown.
	Ownership string `json:"ownership"`
	Provider  string `json:"provider"`
	// Code is the enhanced status code the receiver sent, e.g. "4.7.28".
	Code *string `json:"code"`
	// Message is the receiver's own (truncated) diagnostic text.
	Message    *string `json:"message"`
	Messages   int     `json:"messages"`
	LastSeenAt string  `json:"lastSeenAt"`
}

// InboxPlacementProvider is the outcome at one mailbox provider.
type InboxPlacementProvider struct {
	Provider       string   `json:"provider"`
	Sent           int      `json:"sent"`
	Accepted       int      `json:"accepted"`
	Deferred       int      `json:"deferred"`
	Bounced        int      `json:"bounced"`
	Complained     int      `json:"complained"`
	AcceptanceRate *float64 `json:"acceptanceRate"`
}

// InboxPlacement is the result of GetInboxPlacement.
type InboxPlacement struct {
	WindowDays int                  `json:"windowDays"`
	Totals     InboxPlacementTotals `json:"totals"`
	// SenderSignals are failures the sender can act on, worst first.
	SenderSignals []InboxPlacementSignal `json:"senderSignals"`
	// RecipientSignals are recipient-side failures, worst first.
	RecipientSignals []InboxPlacementSignal   `json:"recipientSignals"`
	Providers        []InboxPlacementProvider `json:"providers"`
}

// GetInboxPlacement summarises how receivers treated the domain's mail over
// the last days (1–90; nil for the server default of 30).
func (r *DomainsResource) GetInboxPlacement(ctx context.Context, id int, days *int) (*InboxPlacement, error) {
	q := url.Values{}
	if days != nil {
		q.Set("days", strconv.Itoa(*days))
	}
	out := &InboxPlacement{}
	if err := r.client.get(ctx, fmt.Sprintf("/domains/%d/placement", id), q, out); err != nil {
		return nil, err
	}
	return out, nil
}

// CheckDeliverability checks a from-address before sending: domain status,
// DNS records, recent rates and warnings.
func (r *DomainsResource) CheckDeliverability(ctx context.Context, from string) (map[string]any, error) {
	out := map[string]any{}
	if err := r.client.get(ctx, "/domains/check-deliverability", url.Values{"from": {from}}, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetDeliverabilitySignals returns mailbox-provider signals (Gmail
// Postmaster, Microsoft SNDS, feedback loops) for a domain.
func (r *DomainsResource) GetDeliverabilitySignals(ctx context.Context, id int) (map[string]any, error) {
	out := map[string]any{}
	if err := r.client.get(ctx, fmt.Sprintf("/domains/%d/deliverability-signals", id), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetDmarcProviders returns DMARC results grouped by reporting provider.
// days 0 uses the server default.
func (r *DomainsResource) GetDmarcProviders(ctx context.Context, id int, days int) (map[string]any, error) {
	q := url.Values{}
	if days > 0 {
		q.Set("days", strconv.Itoa(days))
	}
	out := map[string]any{}
	if err := r.client.get(ctx, fmt.Sprintf("/domains/%d/dmarc/providers", id), q, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetReputation returns the current sender-reputation snapshot
// ({"reputation": null} before the first one).
func (r *DomainsResource) GetReputation(ctx context.Context, id int) (map[string]any, error) {
	out := map[string]any{}
	if err := r.client.get(ctx, fmt.Sprintf("/domains/%d/reputation", id), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}
