package poststack

import (
	"context"
	"fmt"
	"net/url"
)

// TagsResource exposes /tags and the contact tagging endpoints.
type TagsResource struct {
	client *Client
}

// ContactTagRef is a tag on a contact.
type ContactTagRef struct {
	PublicID string `json:"publicId"`
	Name     string `json:"name"`
}

// Tag is a free label on contacts, one brand each. Names are unique per
// brand, ignoring case.
type Tag struct {
	ID int `json:"id"`
	// PublicID (`tag_…`) is what every tag endpoint takes.
	PublicID string `json:"publicId"`
	BrandID  *int   `json:"brandId,omitempty"`
	Name     string `json:"name"`
	// ContactCount is set by List and Get.
	ContactCount *int   `json:"contactCount,omitempty"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt,omitempty"`
}

// TagListResponse is the result of List.
type TagListResponse struct {
	Tags []Tag `json:"tags"`
}

// TagResponse wraps one tag.
type TagResponse struct {
	Tag Tag `json:"tag"`
}

// ListTagsParams narrows List. BrandID is `brd_…` or `none`.
type ListTagsParams struct {
	BrandID string
	Search  string
}

// CreateTagInput is the payload for POST /tags.
type CreateTagInput struct {
	Name    string `json:"name"`
	BrandID string `json:"brand_id,omitempty"`
}

// ContactTagsResponse is a contact's tags after AddToContact or
// RemoveFromContact.
type ContactTagsResponse struct {
	ContactID string          `json:"contact_id"`
	Tags      []ContactTagRef `json:"tags"`
}

// ContactBulkFilter is "select all matching": the contact list's filters,
// limited to the tag's or topic's brand. An empty filter is the whole audience.
type ContactBulkFilter struct {
	SegmentID           string `json:"segment_id,omitempty"`
	TagID               string `json:"tag_id,omitempty"`
	Search              string `json:"search,omitempty"`
	EngagementSegment   string `json:"engagement_segment,omitempty"`
	Unsubscribed        *bool  `json:"unsubscribed,omitempty"`
	PendingConfirmation *bool  `json:"pending_confirmation,omitempty"`
}

// ContactBulkInput is one action over many contacts: IDs (≤1,000, runs now),
// SegmentID (every member, queued) or Filter (every match, queued). Give
// exactly one. Action is tag, untag, subscribe_topic or unsubscribe_topic.
type ContactBulkInput struct {
	Action    string             `json:"action"`
	IDs       []string           `json:"ids,omitempty"`
	SegmentID string             `json:"segment_id,omitempty"`
	Filter    *ContactBulkFilter `json:"filter,omitempty"`
	TagID     string             `json:"tag_id,omitempty"`
	TopicID   string             `json:"topic_id,omitempty"`
}

// ContactBulkResponse: Status "done" with counts, or "queued" with JobID.
type ContactBulkResponse struct {
	Status  string `json:"status"`
	Action  string `json:"action"`
	Matched int    `json:"matched,omitempty"`
	Changed int    `json:"changed,omitempty"`
	Skipped int    `json:"skipped,omitempty"`
	JobID   string `json:"job_id,omitempty"`
	// Total is the number of contacts in scope (queued requests only).
	Total int `json:"total,omitempty"`
}

// ContactBulkJob is the progress of a queued bulk action.
type ContactBulkJob struct {
	ID         string  `json:"id"`
	Object     string  `json:"object"`
	Action     string  `json:"action"`
	Status     string  `json:"status"` // queued, running, completed or failed
	Total      int     `json:"total"`
	Processed  int     `json:"processed"`
	Changed    int     `json:"changed"`
	Error      *string `json:"error"`
	CreatedAt  string  `json:"created_at"`
	StartedAt  *string `json:"started_at"`
	FinishedAt *string `json:"finished_at"`
}

// DeletedResponse is `{ "deleted": true }`.
type DeletedResponse struct {
	Deleted bool `json:"deleted"`
}

// List returns the team's tags (or one brand's), by name.
func (r *TagsResource) List(ctx context.Context, params *ListTagsParams) (*TagListResponse, error) {
	q := url.Values{}
	if params != nil {
		if params.BrandID != "" {
			q.Set("brand_id", params.BrandID)
		}
		if params.Search != "" {
			q.Set("search", params.Search)
		}
	}
	out := &TagListResponse{}
	if err := r.client.get(ctx, "/tags", q, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Create adds a tag.
func (r *TagsResource) Create(ctx context.Context, input *CreateTagInput) (*TagResponse, error) {
	out := &TagResponse{}
	if err := r.client.post(ctx, "/tags", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get returns one tag with its contact count.
func (r *TagsResource) Get(ctx context.Context, id string) (*TagResponse, error) {
	out := &TagResponse{}
	if err := r.client.get(ctx, fmt.Sprintf("/tags/%s", url.PathEscape(id)), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Rename changes a tag's name.
func (r *TagsResource) Rename(ctx context.Context, id string, name string) (*TagResponse, error) {
	out := &TagResponse{}
	body := map[string]string{"name": name}
	if err := r.client.patch(ctx, fmt.Sprintf("/tags/%s", url.PathEscape(id)), body, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Delete removes a tag from every contact and deletes it.
func (r *TagsResource) Delete(ctx context.Context, id string) (*DeletedResponse, error) {
	out := &DeletedResponse{}
	if err := r.client.delete(ctx, fmt.Sprintf("/tags/%s", url.PathEscape(id)), out); err != nil {
		return nil, err
	}
	return out, nil
}

// AddToContact tags a contact by `tag_…` ids or names; a new name creates
// the tag in the contact's brand.
func (r *TagsResource) AddToContact(ctx context.Context, contactID string, tags []string) (*ContactTagsResponse, error) {
	out := &ContactTagsResponse{}
	body := map[string][]string{"tags": tags}
	if err := r.client.post(ctx, fmt.Sprintf("/contacts/%s/tags", url.PathEscape(contactID)), body, out); err != nil {
		return nil, err
	}
	return out, nil
}

// RemoveFromContact untags a contact by ids or names.
func (r *TagsResource) RemoveFromContact(ctx context.Context, contactID string, tags []string) (*ContactTagsResponse, error) {
	out := &ContactTagsResponse{}
	body := map[string][]string{"tags": tags}
	if err := r.client.deleteWithBody(ctx, fmt.Sprintf("/contacts/%s/tags", url.PathEscape(contactID)), body, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Bulk runs one action over many contacts (POST /contacts/bulk).
func (r *TagsResource) Bulk(ctx context.Context, input *ContactBulkInput) (*ContactBulkResponse, error) {
	out := &ContactBulkResponse{}
	if err := r.client.post(ctx, "/contacts/bulk", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetBulkJob returns the progress of a queued bulk action (`cbj_…`).
func (r *TagsResource) GetBulkJob(ctx context.Context, jobID string) (*ContactBulkJob, error) {
	out := &ContactBulkJob{}
	if err := r.client.get(ctx, "/contacts/bulk/"+url.PathEscape(jobID), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}
