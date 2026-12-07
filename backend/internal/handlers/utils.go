package handlers

import (
	"net/http"
	"strconv"

	"github.com/yourorg/gatekeeper/internal/repositories"
)

// parsePagination extracts pagination parameters from HTTP request
func parsePagination(r *http.Request) *repositories.Pagination {
	page := 1
	perPage := 20

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if perPageStr := r.URL.Query().Get("per_page"); perPageStr != "" {
		if p, err := strconv.Atoi(perPageStr); err == nil && p > 0 && p <= 100 {
			perPage = p
		}
	}

	return &repositories.Pagination{
		Offset: (page - 1) * perPage,
		Limit:  perPage,
	}
}
