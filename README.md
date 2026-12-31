# PostStack Go SDK

Official Go client for the [PostStack](https://poststack.dev) Email
API — a GDPR-compliant, [EU-hosted email API](https://poststack.dev)
with transactional email, broadcasts, contacts, templates, webhooks,
mailboxes, and suppressions.

Mirrors the TypeScript ([`@poststack.dev/sdk`](https://poststack.dev/docs/sdk))
and Python (`poststack`) SDKs.

Docs: [poststack.dev/docs/sdk](https://poststack.dev/docs/sdk).

## Install

```bash
go get github.com/getpoststack/go-sdk
```

Requires Go 1.22 or later. No third-party dependencies — just the standard library.

## Quickstart

```go
package main

import (
	"context"
	"errors"
	"log"

	poststack "github.com/getpoststack/go-sdk"
)

func main() {
	client := poststack.NewClient("sk_live_...")
	ctx := context.Background()

	res, err := client.Emails.Send(ctx, &poststack.SendEmailInput{
		From:    "you@yourdomain.com",
		To:      []string{"user@example.com"},
		Subject: "Hello from PostStack",
		Html:    "<p>Hi there!</p>",
	})
	if err != nil {
		var apiErr *poststack.Error
		if errors.As(err, &apiErr) {
			log.Fatalf("API error %d: %s (request %s)",
				apiErr.StatusCode, apiErr.Message, apiErr.RequestID)
		}
		log.Fatalf("transport error: %v", err)
	}
	log.Printf("sent id=%s", res.ID)
}
```

## Client options

```go
client := poststack.NewClient(
	"sk_live_...",
	poststack.WithBaseURL("https://api.poststack.dev"),
	poststack.WithTimeout(60*time.Second),
	poststack.WithHTTPClient(customHTTPClient), // e.g. for tracing
	poststack.WithMaxRetries(3),
	poststack.WithUserAgent("MyApp/1.0"),
)
```

## Retries

Network errors, timeouts, `408` and `5xx` are retried up to `WithMaxRetries`
times (default 3) with full-jitter exponential backoff, waiting for the
server's `Retry-After` instead when it sends one. A `429` is retried only when
it is the request rate limit (it carries `Retry-After`, and the client waits
exactly that long, up to 60 s). A `429` for a plan quota — the monthly email
limit or the daily cap on external sends — is returned at once:
`apiErr.IsQuotaExceeded()` reports it, and `apiErr.RetryAfter` /
`apiErr.Headers` expose the response headers. Every POST carries one
`Idempotency-Key` shared by all its retries.

## Resources

The `*Client` exposes 17 resource fields mirroring the REST API:

- `client.Emails` — send / batch / get / list / reschedule / cancel / events / insights / preview / spam preview
- `client.Domains` — create / verify / update / IP assignment / DKIM rotation (start / activate / cancel) / DMARC reports, stats and sources / inbox placement
- `client.Contacts` — create / list / import / export CSV / unsubscribe
- `client.ContactProperties` — custom contact columns + select option usage
- `client.Segments` — segment CRUD + preview rules / members / growth / broadcasts
- `client.Templates` — template CRUD (search / published filters) + publish / duplicate / render / presets
- `client.Webhooks` — webhook CRUD + test / deliveries / replay / batch replay + signature verification and secret rotation
- `client.Broadcasts` — broadcast CRUD (search / status filters, A/B tests, topics) + send / test / resend / variants / end A/B test / performance / leaderboard / non-openers / non-clickers
- `client.Suppressions` — manage suppression list
- `client.APIKeys` — programmatic API-key management
- `client.Mailboxes` — IMAP mailboxes (domain filter) + aliases / filters / signature / shares / unread summary
- `client.MailMigrations` — move a domain's mailboxes here from another provider (one.com, simply.com, Google Workspace, any IMAP host)
- `client.InboundEmails` — received mail, replies and attachments
- `client.SubscriptionTopics` — topic CRUD + subscribers + per-contact subscriptions
- `client.Workflows` — marketing automation: graph / activate / pause / trigger / application events (`PostEvent`)
- `client.SignupForms` — hosted signup forms
- `client.EmailValidations` — single + batch address verification
- `client.NotificationChannels` — Slack / Discord / Telegram alert channels + test / deliveries / replay

All methods take a `context.Context` first and return typed responses or a `*poststack.Error` on API failure. Use `errors.As` to recover the `*Error` and inspect `StatusCode`, `Message`, `Code`, and `RequestID`.

## Optional fields

Go does not distinguish the zero value from an unset field for primitive types. When you need to explicitly send `false` or `0`, use the pointer helpers:

```go
input := &poststack.UpdateDomainInput{
	OpenTracking: poststack.BoolPtr(false),
}
```

Available helpers: `StringPtr`, `IntPtr`, `Int64Ptr`, `BoolPtr`.

## Links

- [PostStack — EU email API](https://poststack.dev)
- [API documentation](https://poststack.dev/docs)
- [Pricing](https://poststack.dev/pricing)
- [TypeScript SDK](https://poststack.dev/docs/sdk) · [Python SDK](https://pypi.org/project/poststack/)
- [MCP server for AI agents](https://poststack.dev/docs/mcp)
- [Status](https://poststack.dev/status) · [Security](https://poststack.dev/security) · [DPA](https://poststack.dev/dpa)

## License

MIT — see [LICENSE](./LICENSE).
