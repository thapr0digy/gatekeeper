package handlers

import (
	"net/http"
	"strconv"

	"github.com/yourorg/gatekeeper/internal/repositories"
)

const (
	defaultPerPage = 20
	maxPerPage     = 100
)

// parsePageParams reads the page and per_page query parameters. Missing,
// non-numeric or out-of-range values fall back to page 1 and fallbackPerPage
// per page; per_page above 100 is ignored rather than clamped.
func parsePageParams(r *http.Request, fallbackPerPage int) (page, perPage int) {
	page = 1
	perPage = fallbackPerPage

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if perPageStr := r.URL.Query().Get("per_page"); perPageStr != "" {
		if p, err := strconv.Atoi(perPageStr); err == nil && p > 0 && p <= maxPerPage {
			perPage = p
		}
	}

	return page, perPage
}

// parsePagination extracts pagination parameters from HTTP request as an
// offset and limit for repositories.
func parsePagination(r *http.Request) *repositories.Pagination {
	page, perPage := parsePageParams(r, defaultPerPage)

	return &repositories.Pagination{
		Offset: (page - 1) * perPage,
		Limit:  perPage,
	}
}

// totalPages returns how many pages of perPage items it takes to hold total items.
func totalPages(perPage int, total int64) int {
	return (int(total) + perPage - 1) / perPage
}

// paginationMeta builds the pagination metadata returned alongside a page of results.
func paginationMeta(page, perPage int, total int64) map[string]interface{} {
	pages := totalPages(perPage, total)

	return map[string]interface{}{
		"current_page": page,
		"per_page":     perPage,
		"total_count":  total,
		"total_pages":  pages,
		"has_next":     page < pages,
		"has_prev":     page > 1,
	}
}
