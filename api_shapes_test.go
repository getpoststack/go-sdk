package poststack

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Regression tests for 0.8.0: each one feeds the client the response shape
// the API actually sends (read off apps/api) and checks it decodes, or checks
// the request carries what the API reads.

// jsonServer answers every request with body as JSON and records the last
// request's path, raw query and body.
type recorded struct {
	path, query string
	body        map[string]any
	calls       atomic.Int32
}

func jsonServer(t *testing.T, status int, body string) (*httptest.Server, *recorded) {
	t.Helper()
	rec := &recorded{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.calls.Add(1)
		rec.path = r.URL.Path
		rec.query = r.URL.RawQuery
		rec.body = nil
		_ = json.NewDecoder(r.Body).Decode(&rec.body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv, rec
}

func TestQuota429IsNotRetried(t *testing.T) {
	// Monthly limit / daily external cap: 429 with no Retry-After.
	srv, rec := jsonServer(t, http.StatusTooManyRequests,
		`{"error":"Monthly email limit reached. Upgrade your plan.","code":"rate_limit_exceeded"}`)
	c := newTestClient(t, srv)
	_, err := c.Emails.Send(context.Background(), &SendEmailInput{From: "a@x.com", To: []string{"b@y.com"}})
	var apiErr *Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *Error, got %v", err)
	}
	if n := rec.calls.Load(); n != 1 {
		t.Errorf("quota 429 was retried: %d requests, want 1", n)
	}
	if !apiErr.IsQuotaExceeded() || apiErr.IsRateLimited() {
		t.Errorf("quota 429 misclassified: quota=%v rateLimited=%v", apiErr.IsQuotaExceeded(), apiErr.IsRateLimited())
	}
}

func TestQuotaCodes429AreNotRetried(t *testing.T) {
	// The API's specific quota codes: monthly plan limit, the daily external
	// cap, and the platform-wide pause on new senders.
	for _, code := range []string{"monthly_limit_exceeded", "daily_limit_exceeded", "send_limit_exceeded"} {
		t.Run(code, func(t *testing.T) {
			srv, rec := jsonServer(t, http.StatusTooManyRequests, `{"error":"limit","code":"`+code+`"}`)
			c := newTestClient(t, srv)
			_, err := c.Emails.Send(context.Background(), &SendEmailInput{From: "a@x.com", To: []string{"b@y.com"}})
			var apiErr *Error
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected *Error, got %v", err)
			}
			if n := rec.calls.Load(); n != 1 {
				t.Errorf("%s was retried: %d requests, want 1", code, n)
			}
			if apiErr.Code != code || !apiErr.IsQuotaExceeded() || apiErr.IsRateLimited() {
				t.Errorf("%s misclassified: code=%q quota=%v rateLimited=%v", code, apiErr.Code, apiErr.IsQuotaExceeded(), apiErr.IsRateLimited())
			}
		})
	}
}

func TestForwardInboundSendsCcAndBcc(t *testing.T) {
	srv, rec := jsonServer(t, http.StatusAccepted, `{"id":"em_1"}`)
	c := newTestClient(t, srv)
	_, err := c.InboundEmails.Forward(context.Background(), 7, &ForwardInboundInput{
		From: "me@x.com",
		To:   []string{"a@y.com"},
		CC:   []string{"c@y.com"},
		BCC:  []string{"b@y.com"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if rec.path != "/inbound/7/forward" {
		t.Errorf("path = %q", rec.path)
	}
	if cc, _ := rec.body["cc"].([]any); len(cc) != 1 || cc[0] != "c@y.com" {
		t.Errorf("cc = %v", rec.body["cc"])
	}
	if bcc, _ := rec.body["bcc"].([]any); len(bcc) != 1 || bcc[0] != "b@y.com" {
		t.Errorf("bcc = %v", rec.body["bcc"])
	}
}

func TestRateLimit429HonoursRetryAfter(t *testing.T) {
	var calls atomic.Int32
	var gaps []time.Duration
	last := time.Now()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		now := time.Now()
		if calls.Add(1) == 1 {
			w.Header().Set("Retry-After", "1")
			w.Header().Set("X-RateLimit-Limit", "60")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"Rate limit exceeded","code":"rate_limit_exceeded"}`))
			last = now
			return
		}
		gaps = append(gaps, now.Sub(last))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"em_1"}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	res, err := c.Emails.Send(context.Background(), &SendEmailInput{From: "a@x.com", To: []string{"b@y.com"}})
	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	if res.ID != "em_1" || calls.Load() != 2 {
		t.Fatalf("want a retry then success, got id=%q calls=%d", res.ID, calls.Load())
	}
	if len(gaps) != 1 || gaps[0] < 900*time.Millisecond {
		t.Errorf("retry did not wait for Retry-After: gaps=%v", gaps)
	}
}

func TestRateLimitErrorExposesHeaders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "30")
		w.Header().Set("X-RateLimit-Remaining", "0")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()
	c := NewClient("sk_test", WithBaseURL(srv.URL), WithMaxRetries(0))
	_, err := c.Domains.List(context.Background())
	var apiErr *Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *Error, got %v", err)
	}
	if apiErr.RetryAfter != 30*time.Second || apiErr.Headers.Get("X-RateLimit-Remaining") != "0" || !apiErr.IsRateLimited() {
		t.Errorf("got RetryAfter=%v headers=%v rateLimited=%v", apiErr.RetryAfter, apiErr.Headers, apiErr.IsRateLimited())
	}
}

func TestEmailValidationDecodesChecks(t *testing.T) {
	srv, _ := jsonServer(t, 200, `{"email":"a@gmail.com","result":"deliverable","checks":{"syntax":true,"mx":true,"disposable":false,"role":false,"free":true},"risk":"low"}`)
	v, err := newTestClient(t, srv).EmailValidations.Validate(context.Background(), "a@gmail.com")
	if err != nil {
		t.Fatal(err)
	}
	if !v.Checks.Syntax || !v.Checks.MX || !v.Checks.Free || v.Checks.Disposable {
		t.Errorf("checks not decoded: %+v", v.Checks)
	}
}

func TestAddSuppressionAlwaysSendsReason(t *testing.T) {
	srv, rec := jsonServer(t, 201, `{"success":true}`)
	_, _ = newTestClient(t, srv).Suppressions.Add(context.Background(), &AddSuppressionInput{Email: "a@x.com"})
	if _, ok := rec.body["reason"]; !ok {
		t.Errorf("reason omitted from body %v; the API requires it", rec.body)
	}
}

func TestAttachmentContentID(t *testing.T) {
	srv, rec := jsonServer(t, 202, `{"id":"em_1"}`)
	_, err := newTestClient(t, srv).Emails.Send(context.Background(), &SendEmailInput{
		From: "a@x.com", To: []string{"b@y.com"},
		Attachments: []Attachment{{Filename: "logo.png", Content: "AAAA", ContentID: "logo"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	att := rec.body["attachments"].([]any)[0].(map[string]any)
	if att["content_id"] != "logo" {
		t.Errorf("content_id not sent: %v", att)
	}
}

func TestUnpaginatedListShapes(t *testing.T) {
	ctx := context.Background()

	srv, _ := jsonServer(t, 200, `{"domains":[{"id":7,"publicId":"dom_7","name":"x.com","status":"verified"}]}`)
	d, err := newTestClient(t, srv).Domains.List(ctx)
	if err != nil || len(d.Domains) != 1 || d.Domains[0].ID != 7 {
		t.Errorf("Domains.List: %+v, %v", d, err)
	}

	srv, _ = jsonServer(t, 200, `{"segments":[{"id":3,"publicId":"seg_3","name":"VIP","rules":null,"contactCount":12}]}`)
	s, err := newTestClient(t, srv).Segments.List(ctx)
	if err != nil || len(s.Segments) != 1 || s.Segments[0].ID != 3 || s.Segments[0].PublicID != "seg_3" {
		t.Errorf("Segments.List: %+v, %v", s, err)
	}

	srv, _ = jsonServer(t, 200, `{"webhooks":[{"id":9,"url":"https://h","events":["email.sent"],"active":true,"consecutiveFailures":0,"lastDeliveryStatus":200}]}`)
	w, err := newTestClient(t, srv).Webhooks.List(ctx)
	if err != nil || len(w.Webhooks) != 1 || w.Webhooks[0].ID != 9 || *w.Webhooks[0].LastDeliveryStatus != 200 {
		t.Errorf("Webhooks.List: %+v, %v", w, err)
	}
}

func TestWebhookDeliveriesShape(t *testing.T) {
	srv, _ := jsonServer(t, 200, `{"deliveries":[{"id":1,"webhookId":9,"eventType":"email.delivered","payload":{},"statusCode":500,"responseBody":"x","attempts":2,"nextRetryAt":"2026-01-01T00:00:00Z","deliveredAt":null,"createdAt":"2026-01-01T00:00:00Z"}],"pagination":{"page":1,"perPage":20,"total":1,"totalPages":1}}`)
	res, err := newTestClient(t, srv).Webhooks.GetDeliveries(context.Background(), 9, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Deliveries) != 1 || res.Deliveries[0].EventType != "email.delivered" || res.Pagination.Total != 1 {
		t.Errorf("deliveries not decoded: %+v", res)
	}
}

func TestDmarcReportsShapeAndPerPage(t *testing.T) {
	srv, rec := jsonServer(t, 200, `{"reports":[{"id":1,"reportId":"r1","orgName":"google.com","domain":"x.com","status":"processed","createdAt":"2026-01-01T00:00:00Z"}],"pagination":{"page":2,"perPage":5,"total":6,"totalPages":2}}`)
	res, err := newTestClient(t, srv).Domains.GetDmarcReports(context.Background(), 1, &ListParams{Page: IntPtr(2), PerPage: IntPtr(5)})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Reports) != 1 || res.Reports[0].OrgName != "google.com" || res.Pagination.PerPage != 5 {
		t.Errorf("reports not decoded: %+v", res)
	}
	if !strings.Contains(rec.query, "perPage=5") || strings.Contains(rec.query, "per_page") {
		t.Errorf("DMARC reports must send perPage, got %q", rec.query)
	}
}

func TestExportCSVSegmentAndRawBody(t *testing.T) {
	// Even if something in between labels the CSV as JSON, it must come back
	// as text rather than going through the JSON decoder.
	srv, rec := jsonServer(t, 200, "email\na@x.com\n")
	got, err := newTestClient(t, srv).Contacts.ExportCSV(context.Background(), &ExportContactsParams{SegmentID: "seg_1"})
	if err != nil {
		t.Fatal(err)
	}
	if got != "email\na@x.com\n" {
		t.Errorf("CSV body: %q", got)
	}
	if rec.query != "segment_id=seg_1" {
		t.Errorf("segment_id not sent: %q", rec.query)
	}
}

func TestWorkflowTriggerReturnsRun(t *testing.T) {
	srv, _ := jsonServer(t, 201, `{"run":{"id":42,"workflowId":1,"contactId":5,"status":"running","currentNodeId":3,"nodesVisited":0,"startedAt":"2026-01-01T00:00:00Z","completedAt":null}}`)
	res, err := newTestClient(t, srv).Workflows.Trigger(context.Background(), "wf_1", &TriggerWorkflowInput{ContactID: "con_1"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Run.ID != 42 || res.Run.Status != "running" {
		t.Errorf("run not decoded: %+v", res)
	}
}

func TestUsePresetStringIDAndPresetList(t *testing.T) {
	srv, rec := jsonServer(t, 201, `{"template":{"id":1,"publicId":"tpl_1","name":"Welcome","subject":"Hi","published":false,"version":1}}`)
	tpl, err := newTestClient(t, srv).Templates.UsePreset(context.Background(), "welcome")
	if err != nil {
		t.Fatal(err)
	}
	if rec.path != "/templates/presets/welcome/use" || tpl.PublicID != "tpl_1" {
		t.Errorf("path=%q template=%+v", rec.path, tpl)
	}

	srv, _ = jsonServer(t, 200, `{"data":[{"id":"welcome","name":"Welcome","subject":"Hi","html":"<p>","variables":["name"]}]}`)
	p, err := newTestClient(t, srv).Templates.GetPresets(context.Background())
	if err != nil || len(p.Data) != 1 || p.Data[0].ID != "welcome" {
		t.Errorf("GetPresets: %+v, %v", p, err)
	}
}

func TestImportResultErrorsAreStrings(t *testing.T) {
	srv, _ := jsonServer(t, 200, `{"imported":1,"skipped":1,"errors":["bad@x: invalid"]}`)
	res, err := newTestClient(t, srv).Contacts.Import(context.Background(), &ImportContactsInput{
		Contacts: []ImportContactInput{{Email: "a@x.com", Properties: map[string]string{"plan": "pro"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Imported != 1 || len(res.Errors) != 1 || res.Errors[0] != "bad@x: invalid" {
		t.Errorf("import result: %+v", res)
	}
}

func TestNumericIDsDecode(t *testing.T) {
	ctx := context.Background()
	srv, _ := jsonServer(t, 200, `{"contact":{"id":11,"publicId":"con_11","email":"a@x.com","unsubscribed":false}}`)
	con, err := newTestClient(t, srv).Contacts.Get(ctx, "con_11")
	if err != nil || con.ID != 11 || con.PublicID != "con_11" {
		t.Errorf("Contacts.Get: %+v, %v", con, err)
	}

	srv, _ = jsonServer(t, 200, `{"email":{"id":5,"publicId":"em_5","fromAddress":"a@x.com","toAddresses":["b@y.com"],"subject":"s","status":"deferred","attachments":[{"filename":"a.pdf","content_type":null,"size":3}]}}`)
	em, err := newTestClient(t, srv).Emails.Get(ctx, "em_5")
	if err != nil || em.ID != 5 || em.Status != EmailStatusDeferred || em.ToAddresses[0] != "b@y.com" || em.Attachments[0].Size != 3 {
		t.Errorf("Emails.Get: %+v, %v", em, err)
	}
}

func TestVariantStatsWinner(t *testing.T) {
	srv, _ := jsonServer(t, 200, `{"variants":[{"id":1,"name":"A","openRate":0.5}],"winnerVariantId":1}`)
	st, err := newTestClient(t, srv).Broadcasts.GetVariantStats(context.Background(), "bc_1")
	if err != nil || st.WinnerVariantID == nil || *st.WinnerVariantID != 1 || st.Variants[0].OpenRate != 0.5 {
		t.Errorf("variant stats: %+v, %v", st, err)
	}
}

func TestSegmentAddContactsAndMembers(t *testing.T) {
	srv, _ := jsonServer(t, 200, `{"added":2}`)
	res, err := newTestClient(t, srv).Segments.AddContacts(context.Background(), "seg_1", &AddContactsInput{ContactIDs: []string{"con_1", "con_2"}})
	if err != nil || res.Added != 2 {
		t.Errorf("AddContacts: %+v, %v", res, err)
	}
	srv, rec := jsonServer(t, 200, `{"data":[{"id":1,"publicId":"con_1","email":"a@x.com"}],"meta":{"page":1,"perPage":50,"total":1,"totalPages":1}}`)
	m, err := newTestClient(t, srv).Segments.Members(context.Background(), "seg_1", nil)
	if err != nil || rec.path != "/segments/seg_1/members" || len(m.Data) != 1 {
		t.Errorf("Members: %+v, %v (path %q)", m, err, rec.path)
	}
}
