package poststack

// PaginationMeta describes the page metadata returned by list endpoints.
type PaginationMeta struct {
	Page       int `json:"page"`
	PerPage    int `json:"perPage"`
	Total      int `json:"total"`
	TotalPages int `json:"totalPages"`
}

// ListParams is the base struct for paginated list queries.
type ListParams struct {
	Page    *int `json:"page,omitempty"`
	PerPage *int `json:"per_page,omitempty"`
}

// SuccessResponse is the shape of endpoints that only return {"success": true}.
type SuccessResponse struct {
	Success bool `json:"success"`
}

// IDResponse is the shape of endpoints that only return {"id": "..."}.
type IDResponse struct {
	ID string `json:"id"`
}

// intPtr / strPtr are small helpers callers may use to set optional
// pointer-valued fields without manual local variables.

// IntPtr returns a *int for the supplied value.
func IntPtr(v int) *int { return &v }

// StringPtr returns a *string for the supplied value.
func StringPtr(v string) *string { return &v }

// BoolPtr returns a *bool for the supplied value.
func BoolPtr(v bool) *bool { return &v }

// Int64Ptr returns a *int64 for the supplied value.
func Int64Ptr(v int64) *int64 { return &v }
