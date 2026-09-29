package poststack

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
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
	UpdatedAt   string  `json:"updatedAt,omitempty"`
}

// CreateSubscriptionTopicInput is the payload for POST /subscription-topics.
type CreateSubscriptionTopicInput struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// ContactSubscription is a (contact, topic) record. Subscribed false is an
// explicit opt-out, which topic-scoped broadcasts skip. TopicID and
// ContactID are internal numeric ids.
type ContactSubscription struct {
	ID         int    `json:"id"`
	TopicID    int    `json:"topicId"`
	ContactID  int    `json:"contactId"`
	Subscribed bool   `json:"subscribed"`
	UpdatedAt  string `json:"updatedAt"`
	// Topic is set by GetContactSubscriptions only.
	Topic *SubscriptionTopic `json:"topic,omitempty"`
}

// contactSubscriptionEnvelope unwraps `{ "subscription": … }`.
type contactSubscriptionEnvelope struct {
	Subscription ContactSubscription `json:"subscription"`
}

// UpdateSubscriptionTopicInput is the payload for PATCH
// /subscription-topics/:id. Nil fields are left unchanged.
type UpdateSubscriptionTopicInput struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	// ClearDescription sends description: null, removing it.
	ClearDescription bool `json:"-"`
}

// MarshalJSON sends description: null when ClearDescription is set.
func (in UpdateSubscriptionTopicInput) MarshalJSON() ([]byte, error) {
	type plain UpdateSubscriptionTopicInput
	return marshalWithNulls(plain(in), map[string]bool{"description": in.ClearDescription})
}

// SubscriptionTopicDetail is the result of Get: the topic plus its audience
// counts.
type SubscriptionTopicDetail struct {
	Topic             SubscriptionTopic `json:"topic"`
	SubscriberCount   int               `json:"subscriberCount"`
	UnsubscribedCount int               `json:"unsubscribedCount"`
}

// ListTopicSubscribersParams is the query set for GET
// /subscription-topics/:id/subscribers. PerPage defaults to 50 (max 100).
type ListTopicSubscribersParams struct {
	Page    *int
	PerPage *int
	// Subscribed: nil or true lists contacts subscribed to the topic; false
	// lists the ones who opted out.
	Subscribed *bool
}

// TopicSubscriber is one row of ListSubscribers.
type TopicSubscriber struct {
	ContactID       int     `json:"contactId"`
	ContactPublicID string  `json:"contactPublicId"`
	Email           string  `json:"email"`
	FirstName       *string `json:"firstName"`
	LastName        *string `json:"lastName"`
	SubscribedAt    string  `json:"subscribedAt"`
}

// TopicSubscriberListResponse wraps a page of ListSubscribers.
type TopicSubscriberListResponse struct {
	Data []TopicSubscriber `json:"data"`
	Meta PaginationMeta    `json:"meta"`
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
// An existing record, including an opt-out, is flipped back to subscribed.
func (r *SubscriptionTopicsResource) Subscribe(ctx context.Context, contactID, topicID string) (*ContactSubscription, error) {
	body := map[string]string{"topic_id": topicID}
	out := &contactSubscriptionEnvelope{}
	if err := r.client.post(ctx, fmt.Sprintf("/subscription-topics/contacts/%s/subscriptions", url.PathEscape(contactID)), body, out); err != nil {
		return nil, err
	}
	return &out.Subscription, nil
}

// Unsubscribe records an explicit opt-out (Subscribed false) of a contact
// from a topic (both by publicId) and returns the record.
func (r *SubscriptionTopicsResource) Unsubscribe(ctx context.Context, contactID, topicID string) (*ContactSubscription, error) {
	out := &contactSubscriptionEnvelope{}
	if err := r.client.delete(ctx, fmt.Sprintf("/subscription-topics/contacts/%s/subscriptions/%s", url.PathEscape(contactID), url.PathEscape(topicID)), out); err != nil {
		return nil, err
	}
	return &out.Subscription, nil
}

// Get fetches a topic by its publicId, with its subscriber and opt-out
// counts.
func (r *SubscriptionTopicsResource) Get(ctx context.Context, id string) (*SubscriptionTopicDetail, error) {
	out := &SubscriptionTopicDetail{}
	if err := r.client.get(ctx, fmt.Sprintf("/subscription-topics/%s", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Update renames a topic or changes its description.
func (r *SubscriptionTopicsResource) Update(ctx context.Context, id string, input *UpdateSubscriptionTopicInput) (*SubscriptionTopicResponse, error) {
	out := &SubscriptionTopicResponse{}
	if err := r.client.patch(ctx, fmt.Sprintf("/subscription-topics/%s", url.PathEscape(id)), input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListSubscribers pages through the contacts subscribed to a topic (or,
// with Subscribed false, the ones who opted out). params may be nil.
func (r *SubscriptionTopicsResource) ListSubscribers(ctx context.Context, id string, params *ListTopicSubscribersParams) (*TopicSubscriberListResponse, error) {
	q := url.Values{}
	if params != nil {
		q = listParamsValues(&ListParams{Page: params.Page, PerPage: params.PerPage})
		if params.Subscribed != nil {
			q.Set("subscribed", strconv.FormatBool(*params.Subscribed))
		}
	}
	out := &TopicSubscriberListResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/subscription-topics/%s/subscribers", url.PathEscape(id)), q, out); err != nil {
		return nil, err
	}
	return out, nil
}
