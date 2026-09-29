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
	// ConsecutiveFailures counts failed deliveries in a row; the webhook is
	// disabled automatically past a threshold, with DisabledAt and
	// DisabledReason set.
	ConsecutiveFailures int     `json:"consecutiveFailures"`
	DisabledAt          *string `json:"disabledAt,omitempty"`
	DisabledReason      *string `json:"disabledReason,omitempty"`
	// LastDeliveryAt and LastDeliveryStatus describe the most recent
	// delivery. Set by List only.
	LastDeliveryAt     *string `json:"lastDeliveryAt,omitempty"`
	LastDeliveryStatus *int    `json:"lastDeliveryStatus,omitempty"`
	// SecretRotatedAt is when the signing secret was last rotated; nil if
	// it never has been.
	SecretRotatedAt *string `json:"secretRotatedAt,omitempty"`
	// PreviousSecretExpiresAt is set (and in the future) while a rotation
	// grace window is open: deliveries carry a signature from both the
	// current and the retiring secret, and a consumer on either one still
	// verifies. nil once the window lapses.
	PreviousSecretExpiresAt *string `json:"previousSecretExpiresAt,omitempty"`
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

// RotateWebhookSecretInput is the payload for POST /webhooks/:id/rotate-secret.
type RotateWebhookSecretInput struct {
	// GraceHours is how long the retiring secret stays valid after the
	// rotation. While the window is open every delivery carries a signature
	// from BOTH secrets, so a consumer that has not redeployed yet keeps
	// verifying (Verify passes on any signature in the header) and you lose
	// no events between the rotation and your next release.
	//
	// nil takes the server default of 24 hours. 0 cuts over immediately,
	// which is the right call when the old secret has actually leaked — a
	// grace window by definition keeps a compromised secret working for its
	// duration. The maximum is 168 (7 days); the server rejects more.
	GraceHours *int `json:"graceHours,omitempty"`
}

// WebhookDelivery is one recorded delivery of an event to a webhook.
//
// There is no status field: a delivery succeeded when DeliveredAt is set
// (the endpoint answered 2xx), is still being retried while NextRetryAt is
// set, and failed for good when neither is.
type WebhookDelivery struct {
	ID           int            `json:"id"`
	WebhookID    int            `json:"webhookId"`
	EventType    string         `json:"eventType"`
	Payload      map[string]any `json:"payload"`
	StatusCode   *int           `json:"statusCode"`
	ResponseBody *string        `json:"responseBody"`
	Attempts     int            `json:"attempts"`
	NextRetryAt  *string        `json:"nextRetryAt"`
	DeliveredAt  *string        `json:"deliveredAt"`
	CreatedAt    string         `json:"createdAt"`
}

// WebhookListResponse is the result of GET /webhooks: every webhook on the
// team, unpaginated.
type WebhookListResponse struct {
	Webhooks []Webhook `json:"webhooks"`
}

// WebhookDeliveryListResponse is a page of deliveries, newest first. Note
// the keys: `deliveries` and `pagination`, not `data` and `meta`.
type WebhookDeliveryListResponse struct {
	Deliveries []WebhookDelivery `json:"deliveries"`
	Pagination PaginationMeta    `json:"pagination"`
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

// List returns every webhook on the team. The endpoint does not paginate.
func (r *WebhooksResource) List(ctx context.Context) (*WebhookListResponse, error) {
	out := &WebhookListResponse{}
	if err := r.client.get(ctx, "/webhooks", nil, out); err != nil {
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
//
// A nil input takes the server's default 24-hour grace window: the retiring
// secret keeps verifying and every delivery is dual-signed until it lapses, so
// you can deploy the new secret at your own pace. Pass
// &RotateWebhookSecretInput{GraceHours: poststack.IntPtr(0)} for an immediate
// cutover.
func (r *WebhooksResource) RotateSecret(ctx context.Context, id int, input *RotateWebhookSecretInput) (*CreateWebhookResult, error) {
	out := &CreateWebhookResult{}
	// A typed nil pointer in an `any` is not a nil interface, so handing
	// `input` straight to post would marshal a literal `null` body with a JSON
	// content type — which the endpoint's validator rejects with a 400. Keep
	// the bodyless POST bodyless.
	var body any
	if input != nil {
		body = input
	}
	if err := r.client.post(ctx, fmt.Sprintf("/webhooks/%d/rotate-secret", id), body, out); err != nil {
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

// BatchReplayWebhookInput filters Webhooks.BatchReplay. Every field is
// optional.
type BatchReplayWebhookInput struct {
	// WithinMinutes keeps only deliveries created in the last N minutes
	// (max 30 days).
	WithinMinutes *int `json:"withinMinutes,omitempty"`
	// EventType keeps only one event type, e.g. "email.bounced".
	EventType string `json:"eventType,omitempty"`
	// Limit caps the batch; at most 1000.
	Limit *int `json:"limit,omitempty"`
}

// BatchReplayResult is the result of Webhooks.BatchReplay. Remaining counts
// failed deliveries that matched but were left for the next call because of
// the cap; zero means the backlog is clear.
type BatchReplayResult struct {
	Replayed  int `json:"replayed"`
	Remaining int `json:"remaining"`
}

// BatchReplay re-queues every FAILED delivery of a webhook, oldest first, up
// to 1000 per call. Successful deliveries are never re-sent. Call again
// while Remaining is above zero. input may be nil.
func (r *WebhooksResource) BatchReplay(ctx context.Context, id int, input *BatchReplayWebhookInput) (*BatchReplayResult, error) {
	if input == nil {
		input = &BatchReplayWebhookInput{}
	}
	out := &BatchReplayResult{}
	if err := r.client.post(ctx, fmt.Sprintf("/webhooks/%d/deliveries/batch-replay", id), input, out); err != nil {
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
