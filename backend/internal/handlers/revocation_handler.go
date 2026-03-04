package handlers

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/yourorg/gatekeeper/internal/services"
	"github.com/yourorg/gatekeeper/pkg/response"
)

// RevocationMonitor defines the service interface used by RevocationHandler.
// Keeping it handler-local allows easy stubbing in tests.
type RevocationMonitor interface {
	GetSummary(ctx context.Context) (*services.RevocationSummary, error)
	GetEvents(ctx context.Context, filter services.RevocationEventFilter, limit, offset int) (*services.RevocationEventResult, error)
	GetEventByID(ctx context.Context, id string) (*services.RevocationEventEntry, error)
	RetryEvent(ctx context.Context, id string) error
	ResolveEvent(ctx context.Context, id string) error
}

// RevocationHandler exposes HTTP endpoints for the revocation monitoring dashboard.
type RevocationHandler struct {
	monitor RevocationMonitor
}

// NewRevocationHandler creates a new RevocationHandler.
func NewRevocationHandler(monitor RevocationMonitor) *RevocationHandler {
	return &RevocationHandler{monitor: monitor}
}

// GetSummary handles GET /api/v1/admin/revocations/summary.
func (h *RevocationHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.monitor.GetSummary(r.Context())
	if err != nil {
		response.InternalServerError(w, "failed to retrieve revocation summary")
		return
	}

	response.Success(w, summary)
}

// GetEvents handles GET /api/v1/admin/revocations/events.
func (h *RevocationHandler) GetEvents(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	page, _ := strconv.Atoi(query.Get("page"))
	perPage, _ := strconv.Atoi(query.Get("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	filter := services.RevocationEventFilter{
		Status:    query.Get("status"),
		UserEmail: query.Get("user_email"),
	}

	if v := query.Get("start_date"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			filter.StartDate = &t
		}
	}
	if v := query.Get("end_date"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			filter.EndDate = &t
		}
	}

	offset := (page - 1) * perPage

	result, err := h.monitor.GetEvents(r.Context(), filter, perPage, offset)
	if err != nil {
		response.InternalServerError(w, "failed to retrieve revocation events")
		return
	}

	totalPages := (result.Total + perPage - 1) / perPage
	response.SuccessWithMeta(w, result.Events, &response.Meta{
		Page:       page,
		PerPage:    perPage,
		Total:      result.Total,
		TotalPages: totalPages,
	})
}

// GetEvent handles GET /api/v1/admin/revocations/events/{id}.
func (h *RevocationHandler) GetEvent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		response.BadRequest(w, "missing event id")
		return
	}

	entry, err := h.monitor.GetEventByID(r.Context(), id)
	if err != nil {
		response.InternalServerError(w, "failed to retrieve revocation event")
		return
	}

	if entry == nil {
		response.NotFound(w, "revocation event not found")
		return
	}

	response.Success(w, entry)
}

// RetryEvent handles POST /api/v1/admin/revocations/events/{id}/retry.
func (h *RevocationHandler) RetryEvent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		response.BadRequest(w, "missing event id")
		return
	}

	err := h.monitor.RetryEvent(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrEventNotFound):
			response.NotFound(w, "revocation event not found")
		case errors.Is(err, services.ErrEventNotFailed):
			response.Error(w, http.StatusConflict, "conflict", "event is not in failed state")
		case errors.Is(err, services.ErrPublisherNotAvailable):
			response.Error(w, http.StatusServiceUnavailable, "unavailable", "NATS publisher not available")
		default:
			response.InternalServerError(w, "failed to retry revocation event")
		}
		return
	}

	response.Success(w, map[string]string{"status": "queued"})
}

// ResolveEvent handles POST /api/v1/admin/revocations/events/{id}/resolve.
func (h *RevocationHandler) ResolveEvent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		response.BadRequest(w, "missing event id")
		return
	}

	err := h.monitor.ResolveEvent(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrEventNotFound):
			response.NotFound(w, "revocation event not found")
		case errors.Is(err, services.ErrEventNotFailed):
			response.Error(w, http.StatusConflict, "conflict", "event is not in failed state")
		default:
			response.InternalServerError(w, "failed to resolve revocation event")
		}
		return
	}

	response.Success(w, map[string]string{"status": "resolved"})
}
