package handlers

import (
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParsePageParams(t *testing.T) {
	tests := []struct {
		name        string
		query       string
		wantPage    int
		wantPerPage int
	}{
		{"defaults", "", 1, 20},
		{"valid values", "?page=3&per_page=50", 3, 50},
		{"max per_page accepted", "?per_page=100", 1, 100},
		{"per_page over max ignored", "?per_page=101", 1, 20},
		{"zero and negative ignored", "?page=0&per_page=-5", 1, 20},
		{"non-numeric ignored", "?page=abc&per_page=xyz", 1, 20},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/items"+tt.query, nil)

			page, perPage := parsePageParams(r, defaultPerPage)
			assert.Equal(t, tt.wantPage, page)
			assert.Equal(t, tt.wantPerPage, perPage)

			pagination := parsePagination(r)
			assert.Equal(t, (tt.wantPage-1)*tt.wantPerPage, pagination.Offset)
			assert.Equal(t, tt.wantPerPage, pagination.Limit)
		})
	}
}

// The audit log list falls back to 50 per page instead of 20, under the same rules.
func TestParsePageParamsAuditLogsFallback(t *testing.T) {
	tests := []struct {
		name        string
		query       string
		wantPage    int
		wantPerPage int
	}{
		{"defaults", "", 1, 50},
		{"valid values", "?page=2&per_page=10", 2, 10},
		{"max per_page accepted", "?per_page=100", 1, 100},
		{"per_page over max ignored", "?per_page=101", 1, 50},
		{"zero and negative ignored", "?page=-1&per_page=0", 1, 50},
		{"non-numeric ignored", "?page=abc&per_page=xyz", 1, 50},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/audit-logs"+tt.query, nil)

			page, perPage := parsePageParams(r, auditLogsPerPage)
			assert.Equal(t, tt.wantPage, page)
			assert.Equal(t, tt.wantPerPage, perPage)
		})
	}
}

func TestTotalPages(t *testing.T) {
	assert.Equal(t, 0, totalPages(50, 0))
	assert.Equal(t, 1, totalPages(50, 1))
	assert.Equal(t, 1, totalPages(50, 50))
	assert.Equal(t, 2, totalPages(50, 51))
}

func TestPaginationMeta(t *testing.T) {
	tests := []struct {
		name           string
		page, perPage  int
		total          int64
		wantTotalPages int
		wantNext       bool
		wantPrev       bool
	}{
		{"empty", 1, 20, 0, 0, false, false},
		{"single partial page", 1, 20, 5, 1, false, false},
		{"first of several", 1, 20, 45, 3, true, false},
		{"middle page", 2, 20, 45, 3, true, true},
		{"last page exact fit", 2, 20, 40, 2, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			meta := paginationMeta(tt.page, tt.perPage, tt.total)
			assert.Equal(t, map[string]interface{}{
				"current_page": tt.page,
				"per_page":     tt.perPage,
				"total_count":  tt.total,
				"total_pages":  tt.wantTotalPages,
				"has_next":     tt.wantNext,
				"has_prev":     tt.wantPrev,
			}, meta)
		})
	}
}
