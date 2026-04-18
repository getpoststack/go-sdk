package poststack

import (
	"context"
	"fmt"
)

// SubscriptionTopicsResource exposes /subscription-topics endpoints.
type SubscriptionTopicsResource struct {
	client *Client
}

// SubscriptionTopic is a user-facing subscription category.
type SubscriptionTopic struct {
	ID          int     `json:"id"`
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

// Delete removes a topic.
func (r *SubscriptionTopicsResource) Delete(ctx context.Context, id int) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.delete(ctx, fmt.Sprintf("/subscription-topics/%d", id), out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetContactSubscriptions lists the topics a contact is subscribed to.
func (r *SubscriptionTopicsResource) GetContactSubscriptions(ctx context.Context, contactID int) (*ContactSubscriptionsResponse, error) {
	out := &ContactSubscriptionsResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/subscription-topics/contacts/%d/subscriptions", contactID), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Subscribe subscribes a contact to a topic.
func (r *SubscriptionTopicsResource) Subscribe(ctx context.Context, contactID, topicID int) (*ContactSubscription, error) {
	body := map[string]int{"topic_id": topicID}
	out := &ContactSubscription{}
	if err := r.client.post(ctx, fmt.Sprintf("/subscription-topics/contacts/%d/subscriptions", contactID), body, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Unsubscribe removes a (contact, topic) subscription.
func (r *SubscriptionTopicsResource) Unsubscribe(ctx context.Context, contactID, topicID int) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.delete(ctx, fmt.Sprintf("/subscription-topics/contacts/%d/subscriptions/%d", contactID, topicID), out); err != nil {
		return nil, err
	}
	return out, nil
}
