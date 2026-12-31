package poststack

import (
	"context"
	"net/url"
)

// SendingAllowanceResource exposes GET /teams/current/sending-allowance: what
// the team can send now — the rolling-24h and monthly limits, what is used and
// left, the 30-day complaint rate and every hold that applies. Read-only.
type SendingAllowanceResource struct {
	client *Client
}

// SendingAllowance is the team's allowance. Remaining is nil when no limit applies.
type SendingAllowance struct {
	Plan          string                     `json:"plan"`
	Daily         SendingAllowanceDaily      `json:"daily"`
	Monthly       SendingAllowanceMonthly    `json:"monthly"`
	Remaining     *int                       `json:"remaining"`
	ComplaintRate SendingAllowanceComplaints `json:"complaintRate"`
	Holds         []SendingHold              `json:"holds"`
}

// SendingAllowanceDaily is the rolling-24h limit on mail to external recipients.
// Basis is "first_hour", "fresh_domain_first_day", "free_plan" or "ramp".
type SendingAllowanceDaily struct {
	Basis     string  `json:"basis"`
	Limit     *int    `json:"limit"`
	Used      int     `json:"used"`
	Remaining *int    `json:"remaining"`
	ResetAt   *string `json:"resetAt"`
}

// SendingAllowanceMonthly is the plan's limit for the billing period (Limit nil = unlimited).
type SendingAllowanceMonthly struct {
	Limit     *int    `json:"limit"`
	Used      int     `json:"used"`
	Remaining *int    `json:"remaining"`
	HardLimit bool    `json:"hardLimit"`
	PeriodEnd *string `json:"periodEnd"`
}

// SendingAllowanceComplaints is the 30-day complaint guard. Level "block"
// refuses broadcasts with code complaint_rate_too_high.
type SendingAllowanceComplaints struct {
	Level         string   `json:"level"`
	Rate          *float64 `json:"rate"`
	Delivered     int      `json:"delivered"`
	Complained    int      `json:"complained"`
	WindowDays    int      `json:"windowDays"`
	WarnRate      float64  `json:"warnRate"`
	BlockRate     float64  `json:"blockRate"`
	MinDelivered  int      `json:"minDelivered"`
	MinComplaints int      `json:"minComplaints"`
	Overridden    bool     `json:"overridden"`
}

// SendingHold is one hold on sending; Severity is "block" or "warn".
type SendingHold struct {
	Code     string  `json:"code"`
	Severity string  `json:"severity"`
	Message  string  `json:"message"`
	BrandID  *string `json:"brandId"`
	ImportID string  `json:"importId,omitempty"`
	Contacts int     `json:"contacts,omitempty"`
}

// Get returns the allowance; brandID ("brd_…") judges that brand's complaint
// rate and holds, "" the team's own mail.
func (r *SendingAllowanceResource) Get(ctx context.Context, brandID string) (*SendingAllowance, error) {
	q := url.Values{}
	if brandID != "" {
		q.Set("brand_id", brandID)
	}
	out := &SendingAllowance{}
	if err := r.client.get(ctx, "/teams/current/sending-allowance", q, out); err != nil {
		return nil, err
	}
	return out, nil
}
