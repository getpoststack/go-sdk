# PostStack Go SDK

Official Go client for the [PostStack](https://poststack.dev) Email
API — a GDPR-compliant, [EU-hosted email API](https://poststack.dev)
with transactional email, broadcasts, contacts, templates, webhooks,
mailboxes, and suppressions. Up to 75% cheaper than Resend, SendGrid,
and Postmark.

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
	poststack.WithHTTPClient(customHTTPClient), // for retries / tracing
	poststack.WithUserAgent("MyApp/1.0"),
)
```

## Resources

The `*Client` exposes 15 resource fields mirroring the REST API:

- `client.Emails` — send / batch / get / list / reschedule / cancel / events / insights
- `client.Domains` — create / verify / update / DMARC reports / stats
- `client.Contacts` — create / list / import / export CSV / unsubscribe
- `client.ContactProperties` — custom contact columns
- `client.Segments` — segment CRUD + preview rules
- `client.Templates` — template CRUD + publish / duplicate / presets
- `client.Webhooks` — webhook CRUD + test / replay delivery
- `client.Broadcasts` — broadcast CRUD + send / variants
- `client.Suppressions` — manage suppression list
- `client.APIKeys` — programmatic API-key management
- `client.Mailboxes` — IMAP mailboxes + aliases
- `client.SubscriptionTopics` — user-facing subscription preferences
- `client.Workflows` — marketing automation
- `client.SignupForms` — hosted signup forms
- `client.EmailValidations` — single + batch address verification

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
- [Pricing](https://poststack.dev/pricing) · [Compare providers](https://poststack.dev/pricing/compare)
- [TypeScript SDK](https://poststack.dev/docs/sdk) · [Python SDK](https://pypi.org/project/poststack/)
- [MCP server for AI agents](https://poststack.dev/docs/mcp)
- [Status](https://poststack.dev/status) · [Security](https://poststack.dev/security) · [DPA](https://poststack.dev/dpa)

## License

MIT — see [LICENSE](./LICENSE).
