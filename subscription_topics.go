package poststack

import (
	"context"
	"fmt"
	"net/url"
)

// SubscriptionTopicsResource exposes /subscription-topics endpoints.
type SubscriptionTopicsResource struct {
	client *Client
}

// SubscriptionTopic is a user-facing subscription category.
type SubscriptionTopic struct {
	ID int `json:"id"`
	// PublicID is the stable identifier (`top_…`) — pass it to
	// Delete/Subscribe/Unsubscribe.
	PublicID    string  `json:"publicId"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	CreatedAt   string  `json:"createdAt"`
}

// CreateSubscriptionTopicInput is the payload for POST /subscription-topics.
type CreateSubscriptionTopicInput struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// ContactSubscription is a (contact, topic) relation record.
type ContactSubscription struct {
	TopicID      int    `json:"topicId"`
	ContactID    int    `json:"contactId"`
	SubscribedAt string `json:"subscribedAt"`
}

// SubscriptionTopicListResponse wraps the topics-list result.
type SubscriptionTopicListResponse struct {
	Topics []SubscriptionTopic `json:"topics"`
}

// SubscriptionTopicResponse wraps the create-topic result.
type SubscriptionTopicResponse struct {
	Topic SubscriptionTopic `json:"topic"`
}

// ContactSubscriptionsResponse wraps the per-contact subscription list.
type ContactSubscriptionsResponse struct {
	Subscriptions []ContactSubscription `json:"subscriptions"`
}

// List returns all subscription topics.
func (r *SubscriptionTopicsResource) List(ctx context.Context) (*SubscriptionTopicListResponse, error) {
	out := &SubscriptionTopicListResponse{}
	if err := r.client.get(ctx, "/subscription-topics", nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Create adds a new topic.
func (r *SubscriptionTopicsResource) Create(ctx context.Context, input *CreateSubscriptionTopicInput) (*SubscriptionTopicResponse, error) {
	out := &SubscriptionTopicResponse{}
	if err := r.client.post(ctx, "/subscription-topics", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Delete removes a topic by its publicId (e.g. "top_...").
func (r *SubscriptionTopicsResource) Delete(ctx context.Context, id string) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.delete(ctx, fmt.Sprintf("/subscription-topics/%s", url.PathEscape(id)), out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetContactSubscriptions lists the topics a contact (by publicId) is
// subscribed to.
func (r *SubscriptionTopicsResource) GetContactSubscriptions(ctx context.Context, contactID string) (*ContactSubscriptionsResponse, error) {
	out := &ContactSubscriptionsResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/subscription-topics/contacts/%s/subscriptions", url.PathEscape(contactID)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Subscribe subscribes a contact to a topic (both addressed by publicId).
func (r *SubscriptionTopicsResource) Subscribe(ctx context.Context, contactID, topicID string) (*ContactSubscription, error) {
	body := map[string]string{"topic_id": topicID}
	out := &ContactSubscription{}
	if err := r.client.post(ctx, fmt.Sprintf("/subscription-topics/contacts/%s/subscriptions", url.PathEscape(contactID)), body, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Unsubscribe removes a (contact, topic) subscription (both by publicId).
func (r *SubscriptionTopicsResource) Unsubscribe(ctx context.Context, contactID, topicID string) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.delete(ctx, fmt.Sprintf("/subscription-topics/contacts/%s/subscriptions/%s", url.PathEscape(contactID), url.PathEscape(topicID)), out); err != nil {
		return nil, err
	}
	return out, nil
}
