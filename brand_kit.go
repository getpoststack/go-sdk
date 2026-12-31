package poststack

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/textproto"
	"net/url"
	"path"
	"strconv"
	"strings"
)

// BrandKitResource exposes /brand-kit: logo, colours, font, postal address
// and footer per brand (or the team's own).
type BrandKitResource struct {
	client *Client
}

// AssetsResource exposes /assets, the image library. Every upload is
// re-encoded (metadata removed, at most 1200 px wide, SVG converted to PNG)
// and gets a public, immutable URL.
type AssetsResource struct {
	client *Client
}

// BrandKitLogo is the kit's logo image.
type BrandKitLogo struct {
	ID     string `json:"id"`
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// BrandKit is the kit in effect for a brand. Source is "brand" (its own),
// "team" (a brand without its own uses the team's) or "default".
type BrandKit struct {
	BrandID         *string       `json:"brandId"`
	Source          string        `json:"source"`
	Logo            *BrandKitLogo `json:"logo"`
	PrimaryColor    string        `json:"primaryColor"`
	AccentColor     string        `json:"accentColor"`
	TextColor       string        `json:"textColor"`
	BackgroundColor string        `json:"backgroundColor"`
	FontFamily      string        `json:"fontFamily"`
	PostalAddress   *string       `json:"postalAddress"`
	FooterHTML      *string       `json:"footerHtml"`
	// ComplianceFooter is this kit's own setting: "auto", "off" or nil (inherits).
	ComplianceFooter *string `json:"complianceFooter"`
	UpdatedAt        *string `json:"updatedAt"`
}

// UpdateBrandKitInput edits a kit. Nil fields keep their value; name a JSON
// field in Clear (e.g. "logo_asset_id", "postal_address") to reset it.
type UpdateBrandKitInput struct {
	BrandID         string  `json:"brand_id,omitempty"`
	LogoAssetID     *string `json:"logo_asset_id,omitempty"`
	PrimaryColor    *string `json:"primary_color,omitempty"`
	AccentColor     *string `json:"accent_color,omitempty"`
	TextColor       *string `json:"text_color,omitempty"`
	BackgroundColor *string `json:"background_color,omitempty"`
	FontFamily      *string `json:"font_family,omitempty"`
	PostalAddress   *string `json:"postal_address,omitempty"`
	FooterHTML      *string `json:"footer_html,omitempty"`
	// ComplianceFooter: "auto" appends a compliant footer to marketing mail
	// missing an unsubscribe link or postal address, "off" refuses it (422).
	// Put "compliance_footer" in Clear to inherit again.
	ComplianceFooter *string  `json:"compliance_footer,omitempty"`
	Clear            []string `json:"-"`
}

// MarshalJSON writes the set fields plus an explicit null for each Clear name.
func (in UpdateBrandKitInput) MarshalJSON() ([]byte, error) {
	type plain UpdateBrandKitInput
	raw, err := json.Marshal(plain(in))
	if err != nil {
		return nil, err
	}
	if len(in.Clear) == 0 {
		return raw, nil
	}
	fields := map[string]any{}
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	for _, name := range in.Clear {
		fields[name] = nil
	}
	return json.Marshal(fields)
}

type brandKitEnvelope struct {
	BrandKit BrandKit `json:"brandKit"`
}

func brandKitQuery(brandID string) url.Values {
	if brandID == "" {
		return nil
	}
	return url.Values{"brand_id": {brandID}}
}

// Get returns the kit in effect for brandID ("" = the team's own).
func (r *BrandKitResource) Get(ctx context.Context, brandID string) (*BrandKit, error) {
	out := &brandKitEnvelope{}
	if err := r.client.get(ctx, "/brand-kit", brandKitQuery(brandID), out); err != nil {
		return nil, err
	}
	return &out.BrandKit, nil
}

// Update creates or edits the kit of input.BrandID (or the team's own).
func (r *BrandKitResource) Update(ctx context.Context, input *UpdateBrandKitInput) (*BrandKit, error) {
	out := &brandKitEnvelope{}
	if err := r.client.put(ctx, "/brand-kit", input, out); err != nil {
		return nil, err
	}
	return &out.BrandKit, nil
}

// Reset removes a brand's own kit (it falls back to the team's); for the
// team's own kit ("") it resets to the defaults.
func (r *BrandKitResource) Reset(ctx context.Context, brandID string) (*BrandKit, error) {
	p := "/brand-kit"
	if brandID != "" {
		p += "?brand_id=" + url.QueryEscape(brandID)
	}
	out := &brandKitEnvelope{}
	if err := r.client.delete(ctx, p, out); err != nil {
		return nil, err
	}
	return &out.BrandKit, nil
}

// Asset is an image in the library.
type Asset struct {
	ID          string  `json:"id"`
	BrandID     *string `json:"brandId"`
	URL         string  `json:"url"`
	Filename    string  `json:"filename"`
	ContentType string  `json:"contentType"`
	Size        int     `json:"size"`
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	CreatedAt   string  `json:"createdAt"`
}

// AssetListResponse is a page of images plus the team's storage use.
type AssetListResponse struct {
	Assets     []Asset `json:"assets"`
	Total      int     `json:"total"`
	UsedBytes  int64   `json:"usedBytes"`
	QuotaBytes int64   `json:"quotaBytes"`
}

// ListAssetsParams filters List. BrandID is "brd_…", "none" (the team's own)
// or "" for all.
type ListAssetsParams struct {
	BrandID string
	Limit   int
	Offset  int
}

// UploadAssetInput is a PNG, JPEG, GIF, WebP or SVG image of up to 5 MB.
type UploadAssetInput struct {
	File     []byte
	FileName string
	BrandID  string
}

type assetEnvelope struct {
	Asset Asset `json:"asset"`
}

// List returns a page of images, newest first.
func (r *AssetsResource) List(ctx context.Context, params *ListAssetsParams) (*AssetListResponse, error) {
	q := url.Values{}
	if params != nil {
		if params.BrandID != "" {
			q.Set("brand_id", params.BrandID)
		}
		if params.Limit > 0 {
			q.Set("limit", strconv.Itoa(params.Limit))
		}
		if params.Offset > 0 {
			q.Set("offset", strconv.Itoa(params.Offset))
		}
	}
	out := &AssetListResponse{}
	if err := r.client.get(ctx, "/assets", q, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get returns one image by its ast_… id.
func (r *AssetsResource) Get(ctx context.Context, id string) (*Asset, error) {
	out := &assetEnvelope{}
	if err := r.client.get(ctx, "/assets/"+url.PathEscape(id), nil, out); err != nil {
		return nil, err
	}
	return &out.Asset, nil
}

var assetTypes = map[string]string{
	".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg",
	".gif": "image/gif", ".webp": "image/webp", ".svg": "image/svg+xml",
}

// Upload stores an image. The server reads the type from the bytes.
func (r *AssetsResource) Upload(ctx context.Context, input *UploadAssetInput) (*Asset, error) {
	if input == nil || len(input.File) == 0 {
		return nil, fmt.Errorf("poststack: File is required")
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	if input.BrandID != "" {
		if err := w.WriteField("brand_id", input.BrandID); err != nil {
			return nil, err
		}
	}
	fileName := input.FileName
	if fileName == "" {
		fileName = "image"
	}
	contentType := assetTypes[strings.ToLower(path.Ext(fileName))]
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename=%q`, fileName))
	header.Set("Content-Type", contentType)
	part, err := w.CreatePart(header)
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(input.File); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	out := &assetEnvelope{}
	body := &rawRequestBody{data: buf.Bytes(), contentType: w.FormDataContentType()}
	if err := r.client.doRequest(ctx, "POST", "/assets", nil, body, out); err != nil {
		return nil, err
	}
	return &out.Asset, nil
}

// Delete removes an image. While content still uses it the API answers 409,
// unless force is true.
func (r *AssetsResource) Delete(ctx context.Context, id string, force bool) error {
	p := "/assets/" + url.PathEscape(id)
	if force {
		p += "?force=true"
	}
	return r.client.delete(ctx, p, nil)
}
