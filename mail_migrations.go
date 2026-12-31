package poststack

import (
	"context"
	"fmt"
	"net/url"
)

// MailMigrationsResource exposes /mail-migrations: moving a domain's
// mailboxes here from another provider (one.com, simply.com, Google
// Workspace, …) over IMAP.
//
// The usual flow is Discover → Create → AddAccounts → Start, then point the
// domain's MX at PostStack. Until then each pass keeps the copy in step with
// the old mailboxes (new mail, read/flagged state, mail moved or deleted
// there). A week after the MX moves the migration completes on its own (or
// call Finish) and every stored password is deleted. Passwords are never
// returned by any endpoint.
type MailMigrationsResource struct {
	client *Client
}

// MailMigrationStatus is the lifecycle state of a migration.
type MailMigrationStatus string

const (
	MailMigrationDraft      MailMigrationStatus = "draft"
	MailMigrationRunning    MailMigrationStatus = "running"
	MailMigrationCompleting MailMigrationStatus = "completing"
	MailMigrationCompleted  MailMigrationStatus = "completed"
	MailMigrationCancelled  MailMigrationStatus = "cancelled"
)

// MailMigrationAccountStatus is where one mailbox's copy is.
type MailMigrationAccountStatus string

const (
	// MailMigrationAccountAwaitingSignIn is a Microsoft 365 mailbox waiting
	// for its owner to sign in from its SignInLink.
	MailMigrationAccountAwaitingSignIn MailMigrationAccountStatus = "awaiting_sign_in"
	MailMigrationAccountScanning       MailMigrationAccountStatus = "scanning"
	MailMigrationAccountReady          MailMigrationAccountStatus = "ready"
	MailMigrationAccountCopying        MailMigrationAccountStatus = "copying"
	MailMigrationAccountSynced         MailMigrationAccountStatus = "synced"
	MailMigrationAccountAuthFailed     MailMigrationAccountStatus = "auth_failed"
	MailMigrationAccountOverQuota      MailMigrationAccountStatus = "over_quota"
	MailMigrationAccountError          MailMigrationAccountStatus = "error"
	MailMigrationAccountCompleted      MailMigrationAccountStatus = "completed"
	MailMigrationAccountCancelled      MailMigrationAccountStatus = "cancelled"
)

// MailMigrationServer is an IMAP server at the old provider.
type MailMigrationServer struct {
	Host string `json:"host"`
	// Port is 993 (TLS) or 143 (STARTTLS).
	Port   int  `json:"port"`
	Secure bool `json:"secure"`
}

// MailMigrationSourceCandidate is one provider discovery thinks holds the mail.
type MailMigrationSourceCandidate struct {
	ProviderName string `json:"providerName"`
	// Kind is "gmail" (labels become folders), "microsoft" (each mailbox
	// signs in with Microsoft) or "imap".
	Kind string              `json:"kind"`
	IMAP MailMigrationServer `json:"imap"`
	// PasswordHelp says what to use as the password there, when it is not
	// the usual one (an app password, for instance).
	PasswordHelp *string `json:"passwordHelp"`
	// OrgWideAccess is true for Gmail when a Google Workspace admin can
	// authorise PostStack for the whole organisation (GoogleAccess "delegated").
	OrgWideAccess bool `json:"orgWideAccess,omitempty"`
}

// MailMigrationDiscovery is where a domain's mail is today. Kind is one of
// "found" (Candidates), "unsupported" (ProviderName, Reason), "no_mailboxes"
// (Reason), "already_here" or "unknown".
type MailMigrationDiscovery struct {
	Kind         string                         `json:"kind"`
	Candidates   []MailMigrationSourceCandidate `json:"candidates,omitempty"`
	ProviderName string                         `json:"providerName,omitempty"`
	Reason       string                         `json:"reason,omitempty"`
	MXHosts      []string                       `json:"mxHosts"`
}

// MailMigrationDiscoverResponse is the answer of Discover.
type MailMigrationDiscoverResponse struct {
	Domain    MailMigrationDomain    `json:"domain"`
	Discovery MailMigrationDiscovery `json:"discovery"`
}

// MailMigrationDomain names the migration's domain.
type MailMigrationDomain struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// MailMigrationSkippedItem is a message the copy left behind, and why.
type MailMigrationSkippedItem struct {
	Folder    string  `json:"folder"`
	UID       int64   `json:"uid"`
	SizeBytes *int64  `json:"sizeBytes"`
	Date      *string `json:"date"`
	Reason    string  `json:"reason"`
}

// MailMigrationAccount is one mailbox being moved.
// MailMigrationFilters is what became of the old provider's mail filters,
// read over ManageSieve after the first copy. State is "imported", "none",
// "not_offered" (no ManageSieve there: one.com, Gmail, Microsoft 365),
// "kept_existing" (the mailbox here already had filters) or "failed".
type MailMigrationFilters struct {
	State    string `json:"state"`
	Imported int    `json:"imported"`
	// LeftBehind lists the filters that could not come across, and why.
	LeftBehind []struct {
		Name   string `json:"name"`
		Reason string `json:"reason"`
	} `json:"leftBehind"`
	CheckedAt string `json:"checkedAt"`
}

// MailMigrationSettings is a Gmail account's settings brought across after
// its first copy (signature, aliases, auto-reply, forwarding). Nothing that
// exists here is overwritten. State is "imported", "not_available" or "failed".
type MailMigrationSettings struct {
	State     string  `json:"state"`
	Reason    *string `json:"reason"`
	Signature string  `json:"signature"`
	Aliases   struct {
		Added      []string `json:"added"`
		LeftBehind []struct {
			Address string `json:"address"`
			Reason  string `json:"reason"`
		} `json:"leftBehind"`
	} `json:"aliases"`
	Vacation *struct {
		Subject      string  `json:"subject"`
		Text         string  `json:"text"`
		HTML         *string `json:"html"`
		StartsAt     *string `json:"startsAt"`
		EndsAt       *string `json:"endsAt"`
		ContactsOnly bool    `json:"contactsOnly"`
		DomainOnly   bool    `json:"domainOnly"`
		Applied      bool    `json:"applied"`
	} `json:"vacation"`
	Forwarding *struct {
		Address  string  `json:"address"`
		KeepCopy bool    `json:"keepCopy"`
		Applied  bool    `json:"applied"`
		Reason   *string `json:"reason"`
	} `json:"forwarding"`
	CheckedAt string `json:"checkedAt"`
}

type MailMigrationAccount struct {
	// ID is the "mma_…" id.
	ID string `json:"id"`
	// Address is the PostStack address the mail goes to.
	Address string `json:"address"`
	// SourceUsername is the login at the old provider.
	SourceUsername string `json:"sourceUsername"`
	// SignsInWith is "password", "microsoft" or "google" (the owner signs
	// in with Microsoft or Google from SignInLink), or "google_delegated"
	// (read through the Workspace admin's domain-wide delegation).
	SignsInWith string                     `json:"signsInWith"`
	Status      MailMigrationAccountStatus `json:"status"`
	Mailbox     *struct {
		ID         string `json:"id"`
		QuotaBytes int64  `json:"quotaBytes"`
	} `json:"mailbox"`
	CreatesMailbox    bool   `json:"createsMailbox"`
	PlannedQuotaBytes *int64 `json:"plannedQuotaBytes"`
	KeepsPassword     bool   `json:"keepsPassword"`
	Source            struct {
		Folders   *int    `json:"folders"`
		Messages  *int    `json:"messages"`
		Bytes     *int64  `json:"bytes"`
		ScannedAt *string `json:"scannedAt"`
	} `json:"source"`
	Copied struct {
		Messages int   `json:"messages"`
		Bytes    int64 `json:"bytes"`
	} `json:"copied"`
	SkippedMessages int                        `json:"skippedMessages"`
	SkippedItems    []MailMigrationSkippedItem `json:"skippedItems"`
	// Filters is nil until the first copy is done.
	Filters *MailMigrationFilters `json:"filters"`
	// Settings is, for Gmail, what came across besides mail; nil until the
	// first copy is done.
	Settings *MailMigrationSettings `json:"settings"`
	// Aliases are the person's other addresses at the domain (Google
	// Workspace), which become aliases here.
	Aliases       []string `json:"aliases"`
	CopyStartedAt *string  `json:"copyStartedAt"`
	// EstimatedDoneAt is when the first copy should be done, at the rate so far.
	EstimatedDoneAt        *string `json:"estimatedDoneAt"`
	InitialSyncCompletedAt *string `json:"initialSyncCompletedAt"`
	LastSyncAt             *string `json:"lastSyncAt"`
	NextRunAt              *string `json:"nextRunAt"`
	LastError              *string `json:"lastError"`
	LastErrorAt            *string `json:"lastErrorAt"`
}

// MailMigration is a domain's move, with its accounts.
type MailMigration struct {
	// ID is the "mig_…" id.
	ID       string              `json:"id"`
	Domain   MailMigrationDomain `json:"domain"`
	Provider struct {
		Name   string `json:"name"`
		Kind   string `json:"kind"`
		Host   string `json:"host"`
		Port   int    `json:"port"`
		Secure bool   `json:"secure"`
		// AdminConsentURL is, for Microsoft 365, where an admin approves
		// PostStack for the whole organisation.
		AdminConsentURL *string `json:"adminConsentUrl"`
		// SignIn is "microsoft" or "google" when mailboxes can sign in there
		// instead of giving a password (Gmail: those added without an app
		// password), or nil.
		SignIn *string `json:"signIn"`
		// GmailLabels is "keywords" (each message once, labels as keywords)
		// or "folders" (a copy in every label's folder).
		GmailLabels string `json:"gmailLabels"`
		// GoogleAccess is "per_user" or "delegated" (Workspace admin).
		GoogleAccess string `json:"googleAccess"`
		// Google is set for Gmail migrations.
		Google *struct {
			OAuthClientID    *string `json:"oauthClientId"`
			OAuthAppVerified bool    `json:"oauthAppVerified"`
			Delegation       *struct {
				ClientID   string   `json:"clientId"`
				Scopes     []string `json:"scopes"`
				AdminEmail *string  `json:"adminEmail"`
				VerifiedAt *string  `json:"verifiedAt"`
			} `json:"delegation"`
		} `json:"google"`
	} `json:"provider"`
	Status MailMigrationStatus `json:"status"`
	MX     struct {
		PointsHere        bool    `json:"pointsHere"`
		CheckedAt         *string `json:"checkedAt"`
		Hint              *string `json:"hint"`
		CutoverDetectedAt *string `json:"cutoverDetectedAt"`
		// Expected is the MX host to point the domain at.
		Expected string `json:"expected"`
	} `json:"mx"`
	KeepSyncingUntil *string `json:"keepSyncingUntil"`
	ETA              struct {
		FirstCopyDoneAt *string `json:"firstCopyDoneAt"`
		BytesPerSecond  *int64  `json:"bytesPerSecond"`
	} `json:"eta"`
	CreatedAt           string  `json:"createdAt"`
	StartedAt           *string `json:"startedAt"`
	FinishRequestedAt   *string `json:"finishRequestedAt"`
	CompletedAt         *string `json:"completedAt"`
	CancelledAt         *string `json:"cancelledAt"`
	CredentialsPurgedAt *string `json:"credentialsPurgedAt"`
	Totals              struct {
		Accounts        int   `json:"accounts"`
		SourceMessages  int   `json:"sourceMessages"`
		SourceBytes     int64 `json:"sourceBytes"`
		CopiedMessages  int   `json:"copiedMessages"`
		CopiedBytes     int64 `json:"copiedBytes"`
		SkippedMessages int   `json:"skippedMessages"`
		NeedsAttention  int   `json:"needsAttention"`
	} `json:"totals"`
	Accounts []MailMigrationAccount `json:"accounts"`
}

// MailMigrationResponse wraps one migration.
type MailMigrationResponse struct {
	Migration MailMigration `json:"migration"`
}

// MailMigrationListResponse is the answer of List.
type MailMigrationListResponse struct {
	Migrations []MailMigration `json:"migrations"`
}

// MailMigrationSourceInput overrides what discovery found.
type MailMigrationSourceInput struct {
	Host         string `json:"host"`
	Port         int    `json:"port,omitempty"`
	Secure       *bool  `json:"secure,omitempty"`
	ProviderName string `json:"providerName,omitempty"`
	Kind         string `json:"kind,omitempty"`
}

// CreateMailMigrationInput is the payload for POST /mail-migrations.
type CreateMailMigrationInput struct {
	// DomainID is the domain's "dom_…" publicId or its numeric id as a
	// string. It must be verified and receive mail here.
	DomainID string `json:"domainId"`
	// Source is optional: leave it nil to use what discovery finds.
	Source *MailMigrationSourceInput `json:"source,omitempty"`
	// GoogleAccess, for Gmail: "delegated" (the Workspace admin authorises
	// PostStack once) or "per_user" (default).
	GoogleAccess string `json:"googleAccess,omitempty"`
	// GmailLabels, for Gmail: "keywords" (default) or "folders".
	GmailLabels string `json:"gmailLabels,omitempty"`
}

// UpdateMailMigrationInput changes a migration's settings.
type UpdateMailMigrationInput struct {
	// GmailLabels can change only before the copy starts.
	GmailLabels string `json:"gmailLabels,omitempty"`
	// GoogleAdminEmail is a Workspace super admin at the domain.
	GoogleAdminEmail string `json:"googleAdminEmail,omitempty"`
}

// GoogleAccessCheck is one step of TestGoogleAccess.
type GoogleAccessCheck struct {
	OK      bool    `json:"ok"`
	Error   *string `json:"error"`
	Problem *string `json:"problem"`
}

// GoogleAccessTestResponse is the answer of TestGoogleAccess.
type GoogleAccessTestResponse struct {
	Result struct {
		Mailbox   GoogleAccessCheck `json:"mailbox"`
		Settings  GoogleAccessCheck `json:"settings"`
		Directory *struct {
			GoogleAccessCheck
			Users *int `json:"users"`
		} `json:"directory"`
		OK bool `json:"ok"`
	} `json:"result"`
	Migration MailMigration `json:"migration"`
}

// GoogleWorkspaceUser is one user of the Workspace, to choose who moves.
type GoogleWorkspaceUser struct {
	Email         string   `json:"email"`
	Name          *string  `json:"name"`
	Aliases       []string `json:"aliases"`
	Suspended     bool     `json:"suspended"`
	IsAdmin       bool     `json:"isAdmin"`
	InMigration   bool     `json:"inMigration"`
	MailboxExists bool     `json:"mailboxExists"`
}

// MailMigrationDNSCleanupItem is one record left of the old provider in DNS.
// State is "done", "todo", "review" or "unknown".
type MailMigrationDNSCleanupItem struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	State     string `json:"state"`
	Detail    string `json:"detail"`
	Suggested *struct {
		Type  string `json:"type"`
		Name  string `json:"name"`
		Value string `json:"value"`
	} `json:"suggested"`
}

// MailMigrationFolderProgress is one folder of a mailbox and how far its copy is.
type MailMigrationFolderProgress struct {
	SourcePath      string `json:"sourcePath"`
	TargetPath      string `json:"targetPath"`
	PlannedMessages *int   `json:"plannedMessages"`
	PlannedBytes    *int64 `json:"plannedBytes"`
	CopiedMessages  int    `json:"copiedMessages"`
	CopiedBytes     int64  `json:"copiedBytes"`
	SkippedMessages int    `json:"skippedMessages"`
	Started         bool   `json:"started"`
	Done            bool   `json:"done"`
}

// MailMigrationAccountInput is one mailbox to move.
type MailMigrationAccountInput struct {
	// Address is the address, or just its local part, at the migration's domain.
	Address string `json:"address"`
	// SourceUsername is the login at the old provider, when not the address.
	SourceUsername string `json:"sourceUsername,omitempty"`
	// SourcePassword is the password there (an app password where it needs
	// one). Leave empty for Microsoft 365: the owner signs in from SignInLink.
	SourcePassword string `json:"sourcePassword,omitempty"`
	// MailboxPassword is the new PostStack password, for a mailbox that is
	// created. Empty keeps the old one.
	MailboxPassword string `json:"mailboxPassword,omitempty"`
	// QuotaGB is the storage of a created mailbox. Nil sizes it from the old one.
	QuotaGB *int `json:"quotaGb,omitempty"`
}

// UpdateMailMigrationAccountInput changes an account (a new password is re-tested).
type UpdateMailMigrationAccountInput struct {
	SourcePassword string `json:"sourcePassword,omitempty"`
	SourceUsername string `json:"sourceUsername,omitempty"`
	QuotaGB        *int   `json:"quotaGb,omitempty"`
}

// AddMailMigrationAccountsResult is the answer of AddAccounts.
type AddMailMigrationAccountsResult struct {
	Added []MailMigrationAccount `json:"added"`
	// Rejected are rows not added, by position in the request, with the reason.
	Rejected []struct {
		Index   int    `json:"index"`
		Address string `json:"address"`
		Error   string `json:"error"`
	} `json:"rejected"`
}

func migrationPath(id string, rest string) string {
	return fmt.Sprintf("/mail-migrations/%s%s", url.PathEscape(id), rest)
}

func accountPath(id, accountID, rest string) string {
	return migrationPath(id, fmt.Sprintf("/accounts/%s%s", url.PathEscape(accountID), rest))
}

// List returns the team's migrations.
func (r *MailMigrationsResource) List(ctx context.Context) (*MailMigrationListResponse, error) {
	out := &MailMigrationListResponse{}
	if err := r.client.get(ctx, "/mail-migrations", nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Discover says where a domain's mail is today, from its MX. Stores nothing.
func (r *MailMigrationsResource) Discover(ctx context.Context, domainID string) (*MailMigrationDiscoverResponse, error) {
	out := &MailMigrationDiscoverResponse{}
	if err := r.client.post(ctx, "/mail-migrations/discover", map[string]string{"domainId": domainID}, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Create starts a draft migration for a domain.
func (r *MailMigrationsResource) Create(ctx context.Context, input *CreateMailMigrationInput) (*MailMigrationResponse, error) {
	out := &MailMigrationResponse{}
	if err := r.client.post(ctx, "/mail-migrations", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get returns one migration with its accounts.
func (r *MailMigrationsResource) Get(ctx context.Context, id string) (*MailMigrationResponse, error) {
	out := &MailMigrationResponse{}
	if err := r.client.get(ctx, migrationPath(id, ""), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Update changes GmailLabels (before the start) or the Google Workspace admin.
func (r *MailMigrationsResource) Update(ctx context.Context, id string, input *UpdateMailMigrationInput) (*MailMigrationResponse, error) {
	out := &MailMigrationResponse{}
	if err := r.client.patch(ctx, migrationPath(id, ""), input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// TestGoogleAccess proves domain-wide delegation works for one address: its
// mailbox, its Gmail settings and (with adminEmail) the user list.
func (r *MailMigrationsResource) TestGoogleAccess(ctx context.Context, id, address, adminEmail string) (*GoogleAccessTestResponse, error) {
	out := &GoogleAccessTestResponse{}
	body := map[string]string{"address": address}
	if adminEmail != "" {
		body["adminEmail"] = adminEmail
	}
	if err := r.client.post(ctx, migrationPath(id, "/google-workspace/test"), body, out); err != nil {
		return nil, err
	}
	return out, nil
}

// GoogleUsers lists the Workspace's users, read as the migration's admin.
func (r *MailMigrationsResource) GoogleUsers(ctx context.Context, id string) ([]GoogleWorkspaceUser, error) {
	out := &struct {
		Users []GoogleWorkspaceUser `json:"users"`
	}{}
	if err := r.client.get(ctx, migrationPath(id, "/google-workspace/users"), nil, out); err != nil {
		return nil, err
	}
	return out.Users, nil
}

// DNSCleanup lists what is left of the old provider in DNS, checked live.
func (r *MailMigrationsResource) DNSCleanup(ctx context.Context, id string) ([]MailMigrationDNSCleanupItem, error) {
	out := &struct {
		Items []MailMigrationDNSCleanupItem `json:"items"`
	}{}
	if err := r.client.get(ctx, migrationPath(id, "/dns-cleanup"), nil, out); err != nil {
		return nil, err
	}
	return out.Items, nil
}

// MailMigrationAccountDetail is one mailbox, folder by folder.
type MailMigrationAccountDetail struct {
	Account MailMigrationAccount          `json:"account"`
	Folders []MailMigrationFolderProgress `json:"folders"`
}

// GetAccount returns one mailbox with each of its folders.
func (r *MailMigrationsResource) GetAccount(ctx context.Context, id, accountID string) (*MailMigrationAccountDetail, error) {
	out := &MailMigrationAccountDetail{}
	if err := r.client.get(ctx, accountPath(id, accountID, ""), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// AddAccounts adds mailboxes. Each password is tested at the old provider
// first; refused rows come back in Rejected with the reason.
func (r *MailMigrationsResource) AddAccounts(ctx context.Context, id string, accounts []MailMigrationAccountInput) (*AddMailMigrationAccountsResult, error) {
	out := &AddMailMigrationAccountsResult{}
	body := map[string][]MailMigrationAccountInput{"accounts": accounts}
	if err := r.client.post(ctx, migrationPath(id, "/accounts"), body, out); err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateAccount changes an account's login, password or planned storage.
func (r *MailMigrationsResource) UpdateAccount(ctx context.Context, id, accountID string, input *UpdateMailMigrationAccountInput) (*MailMigrationResponse, error) {
	out := &MailMigrationResponse{}
	if err := r.client.patch(ctx, accountPath(id, accountID, ""), input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// RetryAccount runs an account that stopped (an error, a full mailbox) again.
func (r *MailMigrationsResource) RetryAccount(ctx context.Context, id, accountID string) (*MailMigrationResponse, error) {
	return r.action(ctx, accountPath(id, accountID, "/retry"))
}

// MailMigrationSignInLink is a Microsoft or Google sign-in link for one mailbox.
type MailMigrationSignInLink struct {
	URL       string `json:"url"`
	ExpiresAt string `json:"expiresAt"`
}

// SignInLink returns, for a Microsoft 365 or Gmail mailbox that signs in,
// the link its owner opens to sign in (no PostStack login needed). Valid 14 days.
func (r *MailMigrationsResource) SignInLink(ctx context.Context, id, accountID string) (*MailMigrationSignInLink, error) {
	out := &MailMigrationSignInLink{}
	if err := r.client.post(ctx, accountPath(id, accountID, "/sign-in-link"), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// RemoveAccount stops moving one mailbox. Mail already copied stays; its
// stored password is deleted.
func (r *MailMigrationsResource) RemoveAccount(ctx context.Context, id, accountID string) (*MailMigrationResponse, error) {
	out := &MailMigrationResponse{}
	if err := r.client.delete(ctx, accountPath(id, accountID, ""), out); err != nil {
		return nil, err
	}
	return out, nil
}

// Start creates the missing mailboxes (billed like any mailbox) and starts copying.
func (r *MailMigrationsResource) Start(ctx context.Context, id string) (*MailMigrationResponse, error) {
	return r.action(ctx, migrationPath(id, "/start"))
}

// Sync copies what is new now instead of at the next pass.
func (r *MailMigrationsResource) Sync(ctx context.Context, id string) (*MailMigrationResponse, error) {
	return r.action(ctx, migrationPath(id, "/sync"))
}

// Finish makes one last copy, then completes: passwords deleted, report sent.
func (r *MailMigrationsResource) Finish(ctx context.Context, id string) (*MailMigrationResponse, error) {
	return r.action(ctx, migrationPath(id, "/finish"))
}

// Cancel stops now. Copied mail stays; the stored passwords are deleted.
func (r *MailMigrationsResource) Cancel(ctx context.Context, id string) (*MailMigrationResponse, error) {
	return r.action(ctx, migrationPath(id, "/cancel"))
}

// Delete removes the record of a completed or cancelled migration.
func (r *MailMigrationsResource) Delete(ctx context.Context, id string) error {
	return r.client.delete(ctx, migrationPath(id, ""), nil)
}

func (r *MailMigrationsResource) action(ctx context.Context, path string) (*MailMigrationResponse, error) {
	out := &MailMigrationResponse{}
	if err := r.client.post(ctx, path, nil, out); err != nil {
		return nil, err
	}
	return out, nil
}
