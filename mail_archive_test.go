package poststack

import "testing"

func TestMailArchiveRoutes(t *testing.T) {
	c, got := routeServer(t, `{"policy":{"id":"arp_1","domain":null,"retentionYears":7,"locked":true,"lockedAt":null,"createdAt":"","updatedAt":""}}`)
	seven := 7
	p, err := c.MailArchive.SetPolicy(testCtx, &SetMailArchivePolicyInput{RetentionYears: &seven, Lock: true})
	if err != nil || p.ID != "arp_1" || !p.Locked {
		t.Fatalf("SetPolicy = %+v, %v", p, err)
	}
	got.expect(t, "PUT", "/mail-archive/policies", "")
	if b := got.bodyMap(t); b["retentionYears"] != float64(7) || b["lock"] != true {
		t.Errorf("body = %#v", b)
	}

	c, got = routeServer(t, `{"policy":{"id":"arp_2","domain":null,"retentionYears":null,"locked":false}}`)
	if _, err := c.MailArchive.SetPolicy(testCtx, &SetMailArchivePolicyInput{DomainID: "dom_1"}); err != nil {
		t.Fatal(err)
	}
	if b := got.bodyMap(t); b["retentionYears"] != nil || b["domainId"] != "dom_1" {
		t.Errorf("forever body = %#v", b)
	}

	c, got = routeServer(t, `{"hold":{"id":"lh_1","name":"Case","scope":"mailbox","active":true,"createdAt":""}}`)
	h, err := c.MailArchive.PlaceHold(testCtx, &PlaceMailArchiveHoldInput{Name: "Case", Scope: "mailbox", Mailbox: "ceo@acme.dk"})
	if err != nil || h.ID != "lh_1" {
		t.Fatalf("PlaceHold = %+v, %v", h, err)
	}
	got.expect(t, "POST", "/mail-archive/holds", "")

	c, got = routeServer(t, `{"messages":[],"nextCursor":null}`)
	if _, err := c.MailArchive.Search(testCtx, &MailArchiveSearch{Q: "invoice", Limit: 10}); err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/mail-archive/messages", "limit=10&q=invoice")
}
