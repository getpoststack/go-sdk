package poststack

import "testing"

func TestTagsAndContactTagging(t *testing.T) {
	c, got := routeServer(t, `{"tags":[{"id":1,"publicId":"tag_1","name":"vip","contactCount":3}],"contact_id":"con_1","status":"queued","job_id":"9"}`)
	list, err := c.Tags.List(testCtx, &ListTagsParams{BrandID: "none"})
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/tags", "brand_id=none")
	if len(list.Tags) != 1 || list.Tags[0].ContactCount == nil || *list.Tags[0].ContactCount != 3 {
		t.Errorf("decoded %+v", list)
	}
	if _, err := c.Tags.AddToContact(testCtx, "con_1", []string{"vip"}); err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/contacts/con_1/tags", "")
	if _, err := c.Tags.RemoveFromContact(testCtx, "con_1", []string{"tag_1"}); err != nil {
		t.Fatal(err)
	}
	got.expect(t, "DELETE", "/contacts/con_1/tags", "")
	if tags, ok := got.bodyMap(t)["tags"].([]any); !ok || len(tags) != 1 {
		t.Errorf("body = %v", got.body)
	}
	res, err := c.Tags.Bulk(testCtx, &ContactBulkInput{Action: "tag", SegmentID: "seg_1", TagID: "tag_1"})
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/contacts/bulk", "")
	if res.Status != "queued" || res.JobID != "9" {
		t.Errorf("decoded %+v", res)
	}
}
