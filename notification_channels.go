package poststack

import (
	"context"
	"fmt"
	"net/url"
)

// NotificationChannelsResource exposes /notification-channels endpoints:
// Slack, Discord and Telegram alerts for account events.
type NotificationChannelsResource struct {
	client *Client
}

// NotificationChannelType is the platform a channel posts to.
type NotificationChannelType string

const (
	NotificationChannelSlack    NotificationChannelType = "slack"
	NotificationChannelDiscord  NotificationChannelType = "discord"
	NotificationChannelTelegram NotificationChannelType = "telegram"
	// NotificationChannelWebPush channels are created from the dashboard
	// only; the API does not accept this type on Create.
	NotificationChannelWebPush NotificationChannelType = "web_push"
)

// NotificationChannel is a channel as the API returns it. Secrets (webhook
// URLs, bot tokens) never come back; ConfigSummary holds masked
// descriptors instead.
type NotificationChannel struct {
	// PublicID ("nc_…") is what every channel method takes.
	PublicID            string                  `json:"publicId"`
	Type                NotificationChannelType `json:"type"`
	Name                string                  `json:"name"`
	DomainID            *int                    `json:"domainId"`
	MailboxID           *int                    `json:"mailboxId"`
	Events              []string                `json:"events"`
	Active              bool                    `json:"active"`
	ConfigSummary       map[string]string       `json:"configSummary"`
	ConsecutiveFailures int                     `json:"consecutiveFailures"`
	DisabledAt          *string                 `json:"disabledAt"`
	DisabledReason      *string                 `json:"disabledReason"`
	LastUsedAt          *string                 `json:"lastUsedAt"`
	CreatedAt           string                  `json:"createdAt"`
	UpdatedAt           string                  `json:"updatedAt"`
}

// CreateNotificationChannelInput is the payload for POST
// /notification-channels. Config depends on Type: {"webhookUrl"} for slack
// and discord, {"botToken", "chatId"} for telegram.
type CreateNotificationChannelInput struct {
	Type NotificationChannelType `json:"type"`
	Name string                  `json:"name"`
	// Events are the event names to forward, e.g. "email.bounced". At least
	// one; an unknown name is a 400.
	Events []string          `json:"events"`
	Config map[string]string `json:"config"`
	// DomainID limits the channel to one domain (numeric id).
	DomainID *int `json:"domainId,omitempty"`
	// MailboxID limits the channel to one mailbox (numeric id).
	MailboxID *int `json:"mailboxId,omitempty"`
}

// UpdateNotificationChannelInput is the payload for PUT
// /notification-channels/:id. Every field is optional; Type cannot change.
// Config keys overwrite the stored ones and missing keys are kept.
type UpdateNotificationChannelInput struct {
	Name      *string           `json:"name,omitempty"`
	Events    []string          `json:"events,omitempty"`
	Enabled   *bool             `json:"enabled,omitempty"`
	Config    map[string]string `json:"config,omitempty"`
	DomainID  *int              `json:"domainId,omitempty"`
	MailboxID *int              `json:"mailboxId,omitempty"`
	// ClearDomain / ClearMailbox remove the scope (send null).
	ClearDomain  bool `json:"-"`
	ClearMailbox bool `json:"-"`
}

// MarshalJSON sends domainId/mailboxId: null for the Clear flags.
func (in UpdateNotificationChannelInput) MarshalJSON() ([]byte, error) {
	type plain UpdateNotificationChannelInput
	return marshalWithNulls(plain(in), map[string]bool{"domainId": in.ClearDomain, "mailboxId": in.ClearMailbox})
}

// NotificationChannelListResponse wraps GET /notification-channels.
type NotificationChannelListResponse struct {
	Channels []NotificationChannel `json:"channels"`
}

type notificationChannelEnvelope struct {
	Channel NotificationChannel `json:"channel"`
}

// NotificationDelivery is one attempt to post an event to a channel.
type NotificationDelivery struct {
	ID           int            `json:"id"`
	ChannelID    int            `json:"channelId"`
	EventType    string         `json:"eventType"`
	Payload      map[string]any `json:"payload"`
	StatusCode   *int           `json:"statusCode"`
	ResponseBody *string        `json:"responseBody"`
	Attempts     int            `json:"attempts"`
	NextRetryAt  *string        `json:"nextRetryAt"`
	DeliveredAt  *string        `json:"deliveredAt"`
	CreatedAt    string         `json:"createdAt"`
}

// NotificationDeliveryListResponse is a page of GetDeliveries.
type NotificationDeliveryListResponse struct {
	Deliveries []NotificationDelivery `json:"deliveries"`
	Meta       PaginationMeta         `json:"meta"`
}

// NotificationTestResult is the result of Test. Success reports whether the
// platform accepted the message, not merely that it was attempted.
type NotificationTestResult struct {
	Success      bool    `json:"success"`
	StatusCode   *int    `json:"statusCode"`
	ResponseBody *string `json:"responseBody"`
}

// Create adds a notification channel.
func (r *NotificationChannelsResource) Create(ctx context.Context, input *CreateNotificationChannelInput) (*NotificationChannel, error) {
	out := &notificationChannelEnvelope{}
	if err := r.client.post(ctx, "/notification-channels", input, out); err != nil {
		return nil, err
	}
	return &out.Channel, nil
}

// List returns every notification channel on the team.
func (r *NotificationChannelsResource) List(ctx context.Context) (*NotificationChannelListResponse, error) {
	out := &NotificationChannelListResponse{}
	if err := r.client.get(ctx, "/notification-channels", nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get fetches a channel by its publicId ("nc_…").
func (r *NotificationChannelsResource) Get(ctx context.Context, id string) (*NotificationChannel, error) {
	out := &notificationChannelEnvelope{}
	if err := r.client.get(ctx, fmt.Sprintf("/notification-channels/%s", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return &out.Channel, nil
}

// Update changes a channel (partial update, sent as PUT).
func (r *NotificationChannelsResource) Update(ctx context.Context, id string, input *UpdateNotificationChannelInput) (*NotificationChannel, error) {
	out := &notificationChannelEnvelope{}
	if err := r.client.put(ctx, fmt.Sprintf("/notification-channels/%s", url.PathEscape(id)), input, out); err != nil {
		return nil, err
	}
	return &out.Channel, nil
}

// Delete removes a channel.
func (r *NotificationChannelsResource) Delete(ctx context.Context, id string) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.delete(ctx, fmt.Sprintf("/notification-channels/%s", url.PathEscape(id)), out); err != nil {
		return nil, err
	}
	return out, nil
}

// Test posts a test message to the channel and reports what the platform
// answered.
func (r *NotificationChannelsResource) Test(ctx context.Context, id string) (*NotificationTestResult, error) {
	out := &NotificationTestResult{}
	if err := r.client.post(ctx, fmt.Sprintf("/notification-channels/%s/test", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetDeliveries pages through a channel's delivery attempts, newest first.
// params may be nil.
func (r *NotificationChannelsResource) GetDeliveries(ctx context.Context, id string, params *ListParams) (*NotificationDeliveryListResponse, error) {
	out := &NotificationDeliveryListResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/notification-channels/%s/deliveries", url.PathEscape(id)), listParamsValues(params), out); err != nil {
		return nil, err
	}
	return out, nil
}

// ReplayDelivery re-sends one delivery.
func (r *NotificationChannelsResource) ReplayDelivery(ctx context.Context, id string, deliveryID int) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.post(ctx, fmt.Sprintf("/notification-channels/%s/deliveries/%d/replay", url.PathEscape(id), deliveryID), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}
