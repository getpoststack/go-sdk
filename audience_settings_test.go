package poststack

import "testing"

func TestAudienceSettings(t *testing.T) {
	c, got := routeServer(t, `{"brand_id":"brd_1","sunset_enabled":true,"sunset_after_days":180,"sunset_min_sends":5,"count":2,"sample":[{"id":"con_1","email":"a@x.test","last_engaged_at":null}]}`)
	s, err := c.AudienceSettings.Get(testCtx, "brd_1")
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/audience-settings", "brand_id=brd_1")
	if !s.SunsetEnabled || s.SunsetAfterDays != 180 {
		t.Errorf("decoded %+v", s)
	}
	on := true
	if _, err := c.AudienceSettings.Update(testCtx, &UpdateAudienceSettingsInput{SunsetEnabled: &on, ClearLogoURL: true}); err != nil {
		t.Fatal(err)
	}
	got.expect(t, "PATCH", "/audience-settings", "")
	body := got.bodyMap(t)
	if v, ok := body["logo_url"]; !ok || v != nil || body["sunset_enabled"] != true {
		t.Errorf("body = %v", got.body)
	}
	p, err := c.AudienceSettings.PreviewSunset(testCtx, &SunsetPreviewInput{SunsetMinSends: 3})
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/audience-settings/sunset-preview", "")
	if p.Count != 2 || len(p.Sample) != 1 {
		t.Errorf("decoded %+v", p)
	}
}

func TestSunsetExcludeAndBulkJob(t *testing.T) {
	c, got := routeServer(t, `{"id":"cbj_1","status":"running","total":10,"processed":4,"count":3,"restored":3}`)
	n, err := c.AudienceSettings.CountSunsetExcluded(testCtx, "brd_1", "seg_1")
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/audience-settings/sunset/excluded", "brand_id=brd_1&segment_id=seg_1")
	if n.Count != 3 {
		t.Errorf("decoded %+v", n)
	}
	r, err := c.AudienceSettings.RestoreSunsetExcluded(testCtx, &SunsetRestoreInput{BrandID: "brd_1"})
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/audience-settings/sunset/restore", "")
	if r.Restored != 3 {
		t.Errorf("decoded %+v", r)
	}
	job, err := c.Tags.GetBulkJob(testCtx, "cbj_1")
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/contacts/bulk/cbj_1", "")
	if job.Status != "running" || job.Processed != 4 || job.Total != 10 {
		t.Errorf("decoded %+v", job)
	}
}
