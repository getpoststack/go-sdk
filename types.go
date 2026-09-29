package poststack

import "encoding/json"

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

// marshalWithNulls marshals v (which must not itself implement
// json.Marshaler, or this recurses) and then sets each key in nulls whose
// flag is true to JSON null. It is how an update input sends "clear this
// field", which an omitempty pointer cannot express.
func marshalWithNulls(v any, nulls map[string]bool) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	for key, clear := range nulls {
		if clear {
			m[key] = nil
		}
	}
	return json.Marshal(m)
}
