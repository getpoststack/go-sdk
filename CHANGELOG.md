# go-sdk (PostStack Go SDK)

## 0.9.0

### Changed

- **Breaking (type):** non-openers / non-clickers `BroadcastNonResponder.ID` is now the contact's `con_…` public id (`string`, was `int`), as the API reference always said; it used to be the internal numeric id, which no endpoint accepts.

### Added

- `Emails.ListRefused`: sends that got an error instead of an email id.
- `InboundEmails.SetRead`, `InboundEmails.Delete`, `InboundEmail.ReadAt` and the `Read` / `Replied` list filters.
- `DmarcSource.ServerName`.
- `Domains.EnableDkimCname`; `DkimRotation.PendingRecordType` and `Hosted`.
- `Brands` (`List`, `Create`, `Current`, `Get`, `Update`, `Delete`) and `Agency` (client teams, billing contacts, pay links, price, invites, domain moves; responses as maps).
- `Suppressions.Stats`, `Suppressions.Import`, `Suppressions.ExportCSV`; `Contacts.Activity`, `Contacts.Engagement`.
- `Domains.CheckDeliverability`, `GetDeliverabilitySignals`, `GetDmarcProviders`, `GetReputation`; `Emails.GetConversation`, `Emails.DownloadAttachment`; `InboundEmails.ListRecipients`; `Mailboxes.GetSecurity`, `ResetTwoFactor`, `RevokeAppPassword`, `RevokeAllAppPasswords`, `ListSenderRules`, `AddSenderRule`, `RemoveSenderRule`, `SetCategories`.
- `AudienceSettings.UnsubscribeScope` and `UpdateAudienceSettingsInput.UnsubscribeScope` (team-wide; leave `BrandID` empty).
- `SendingAllowance.Get(ctx, brandID)` — daily and monthly limits, used, remaining, the 30-day complaint rate and holds. `BrandKit.ComplianceFooter` / `UpdateBrandKitInput.ComplianceFooter`.
- `BrandKit.Get/Update/Reset` and `Assets.List/Get/Upload/Delete`: the brand kit (logo, colours, font, postal address, footer) and the image library (re-encoded uploads with public, immutable URLs). `UpdateBrandKitInput.Clear` sends explicit nulls.
- `Templates.ListVersions`, `Templates.GetVersion`, `Templates.RestoreVersion`; `RenderTemplateInput.Version`, `UpdateTemplateInput.Publish` (*bool: false = draft only; nil keeps the old behaviour, a published template's edit goes live), `Template.PublishedVersion`.
- `SegmentCondition` can be a nested group (`Operator` + `Conditions`, built with `SegmentGroup`); `Field`/`Comparator` are now `omitempty`. New rule fields documented on `SegmentCondition`.
- `TestBroadcastInput.ContactID` — merge a broadcast test copy as that contact.
- `UpdateDomainInput.WebmailHost` / `ClearWebmailHost` and
  `Domain.WebmailHost` / `WebmailHostReadyAt`: give a verified domain its own
  webmail address (e.g. `mail.example.com`); `DNSPurposeWebmail` is the CNAME
  it adds to `DNSRecords`.
- `MailMigrations.Update`, `TestGoogleAccess`, `GoogleUsers`, `DNSCleanup`
  and `GetAccount`; `CreateMailMigrationInput.GoogleAccess` / `GmailLabels`;
  `MailMigrationAccount.Settings`, `Aliases`, `EstimatedDoneAt`; provider
  `GmailLabels`, `GoogleAccess`, `Google`; migration `ETA`.
- `Mailboxes.BulkCreate` (rows or CSV, `DryRun`, per-row results) and
  `Mailboxes.SendInvite`.
- `client.MailArchive` — retention policies and legal holds for hosted
  mailboxes: `Get`, `SetPolicy` (`Lock` is permanent), `DeletePolicy`,
  `PlaceHold`, `ReleaseHold`, `Sweep`, `Search`, `GetMessage`,
  `DownloadMessage` (.eml bytes) and `Export` (mbox). Needs
  `mail-archive:manage`.
- `Mailboxes.GetVacation` / `SetVacation` (automatic replies), `ListIdentities`,
  `ListGroups`; `MailGroups` (List, Get, Create, Update, Delete, AddMembers,
  UpdateMember, RemoveMember).
- `MailMigration.Provider.SignIn` and `SignsInWith == "google"`: Gmail
  mailboxes added without an app password sign in with Google from
  `SignInLink`.
- `MailMigrationAccount.Filters` (`*MailMigrationFilters`) — what became of
  the old provider's mail filters; nil until the first copy is done.
- `client.MailMigrations` — move a domain's mailboxes here from another
  provider over IMAP: `Discover`, `Create`, `Get`, `List`, `AddAccounts`,
  `UpdateAccount`, `RetryAccount`, `RemoveAccount`, `Start`, `Sync`, `Finish`,
  `Cancel`, `Delete`, with typed `MailMigration` / `MailMigrationAccount`,
  and `SignInLink` for Microsoft 365 mailboxes (signed in with Microsoft
  instead of a password).

## 0.8.0

Every type below was checked against the response the API actually sends.
Several methods could not decode a real response at all before this release.

### Breaking

- **`Domains.List`, `Segments.List`, `Webhooks.List`, `APIKeys.List` take no
  `*ListParams`** (those endpoints never paginated) and decode the real
  shapes: `DomainListResponse.Domains`, `SegmentListResponse.Segments`,
  `WebhookListResponse.Webhooks` (before: `Data`/`Meta`, always empty).
- **`Domains.Create`/`Get`/`Verify`/`Update` unwrap `{ "domain": … }`.**
  Before, every field of the returned `Domain` was zero. `Domain.PublicID`
  added.
- **`Email` matches the API**: numeric `ID int` (decoding a real email into
  the old `ID string` failed outright), `FromAddress`, `ToAddresses`,
  `CcAddresses`, `BccAddresses`, `ReplyTo`, `HTMLBody`, `TextBody`, `Tags`,
  `Attachments` (metadata), `TestMode`, `RecipientProvider`, `ScheduledAt`,
  … `EmailEvent` is `EventType`/`CreatedAt` plus geo and user-agent fields.
  `EmailInsightWarning` is `Code`/`Message`/`Severity` (`warning` | `info`).
- **`Contact.ID` and `Segment.ID` are `int`** (the API sends the numeric
  internal id); `PublicID` (`con_…`, `seg_…`) added, and is what every
  method takes.
- **`EmailValidation` decodes the nested `Checks`** (`Syntax`, `MX`,
  `Disposable`, `Role`, `Free`); the old flat fields were always false.
- **`Workflows.Trigger` returns `*TriggerWorkflowResult{Run}`**, the run the
  API starts (it answers `201 { run }`, never `{ success }`).
- **`Webhooks.GetDeliveries` returns `{ Deliveries, Pagination }`** and
  `WebhookDelivery` has the real fields (`EventType`, `Payload`,
  `ResponseBody`, `NextRetryAt`, `DeliveredAt`); `WebhookDeliveryStatus`
  removed (the API has no such field).
- **`Domains.GetDmarcReports` returns `{ Reports, Pagination }`** and sends
  `perPage` (the endpoint ignored `per_page`). `DmarcReport`, `DmarcStats`
  (`Totals`, `Daily`) and `DmarcSource` (`Total`, `Passed`, `Failed`) match
  the API.
- **`Contacts.ExportCSV(ctx, *ExportContactsParams)`**: pass nil for every
  contact or `SegmentID` for one segment. Always returns the raw body.
- **`Contacts.Import`**: `ImportContactsResult.Errors` is `[]string`
  (`"<email>: <reason>"`), `Updated` removed; `ImportContactsInput.UpdateExisting`
  and `ImportContactInput.Unsubscribed` removed (the API never accepted them —
  existing contacts are skipped); `Properties` is `map[string]string`.
- **`Segments.AddContacts` returns `*AddContactsResult{Added}`.**
- **`Broadcasts.GetVariantStats`** returns `Variants []BroadcastVariantStat`
  (with recipient/bounce counts and open/click rates) and
  `WinnerVariantID *int`; `BroadcastVariantWinner` removed.
- **`Templates.GetPresets`** decodes `{ data }` (`TemplatePresetsResponse.Data`);
  `TemplatePreset` has `Variables`. `Templates.UsePreset` unwraps
  `{ template }`.
- **`SubscriptionTopics.Subscribe` / `Unsubscribe` unwrap `{ subscription }`**
  and both return `*ContactSubscription` (`Unsubscribe` returned
  `*SuccessResponse`, whose `Success` was always false; `Subscribe` decoded
  every field as zero). `ContactSubscription` is the real record: `ID`,
  `Subscribed`, `UpdatedAt`, and `Topic` on `GetContactSubscriptions`;
  `SubscribedAt` removed (the API has no such field).
- **Broadcast and signup-form `TopicID` / `SegmentID` inputs are `string`
  publicIds** (`top_…`, `seg_…`). They were `*int`, which the API rejects
  with a 400. `SignupFormField.Required` is a plain `bool` and always sent
  (the API requires it; a nil pointer was omitted and rejected).
- **`Broadcasts.List`, `Templates.List` and `Mailboxes.List` take their own
  params** (`*ListBroadcastsParams` with `Search` / `Status`,
  `*ListTemplatesParams` with `Search` / `Published`, `*ListMailboxesParams`
  with `DomainID`) instead of `*ListParams`. nil still lists everything.
- `SegmentCondition.Value` is `omitempty` (for `is_set`/`is_not_set`),
  `UpdateSegmentInput.Name` is `omitempty` (a partial update no longer sends
  an empty name the API rejects).

### Changed

- **Retries honour `Retry-After`, and quota 429s are no longer retried.** A
  `429` is retried only when it is the request rate limit, which carries
  `Retry-After` (the client waits exactly that long, up to 60 s). The monthly
  email limit and the daily external-send cap are also `429` but send no
  `Retry-After`; they are returned at once instead of being retried three
  times into the same wall. `5xx` with a `Retry-After` waits for it too.
- `*Error` gains `RetryAfter`, `Headers`, `IsRateLimited()` and
  `IsQuotaExceeded()`. The `Code` comment names the real code,
  `rate_limit_exceeded` (it said `rate_limited`).
- `AddSuppressionInput.Reason` is always sent (the API requires it; an
  omitted reason was a 400).

### Added

- `InboundEmail.ToAddresses` / `CcAddresses` (every address on the To and Cc
  headers) and `BatchSendResult.Code` (e.g. `daily_limit_exceeded`).
- `EmailStatusDeferred` and `EmailEventDeferred`.
- `Attachment.ContentID` (`content_id`) for inline `cid:` images.
- `ListEmailsParams` `From`, `Subject`, `Provider`, `Country`, `Device`;
  `ListContactsParams` `EngagementSegment`, `Unsubscribed`.
- `CreateAPIKeyInput.AllowFullAccess` (`allow_full_access`).
- `Segments.Members`, `Segments.Growth`, `Segments.Broadcasts`;
  `SegmentComparator` constants for all 14 comparators and
  `SegmentCondition.WindowDays` for behavioural fields.
- `Templates.Render`, `Broadcasts.EndAbTest`, `WorkflowRun`.
- `Webhook.ConsecutiveFailures`, `DisabledAt`, `DisabledReason`,
  `LastDeliveryAt`, `LastDeliveryStatus`.
- `Mailboxes.ListFilters`, `Mailboxes.SetFilters` (replaces the whole set),
  `Mailboxes.GetSignature`, `Mailboxes.SetSignature`, with `MailboxFilterRule`
  and `MailboxSignature`.
- `ForwardInboundInput.CC` / `BCC` — the API now accepts copy recipients on
  `InboundEmails.Forward`. The API's quota 429 codes (`monthly_limit_exceeded`,
  `daily_limit_exceeded`, `send_limit_exceeded`) report `IsQuotaExceeded()` and
  are never retried.

- Parity with the TypeScript SDK 0.13.0 — every method it has:
    - `Emails.Preview` (render a message or template, size, spam verdict and
      warnings, nothing sent) and `Emails.SpamPreview`; `Email.SpamWarnings`
      and `Email.Events` (on `Get`).
    - `Broadcasts.ListPerformance` (leaderboard by open rate, click rate or
      delivered), `Performance` (with `InProgress` and A/B variant stats),
      `NonOpeners`, `NonClickers`; `CreateBroadcastInput.ABTest` /
      `UpdateBroadcastInput.ABTest`, `UpdateBroadcastInput.ClearTopic`;
      `Broadcast.Name`, `SegmentPublicID`, `TopicPublicID`.
    - `Domains.StartDkimRotation`, `ActivateDkimRotation` (with `Force`),
      `CancelDkimRotation`, `GetInboxPlacement`; `UpdateDomainInput`
      `TrackingDomain`, `InboundEnabled`, `CatchAll`, `CatchAllMailboxID`,
      `StreamPreference`, `BimiLogoURL` (with `Clear…` flags that send null);
      the same fields on `Domain`.
    - `SubscriptionTopics.Get` (with subscriber / opt-out counts), `Update`,
      `ListSubscribers`.
    - `ContactProperties.OptionUsage`.
    - `Mailboxes.ListShares`, `GrantShare`, `RevokeShare`, `UnreadSummary`.
    - `Webhooks.BatchReplay` (failed deliveries, up to 1,000 per call, reports
      `Remaining`).
    - `Workflows.PostEvent` for custom-trigger workflows,
      `WorkflowTriggerCustom`, `UpdateWorkflowInput.TriggerType` /
      `ClearTriggerConfig`.
    - `Templates` `BuilderType` / `BuilderBlocks` inputs and
      `TemplateListResponse.Counts`.
    - `UpdateSignupFormInput` `ClearSegment` / `ClearTopic` /
      `ClearRedirectURL`; `SignupFormField.Placeholder`.
    - The `NotificationChannels` resource: `Create`, `List`, `Get`, `Update`,
      `Delete`, `Test`, `GetDeliveries`, `ReplayDelivery`.

## 0.7.0

### Breaking

- **`Emails.Send` returns `*SendEmailResponse`** instead of the shared
  `*IDResponse`, so a caller can see `Replayed` (the idempotency key matched
  an earlier send, and nothing was sent this time) and `TestMode`. `res.ID`
  still works; only code that names the `*IDResponse` type needs changing.
- **`BatchSendResponse.Data` is `[]BatchSendResult`**, which carries each
  element's `Error` and `Replayed`. Before, a rejected element decoded as an
  empty `ID` and its error was dropped.

### Changed

- The API now rejects a reused `IdempotencyKey` whose payload differs from the
  first request with a 422 `*Error`, instead of silently replaying the first
  email. A retry of the same request still replays.
- `IdempotencyWindowHours` is deprecated. The server ignores it; a key is
  honoured for the team's log-retention period.

## 0.6.0

### Breaking

- **`Webhooks.RotateSecret` takes an input struct.** It now accepts a
  `*RotateWebhookSecretInput` so a caller can choose the rotation grace
  window, matching every other write method on the SDK. Migration:

    ```go
    // before
    result, err := client.Webhooks.RotateSecret(ctx, 17)

    // after — nil keeps the previous call site's meaning plus the server's
    // 24h default grace window
    result, err := client.Webhooks.RotateSecret(ctx, 17, nil)

    // or cut over immediately, e.g. because the old secret leaked
    result, err := client.Webhooks.RotateSecret(ctx, 17,
        &poststack.RotateWebhookSecretInput{GraceHours: poststack.IntPtr(0)})
    ```

### Added

- `RotateWebhookSecretInput.GraceHours`. Rotating a signing secret keeps the
  OLD secret valid for a grace window — 24 hours by default, up to 168 —
  during which every delivery carries a signature from both secrets, so the
  consumer can deploy the new secret at its own pace instead of losing every
  event between the rotation and its next release. `Verify` already matches
  any signature in the header (0.5.0), so a consumer on either secret keeps
  working with no code change. `GraceHours: IntPtr(0)` cuts over immediately —
  the right call when the old secret has actually leaked, since a grace window
  by definition keeps a compromised secret working for its duration.
- `Webhook.SecretRotatedAt` and `Webhook.PreviousSecretExpiresAt`. The latter
  is non-nil while a rotation grace window is open, so you can tell whether
  deliveries are currently dual-signed.
- Mailbox auto-forwarding: `Mailbox.ForwardTo` / `ForwardMode` /
  `ForwardKeepCopy` and the same three on `UpdateMailboxInput`, plus the
  `MailboxForwardMode` type (`MailboxForwardRelay`, `MailboxForwardWrapped`).
  The API has accepted these since the feature shipped; the Go SDK could not
  reach them. `ForwardTo: StringPtr("")` turns forwarding off.

## 0.5.0

### Added

- `WebhooksResource.Verify` now accepts a **comma-separated list of signatures**
  in `X-PostStack-Signature` and passes if your secret matches **any** of them.
  Fully backward-compatible — a single `sha256=<hex>` behaves exactly as before.
  This is the consumer-side prerequisite for server-side signing-secret rotation
  with a grace window (dual-signing with the new + old secret). Non-`sha256`
  schemes are ignored. (Tag `v0.5.0`.)

## 0.4.0

### Breaking

- **Workflow step API removed.** `AddStep`/`RemoveStep`/`UpdateStep` and the
  `WorkflowStep`/`AddWorkflowStepInput`/`UpdateWorkflowStepInput` types are
  gone, along with `Workflow.Steps`. The `/workflows/:id/steps` endpoints were
  dropped server-side by migration 0102 and always 404'd. Use the graph API
  instead: `GetGraph`, `PutGraph`, `ValidateGraph` (plus new `Update`).
- **publicId addressing.** `Mailboxes.Get/Update/Delete/ChangePassword` and
  `SubscriptionTopics.Delete/GetContactSubscriptions/Subscribe/Unsubscribe`
  now take `string` publicIds (e.g. `mb_…`, `top_…`, `con_…`) instead of `int`.
  The integer paths always 404'd. `Subscribe` sends `topic_id` as a string.
- **`TriggerWorkflowInput.ContactID` is now `string`** (contact publicId), not
  `int`.

### Added

- `Workflows.GetGraph` / `PutGraph` / `ValidateGraph` / `Update`, with the
  `WorkflowNode`/`WorkflowEdge`/`WorkflowGraph`/`PutWorkflowGraphInput`/
  `WorkflowGraphValidation` types and a `put` HTTP verb on the client.
- `Broadcasts.Resend` (resend to non-openers/non-clickers) and
  `Webhooks.RotateSecret`.
- `Mailbox.PublicID` and `SubscriptionTopic.PublicID` response fields.
- `InboundEmails` resource (List/Get/ListAttachments/DownloadAttachment/
  DraftReply/Reply/Forward) — parity with the TS/Python SDKs. The client now
  fills a `*[]byte` `out` with the raw body so attachment downloads work.

## 0.3.0

### Breaking

- **`Webhooks.Create` now returns `*CreateWebhookResult`** instead of
  `*Webhook`. The new struct exposes the plaintext `SigningSecret` —
  previously the SDK threw away the secret on decode, leaving callers
  unable to verify any inbound webhook. Migration:

    ```go
    // before
    webhook, err := client.Webhooks.Create(ctx, &poststack.CreateWebhookInput{...})

    // after
    result, err := client.Webhooks.Create(ctx, &poststack.CreateWebhookInput{...})
    // result.Webhook is the record; result.SigningSecret is the plaintext key
    // — store it immediately, only exposed here.
    ```

- **Segment rule types reshaped to match the server schema.** `SegmentRule`
  is replaced by `SegmentCondition` (`Field`, `Comparator`, `Value`) and a
  new `SegmentRules` wrapper (`Operator`, `Conditions`). The leaf field is
  `Comparator`, not `Operator`. `SegmentPreviewInput.Rules` is now a single
  `SegmentRules` value, not a slice. `SegmentPreviewResult` drops the
  `Sample` field (server never returned it).

### Fixed

- `Emails.Get`, `Contacts.{Create, Get, Update, Unsubscribe}`,
  `Templates.{Create, Get, Update, Publish, Unpublish, Duplicate}`,
  `Segments.{Create, Get, Update}`, `Webhooks.{Get, Update}` now correctly
  unwrap the server's `{ "email": ... }` / `{ "contact": ... }` / etc.
  envelope. Direct-decoding into the bare struct left every field
  zero-valued.

### Added

- `APIKey.Key` (`omitempty`) — plaintext secret populated only on
  `APIKeys.Create` and the new `APIKeys.Rotate`. List/Get responses leave
  it empty (server stores only a peppered hash).

- `APIKeys.Rotate(ctx, id)` — atomically swaps an API key's secret while
  preserving name/permission/mode/domain. Returns `*APIKey` with the new
  plaintext `Key`.

- `WebhooksResource.Verify(payload, signatureHeader, secret) bool` —
  validates inbound `X-PostStack-Signature` headers using
  `crypto/hmac` + `subtle.ConstantTimeCompare`. Returns false on any
  shape mismatch so callers can `http.Error(w, "", 401)` directly off
  the boolean.

- `SendEmailInput.Unsubscribe`, `SendEmailInput.Tracking`,
  `SendEmailInput.IdempotencyWindowHours` — three send-time toggles the
  server has long supported but the SDK omitted.

- `SegmentCondition`, `SegmentRules`, `SegmentComparator`,
  `SegmentOperator` types + named constants
  (`SegmentEquals`, `SegmentNotEquals`, ..., `SegmentOperatorAnd`,
  `SegmentOperatorOr`).

- `CreateSegmentInput.Rules` / `UpdateSegmentInput.Rules` — opt into
  dynamic segments by setting `Rules` to a `*SegmentRules`. Leave nil for
  a manual segment.

### Changed

- `SDKVersion` bumped to `0.3.0`. Now aligned with the TypeScript and
  Python SDK release cadence (TS 0.7.0, Python 0.5.0, Go 0.3.0 in the
  same release window).

## 0.2.0

Pre-MCP-1 baseline.
