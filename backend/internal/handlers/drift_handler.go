package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	ghclient "github.com/yourorg/gatekeeper/internal/integrations/github"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
	"github.com/yourorg/gatekeeper/internal/services"
	"github.com/yourorg/gatekeeper/pkg/response"
)

type DriftHandler struct {
	driftService *services.DriftDetectionService
	driftRepo    repositories.DriftEventRepository
	auditLogRepo repositories.AuditLogRepository
	githubClient *ghclient.Client
	githubOrg    string
}

func NewDriftHandler(
	driftService *services.DriftDetectionService,
	driftRepo repositories.DriftEventRepository,
	auditLogRepo repositories.AuditLogRepository,
	githubClient *ghclient.Client,
	githubOrg string,
) *DriftHandler {
	return &DriftHandler{
		driftService: driftService,
		driftRepo:    driftRepo,
		auditLogRepo: auditLogRepo,
		githubClient: githubClient,
		githubOrg:    githubOrg,
	}
}

func (h *DriftHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.driftService.GetSummary(r.Context())
	if err != nil {
		response.InternalServerError(w, "Failed to get drift summary")
		return
	}
	response.JSON(w, http.StatusOK, summary)
}

func (h *DriftHandler) GetEvents(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	perPage, _ := strconv.Atoi(q.Get("per_page"))
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	filter := &models.DriftEventFilter{
		Status:    q.Get("status"),
		Provider:  q.Get("provider"),
		DriftType: q.Get("drift_type"),
	}
	if sd := q.Get("start_date"); sd != "" {
		if t, err := time.Parse("2006-01-02", sd); err == nil {
			filter.StartDate = &t
		}
	}
	if ed := q.Get("end_date"); ed != "" {
		if t, err := time.Parse("2006-01-02", ed); err == nil {
			end := t.Add(24*time.Hour - time.Second)
			filter.EndDate = &end
		}
	}

	offset := (page - 1) * perPage
	events, total, err := h.driftRepo.List(r.Context(), filter, perPage, offset)
	if err != nil {
		response.InternalServerError(w, "Failed to list drift events")
		return
	}

	totalPages := int(total) / perPage
	if int(total)%perPage > 0 {
		totalPages++
	}

	response.SuccessWithMeta(w, events, &response.Meta{
		Page:       page,
		PerPage:    perPage,
		Total:      int(total),
		TotalPages: totalPages,
	})
}

func (h *DriftHandler) Remediate(w http.ResponseWriter, r *http.Request) {
	eventID := r.PathValue("id")
	userID := ""
	if uid := r.Context().Value("user_id"); uid != nil {
		if s, ok := uid.(string); ok {
			userID = s
		}
	}

	var req struct {
		Action string `json:"action"`
		Notes  string `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	event, err := h.driftRepo.GetByID(r.Context(), eventID)
	if err != nil {
		response.NotFound(w, "Drift event not found")
		return
	}
	if event.RemediationStatus != models.DriftStatusPending {
		response.BadRequest(w, "Drift event already remediated")
		return
	}

	now := time.Now()
	ctx := r.Context()

	switch req.Action {
	case "remove_from_github":
		if err := h.githubClient.RemoveTeamMember(ctx, h.githubOrg, event.ExternalResource, event.ExternalUser); err != nil {
			response.InternalServerError(w, "Failed to remove user from GitHub team")
			return
		}
		event.RemediationStatus = models.DriftStatusRemoved
	case "add_to_google_group":
		event.RemediationStatus = models.DriftStatusApproved
	case "ignore":
		if req.Notes == "" {
			response.BadRequest(w, "Notes required when ignoring drift")
			return
		}
		event.RemediationStatus = models.DriftStatusIgnored
	default:
		response.BadRequest(w, "Invalid action: must be remove_from_github, add_to_google_group, or ignore")
		return
	}

	event.RemediationAction = req.Action
	event.RemediatedAt = &now
	event.RemediatedBy = &userID
	event.Notes = req.Notes

	if err := h.driftRepo.Update(ctx, event); err != nil {
		response.InternalServerError(w, "Failed to update drift event")
		return
	}

	auditLog := models.NewAuditLog(&userID, models.AuditActionDriftRemediated, models.ResourceTypeDriftEvent, &eventID).
		WithMetadata(map[string]any{
			"action":        req.Action,
			"external_user": event.ExternalUser,
			"github_team":   event.ExternalResource,
			"notes":         req.Notes,
		})
	recordAudit(ctx, h.auditLogRepo, auditLog)

	response.JSON(w, http.StatusOK, event)
}

func (h *DriftHandler) TriggerScan(w http.ResponseWriter, r *http.Request) {
	result := h.driftService.RunScan(r.Context())
	response.JSON(w, http.StatusOK, result)
}
