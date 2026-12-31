package poststack

import "testing"

func TestMailGroupsCreateAndMembers(t *testing.T) {
	c, got := routeServer(t, `{"group":{"id":"grp_1","address":"sales@x.dk","members":[{"id":7,"kind":"external","address":"a@b.com","canSendAs":false}]}}`)
	g, err := c.MailGroups.Create(testCtx, &CreateMailGroupInput{DomainID: "dom_1", LocalPart: "sales", Name: "Sales"})
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/mail-groups", "")
	if g.ID != "grp_1" || len(g.Members) != 1 || g.Members[0].ID != 7 {
		t.Errorf("decoded %+v", g)
	}
	if _, err := c.MailGroups.UpdateMember(testCtx, "grp_1", 7, nil, BoolPtr(true)); err != nil {
		t.Fatal(err)
	}
	got.expect(t, "PATCH", "/mail-groups/grp_1/members/7", "")
	if got.bodyMap(t)["canSendAs"] != true {
		t.Errorf("body = %v", got.body)
	}
	if _, err := c.MailGroups.List(testCtx, &ListParams{Page: IntPtr(2)}); err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/mail-groups", "page=2")
}

func TestMailboxVacation(t *testing.T) {
	c, got := routeServer(t, `{"vacation":{"enabled":true,"active":true,"subject":"Away","bodyText":"Back soon","intervalDays":4}}`)
	v, err := c.Mailboxes.SetVacation(testCtx, "mb_1", &MailboxVacation{Enabled: true, BodyText: "Back soon"})
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "PUT", "/mailboxes/mb_1/vacation", "")
	if !v.Active || v.IntervalDays != 4 {
		t.Errorf("decoded %+v", v)
	}
}
