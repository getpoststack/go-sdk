package poststack

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestContactsCreateImportSendsMultipart(t *testing.T) {
	var fields = map[string]string{}
	var fileName, fileBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/contacts/imports" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatalf("parse multipart: %v", err)
		}
		for k, v := range r.MultipartForm.Value {
			fields[k] = v[0]
		}
		f, h, err := r.FormFile("file")
		if err != nil {
			t.Fatalf("file: %v", err)
		}
		b, _ := io.ReadAll(f)
		fileName, fileBody = h.Filename, string(b)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"import":{"id":"imp_1","status":"queued","mode":"update"}}`))
	}))
	t.Cleanup(srv.Close)
	c := newTestClient(t, srv)

	imp, err := c.Contacts.CreateImport(testCtx, &CreateContactImportInput{
		File:               []byte("email\na@x.test\n"),
		FileName:           "list.csv",
		PermissionAttested: true,
		Mode:               "update",
		Mapping:            map[string]string{"email": "email"},
		TopicIDs:           []string{"top_1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if imp.ID != "imp_1" || imp.Status != "queued" {
		t.Errorf("import = %+v", imp)
	}
	if fields["permission_attested"] != "true" || fields["mode"] != "update" {
		t.Errorf("fields = %v", fields)
	}
	if fields["mapping"] != `{"email":"email"}` || fields["topic_ids"] != `["top_1"]` {
		t.Errorf("json fields = %v", fields)
	}
	if _, ok := fields["create_properties"]; ok {
		t.Errorf("create_properties sent although nil")
	}
	if fileName != "list.csv" || !strings.Contains(fileBody, "a@x.test") {
		t.Errorf("file = %q %q", fileName, fileBody)
	}
}

func TestContactsCreateImportRequiresAttestation(t *testing.T) {
	c := NewClient("sk_test_x")
	if _, err := c.Contacts.CreateImport(testCtx, &CreateContactImportInput{File: []byte("email\n")}); err == nil {
		t.Fatal("expected an error without PermissionAttested")
	}
}

func TestContactsGDPR(t *testing.T) {
	c, got := routeServer(t, `{"erased":true,"contact_id":"con_1","erased_at":"2026-12-02T00:00:00Z","emails_redacted":2,"consent_records_anonymised":1}`)
	res, err := c.Contacts.Erase(testCtx, "con_1")
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/contacts/con_1/erase", "")
	if !res.Erased || res.EmailsRedacted != 2 {
		t.Errorf("result = %+v", res)
	}
	c2, got2 := routeServer(t, `{"contact_id":"con_1","consent":[{"source":"api","status":"confirmed","obtained_at":"x","created_at":"x"}]}`)
	recs, err := c2.Contacts.GetConsent(testCtx, "con_1")
	if err != nil || len(recs) != 1 || recs[0].Source != "api" {
		t.Fatalf("consent = %+v, %v", recs, err)
	}
	got2.expect(t, "GET", "/contacts/con_1/consent", "")
}

func TestContactsUpsert(t *testing.T) {
	c, got := routeServer(t, `{"contact":{"id":1,"publicId":"con_1","email":"a@x.test","unsubscribed":false,"createdAt":"x"},"created":false}`)
	res, err := c.Contacts.Upsert(testCtx, &CreateContactInput{Email: "a@x.test", BrandID: "brd_1", Properties: map[string]any{"plan": "pro"}})
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "PUT", "/contacts", "")
	body := got.bodyMap(t)
	if body["email"] != "a@x.test" || body["brand_id"] != "brd_1" {
		t.Errorf("body = %v", body)
	}
	if res.Created || res.Contact.PublicID != "con_1" {
		t.Errorf("result = %+v", res)
	}
}
