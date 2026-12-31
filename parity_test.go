package poststack

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Tests for the methods added in 0.8.0 to reach parity with the TS SDK. Each
// response body is the shape the API handler actually sends (read off
// apps/api), and each check asserts the method, path, query and body the
// route reads.

type call struct {
	method, path, query string
	body                any
}

// routeServer answers with body as JSON and records the request.
func routeServer(t *testing.T, body string) (*Client, *call) {
	t.Helper()
	got := &call{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.method = r.Method
		got.path = r.URL.EscapedPath()
		got.query = r.URL.RawQuery
		got.body = nil
		_ = json.NewDecoder(r.Body).Decode(&got.body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return newTestClient(t, srv), got
}

func (c *call) expect(t *testing.T, method, path, query string) {
	t.Helper()
	if c.method != method || c.path != path || c.query != query {
		t.Errorf("request = %s %s?%s, want %s %s?%s", c.method, c.path, c.query, method, path, query)
	}
}

func (c *call) bodyMap(t *testing.T) map[string]any {
	t.Helper()
	m, ok := c.body.(map[string]any)
	if !ok {
		t.Fatalf("request body = %#v, want a JSON object", c.body)
	}
	return m
}

var testCtx = context.Background()

func TestEmailsPreview(t *testing.T) {
	c, got := routeServer(t, `{"rendered_subject":"Hi Ann","rendered_html":"<p>Hi</p>","rendered_text":null,
		"size":{"html_bytes":9,"text_bytes":0},
		"spam":{"score":1.5,"action":"no_action","symbols":[{"name":"MIME_HTML_ONLY","score":0.2}],"skipped":false},
		"warnings":[{"code":"missing_text_body","message":"m","severity":"warning"}]}`)
	res, err := c.Emails.Preview(testCtx, &PreviewEmailInput{
		From: "a@x.com", To: []string{"b@y.com"}, TemplateID: "tpl_1", Variables: map[string]string{"name": "Ann"},
	})
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/emails/preview", "")
	b := got.bodyMap(t)
	if b["template_id"] != "tpl_1" || b["variables"].(map[string]any)["name"] != "Ann" {
		t.Errorf("body = %v", b)
	}
	if _, ok := b["subject"]; ok {
		t.Error("empty subject must be omitted")
	}
	if res.RenderedSubject != "Hi Ann" || res.RenderedText != nil || *res.RenderedHTML != "<p>Hi</p>" ||
		res.Size.HTMLBytes != 9 || res.Spam.Score != 1.5 || res.Spam.Symbols[0].Name != "MIME_HTML_ONLY" ||
		res.Warnings[0].Code != "missing_text_body" {
		t.Errorf("decoded %+v", res)
	}
}

func TestEmailsSpamPreview(t *testing.T) {
	c, got := routeServer(t, `{"score":6.1,"action":"add_header","symbols":[],"skipped":false}`)
	res, err := c.Emails.SpamPreview(testCtx, &SpamPreviewInput{From: "a@x.com", To: []string{"b@y.com"}, Subject: "s", Html: "<p/>"})
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/emails/spam-preview", "")
	if got.bodyMap(t)["subject"] != "s" || res.Action != "add_header" || res.Score != 6.1 {
		t.Errorf("body %v decoded %+v", got.body, res)
	}
}

func TestBroadcastsListFilters(t *testing.T) {
	c, got := routeServer(t, `{"data":[],"meta":{"page":2,"perPage":10,"total":0,"totalPages":0}}`)
	if _, err := c.Broadcasts.List(testCtx, &ListBroadcastsParams{Page: IntPtr(2), Search: "sale", Status: BroadcastSent}); err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/broadcasts", "page=2&search=sale&status=sent")
	if _, err := c.Broadcasts.List(testCtx, nil); err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/broadcasts", "")
}

func TestBroadcastsListPerformance(t *testing.T) {
	c, got := routeServer(t, `{"metric":"open_rate","since":null,"broadcasts":[{"id":"brd_1","subject":"s","status":"sent",
		"sent_at":"2026-09-01T00:00:00.000Z","total_recipients":10,"delivered":9,"opened":5,"clicked":1,"bounced":1,"open_rate":0.5,"click_rate":0.1}]}`)
	res, err := c.Broadcasts.ListPerformance(testCtx, &ListBroadcastPerformanceParams{Metric: BroadcastMetricOpenRate, Limit: IntPtr(5)})
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/broadcasts/performance", "limit=5&metric=open_rate")
	if res.Since != nil || res.Broadcasts[0].OpenRate != 0.5 || res.Broadcasts[0].TotalRecipients != 10 {
		t.Errorf("decoded %+v", res)
	}
}

func TestBroadcastsPerformance(t *testing.T) {
	c, got := routeServer(t, `{"broadcast":{"id":"brd_1","subject":"s","status":"sent","sent_at":null,"total_recipients":10,
		"delivered":7,"in_progress":2,"opened":3,"clicked":1,"bounced":1,"open_rate":0.3,"click_rate":0.1},
		"variants":{"variants":[{"id":4,"name":"A","subject":"a","weight":50,"recipientCount":5,"deliveredCount":4,
		"openedCount":2,"clickedCount":1,"bouncedCount":0,"openRate":0.4,"clickRate":0.2}],"winnerVariantId":null}}`)
	res, err := c.Broadcasts.Performance(testCtx, "brd_1")
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/broadcasts/brd_1/performance", "")
	if res.Broadcast.InProgress != 2 || res.Broadcast.Delivered != 7 || res.Broadcast.ID != "brd_1" ||
		res.Variants == nil || res.Variants.Variants[0].OpenRate != 0.4 {
		t.Errorf("decoded %+v", res)
	}

	c, _ = routeServer(t, `{"broadcast":{"id":"brd_2"},"variants":null}`)
	res, err = c.Broadcasts.Performance(testCtx, "brd_2")
	if err != nil || res.Variants != nil {
		t.Errorf("non-A/B broadcast: variants %+v err %v", res.Variants, err)
	}
}

func TestBroadcastsNonResponders(t *testing.T) {
	body := `{"broadcast":{"id":"brd_1","subject":"s"},"count":1,"contacts":[{"id":"con_42","email":"a@b.c","first_name":"Ann","last_name":null}]}`
	c, got := routeServer(t, body)
	res, err := c.Broadcasts.NonOpeners(testCtx, "brd_1", &NonRespondersParams{Limit: IntPtr(100)})
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/broadcasts/brd_1/non-openers", "limit=100")
	if res.Count != 1 || res.Contacts[0].ID != "con_42" || *res.Contacts[0].FirstName != "Ann" || res.Contacts[0].LastName != nil {
		t.Errorf("decoded %+v", res)
	}
	if _, err := c.Broadcasts.NonClickers(testCtx, "brd_1", nil); err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/broadcasts/brd_1/non-clickers", "")
}

func TestTemplatesListFilters(t *testing.T) {
	c, got := routeServer(t, `{"data":[],"meta":{"page":1,"perPage":20,"total":0,"totalPages":0},"counts":{"published":3,"draft":2}}`)
	res, err := c.Templates.List(testCtx, &ListTemplatesParams{Search: "welcome", Published: BoolPtr(false)})
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/templates", "published=false&search=welcome")
	if res.Counts.Published != 3 || res.Counts.Draft != 2 {
		t.Errorf("counts %+v", res.Counts)
	}
}

func TestContactPropertiesOptionUsage(t *testing.T) {
	c, got := routeServer(t, `{"usage":{"gold":12,"silver":3}}`)
	res, err := c.ContactProperties.OptionUsage(testCtx, 7)
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/contact-properties/7/option-usage", "")
	if res.Usage["gold"] != 12 {
		t.Errorf("decoded %+v", res)
	}
}

func TestSubscriptionTopicsGetUpdateSubscribers(t *testing.T) {
	c, got := routeServer(t, `{"topic":{"id":1,"publicId":"top_1","name":"News","description":null,"createdAt":"x","updatedAt":"y"},
		"subscriberCount":10,"unsubscribedCount":2}`)
	d, err := c.SubscriptionTopics.Get(testCtx, "top_1")
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/subscription-topics/top_1", "")
	if d.Topic.PublicID != "top_1" || d.SubscriberCount != 10 || d.UnsubscribedCount != 2 {
		t.Errorf("decoded %+v", d)
	}

	c, got = routeServer(t, `{"topic":{"id":1,"publicId":"top_1","name":"Weekly"}}`)
	u, err := c.SubscriptionTopics.Update(testCtx, "top_1", &UpdateSubscriptionTopicInput{Name: StringPtr("Weekly"), ClearDescription: true})
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "PATCH", "/subscription-topics/top_1", "")
	b := got.bodyMap(t)
	if desc, ok := b["description"]; !ok || desc != nil || b["name"] != "Weekly" {
		t.Errorf("update body = %v, want name and description:null", b)
	}
	if u.Topic.Name != "Weekly" {
		t.Errorf("decoded %+v", u)
	}

	c, got = routeServer(t, `{"data":[{"contactId":5,"contactPublicId":"con_5","email":"a@b.c","firstName":null,"lastName":"Lee",
		"subscribedAt":"2026-01-01T00:00:00.000Z"}],"meta":{"page":1,"perPage":50,"total":1,"totalPages":1}}`)
	s, err := c.SubscriptionTopics.ListSubscribers(testCtx, "top_1", &ListTopicSubscribersParams{PerPage: IntPtr(50), Subscribed: BoolPtr(false)})
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/subscription-topics/top_1/subscribers", "per_page=50&subscribed=false")
	if s.Data[0].ContactPublicID != "con_5" || *s.Data[0].LastName != "Lee" || s.Meta.Total != 1 {
		t.Errorf("decoded %+v", s)
	}
}

// Subscribe and Unsubscribe answer { subscription }; before 0.8.0 Subscribe
// decoded the envelope as the record (every field zero) and Unsubscribe
// decoded it as { success } (always false).
func TestSubscriptionTopicsSubscribeUnwraps(t *testing.T) {
	sub := `{"subscription":{"id":9,"contactId":5,"topicId":1,"subscribed":%s,"updatedAt":"2026-01-01T00:00:00.000Z"}}`
	c, got := routeServer(t, fmt.Sprintf(sub, "true"))
	s, err := c.SubscriptionTopics.Subscribe(testCtx, "con_5", "top_1")
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/subscription-topics/contacts/con_5/subscriptions", "")
	if s.ID != 9 || s.ContactID != 5 || !s.Subscribed {
		t.Errorf("Subscribe decoded %+v", s)
	}

	c, got = routeServer(t, fmt.Sprintf(sub, "false"))
	u, err := c.SubscriptionTopics.Unsubscribe(testCtx, "con_5", "top_1")
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "DELETE", "/subscription-topics/contacts/con_5/subscriptions/top_1", "")
	if u.ID != 9 || u.Subscribed {
		t.Errorf("Unsubscribe decoded %+v", u)
	}

	c, _ = routeServer(t, `{"subscriptions":[{"id":9,"contactId":5,"topicId":1,"subscribed":true,"updatedAt":"x",
		"topic":{"id":1,"publicId":"top_1","name":"News"}}]}`)
	l, err := c.SubscriptionTopics.GetContactSubscriptions(testCtx, "con_5")
	if err != nil {
		t.Fatal(err)
	}
	if l.Subscriptions[0].Topic == nil || l.Subscriptions[0].Topic.PublicID != "top_1" {
		t.Errorf("GetContactSubscriptions decoded %+v", l)
	}
}

func TestMailboxesListDomainFilter(t *testing.T) {
	c, got := routeServer(t, `{"data":[],"meta":{"page":1,"perPage":20,"total":0,"totalPages":0}}`)
	if _, err := c.Mailboxes.List(testCtx, &ListMailboxesParams{PerPage: IntPtr(10), DomainID: "dom_1"}); err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/mailboxes", "domain_id=dom_1&per_page=10")
}

func TestMailboxesShares(t *testing.T) {
	c, got := routeServer(t, `{"shares":[{"id":1,"sharedWithMailboxId":8,"sharedWithEmail":"b@x.com","access":"write","createdAt":"x"}]}`)
	l, err := c.Mailboxes.ListShares(testCtx, "mb_1")
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/mailboxes/mb_1/shares", "")
	if l.Shares[0].SharedWithEmail != "b@x.com" || l.Shares[0].Access != MailboxShareWrite {
		t.Errorf("decoded %+v", l)
	}

	c, got = routeServer(t, `{"share":{"id":1,"mailboxId":3,"sharedWithMailboxId":8,"access":"read","createdAt":"x","updatedAt":"y"}}`)
	g, err := c.Mailboxes.GrantShare(testCtx, "mb_1", &GrantMailboxShareInput{SharedWithMailboxID: "mb_8"})
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/mailboxes/mb_1/shares", "")
	b := got.bodyMap(t)
	if b["sharedWithMailboxId"] != "mb_8" {
		t.Errorf("body = %v", b)
	}
	if _, ok := b["access"]; ok {
		t.Error("empty access must be omitted so the server default (read) applies")
	}
	if g.Share.MailboxID != 3 || g.Share.SharedWithMailboxID != 8 {
		t.Errorf("decoded %+v", g)
	}

	c, got = routeServer(t, `{"success":true}`)
	r, err := c.Mailboxes.RevokeShare(testCtx, "mb_1", "mb_8")
	if err != nil || !r.Success {
		t.Fatalf("RevokeShare %+v %v", r, err)
	}
	got.expect(t, "DELETE", "/mailboxes/mb_1/shares/mb_8", "")
}

func TestMailboxesUnreadSummary(t *testing.T) {
	c, got := routeServer(t, `{"items":[{"mailboxId":1,"mailboxPublicId":"mb_1","inboxUnread":4},{"mailboxId":2,"mailboxPublicId":"mb_2","inboxUnread":null}]}`)
	res, err := c.Mailboxes.UnreadSummary(testCtx)
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/mailboxes/unread-summary", "")
	if *res.Items[0].InboxUnread != 4 || res.Items[1].InboxUnread != nil {
		t.Errorf("decoded %+v", res)
	}
}

func TestDomainsDkimRotation(t *testing.T) {
	body := `{"rotation":{"domainId":3,"state":"pending_dns","activeSelector":"ps1","pendingSelector":"ps2",
		"pendingPublicKey":"MIIB","pendingRecordName":"ps2._domainkey.x.com","pendingRecordValue":"v=DKIM1; k=rsa; p=MIIB",
		"startedAt":"x","publishedAt":null,"activatesAfter":null,"retiredSelector":null,"retireAfter":null}}`
	c, got := routeServer(t, body)
	r, err := c.Domains.StartDkimRotation(testCtx, 3)
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/domains/3/dkim/rotate", "")
	if r.State != DkimRotationPendingDNS || *r.PendingRecordName != "ps2._domainkey.x.com" || r.PublishedAt != nil {
		t.Errorf("decoded %+v", r)
	}
	if _, err := c.Domains.ActivateDkimRotation(testCtx, 3, &ActivateDkimRotationParams{Force: true}); err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/domains/3/dkim/rotate/activate", "force=true")
	if _, err := c.Domains.ActivateDkimRotation(testCtx, 3, nil); err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/domains/3/dkim/rotate/activate", "")
	if _, err := c.Domains.EnableDkimCname(testCtx, 3); err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/domains/3/dkim/cname", "")
	if _, err := c.Domains.CancelDkimRotation(testCtx, 3); err != nil {
		t.Fatal(err)
	}
	got.expect(t, "DELETE", "/domains/3/dkim/rotate", "")
}

func TestDomainsInboxPlacement(t *testing.T) {
	c, got := routeServer(t, `{"windowDays":7,"totals":{"sent":10,"accepted":8,"deferred":1,"bounced":1,"complained":0,
		"acceptanceRate":0.8,"complaintRate":0,"avgSpamScore":null},
		"senderSignals":[{"bucket":"throttled","ownership":"sender","provider":"gmail","code":"4.7.28","message":"rate","messages":1,"lastSeenAt":"x"}],
		"recipientSignals":[],"providers":[{"provider":"gmail","sent":10,"accepted":8,"deferred":1,"bounced":1,"complained":0,"acceptanceRate":0.8}]}`)
	res, err := c.Domains.GetInboxPlacement(testCtx, 3, IntPtr(7))
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/domains/3/placement", "days=7")
	if res.WindowDays != 7 || *res.Totals.AcceptanceRate != 0.8 || res.Totals.AvgSpamScore != nil ||
		*res.SenderSignals[0].Code != "4.7.28" || res.Providers[0].Provider != "gmail" {
		t.Errorf("decoded %+v", res)
	}
}

func TestWebhooksBatchReplay(t *testing.T) {
	c, got := routeServer(t, `{"replayed":1000,"remaining":12}`)
	res, err := c.Webhooks.BatchReplay(testCtx, 4, &BatchReplayWebhookInput{EventType: "email.bounced", WithinMinutes: IntPtr(60)})
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/webhooks/4/deliveries/batch-replay", "")
	b := got.bodyMap(t)
	if b["eventType"] != "email.bounced" || b["withinMinutes"] != float64(60) {
		t.Errorf("body = %v", b)
	}
	if res.Replayed != 1000 || res.Remaining != 12 {
		t.Errorf("decoded %+v", res)
	}
	if _, err := c.Webhooks.BatchReplay(testCtx, 4, nil); err != nil {
		t.Fatal(err)
	}
	if b := got.bodyMap(t); len(b) != 0 {
		t.Errorf("nil input must send {}, sent %v", b)
	}
}

func TestWorkflowsPostEvent(t *testing.T) {
	c, got := routeServer(t, `{"event":"order.placed","matched":2}`)
	res, err := c.Workflows.PostEvent(testCtx, &WorkflowEventInput{Event: "order.placed", Email: "a@b.c"})
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/workflows/events", "")
	b := got.bodyMap(t)
	if b["event"] != "order.placed" || b["email"] != "a@b.c" {
		t.Errorf("body = %v", b)
	}
	if _, ok := b["contact_id"]; ok {
		t.Error("empty contact_id must be omitted")
	}
	if res.Matched != 2 {
		t.Errorf("decoded %+v", res)
	}
}

func TestNotificationChannels(t *testing.T) {
	ch := `{"publicId":"nc_abc","type":"slack","name":"Ops","domainId":null,"mailboxId":null,"events":["email.bounced"],
		"active":true,"configSummary":{"webhookUrl":"https://hooks.slack.com/…"},"consecutiveFailures":0,"disabledAt":null,
		"disabledReason":null,"lastUsedAt":null,"createdAt":"x","updatedAt":"y"}`
	c, got := routeServer(t, `{"channel":`+ch+`}`)
	created, err := c.NotificationChannels.Create(testCtx, &CreateNotificationChannelInput{
		Type: NotificationChannelSlack, Name: "Ops", Events: []string{"email.bounced"},
		Config: map[string]string{"webhookUrl": "https://hooks.slack.com/x"},
	})
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/notification-channels", "")
	if b := got.bodyMap(t); b["type"] != "slack" || b["config"].(map[string]any)["webhookUrl"] == nil {
		t.Errorf("body = %v", b)
	}
	if created.PublicID != "nc_abc" || created.DomainID != nil || created.ConfigSummary["webhookUrl"] == "" {
		t.Errorf("decoded %+v", created)
	}

	if _, err := c.NotificationChannels.Get(testCtx, "nc_abc"); err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/notification-channels/nc_abc", "")

	if _, err := c.NotificationChannels.Update(testCtx, "nc_abc", &UpdateNotificationChannelInput{Enabled: BoolPtr(false), ClearDomain: true}); err != nil {
		t.Fatal(err)
	}
	got.expect(t, "PUT", "/notification-channels/nc_abc", "")
	b := got.bodyMap(t)
	if d, ok := b["domainId"]; !ok || d != nil || b["enabled"] != false {
		t.Errorf("update body = %v", b)
	}
	if _, ok := b["mailboxId"]; ok {
		t.Error("untouched mailboxId must be omitted")
	}

	c, got = routeServer(t, `{"channels":[`+ch+`]}`)
	l, err := c.NotificationChannels.List(testCtx)
	if err != nil || len(l.Channels) != 1 {
		t.Fatalf("List %+v %v", l, err)
	}
	got.expect(t, "GET", "/notification-channels", "")

	c, got = routeServer(t, `{"success":false,"statusCode":404,"responseBody":"no_service"}`)
	tr, err := c.NotificationChannels.Test(testCtx, "nc_abc")
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/notification-channels/nc_abc/test", "")
	if tr.Success || *tr.StatusCode != 404 {
		t.Errorf("decoded %+v", tr)
	}

	c, got = routeServer(t, `{"deliveries":[{"id":1,"channelId":2,"eventType":"email.bounced","payload":{"a":1},"statusCode":200,
		"responseBody":"ok","attempts":1,"nextRetryAt":null,"deliveredAt":"x","createdAt":"y"}],"meta":{"page":1,"perPage":20,"total":1,"totalPages":1}}`)
	d, err := c.NotificationChannels.GetDeliveries(testCtx, "nc_abc", &ListParams{Page: IntPtr(1)})
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/notification-channels/nc_abc/deliveries", "page=1")
	if d.Deliveries[0].EventType != "email.bounced" || d.Meta.Total != 1 {
		t.Errorf("decoded %+v", d)
	}

	c, got = routeServer(t, `{"success":true}`)
	if _, err := c.NotificationChannels.ReplayDelivery(testCtx, "nc_abc", 1); err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/notification-channels/nc_abc/deliveries/1/replay", "")
	if _, err := c.NotificationChannels.Delete(testCtx, "nc_abc"); err != nil {
		t.Fatal(err)
	}
	got.expect(t, "DELETE", "/notification-channels/nc_abc", "")
}

// Inputs the API reads as publicId strings or nullable fields. Before 0.8.0
// broadcast and signup-form topic/segment ids were sent as numbers (a 400
// from the API) and SignupFormField.Required could be omitted (also a 400).
func TestInputShapesMatchAPI(t *testing.T) {
	c, got := routeServer(t, `{"broadcast":{"id":1}}`)
	if _, err := c.Broadcasts.Create(testCtx, &CreateBroadcastInput{
		SegmentID: "seg_1", TopicID: "top_1", From: "a@x.com", Subject: "s",
		ABTest: &BroadcastABTestInput{Variants: []BroadcastABTestVariantInput{
			{Name: "A", Subject: "a", Weight: 50}, {Name: "B", Subject: "b", Weight: 50},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	b := got.bodyMap(t)
	if b["topic_id"] != "top_1" || len(b["ab_test"].(map[string]any)["variants"].([]any)) != 2 {
		t.Errorf("create broadcast body = %v", b)
	}

	if _, err := c.Broadcasts.Update(testCtx, "brd_1", &UpdateBroadcastInput{ClearTopic: true}); err != nil {
		t.Fatal(err)
	}
	if b := got.bodyMap(t); len(b) != 1 || b["topic_id"] != nil {
		t.Errorf("update broadcast body = %v, want only topic_id:null", b)
	}

	c, got = routeServer(t, `{"signupForm":{"id":1}}`)
	if _, err := c.SignupForms.Create(testCtx, &CreateSignupFormInput{
		Name: "f", SegmentID: "seg_1", TopicID: "top_1",
		Fields: []SignupFormField{{Name: "email", Type: "email", Label: "Email"}},
	}); err != nil {
		t.Fatal(err)
	}
	b = got.bodyMap(t)
	field := b["fields"].([]any)[0].(map[string]any)
	if b["segment_id"] != "seg_1" || b["topic_id"] != "top_1" || field["required"] != false {
		t.Errorf("create signup form body = %v", b)
	}
	if _, err := c.SignupForms.Update(testCtx, "sf_1", &UpdateSignupFormInput{Active: BoolPtr(true), ClearSegment: true}); err != nil {
		t.Fatal(err)
	}
	if b := got.bodyMap(t); len(b) != 2 || b["segment_id"] != nil || b["active"] != true {
		t.Errorf("update signup form body = %v", b)
	}

	c, got = routeServer(t, `{"domain":{"id":1}}`)
	if _, err := c.Domains.Update(testCtx, 1, &UpdateDomainInput{CatchAll: BoolPtr(true), CatchAllMailboxID: IntPtr(9), ClearBimiLogoURL: true}); err != nil {
		t.Fatal(err)
	}
	b = got.bodyMap(t)
	if bimi, ok := b["bimi_logo_url"]; !ok || bimi != nil || b["catch_all"] != true || b["catch_all_mailbox_id"] != float64(9) || len(b) != 3 {
		t.Errorf("update domain body = %v", b)
	}

	c, got = routeServer(t, `{"workflow":{"id":1}}`)
	if _, err := c.Workflows.Update(testCtx, "wf_1", &UpdateWorkflowInput{TriggerType: WorkflowTriggerCustom, TriggerConfig: map[string]any{"eventName": "order.placed"}}); err != nil {
		t.Fatal(err)
	}
	if b := got.bodyMap(t); b["trigger_type"] != "custom" || b["trigger_config"].(map[string]any)["eventName"] != "order.placed" {
		t.Errorf("update workflow body = %v", b)
	}
}

func TestMailboxesBulkCreate(t *testing.T) {
	c, got := routeServer(t, `{"dryRun":true,"summary":{"total":1,"created":0,"ready":1,"exists":0,"failed":0,"invitesSent":0},
		"rows":[{"index":0,"line":2,"address":"a@b.dk","status":"ready","error":null,"mailboxId":null,"aliases":["x@b.dk"],"quotaBytes":1073741824,"invite":"will_send"}]}`)
	res, err := c.Mailboxes.BulkCreate(testCtx, &BulkCreateMailboxesInput{
		Rows:   []BulkMailboxRow{{Address: "a@b.dk", Aliases: []string{"x"}, InviteEmail: "a@home.example", Line: 2}},
		DryRun: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/mailboxes/bulk", "")
	body := got.bodyMap(t)
	if body["dryRun"] != true {
		t.Errorf("dryRun = %v", body["dryRun"])
	}
	rows, _ := body["rows"].([]any)
	if len(rows) != 1 {
		t.Fatalf("rows = %#v", body["rows"])
	}
	if res.Summary.Ready != 1 || res.Rows[0].Status != "ready" || *res.Rows[0].Line != 2 || *res.Rows[0].Invite != "will_send" {
		t.Errorf("result = %+v", res)
	}
}

func TestMailboxesSendInvite(t *testing.T) {
	c, got := routeServer(t, `{"sent":true,"expiresAt":"2026-12-07T10:00:00.000Z"}`)
	res, err := c.Mailboxes.SendInvite(testCtx, "mb_1", "anna@home.example")
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/mailboxes/mb_1/invite", "")
	if got.bodyMap(t)["email"] != "anna@home.example" || !res.Sent {
		t.Errorf("body = %#v, res = %+v", got.body, res)
	}
}
