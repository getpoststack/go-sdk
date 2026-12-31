package poststack

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

// newTestClient returns a client pointed at the supplied test server.
func newTestClient(t *testing.T, srv *httptest.Server) *Client {
	t.Helper()
	return NewClient("sk_test_abc", WithBaseURL(srv.URL), WithTimeout(5*time.Second))
}

// TestAuthHeader verifies every request carries the Bearer token, JSON headers,
// and user-agent.
func TestAuthHeader(t *testing.T) {
	var gotAuth, gotUA, gotAccept string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotUA = r.Header.Get("User-Agent")
		gotAccept = r.Header.Get("Accept")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"em_123"}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	res, err := c.Emails.Send(context.Background(), &SendEmailInput{
		From:    "a@example.com",
		To:      []string{"b@example.com"},
		Subject: "hi",
	})
	if err != nil {
		t.Fatalf("Send: unexpected error: %v", err)
	}
	if res.ID != "em_123" {
		t.Fatalf("Send: expected id em_123, got %q", res.ID)
	}
	if gotAuth != "Bearer sk_test_abc" {
		t.Errorf("Authorization header: want %q, got %q", "Bearer sk_test_abc", gotAuth)
	}
	if !strings.HasPrefix(gotUA, "PostStack-Go-SDK/") {
		t.Errorf("User-Agent: expected PostStack-Go-SDK/ prefix, got %q", gotUA)
	}
	if gotAccept != "application/json" {
		t.Errorf("Accept header: want application/json, got %q", gotAccept)
	}
}

// TestErrorParsing verifies a 4xx JSON body is turned into *Error with status,
// code, message, and request id.
func TestErrorParsing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Request-Id", "req_xyz")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"error":"bad email","code":"invalid_request"}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	_, err := c.Emails.Send(context.Background(), &SendEmailInput{From: "x", To: []string{"y"}})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var apiErr *Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *Error, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("StatusCode: want 422, got %d", apiErr.StatusCode)
	}
	if apiErr.Message != "bad email" {
		t.Errorf("Message: want 'bad email', got %q", apiErr.Message)
	}
	if apiErr.Code != "invalid_request" {
		t.Errorf("Code: want 'invalid_request', got %q", apiErr.Code)
	}
	if apiErr.RequestID != "req_xyz" {
		t.Errorf("RequestID: want 'req_xyz', got %q", apiErr.RequestID)
	}
	if !strings.Contains(apiErr.Error(), "bad email") {
		t.Errorf("Error() string missing message: %s", apiErr.Error())
	}
}

// TestErrorFallback verifies a 5xx without JSON body still produces a
// usable *Error using HTTP status text.
func TestErrorFallback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	_, err := c.Emails.Get(context.Background(), "em_missing")
	var apiErr *Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *Error, got %v", err)
	}
	if apiErr.StatusCode != 502 {
		t.Errorf("StatusCode: want 502, got %d", apiErr.StatusCode)
	}
	if apiErr.Message == "" {
		t.Error("Message: expected non-empty fallback")
	}
}

// TestQueryParams verifies list parameters are serialized correctly.
func TestQueryParams(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[],"meta":{"page":2,"perPage":25,"total":0,"totalPages":0}}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	page := 2
	per := 25
	_, err := c.Emails.List(context.Background(), &ListEmailsParams{
		Page:    &page,
		PerPage: &per,
		Status:  EmailStatusDelivered,
		Tag:     "welcome",
	})
	if err != nil {
		t.Fatalf("List: unexpected error: %v", err)
	}
	// Query order is not guaranteed but url.Values.Encode sorts alphabetically.
	wantContains := []string{"page=2", "per_page=25", "status=delivered", "tag=welcome"}
	for _, w := range wantContains {
		if !strings.Contains(gotQuery, w) {
			t.Errorf("query %q missing %q", gotQuery, w)
		}
	}
}

// TestJSONBody verifies POST body is correctly marshalled.
func TestJSONBody(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"domain":{"id":1,"publicId":"dom_1","name":"example.com","status":"pending","region":"eu-west-1","dnsRecords":[],"openTracking":true,"clickTracking":true,"catchAll":false,"tlsMode":"opportunistic","createdAt":"2026-01-01T00:00:00Z"}}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	d, err := c.Domains.Create(context.Background(), &CreateDomainInput{
		Name:   "example.com",
		Region: RegionEUWest1,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	// The API wraps the domain in {"domain": ...}; decoding the body straight
	// into Domain left every field zero.
	if d.ID != 1 || d.Name != "example.com" || d.PublicID != "dom_1" {
		t.Errorf("Create: domain not unwrapped, got %+v", d)
	}
	if gotBody["name"] != "example.com" {
		t.Errorf("body.name: want example.com, got %v", gotBody["name"])
	}
	if gotBody["region"] != "eu-west-1" {
		t.Errorf("body.region: want eu-west-1, got %v", gotBody["region"])
	}
}

// TestRotateSecretSendsGraceHours verifies the rotation grace window reaches
// the wire, including the one value that matters most: 0, the immediate
// cutover you ask for when the old secret has leaked. A `*int` is used
// precisely so 0 survives `omitempty` — a plain int would be dropped and
// silently turn a leak response into a 24h window in which the compromised
// secret still verifies.
func TestRotateSecretSendsGraceHours(t *testing.T) {
	var gotBody map[string]any
	var gotContentType string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotContentType = r.Header.Get("Content-Type")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"webhook":{"id":17,"url":"https://x.test","events":[],"active":true,"createdAt":"2026-01-01T00:00:00Z","secretRotatedAt":"2026-01-02T00:00:00Z","previousSecretExpiresAt":null},"signingSecret":"whsec_new"}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	res, err := c.Webhooks.RotateSecret(context.Background(), 17, &RotateWebhookSecretInput{
		GraceHours: IntPtr(0),
	})
	if err != nil {
		t.Fatalf("RotateSecret: %v", err)
	}
	if gotContentType != "application/json" {
		t.Errorf("Content-Type: want application/json, got %q", gotContentType)
	}
	grace, ok := gotBody["graceHours"]
	if !ok {
		t.Fatalf("body missing graceHours: %v", gotBody)
	}
	if grace != float64(0) {
		t.Errorf("body.graceHours: want 0, got %v", grace)
	}
	if res.SigningSecret != "whsec_new" {
		t.Errorf("SigningSecret: want whsec_new, got %q", res.SigningSecret)
	}
	if res.Webhook.SecretRotatedAt == nil || *res.Webhook.SecretRotatedAt != "2026-01-02T00:00:00Z" {
		t.Errorf("SecretRotatedAt not decoded: %v", res.Webhook.SecretRotatedAt)
	}
	if res.Webhook.PreviousSecretExpiresAt != nil {
		t.Errorf("PreviousSecretExpiresAt: want nil for an immediate cutover, got %v", *res.Webhook.PreviousSecretExpiresAt)
	}
}

// TestRotateSecretNilInputSendsNoBody pins the bodyless POST. A typed nil
// *RotateWebhookSecretInput handed straight to the marshaller becomes a
// literal `null` body with a JSON content type, which the endpoint's validator
// rejects — so the nil case must produce no body at all and let the server
// apply its default window.
func TestRotateSecretNilInputSendsNoBody(t *testing.T) {
	var gotContentType string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotContentType = r.Header.Get("Content-Type")
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"webhook":{"id":17,"url":"https://x.test","events":[],"active":true,"createdAt":"2026-01-01T00:00:00Z"},"signingSecret":"whsec_new"}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	if _, err := c.Webhooks.RotateSecret(context.Background(), 17, nil); err != nil {
		t.Fatalf("RotateSecret: %v", err)
	}
	if len(gotBody) != 0 {
		t.Errorf("body: want empty, got %q", gotBody)
	}
	if gotContentType != "" {
		t.Errorf("Content-Type: want unset for a bodyless POST, got %q", gotContentType)
	}
}

// TestUpdateMailboxForwardingBody verifies the auto-forward fields serialize,
// and in particular that clearing the destination survives `omitempty`: an
// empty *string is the only way to turn forwarding off, so it must be sent
// rather than dropped.
func TestUpdateMailboxForwardingBody(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"mailbox":{"id":1,"publicId":"mb_abc","teamId":1,"domainId":2,"emailAddress":"a@x.test","displayName":null,"quotaBytes":1073741824,"status":"active","webhookEnabled":true,"forwardTo":null,"forwardMode":"relay","forwardKeepCopy":true,"lastLoginAt":null,"createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z"}}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	res, err := c.Mailboxes.Update(context.Background(), "mb_abc", &UpdateMailboxInput{
		ForwardTo:       StringPtr(""),
		ForwardMode:     MailboxForwardWrapped,
		ForwardKeepCopy: BoolPtr(false),
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if got, ok := gotBody["forwardTo"]; !ok || got != "" {
		t.Errorf("body.forwardTo: want \"\" (disable), got %v (present=%t)", got, ok)
	}
	if gotBody["forwardMode"] != "wrapped" {
		t.Errorf("body.forwardMode: want wrapped, got %v", gotBody["forwardMode"])
	}
	if gotBody["forwardKeepCopy"] != false {
		t.Errorf("body.forwardKeepCopy: want false, got %v", gotBody["forwardKeepCopy"])
	}
	if res.Mailbox.ForwardMode != MailboxForwardRelay {
		t.Errorf("response ForwardMode: want relay, got %q", res.Mailbox.ForwardMode)
	}
	if !res.Mailbox.ForwardKeepCopy {
		t.Error("response ForwardKeepCopy: want true")
	}
}

// TestResourceWiring verifies every resource field is attached.
func TestResourceWiring(t *testing.T) {
	c := NewClient("sk_test")
	cases := map[string]any{
		"Emails":               c.Emails,
		"Domains":              c.Domains,
		"Contacts":             c.Contacts,
		"ContactProperties":    c.ContactProperties,
		"Segments":             c.Segments,
		"Templates":            c.Templates,
		"Webhooks":             c.Webhooks,
		"Broadcasts":           c.Broadcasts,
		"Suppressions":         c.Suppressions,
		"APIKeys":              c.APIKeys,
		"Mailboxes":            c.Mailboxes,
		"MailMigrations":       c.MailMigrations,
		"MailArchive":          c.MailArchive,
		"MailGroups":           c.MailGroups,
		"InboundEmails":        c.InboundEmails,
		"SubscriptionTopics":   c.SubscriptionTopics,
		"Tags":                 c.Tags,
		"AudienceSettings":     c.AudienceSettings,
		"SendingAllowance":     c.SendingAllowance,
		"Workflows":            c.Workflows,
		"SignupForms":          c.SignupForms,
		"EmailValidations":     c.EmailValidations,
		"NotificationChannels": c.NotificationChannels,
		"BrandKit":             c.BrandKit,
		"Assets":               c.Assets,
		"Brands":               c.Brands,
		"Agency":               c.Agency,
	}
	for name, ref := range cases {
		if ref == nil {
			t.Errorf("resource %s is nil", name)
		}
	}
	// Every *Resource field on Client must be covered by `cases` above, so a
	// newly added resource can't silently skip the nil check. Derived via
	// reflection instead of a hardcoded count (which went stale when resources
	// were added past 15).
	ct := reflect.TypeOf(c).Elem()
	for i := 0; i < ct.NumField(); i++ {
		f := ct.Field(i)
		if !strings.HasSuffix(f.Type.String(), "Resource") {
			continue
		}
		if _, ok := cases[f.Name]; !ok {
			t.Errorf("resource field %q is not covered by TestResourceWiring", f.Name)
		}
	}
}

// TestBaseURLTrimming verifies WithBaseURL strips a trailing slash.
func TestBaseURLTrimming(t *testing.T) {
	c := NewClient("sk_test", WithBaseURL("https://api.example.com/"))
	if c.baseURL != "https://api.example.com" {
		t.Errorf("baseURL: want https://api.example.com, got %q", c.baseURL)
	}
}

// TestCSVExport verifies non-JSON responses are returned as a string when the
// caller passes *string.
func TestCSVExport(t *testing.T) {
	csv := "email,first_name\na@example.com,Alice\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/csv")
		_, _ = w.Write([]byte(csv))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	got, err := c.Contacts.ExportCSV(context.Background(), nil)
	if err != nil {
		t.Fatalf("ExportCSV: %v", err)
	}
	if got != csv {
		t.Errorf("ExportCSV body: want %q, got %q", csv, got)
	}
}

// TestDeleteSendsCorrectMethod verifies DELETE routes use DELETE.
func TestDeleteSendsCorrectMethod(t *testing.T) {
	var gotMethod string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	_, err := c.Domains.Delete(context.Background(), 42)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method: want DELETE, got %s", gotMethod)
	}
}

// TestPatchSendsCorrectMethod verifies PATCH routes use PATCH.
func TestPatchSendsCorrectMethod(t *testing.T) {
	var gotMethod string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"c_1","email":"a@example.com","unsubscribed":false,"createdAt":"2026-01-01"}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	_, err := c.Contacts.Update(context.Background(), "c_1", &UpdateContactInput{FirstName: "Alice"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if gotMethod != http.MethodPatch {
		t.Errorf("method: want PATCH, got %s", gotMethod)
	}
}

// TestSendReplayAndBatchResults verifies the idempotency and per-element
// fields decode: a replay used to be indistinguishable from a fresh send, and
// a failed batch element came back as an empty ID with its error dropped.
func TestSendReplayAndBatchResults(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		if strings.HasSuffix(r.URL.Path, "/batch") {
			_, _ = w.Write([]byte(`{"data":[{"id":"em_1","replayed":true},{"error":"Domain 'x.com' is not verified"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"id":"em_1","replayed":true}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	res, err := c.Emails.Send(context.Background(), &SendEmailInput{From: "a@example.com", To: []string{"b@example.com"}, IdempotencyKey: "order-1"})
	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	if res.ID != "em_1" || !res.Replayed || res.TestMode {
		t.Fatalf("Send: got %+v", res)
	}

	batch, err := c.Emails.Batch(context.Background(), &BatchSendInput{Emails: []SendEmailInput{{}, {}}})
	if err != nil {
		t.Fatalf("Batch: %v", err)
	}
	want := []BatchSendResult{{ID: "em_1", Replayed: true}, {Error: "Domain 'x.com' is not verified"}}
	if !reflect.DeepEqual(batch.Data, want) {
		t.Fatalf("Batch: want %+v, got %+v", want, batch.Data)
	}
}
