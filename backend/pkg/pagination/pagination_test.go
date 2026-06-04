package pagination

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOffsetParams_Offset(t *testing.T) {
	tests := []struct {
		name     string
		page     int
		perPage  int
		expected int
	}{
		{"page 1", 1, 25, 0},
		{"page 2", 2, 25, 25},
		{"page 3 with 10 per page", 3, 10, 20},
		{"page 5 with 50 per page", 5, 50, 200},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := OffsetParams{Page: tt.page, PerPage: tt.perPage}
			if got := p.Offset(); got != tt.expected {
				t.Errorf("Offset() = %d, want %d", got, tt.expected)
			}
		})
	}
}

func TestOffsetParams_TotalPages(t *testing.T) {
	tests := []struct {
		name     string
		perPage  int
		total    int64
		expected int
	}{
		{"zero total", 25, 0, 0},
		{"exact division", 25, 50, 2},
		{"with remainder", 25, 51, 3},
		{"single page", 25, 5, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := OffsetParams{Page: 1, PerPage: tt.perPage}
			if got := p.TotalPages(tt.total); got != tt.expected {
				t.Errorf("TotalPages(%d) = %d, want %d", tt.total, got, tt.expected)
			}
		})
	}
}

func TestEncodeCursor(t *testing.T) {
	cursor := EncodeCursor("2024-01-01T00:00:00Z")
	if cursor == "" {
		t.Error("expected non-empty cursor")
	}

	// Decode and verify round-trip
	p := CursorParams{Cursor: cursor, Limit: 25, Forward: true}
	decoded, err := p.DecodedCursor()
	if err != nil {
		t.Fatalf("failed to decode cursor: %v", err)
	}
	if decoded != "2024-01-01T00:00:00Z" {
		t.Errorf("expected '2024-01-01T00:00:00Z', got '%s'", decoded)
	}
}

func TestCursorParams_EmptyCursor(t *testing.T) {
	p := CursorParams{Cursor: "", Limit: 25, Forward: true}
	decoded, err := p.DecodedCursor()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if decoded != "" {
		t.Errorf("expected empty string, got '%s'", decoded)
	}
}

func TestCursorParams_InvalidCursor(t *testing.T) {
	p := CursorParams{Cursor: "not-valid-base64!!!", Limit: 25, Forward: true}
	_, err := p.DecodedCursor()
	if err == nil {
		t.Error("expected error for invalid cursor")
	}
}

func TestParseOffsetFromRequest(t *testing.T) {
	tests := []struct {
		name        string
		query       string
		wantPage    int
		wantPerPage int
	}{
		{"defaults", "", DefaultPage, DefaultPerPage},
		{"custom values", "page=3&per_page=50", 3, 50},
		{"negative page defaults", "page=-1&per_page=10", DefaultPage, 10},
		{"exceeds max per_page", "page=1&per_page=200", 1, MaxPerPage},
		{"invalid values default", "page=abc&per_page=xyz", DefaultPage, DefaultPerPage},
		{"default per_page is 25", "", 1, 25},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/?"+tt.query, nil)
			params := ParseOffsetFromRequest(req)
			if params.Page != tt.wantPage {
				t.Errorf("Page = %d, want %d", params.Page, tt.wantPage)
			}
			if params.PerPage != tt.wantPerPage {
				t.Errorf("PerPage = %d, want %d", params.PerPage, tt.wantPerPage)
			}
		})
	}
}

func TestParseCursorFromRequest(t *testing.T) {
	tests := []struct {
		name        string
		query       string
		wantForward bool
		wantLimit   int
	}{
		{"defaults", "", true, DefaultPerPage},
		{"prev direction", "direction=prev&limit=10", false, 10},
		{"exceeds max limit", "limit=200", true, MaxPerPage},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/?"+tt.query, nil)
			params := ParseCursorFromRequest(req)
			if params.Forward != tt.wantForward {
				t.Errorf("Forward = %v, want %v", params.Forward, tt.wantForward)
			}
			if params.Limit != tt.wantLimit {
				t.Errorf("Limit = %d, want %d", params.Limit, tt.wantLimit)
			}
		})
	}
}

func TestParseListParams(t *testing.T) {
	tests := []struct {
		name        string
		query       string
		wantPage    int
		wantPerPage int
		wantSearch  string
		wantSorts   int
	}{
		{"defaults", "", DefaultPage, DefaultPerPage, "", 0},
		{"custom pagination", "page=2&per_page=50", 2, 50, "", 0},
		{"with search", "search=hello", DefaultPage, DefaultPerPage, "hello", 0},
		{"with sort", "sort=name:asc,created_at:desc", DefaultPage, DefaultPerPage, "", 2},
		{"exceeds max per_page", "per_page=200", DefaultPage, MaxPerPage, "", 0},
		{"negative page defaults", "page=-5", DefaultPage, DefaultPerPage, "", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/?"+tt.query, nil)
			params := ParseListParams(req)
			if params.Page != tt.wantPage {
				t.Errorf("Page = %d, want %d", params.Page, tt.wantPage)
			}
			if params.PerPage != tt.wantPerPage {
				t.Errorf("PerPage = %d, want %d", params.PerPage, tt.wantPerPage)
			}
			if params.Search != tt.wantSearch {
				t.Errorf("Search = %q, want %q", params.Search, tt.wantSearch)
			}
			if len(params.Sort) != tt.wantSorts {
				t.Errorf("Sort count = %d, want %d", len(params.Sort), tt.wantSorts)
			}
		})
	}
}

func TestParseListParams_SortParsing(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/?sort=name:asc,created_at:desc,status", nil)
	params := ParseListParams(req)

	if len(params.Sort) != 3 {
		t.Fatalf("expected 3 sort params, got %d", len(params.Sort))
	}

	// First sort: name ascending
	if params.Sort[0].Field != "name" || params.Sort[0].Direction != SortAsc {
		t.Errorf("sort[0] = %+v, want {name, asc}", params.Sort[0])
	}

	// Second sort: created_at descending
	if params.Sort[1].Field != "created_at" || params.Sort[1].Direction != SortDesc {
		t.Errorf("sort[1] = %+v, want {created_at, desc}", params.Sort[1])
	}

	// Third sort: status defaults to ascending
	if params.Sort[2].Field != "status" || params.Sort[2].Direction != SortAsc {
		t.Errorf("sort[2] = %+v, want {status, asc}", params.Sort[2])
	}
}

func TestParseListParams_Filters(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/?page=1&per_page=25&status=active&category=materials&search=test", nil)
	params := ParseListParams(req)

	// Reserved params should not be in filters
	if _, ok := params.Filters["page"]; ok {
		t.Error("page should not be in filters")
	}
	if _, ok := params.Filters["per_page"]; ok {
		t.Error("per_page should not be in filters")
	}
	if _, ok := params.Filters["search"]; ok {
		t.Error("search should not be in filters")
	}

	// Non-reserved params should be in filters
	if params.Filters["status"] != "active" {
		t.Errorf("filters[status] = %q, want %q", params.Filters["status"], "active")
	}
	if params.Filters["category"] != "materials" {
		t.Errorf("filters[category] = %q, want %q", params.Filters["category"], "materials")
	}
}

func TestListParams_OrderBySQL(t *testing.T) {
	allowedFields := map[string]string{
		"name":       "v.vendor_name",
		"created_at": "v.created_at",
		"status":     "v.status",
	}

	tests := []struct {
		name   string
		sorts  []SortParam
		want   string
	}{
		{"no sorts", nil, ""},
		{"single asc", []SortParam{{Field: "name", Direction: SortAsc}}, "ORDER BY v.vendor_name ASC"},
		{"single desc", []SortParam{{Field: "created_at", Direction: SortDesc}}, "ORDER BY v.created_at DESC"},
		{"multiple", []SortParam{
			{Field: "status", Direction: SortAsc},
			{Field: "created_at", Direction: SortDesc},
		}, "ORDER BY v.status ASC, v.created_at DESC"},
		{"unknown field ignored", []SortParam{{Field: "unknown", Direction: SortAsc}}, ""},
		{"mixed known and unknown", []SortParam{
			{Field: "name", Direction: SortAsc},
			{Field: "unknown", Direction: SortDesc},
		}, "ORDER BY v.vendor_name ASC"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := ListParams{Page: 1, PerPage: 25, Sort: tt.sorts}
			got := p.OrderBySQL(allowedFields)
			if got != tt.want {
				t.Errorf("OrderBySQL() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestListParams_Offset(t *testing.T) {
	p := ListParams{Page: 3, PerPage: 25}
	if got := p.Offset(); got != 50 {
		t.Errorf("Offset() = %d, want 50", got)
	}
}

func TestListParams_TotalPages(t *testing.T) {
	p := ListParams{Page: 1, PerPage: 25}
	if got := p.TotalPages(100); got != 4 {
		t.Errorf("TotalPages(100) = %d, want 4", got)
	}
	if got := p.TotalPages(101); got != 5 {
		t.Errorf("TotalPages(101) = %d, want 5", got)
	}
	if got := p.TotalPages(0); got != 0 {
		t.Errorf("TotalPages(0) = %d, want 0", got)
	}
}

func TestDefaultPerPage_Is25(t *testing.T) {
	// Requirement 27.4: default page size of 25 records
	if DefaultPerPage != 25 {
		t.Errorf("DefaultPerPage = %d, want 25 (Requirement 27.4)", DefaultPerPage)
	}
}

func TestMaxPerPage_Is100(t *testing.T) {
	// Requirement 27.4: maximum page size of 100 records
	if MaxPerPage != 100 {
		t.Errorf("MaxPerPage = %d, want 100 (Requirement 27.4)", MaxPerPage)
	}
}
