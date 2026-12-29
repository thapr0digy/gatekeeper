package handlers

import (
	"context"
	"log"
	"net/http"
	"strconv"

	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
	"github.com/yourorg/gatekeeper/pkg/response"
)

const (
	defaultPerPage = 20
	maxPerPage     = 100
)

// parsePageParams reads the page and per_page query parameters, accepting
// per_page up to 100. See parsePageParamsUpTo.
func parsePageParams(r *http.Request, fallbackPerPage int) (page, perPage int) {
	return parsePageParamsUpTo(r, fallbackPerPage, maxPerPage)
}

// parsePageParamsUpTo reads the page and per_page query parameters. Missing,
// non-numeric or out-of-range values fall back to page 1 and fallbackPerPage
// per page; per_page above perPageLimit is ignored rather than clamped.
func parsePageParamsUpTo(r *http.Request, fallbackPerPage, perPageLimit int) (page, perPage int) {
	page = 1
	perPage = fallbackPerPage

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if perPageStr := r.URL.Query().Get("per_page"); perPageStr != "" {
		if p, err := strconv.Atoi(perPageStr); err == nil && p > 0 && p <= perPageLimit {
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

// writeLookupError answers a failed repository lookup of a resource: 404 only
// when the record does not exist; any other error (timeout, lost connection) is
// logged and returned as 500 so an outage is not reported as a missing record.
func writeLookupError(w http.ResponseWriter, err error, resource string) {
	if repositories.IsNotFound(err) {
		response.NotFound(w, resource+" not found")
		return
	}
	log.Printf("Failed to look up %s: %v", resource, err)
	response.InternalServerError(w, "failed to get "+resource)
}

// recordAudit writes an audit log entry. A failed write is logged, not
// returned: losing the audit trail must not fail the request it describes.
func recordAudit(ctx context.Context, repo repositories.AuditLogRepository, entry *models.AuditLog) {
	if err := repo.Create(ctx, entry); err != nil {
		log.Printf("Failed to record audit log %s on %s: %v", entry.Action, entry.ResourceType, err)
	}
}
