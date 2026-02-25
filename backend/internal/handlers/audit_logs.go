package handlers

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/yourorg/gatekeeper/internal/middleware"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
	"github.com/yourorg/gatekeeper/pkg/response"
)

const maxExportRows = 10000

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

func (h *AuditLogHandler) parseFilter(r *http.Request, userID string, isAdmin bool) *repositories.AuditLogFilter {
	query := r.URL.Query()
	filter := &repositories.AuditLogFilter{}

	if !isAdmin {
		filter.UserID = &userID
	} else if uid := query.Get("user_id"); uid != "" {
		filter.UserID = &uid
	}

	if v := query.Get("action"); v != "" {
		filter.Action = models.AuditAction(v)
	}
	if v := query.Get("resource_type"); v != "" {
		filter.ResourceType = models.ResourceType(v)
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

	return filter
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
	filter := h.parseFilter(r, userID, middleware.IsAdmin(r.Context()))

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

// Export handles GET /api/v1/audit-logs/export.
// Streams all matching audit logs as a CSV file.
func (h *AuditLogHandler) Export(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	filter := h.parseFilter(r, userID, middleware.IsAdmin(r.Context()))

	logs, _, err := h.auditLogRepo.List(r.Context(), filter, maxExportRows, 0)
	if err != nil {
		response.InternalServerError(w, "failed to export audit logs")
		return
	}

	filename := fmt.Sprintf("audit-logs-%s.csv", time.Now().Format("2006-01-02"))
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

	writer := csv.NewWriter(w)
	defer writer.Flush()

	_ = writer.Write([]string{"Timestamp", "User Email", "Action", "Resource Type", "Resource ID", "IP Address", "Metadata"})

	for _, log := range logs {
		email := ""
		if log.User != nil {
			email = log.User.Email
		}
		resourceID := ""
		if log.ResourceID != nil {
			resourceID = *log.ResourceID
		}
		metadata := ""
		if log.Metadata != nil {
			// Re-marshal for consistent JSON formatting
			var raw json.RawMessage
			if json.Unmarshal(log.Metadata, &raw) == nil {
				metadata = string(raw)
			}
		}

		_ = writer.Write([]string{
			log.CreatedAt.Format(time.RFC3339),
			email,
			string(log.Action),
			string(log.ResourceType),
			resourceID,
			log.IPAddress,
			metadata,
		})
	}
}
