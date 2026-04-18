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
	Name          string       `json:"name"`
	Status        DomainStatus `json:"status"`
	Region        Region       `json:"region"`
	DNSRecords    []DNSRecord  `json:"dnsRecords"`
	OpenTracking  bool         `json:"openTracking"`
	ClickTracking bool         `json:"clickTracking"`
	CatchAll      bool         `json:"catchAll"`
	TLSMode       TLSMode      `json:"tlsMode"`
	VerifiedAt    string       `json:"verifiedAt,omitempty"`
	CreatedAt     string       `json:"createdAt"`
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
}

// DomainListResponse wraps a paginated domain collection.
type DomainListResponse struct {
	Data []Domain       `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

// DmarcReport is a single parsed DMARC aggregate report.
type DmarcReport struct {
	ID             int    `json:"id"`
	OrgName        string `json:"orgName"`
	DateRangeBegin string `json:"dateRangeBegin"`
	DateRangeEnd   string `json:"dateRangeEnd"`
	TotalCount     int    `json:"totalCount"`
	PassCount      int    `json:"passCount"`
	FailCount      int    `json:"failCount"`
}

// DmarcDailyStat is a per-day DMARC pass/fail count.
type DmarcDailyStat struct {
	Date string `json:"date"`
	Pass int    `json:"pass"`
	Fail int    `json:"fail"`
}

// DmarcStats aggregates DMARC counts over a time window.
type DmarcStats struct {
	TotalMessages   int              `json:"totalMessages"`
	PassRate        float64          `json:"passRate"`
	FailedMessages  int              `json:"failedMessages"`
	DailyStats      []DmarcDailyStat `json:"dailyStats"`
}

// DmarcSource summarizes DMARC results per sending source IP.
type DmarcSource struct {
	SourceIP  string `json:"sourceIp"`
	OrgName   string `json:"orgName,omitempty"`
	Count     int    `json:"count"`
	PassCount int    `json:"passCount"`
	FailCount int    `json:"failCount"`
}

// DmarcReportListResponse wraps paginated DMARC reports.
type DmarcReportListResponse struct {
	Data []DmarcReport  `json:"data"`
	Meta PaginationMeta `json:"meta"`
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
	out := &Domain{}
	if err := r.client.post(ctx, "/domains", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// List returns all domains visible to the API key.
func (r *DomainsResource) List(ctx context.Context, params *ListParams) (*DomainListResponse, error) {
	out := &DomainListResponse{}
	if err := r.client.get(ctx, "/domains", listParamsValues(params), out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get fetches a single domain.
func (r *DomainsResource) Get(ctx context.Context, id int) (*Domain, error) {
	out := &Domain{}
	if err := r.client.get(ctx, fmt.Sprintf("/domains/%d", id), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Verify triggers a DNS verification check against the domain.
func (r *DomainsResource) Verify(ctx context.Context, id int) (*Domain, error) {
	out := &Domain{}
	if err := r.client.post(ctx, fmt.Sprintf("/domains/%d/verify", id), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Update modifies a domain's settings.
func (r *DomainsResource) Update(ctx context.Context, id int, input *UpdateDomainInput) (*Domain, error) {
	out := &Domain{}
	if err := r.client.patch(ctx, fmt.Sprintf("/domains/%d", id), input, out); err != nil {
		return nil, err
	}
	return out, nil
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

// GetDmarcReports lists DMARC aggregate reports for the domain.
func (r *DomainsResource) GetDmarcReports(ctx context.Context, id int, params *ListParams) (*DmarcReportListResponse, error) {
	out := &DmarcReportListResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/domains/%d/dmarc/reports", id), listParamsValues(params), out); err != nil {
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
