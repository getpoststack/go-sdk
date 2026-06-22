package poststack

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"strings"
)

// WebhooksResource exposes /webhooks endpoints.
type WebhooksResource struct {
	client *Client
}

// Webhook is a registered HTTP webhook destination.
type Webhook struct {
	ID        int      `json:"id"`
	URL       string   `json:"url"`
	Events    []string `json:"events"`
	Active    bool     `json:"active"`
	CreatedAt string   `json:"createdAt"`
}

// CreateWebhookInput is the payload for POST /webhooks.
type CreateWebhookInput struct {
	URL    string   `json:"url"`
	Events []string `json:"events"`
}

// UpdateWebhookInput is the payload for PATCH /webhooks/:id.
type UpdateWebhookInput struct {
	URL     string   `json:"url,omitempty"`
	Events  []string `json:"events,omitempty"`
	Enabled *bool    `json:"enabled,omitempty"`
}

// WebhookDeliveryStatus is the terminal state of a webhook delivery attempt.
type WebhookDeliveryStatus string

const (
	WebhookDeliveryPending WebhookDeliveryStatus = "pending"
	WebhookDeliverySuccess WebhookDeliveryStatus = "success"
	WebhookDeliveryFailed  WebhookDeliveryStatus = "failed"
)

// WebhookDelivery is one recorded delivery attempt.
type WebhookDelivery struct {
	ID            int    `json:"id"`
	WebhookID     int    `json:"webhookId"`
	Event         string `json:"event"`
	StatusCode    *int   `json:"statusCode"`
	Success       bool   `json:"success"`
	Attempts      int    `json:"attempts"`
	CreatedAt     string `json:"createdAt"`
	NextAttemptAt string `json:"nextAttemptAt,omitempty"`
}

// WebhookListResponse wraps a paginated webhook collection.
type WebhookListResponse struct {
	Data []Webhook      `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

// WebhookDeliveryListResponse wraps a paginated delivery collection.
type WebhookDeliveryListResponse struct {
	Data []WebhookDelivery `json:"data"`
	Meta PaginationMeta    `json:"meta"`
}

// CreateWebhookResult is the response from Webhooks.Create. SigningSecret is
// the plaintext webhook signing secret — store it immediately, this is the
// only time it's exposed (the server keeps an encrypted copy and on
// subsequent reads only returns a masked prefix). Pass it to
// WebhooksResource.Verify to validate inbound deliveries.
type CreateWebhookResult struct {
	Webhook       Webhook `json:"webhook"`
	SigningSecret string  `json:"signingSecret"`
}

// Create registers a new webhook. Returns both the webhook and the
// plaintext signing secret (only exposed here).
func (r *WebhooksResource) Create(ctx context.Context, input *CreateWebhookInput) (*CreateWebhookResult, error) {
	out := &CreateWebhookResult{}
	if err := r.client.post(ctx, "/webhooks", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get fetches a single webhook.
func (r *WebhooksResource) Get(ctx context.Context, id int) (*Webhook, error) {
	out := &struct {
		Webhook Webhook `json:"webhook"`
	}{}
	if err := r.client.get(ctx, fmt.Sprintf("/webhooks/%d", id), nil, out); err != nil {
		return nil, err
	}
	return &out.Webhook, nil
}

// List returns all registered webhooks.
func (r *WebhooksResource) List(ctx context.Context, params *ListParams) (*WebhookListResponse, error) {
	out := &WebhookListResponse{}
	if err := r.client.get(ctx, "/webhooks", listParamsValues(params), out); err != nil {
		return nil, err
	}
	return out, nil
}

// Update modifies a webhook.
func (r *WebhooksResource) Update(ctx context.Context, id int, input *UpdateWebhookInput) (*Webhook, error) {
	out := &struct {
		Webhook Webhook `json:"webhook"`
	}{}
	if err := r.client.patch(ctx, fmt.Sprintf("/webhooks/%d", id), input, out); err != nil {
		return nil, err
	}
	return &out.Webhook, nil
}

// Delete removes a webhook.
func (r *WebhooksResource) Delete(ctx context.Context, id int) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.delete(ctx, fmt.Sprintf("/webhooks/%d", id), out); err != nil {
		return nil, err
	}
	return out, nil
}

// Test sends a synthetic event to the webhook destination.
func (r *WebhooksResource) Test(ctx context.Context, id int) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.post(ctx, fmt.Sprintf("/webhooks/%d/test", id), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// RotateSecret generates a new signing secret for a webhook. The plaintext
// secret is returned only here (SigningSecret) — store it immediately.
func (r *WebhooksResource) RotateSecret(ctx context.Context, id int) (*CreateWebhookResult, error) {
	out := &CreateWebhookResult{}
	if err := r.client.post(ctx, fmt.Sprintf("/webhooks/%d/rotate-secret", id), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetDeliveries lists delivery attempts for a webhook.
func (r *WebhooksResource) GetDeliveries(ctx context.Context, id int, params *ListParams) (*WebhookDeliveryListResponse, error) {
	out := &WebhookDeliveryListResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/webhooks/%d/deliveries", id), listParamsValues(params), out); err != nil {
		return nil, err
	}
	return out, nil
}

// Replay re-attempts a prior failed delivery.
func (r *WebhooksResource) Replay(ctx context.Context, id, deliveryID int) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.post(ctx, fmt.Sprintf("/webhooks/%d/deliveries/%d/replay", id, deliveryID), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Verify validates an inbound webhook against the X-PostStack-Signature
// header.
//
// The header is a comma-separated list of `sha256=<hex-hmac>` signatures —
// normally one, but two during a signing-secret rotation grace window (the new
// and old secret). Verification passes if your secret matches any of them, so a
// delivery stays verifiable whether you are still on the old secret or already
// rotated to the new one. The HMAC is SHA-256 of the raw JSON request body
// keyed by the webhook's plaintext signing secret. Pass `payload` exactly as
// received — re-marshaling will change byte-for-byte content and the signature
// will not match.
//
// Returns false on any shape mismatch (missing/malformed header, no usable
// signature, mismatched HMAC) so callers can `http.Error(w, "", 401)` on the
// bare boolean. Uses subtle.ConstantTimeCompare for the byte comparison.
func (r *WebhooksResource) Verify(payload []byte, signatureHeader string, secret string) bool {
	return verifyWebhookSignature(payload, signatureHeader, secret)
}

// verifyWebhookSignature is the package-level implementation so the helper
// is also reachable without holding a *WebhooksResource (handy in tests
// and middleware that don't construct a full Client).
func verifyWebhookSignature(payload []byte, signatureHeader string, secret string) bool {
	provided := parseSignatureMACs(signatureHeader)
	if len(provided) == 0 {
		return false
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	expected := mac.Sum(nil)

	// Any match passes (a rotation grace window dual-signs). Evaluate every
	// candidate with no early-out; subtle.ConstantTimeCompare is constant-time.
	matched := false
	for _, p := range provided {
		if subtle.ConstantTimeCompare(expected, p) == 1 {
			matched = true
		}
	}
	return matched
}

// parseSignatureMACs parses an X-PostStack-Signature value into its decoded
// SHA-256 HMAC bytes. The header is a comma-separated list of `<scheme>=<hex>`
// elements: today one (`sha256=<hex>`); during a signing-secret rotation grace
// window both the new and old secret's signatures. Non-`sha256` schemes are
// ignored (algorithm agility); malformed / odd-length / non-hex elements are
// dropped (hex.DecodeString rejects them).
func parseSignatureMACs(signatureHeader string) [][]byte {
	const prefix = "sha256="
	var out [][]byte
	for _, element := range strings.Split(signatureHeader, ",") {
		part := strings.TrimSpace(element)
		if !strings.HasPrefix(part, prefix) {
			continue
		}
		hexValue := strings.ToLower(strings.TrimSpace(part[len(prefix):]))
		if hexValue == "" {
			continue
		}
		decoded, err := hex.DecodeString(hexValue)
		if err != nil {
			continue
		}
		out = append(out, decoded)
	}
	return out
}
