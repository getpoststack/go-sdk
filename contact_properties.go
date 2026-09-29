package poststack

import (
	"context"
	"fmt"
)

// ContactPropertiesResource exposes /contact-properties endpoints.
type ContactPropertiesResource struct {
	client *Client
}

// ContactPropertyType is the column type of a custom contact property.
type ContactPropertyType string

const (
	ContactPropertyText    ContactPropertyType = "text"
	ContactPropertyNumber  ContactPropertyType = "number"
	ContactPropertyBoolean ContactPropertyType = "boolean"
	ContactPropertyDate    ContactPropertyType = "date"
	ContactPropertySelect  ContactPropertyType = "select"
)

// ContactProperty is a user-defined column on contacts.
type ContactProperty struct {
	ID        int                 `json:"id"`
	Name      string              `json:"name"`
	Label     string              `json:"label"`
	Type      ContactPropertyType `json:"type"`
	Options   []string            `json:"options,omitempty"`
	Required  bool                `json:"required"`
	CreatedAt string              `json:"createdAt"`
}

// CreateContactPropertyInput is the payload for POST /contact-properties.
type CreateContactPropertyInput struct {
	Name     string              `json:"name"`
	Label    string              `json:"label"`
	Type     ContactPropertyType `json:"type"`
	Options  []string            `json:"options,omitempty"`
	Required *bool               `json:"required,omitempty"`
}

// UpdateContactPropertyInput is the payload for PATCH /contact-properties/:id.
type UpdateContactPropertyInput struct {
	Label    string   `json:"label,omitempty"`
	Options  []string `json:"options,omitempty"`
	Required *bool    `json:"required,omitempty"`
}

// ContactPropertyListResponse wraps the list endpoint result.
type ContactPropertyListResponse struct {
	Properties []ContactProperty `json:"properties"`
}

// List returns all custom contact properties.
func (r *ContactPropertiesResource) List(ctx context.Context) (*ContactPropertyListResponse, error) {
	out := &ContactPropertyListResponse{}
	if err := r.client.get(ctx, "/contact-properties", nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Create adds a new custom property.
func (r *ContactPropertiesResource) Create(ctx context.Context, input *CreateContactPropertyInput) (*ContactProperty, error) {
	out := &ContactProperty{}
	if err := r.client.post(ctx, "/contact-properties", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Update modifies a custom property.
func (r *ContactPropertiesResource) Update(ctx context.Context, id int, input *UpdateContactPropertyInput) (*ContactProperty, error) {
	out := &ContactProperty{}
	if err := r.client.patch(ctx, fmt.Sprintf("/contact-properties/%d", id), input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Delete removes a custom property.
func (r *ContactPropertiesResource) Delete(ctx context.Context, id int) (*SuccessResponse, error) {
	out := &SuccessResponse{}
	if err := r.client.delete(ctx, fmt.Sprintf("/contact-properties/%d", id), out); err != nil {
		return nil, err
	}
	return out, nil
}

// ContactPropertyOptionUsage is the result of OptionUsage: how many contacts
// hold each stored value of a select property. Usage is empty for any other
// property type.
type ContactPropertyOptionUsage struct {
	Usage map[string]int `json:"usage"`
}

// OptionUsage counts, per stored value, the contacts that hold it for a
// select property — check it before removing an option.
func (r *ContactPropertiesResource) OptionUsage(ctx context.Context, id int) (*ContactPropertyOptionUsage, error) {
	out := &ContactPropertyOptionUsage{}
	if err := r.client.get(ctx, fmt.Sprintf("/contact-properties/%d/option-usage", id), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}
