package poststack

import (
	"context"
	"encoding/json"
	"net/url"
)

// AudienceSettingsResource exposes /audience-settings: per-audience (brand)
// branding of the hosted recipient pages and the opt-in sunset policy.
type AudienceSettingsResource struct {
	client *Client
}

// AudienceSettings is one audience's settings. BrandID is `brd_…`, or nil for
// the team's own audience.
type AudienceSettings struct {
	BrandID         *string `json:"brand_id"`
	LogoURL         *string `json:"logo_url"`
	PrimaryColor    *string `json:"primary_color"`
	SunsetEnabled   bool    `json:"sunset_enabled"`
	SunsetAfterDays int     `json:"sunset_after_days"`
	SunsetMinSends  int     `json:"sunset_min_sends"`
	// SunsetAction is "exclude" (skipped by broadcasts, still subscribed) or
	// "unsubscribe" (unsubscribed with an "inactive" suppression).
	SunsetAction       string  `json:"sunset_action"`
	SunsetLastRunAt    *string `json:"sunset_last_run_at"`
	SunsetLastRunCount *int    `json:"sunset_last_run_count"`
	// UnsubscribeScope is team-wide: "all" (an unsubscribe stops every send)
	// or "marketing" (plain transactional mail still arrives).
	UnsubscribeScope string `json:"unsubscribe_scope"`
}

// UpdateAudienceSettingsInput changes only the fields that are set.
// ClearLogoURL / ClearPrimaryColor send null to remove a stored value.
type UpdateAudienceSettingsInput struct {
	BrandID           string
	LogoURL           string
	ClearLogoURL      bool
	PrimaryColor      string
	ClearPrimaryColor bool
	SunsetEnabled     *bool
	SunsetAfterDays   int
	SunsetMinSends    int
	SunsetAction      string
	// UnsubscribeScope ("all" | "marketing") is team-wide: leave BrandID empty.
	UnsubscribeScope string
}

// MarshalJSON writes only the set fields (and null for a cleared one).
func (in UpdateAudienceSettingsInput) MarshalJSON() ([]byte, error) {
	body := map[string]any{}
	if in.BrandID != "" {
		body["brand_id"] = in.BrandID
	}
	if in.ClearLogoURL {
		body["logo_url"] = nil
	} else if in.LogoURL != "" {
		body["logo_url"] = in.LogoURL
	}
	if in.ClearPrimaryColor {
		body["primary_color"] = nil
	} else if in.PrimaryColor != "" {
		body["primary_color"] = in.PrimaryColor
	}
	if in.SunsetEnabled != nil {
		body["sunset_enabled"] = *in.SunsetEnabled
	}
	if in.SunsetAfterDays != 0 {
		body["sunset_after_days"] = in.SunsetAfterDays
	}
	if in.SunsetMinSends != 0 {
		body["sunset_min_sends"] = in.SunsetMinSends
	}
	if in.SunsetAction != "" {
		body["sunset_action"] = in.SunsetAction
	}
	if in.UnsubscribeScope != "" {
		body["unsubscribe_scope"] = in.UnsubscribeScope
	}
	return json.Marshal(body)
}

// SunsetPreviewInput is a dry run; zero values use the saved thresholds.
type SunsetPreviewInput struct {
	BrandID         string `json:"brand_id,omitempty"`
	SunsetAfterDays int    `json:"sunset_after_days,omitempty"`
	SunsetMinSends  int    `json:"sunset_min_sends,omitempty"`
}

// SunsetPreviewContact is one contact the policy would unsubscribe.
type SunsetPreviewContact struct {
	ID            string  `json:"id"`
	Email         string  `json:"email"`
	LastEngagedAt *string `json:"last_engaged_at"`
}

// SunsetPreview is the dry run's answer: how many, and up to 20 of them.
type SunsetPreview struct {
	BrandID         *string                `json:"brand_id"`
	SunsetAfterDays int                    `json:"sunset_after_days"`
	SunsetMinSends  int                    `json:"sunset_min_sends"`
	Count           int                    `json:"count"`
	Sample          []SunsetPreviewContact `json:"sample"`
}

// Get returns one audience's settings. brandID is `brd_…`, or "" / "none"
// for the team's own audience.
func (r *AudienceSettingsResource) Get(ctx context.Context, brandID string) (*AudienceSettings, error) {
	q := url.Values{}
	if brandID != "" {
		q.Set("brand_id", brandID)
	}
	out := &AudienceSettings{}
	if err := r.client.get(ctx, "/audience-settings", q, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Update changes the set fields and returns the saved settings.
func (r *AudienceSettingsResource) Update(ctx context.Context, input *UpdateAudienceSettingsInput) (*AudienceSettings, error) {
	out := &AudienceSettings{}
	if err := r.client.patch(ctx, "/audience-settings", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// PreviewSunset dry-runs the sunset policy. Nothing changes.
func (r *AudienceSettingsResource) PreviewSunset(ctx context.Context, input *SunsetPreviewInput) (*SunsetPreview, error) {
	if input == nil {
		input = &SunsetPreviewInput{}
	}
	out := &SunsetPreview{}
	if err := r.client.post(ctx, "/audience-settings/sunset-preview", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// SunsetExcludedCount is how many contacts a sunset "exclude" holds back.
type SunsetExcludedCount struct {
	BrandID   *string `json:"brand_id"`
	SegmentID *string `json:"segment_id"`
	Count     int     `json:"count"`
}

// CountSunsetExcluded counts an audience's excluded contacts; segmentID ("" for
// all) narrows it to what a broadcast to that segment will skip.
func (r *AudienceSettingsResource) CountSunsetExcluded(ctx context.Context, brandID, segmentID string) (*SunsetExcludedCount, error) {
	q := url.Values{}
	if brandID != "" {
		q.Set("brand_id", brandID)
	}
	if segmentID != "" {
		q.Set("segment_id", segmentID)
	}
	out := &SunsetExcludedCount{}
	if err := r.client.get(ctx, "/audience-settings/sunset/excluded", q, out); err != nil {
		return nil, err
	}
	return out, nil
}

// SunsetRestoreInput undoes a sunset "exclude"; no ContactIDs = the whole audience.
type SunsetRestoreInput struct {
	BrandID    string   `json:"brand_id,omitempty"`
	ContactIDs []string `json:"contact_ids,omitempty"`
}

// SunsetRestoreResponse says how many contacts were restored.
type SunsetRestoreResponse struct {
	BrandID  *string `json:"brand_id"`
	Restored int     `json:"restored"`
}

// RestoreSunsetExcluded brings excluded contacts back to broadcasts.
func (r *AudienceSettingsResource) RestoreSunsetExcluded(ctx context.Context, input *SunsetRestoreInput) (*SunsetRestoreResponse, error) {
	if input == nil {
		input = &SunsetRestoreInput{}
	}
	out := &SunsetRestoreResponse{}
	if err := r.client.post(ctx, "/audience-settings/sunset/restore", input, out); err != nil {
		return nil, err
	}
	return out, nil
}
