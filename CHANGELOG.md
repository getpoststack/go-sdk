# go-sdk (PostStack Go SDK)

## 0.5.0

### Added

- `WebhooksResource.Verify` now accepts a **comma-separated list of signatures**
  in `X-PostStack-Signature` and passes if your secret matches **any** of them.
  Fully backward-compatible — a single `sha256=<hex>` behaves exactly as before.
  This is the consumer-side prerequisite for server-side signing-secret rotation
  with a grace window (dual-signing with the new + old secret). Non-`sha256`
  schemes are ignored. See `WEBHOOK-MULTISIG-DESIGN-2026-06-22.md`. (Tag `v0.5.0`.)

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
