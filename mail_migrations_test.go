package poststack

import "testing"

const migrationBody = `{"migration":{"id":"mig_1","domain":{"id":"dom_1","name":"kunde.dk"},
	"provider":{"name":"one.com","kind":"imap","host":"imap.one.com","port":993,"secure":true},
	"status":"running","mx":{"pointsHere":false,"checkedAt":null,"hint":"mx1.one.com","cutoverDetectedAt":null,"expected":"inbound.poststack.dev"},
	"keepSyncingUntil":null,"createdAt":"2026-11-22T10:00:00.000Z","startedAt":null,"finishRequestedAt":null,
	"completedAt":null,"cancelledAt":null,"credentialsPurgedAt":null,
	"totals":{"accounts":1,"sourceMessages":10,"sourceBytes":2048,"copiedMessages":4,"copiedBytes":512,"skippedMessages":0,"needsAttention":0},
	"accounts":[{"id":"mma_1","address":"anna@kunde.dk","sourceUsername":"anna@kunde.dk","status":"copying",
		"mailbox":{"id":"mb_1","quotaBytes":1073741824},"createsMailbox":false,"plannedQuotaBytes":null,"keepsPassword":true,
		"source":{"folders":3,"messages":10,"bytes":2048,"scannedAt":"2026-11-22T10:01:00.000Z"},
		"copied":{"messages":4,"bytes":512},"skippedMessages":0,"skippedItems":[],
		"initialSyncCompletedAt":null,"lastSyncAt":null,"nextRunAt":null,"lastError":null,"lastErrorAt":null}]}}`

func TestMailMigrationsGet(t *testing.T) {
	c, got := routeServer(t, migrationBody)
	res, err := c.MailMigrations.Get(testCtx, "mig_1")
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "GET", "/mail-migrations/mig_1", "")
	m := res.Migration
	if m.Provider.Host != "imap.one.com" || m.MX.Expected != "inbound.poststack.dev" || *m.MX.Hint != "mx1.one.com" ||
		m.Totals.CopiedMessages != 4 || m.Accounts[0].Mailbox.ID != "mb_1" || *m.Accounts[0].Source.Folders != 3 ||
		m.Accounts[0].Status != MailMigrationAccountCopying {
		t.Errorf("decoded %+v", m)
	}
}

func TestMailMigrationsDiscover(t *testing.T) {
	c, got := routeServer(t, `{"domain":{"id":"dom_1","name":"kunde.dk"},"discovery":{"kind":"found",
		"candidates":[{"providerName":"simply.com","kind":"imap","imap":{"host":"mail.simply.com","port":993,"secure":true},"passwordHelp":null}],
		"mxHosts":["mx.simply.com"]}}`)
	res, err := c.MailMigrations.Discover(testCtx, "dom_1")
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/mail-migrations/discover", "")
	if got.bodyMap(t)["domainId"] != "dom_1" {
		t.Errorf("body = %v", got.body)
	}
	if res.Discovery.Kind != "found" || res.Discovery.Candidates[0].IMAP.Host != "mail.simply.com" {
		t.Errorf("decoded %+v", res)
	}
}

func TestMailMigrationsAddAccounts(t *testing.T) {
	c, got := routeServer(t, `{"added":[],"rejected":[{"index":0,"address":"anna@kunde.dk","error":"one.com did not accept the password."}]}`)
	res, err := c.MailMigrations.AddAccounts(testCtx, "mig_1", []MailMigrationAccountInput{{Address: "anna", SourcePassword: "pw"}})
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/mail-migrations/mig_1/accounts", "")
	accounts := got.bodyMap(t)["accounts"].([]any)
	first := accounts[0].(map[string]any)
	if first["address"] != "anna" || first["sourcePassword"] != "pw" {
		t.Errorf("body = %v", first)
	}
	if _, ok := first["mailboxPassword"]; ok {
		t.Error("an empty mailboxPassword must be omitted (it would replace the kept password)")
	}
	if res.Rejected[0].Index != 0 || res.Rejected[0].Error == "" {
		t.Errorf("decoded %+v", res)
	}
}

func TestMailMigrationsActions(t *testing.T) {
	c, got := routeServer(t, migrationBody)
	for path, call := range map[string]func() (*MailMigrationResponse, error){
		"/mail-migrations/mig_1/start":  func() (*MailMigrationResponse, error) { return c.MailMigrations.Start(testCtx, "mig_1") },
		"/mail-migrations/mig_1/sync":   func() (*MailMigrationResponse, error) { return c.MailMigrations.Sync(testCtx, "mig_1") },
		"/mail-migrations/mig_1/finish": func() (*MailMigrationResponse, error) { return c.MailMigrations.Finish(testCtx, "mig_1") },
		"/mail-migrations/mig_1/cancel": func() (*MailMigrationResponse, error) { return c.MailMigrations.Cancel(testCtx, "mig_1") },
		"/mail-migrations/mig_1/accounts/mma_1/retry": func() (*MailMigrationResponse, error) {
			return c.MailMigrations.RetryAccount(testCtx, "mig_1", "mma_1")
		},
	} {
		if _, err := call(); err != nil {
			t.Fatal(err)
		}
		got.expect(t, "POST", path, "")
		if got.body != nil {
			t.Errorf("%s sent a body: %v", path, got.body)
		}
	}
	if _, err := c.MailMigrations.RemoveAccount(testCtx, "mig_1", "mma_1"); err != nil {
		t.Fatal(err)
	}
	got.expect(t, "DELETE", "/mail-migrations/mig_1/accounts/mma_1", "")
	if err := c.MailMigrations.Delete(testCtx, "mig/1"); err != nil {
		t.Fatal(err)
	}
	got.expect(t, "DELETE", "/mail-migrations/mig%2F1", "")
}

func TestMailMigrationsSignInLink(t *testing.T) {
	c, got := routeServer(t, `{"url":"https://poststack.dev/api/mail-migration-sign-in/microsoft?t=x","expiresAt":"2026-12-06T10:00:00.000Z"}`)
	res, err := c.MailMigrations.SignInLink(testCtx, "mig_1", "mma_1")
	if err != nil {
		t.Fatal(err)
	}
	got.expect(t, "POST", "/mail-migrations/mig_1/accounts/mma_1/sign-in-link", "")
	if res.URL == "" || res.ExpiresAt == "" {
		t.Errorf("decoded %+v", res)
	}
}
