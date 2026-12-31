package poststack

import (
	"context"
	"net/url"
)

// BrandsResource manages brands: separate audiences, senders and branding
// under one team (agencies, multi-product companies).
type BrandsResource struct {
	client *Client
}

// Brand is one brand of the team. PublicID is the `brd_…` id every other
// endpoint takes.
type Brand struct {
	ID        int    `json:"id"`
	PublicID  string `json:"publicId"`
	TeamID    int    `json:"teamId"`
	Name      string `json:"name"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// BrandInput is the body of Create and Update.
type BrandInput struct {
	Name string `json:"name,omitempty"`
}

// BrandResponse wraps one brand; Brand is nil from Current with a team key.
type BrandResponse struct {
	Brand *Brand `json:"brand"`
}

// BrandListResponse wraps every brand of the team.
type BrandListResponse struct {
	Brands []Brand `json:"brands"`
}

// List returns every brand of the team.
func (r *BrandsResource) List(ctx context.Context) (*BrandListResponse, error) {
	out := &BrandListResponse{}
	if err := r.client.get(ctx, "/brands", nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Create adds a brand.
func (r *BrandsResource) Create(ctx context.Context, input *BrandInput) (*BrandResponse, error) {
	out := &BrandResponse{}
	if err := r.client.post(ctx, "/brands", input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Current returns the brand a brand-scoped API key belongs to (Brand is nil
// for a team key).
func (r *BrandsResource) Current(ctx context.Context) (*BrandResponse, error) {
	out := &BrandResponse{}
	if err := r.client.get(ctx, "/brands/current", nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get returns one brand by its `brd_…` id.
func (r *BrandsResource) Get(ctx context.Context, id string) (*BrandResponse, error) {
	out := &BrandResponse{}
	if err := r.client.get(ctx, "/brands/"+url.PathEscape(id), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Update renames a brand.
func (r *BrandsResource) Update(ctx context.Context, id string, input *BrandInput) (*BrandResponse, error) {
	out := &BrandResponse{}
	if err := r.client.patch(ctx, "/brands/"+url.PathEscape(id), input, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Delete removes a brand.
func (r *BrandsResource) Delete(ctx context.Context, id string) (*DeletedResponse, error) {
	out := &DeletedResponse{}
	if err := r.client.delete(ctx, "/brands/"+url.PathEscape(id), out); err != nil {
		return nil, err
	}
	return out, nil
}
