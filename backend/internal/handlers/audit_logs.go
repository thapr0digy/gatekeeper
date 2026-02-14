package handlers

import (
	"net/http"
	"strconv"

	"github.com/yourorg/gatekeeper/internal/middleware"
	"github.com/yourorg/gatekeeper/internal/repositories"
	"github.com/yourorg/gatekeeper/pkg/response"
)

// AuditLogHandler handles audit log HTTP endpoints.
type AuditLogHandler struct {
	auditLogRepo repositories.AuditLogRepository
}

// NewAuditLogHandler creates a new AuditLogHandler.
func NewAuditLogHandler(auditLogRepo repositories.AuditLogRepository) *AuditLogHandler {
	return &AuditLogHandler{
		auditLogRepo: auditLogRepo,
	}
}

// List handles GET /api/v1/audit-logs.
// Admins see all logs, regular users see only their own.
func (h *AuditLogHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	query := r.URL.Query()
	page, _ := strconv.Atoi(query.Get("page"))
	perPage, _ := strconv.Atoi(query.Get("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 50
	}

	offset := (page - 1) * perPage

	var filter *repositories.AuditLogFilter

	// Non-admins can only see their own logs
	if !middleware.IsAdmin(r.Context()) {
		filter = &repositories.AuditLogFilter{
			UserID: &userID,
		}
	}

	logs, total, err := h.auditLogRepo.List(r.Context(), filter, perPage, offset)
	if err != nil {
		response.InternalServerError(w, "failed to list audit logs")
		return
	}

	totalPages := (int(total) + perPage - 1) / perPage
	response.SuccessWithMeta(w, logs, &response.Meta{
		Page:       page,
		PerPage:    perPage,
		Total:      int(total),
		TotalPages: totalPages,
	})
}
