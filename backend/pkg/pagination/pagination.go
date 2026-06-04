package pagination

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

const (
	DefaultPage    = 1
	DefaultPerPage = 25  // Requirement 27.4: default page size of 25 records
	MaxPerPage     = 100 // Requirement 27.4: maximum page size of 100 records
)

// SortDirection represents the sort order.
type SortDirection string

const (
	SortAsc  SortDirection = "asc"
	SortDesc SortDirection = "desc"
)

// OffsetParams holds offset-based pagination parameters.
type OffsetParams struct {
	Page    int
	PerPage int
}

// Offset returns the SQL OFFSET value.
func (p OffsetParams) Offset() int {
	return (p.Page - 1) * p.PerPage
}

// Limit returns the SQL LIMIT value.
func (p OffsetParams) Limit() int {
	return p.PerPage
}

// TotalPages calculates total pages from total count.
func (p OffsetParams) TotalPages(total int64) int {
	if total == 0 {
		return 0
	}
	pages := int(total) / p.PerPage
	if int(total)%p.PerPage > 0 {
		pages++
	}
	return pages
}

// SortParam holds a single sort field and direction.
type SortParam struct {
	Field     string
	Direction SortDirection
}

// ListParams combines pagination, filtering, and sorting for list endpoints.
// Requirement 27.4: server-side pagination, filtering, and sorting on all list endpoints.
type ListParams struct {
	Page    int
	PerPage int
	Sort    []SortParam
	Filters map[string]string
	Search  string
}

// Offset returns the SQL OFFSET value.
func (p ListParams) Offset() int {
	return (p.Page - 1) * p.PerPage
}

// Limit returns the SQL LIMIT value.
func (p ListParams) Limit() int {
	return p.PerPage
}

// TotalPages calculates total pages from total count.
func (p ListParams) TotalPages(total int64) int {
	if total == 0 {
		return 0
	}
	pages := int(total) / p.PerPage
	if int(total)%p.PerPage > 0 {
		pages++
	}
	return pages
}

// OrderBySQL returns a SQL ORDER BY clause from the sort params.
// allowedFields is a map of allowed field names to their SQL column names.
// Returns empty string if no valid sort fields are found.
func (p ListParams) OrderBySQL(allowedFields map[string]string) string {
	if len(p.Sort) == 0 {
		return ""
	}

	var clauses []string
	for _, s := range p.Sort {
		col, ok := allowedFields[s.Field]
		if !ok {
			continue
		}
		dir := "ASC"
		if s.Direction == SortDesc {
			dir = "DESC"
		}
		clauses = append(clauses, col+" "+dir)
	}

	if len(clauses) == 0 {
		return ""
	}
	return "ORDER BY " + strings.Join(clauses, ", ")
}

// CursorParams holds cursor-based pagination parameters.
type CursorParams struct {
	Cursor  string
	Limit   int
	Forward bool // true = next, false = previous
}

// DecodedCursor returns the decoded cursor value.
func (p CursorParams) DecodedCursor() (string, error) {
	if p.Cursor == "" {
		return "", nil
	}
	decoded, err := base64.URLEncoding.DecodeString(p.Cursor)
	if err != nil {
		return "", fmt.Errorf("invalid cursor: %w", err)
	}
	return string(decoded), nil
}

// EncodeCursor encodes a value as a cursor string.
func EncodeCursor(value string) string {
	return base64.URLEncoding.EncodeToString([]byte(value))
}

// ParseOffsetFromRequest extracts offset pagination params from an HTTP request.
func ParseOffsetFromRequest(r *http.Request) OffsetParams {
	page := parseIntParam(r, "page", DefaultPage)
	perPage := parseIntParam(r, "per_page", DefaultPerPage)

	if page < 1 {
		page = DefaultPage
	}
	if perPage < 1 {
		perPage = DefaultPerPage
	}
	if perPage > MaxPerPage {
		perPage = MaxPerPage
	}

	return OffsetParams{
		Page:    page,
		PerPage: perPage,
	}
}

// ParseListParams extracts pagination, filtering, and sorting params from an HTTP request.
// Requirement 27.4: server-side pagination with default 25, max 100, filtering, and sorting.
func ParseListParams(r *http.Request) ListParams {
	page := parseIntParam(r, "page", DefaultPage)
	perPage := parseIntParam(r, "per_page", DefaultPerPage)

	if page < 1 {
		page = DefaultPage
	}
	if perPage < 1 {
		perPage = DefaultPerPage
	}
	if perPage > MaxPerPage {
		perPage = MaxPerPage
	}

	// Parse sort parameter: "field:direction,field2:direction"
	// e.g., "created_at:desc,name:asc"
	var sorts []SortParam
	if sortStr := r.URL.Query().Get("sort"); sortStr != "" {
		parts := strings.Split(sortStr, ",")
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			fieldDir := strings.SplitN(part, ":", 2)
			field := strings.TrimSpace(fieldDir[0])
			dir := SortAsc
			if len(fieldDir) == 2 && strings.ToLower(strings.TrimSpace(fieldDir[1])) == "desc" {
				dir = SortDesc
			}
			if field != "" {
				sorts = append(sorts, SortParam{Field: field, Direction: dir})
			}
		}
	}

	// Parse search parameter
	search := strings.TrimSpace(r.URL.Query().Get("search"))

	// Parse filter parameters (all query params except reserved ones)
	reserved := map[string]bool{
		"page": true, "per_page": true, "sort": true,
		"search": true, "cursor": true, "limit": true, "direction": true,
	}
	filters := make(map[string]string)
	for key, values := range r.URL.Query() {
		if reserved[key] || len(values) == 0 {
			continue
		}
		filters[key] = values[0]
	}

	return ListParams{
		Page:    page,
		PerPage: perPage,
		Sort:    sorts,
		Filters: filters,
		Search:  search,
	}
}

// ParseCursorFromRequest extracts cursor pagination params from an HTTP request.
func ParseCursorFromRequest(r *http.Request) CursorParams {
	cursor := r.URL.Query().Get("cursor")
	limit := parseIntParam(r, "limit", DefaultPerPage)
	direction := r.URL.Query().Get("direction")

	if limit < 1 {
		limit = DefaultPerPage
	}
	if limit > MaxPerPage {
		limit = MaxPerPage
	}

	forward := true
	if direction == "prev" {
		forward = false
	}

	return CursorParams{
		Cursor:  cursor,
		Limit:   limit,
		Forward: forward,
	}
}

func parseIntParam(r *http.Request, key string, defaultVal int) int {
	val := r.URL.Query().Get(key)
	if val == "" {
		return defaultVal
	}
	parsed, err := strconv.Atoi(val)
	if err != nil {
		return defaultVal
	}
	return parsed
}
