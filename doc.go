// Package poststack is the official Go SDK for the PostStack API
// (https://poststack.dev).
//
// PostStack is a privacy-first, EU-hosted email platform: transactional
// sending, contacts, broadcasts, templates, webhooks, mailboxes, suppressions,
// and more. This SDK mirrors the TypeScript and Python SDKs and exposes a
// resource-oriented interface backed by the standard library's net/http.
//
// # Basic usage
//
//	client := poststack.NewClient("sk_live_...")
//	ctx := context.Background()
//
//	res, err := client.Emails.Send(ctx, &poststack.SendEmailInput{
//	    From:    "you@yourdomain.com",
//	    To:      []string{"user@example.com"},
//	    Subject: "Hello from PostStack",
//	    Html:    "<p>Hi there!</p>",
//	})
//	if err != nil {
//	    var apiErr *poststack.Error
//	    if errors.As(err, &apiErr) {
//	        log.Printf("API error: status=%d code=%s", apiErr.StatusCode, apiErr.Code)
//	    }
//	    return err
//	}
//	log.Printf("sent id=%s", res.ID)
//
// # Options
//
// Customize the base URL, inject a custom *http.Client (for retries or
// instrumentation), or change the request timeout:
//
//	client := poststack.NewClient(
//	    "sk_live_...",
//	    poststack.WithBaseURL("https://api.poststack.dev"),
//	    poststack.WithTimeout(60*time.Second),
//	    poststack.WithHTTPClient(myHTTPClient),
//	)
//
// All resource methods accept a context.Context as the first argument and
// return typed responses or a *Error on API failure.
package poststack
