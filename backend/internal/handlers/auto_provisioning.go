package handlers

import (
	"net/http"
	"strconv"

	"github.com/yourorg/gatekeeper/internal/middleware"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/services"
	"github.com/yourorg/gatekeeper/internal/validation"
	"github.com/yourorg/gatekeeper/pkg/response"
)

type AutoProvisioningHandler struct {
	autoProvisioningService services.AutoProvisioningService
}

func NewAutoProvisioningHandler(autoProvisioningService services.AutoProvisioningService) *AutoProvisioningHandler {
	return &AutoProvisioningHandler{
		autoProvisioningService: autoProvisioningService,
	}
}

// Mapping Management Endpoints

func (h *AutoProvisioningHandler) CreateMapping(w http.ResponseWriter, r *http.Request) {
	var req models.CreateMappingRequest
	if err := validation.DecodeAndValidate(r, &req); err != nil {
		response.BadRequest(w, err.Error())
		return
	}

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user ID required")
		return
	}

	mapping, err := h.autoProvisioningService.CreateMapping(r.Context(), &req, userID)
	if err != nil {
		response.HandleServiceError(w, err)
		return
	}

	response.Created(w, mapping)
}

func (h *AutoProvisioningHandler) GetMapping(w http.ResponseWriter, r *http.Request) {
	mappingID := r.PathValue("id")
	if mappingID == "" {
		response.BadRequest(w, "mapping ID is required")
		return
	}

	mapping, err := h.autoProvisioningService.GetMapping(r.Context(), mappingID)
	if err != nil {
		response.HandleServiceError(w, err)
		return
	}

	response.Success(w, mapping)
}

func (h *AutoProvisioningHandler) UpdateMapping(w http.ResponseWriter, r *http.Request) {
	mappingID := r.PathValue("id")
	if mappingID == "" {
		response.BadRequest(w, "mapping ID is required")
		return
	}

	var req models.UpdateMappingRequest
	if err := validation.DecodeAndValidate(r, &req); err != nil {
		response.BadRequest(w, err.Error())
		return
	}

	mapping, err := h.autoProvisioningService.UpdateMapping(r.Context(), mappingID, &req)
	if err != nil {
		response.HandleServiceError(w, err)
		return
	}

	response.Success(w, mapping)
}

func (h *AutoProvisioningHandler) DeleteMapping(w http.ResponseWriter, r *http.Request) {
	mappingID := r.PathValue("id")
	if mappingID == "" {
		response.BadRequest(w, "mapping ID is required")
		return
	}

	err := h.autoProvisioningService.DeleteMapping(r.Context(), mappingID)
	if err != nil {
		response.HandleServiceError(w, err)
		return
	}

	response.Success(w, map[string]string{"message": "Mapping deleted successfully"})
}

func (h *AutoProvisioningHandler) ListMappings(w http.ResponseWriter, r *http.Request) {
	filter := &models.MappingFilter{}

	// Parse query parameters
	if applicationID := r.URL.Query().Get("application_id"); applicationID != "" {
		filter.ApplicationID = &applicationID
	}
	if workspaceGroupID := r.URL.Query().Get("workspace_group_id"); workspaceGroupID != "" {
		filter.WorkspaceGroupID = &workspaceGroupID
	}
	if isActiveStr := r.URL.Query().Get("is_active"); isActiveStr != "" {
		if isActive, err := strconv.ParseBool(isActiveStr); err == nil {
			filter.IsActive = &isActive
		}
	}
	if autoCreateRoleStr := r.URL.Query().Get("auto_create_role"); autoCreateRoleStr != "" {
		if autoCreateRole, err := strconv.ParseBool(autoCreateRoleStr); err == nil {
			filter.AutoCreateRole = &autoCreateRole
		}
	}

	// Parse pagination
	pagination := parsePagination(r)

	mappings, total, err := h.autoProvisioningService.ListMappings(r.Context(), filter, pagination)
	if err != nil {
		response.HandleServiceError(w, err)
		return
	}

	response.Success(w, map[string]interface{}{
		"mappings": mappings,
		"total":    total,
		"page":     pagination.Offset/pagination.Limit + 1,
		"per_page": pagination.Limit,
	})
}

// Provisioning Job Endpoints

func (h *AutoProvisioningHandler) TriggerProvisioning(w http.ResponseWriter, r *http.Request) {
	var req models.ProvisioningJobRequest
	if err := validation.DecodeAndValidate(r, &req); err != nil {
		response.BadRequest(w, err.Error())
		return
	}

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user ID required")
		return
	}

	job, err := h.autoProvisioningService.TriggerProvisioning(r.Context(), &req, userID)
	if err != nil {
		response.HandleServiceError(w, err)
		return
	}

	response.Created(w, job)
}

func (h *AutoProvisioningHandler) TriggerGroupProvisioning(w http.ResponseWriter, r *http.Request) {
	groupID := r.PathValue("id")
	if groupID == "" {
		response.BadRequest(w, "group ID is required")
		return
	}

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user ID required")
		return
	}

	job, err := h.autoProvisioningService.TriggerGroupProvisioning(r.Context(), groupID, userID)
	if err != nil {
		response.HandleServiceError(w, err)
		return
	}

	response.Created(w, job)
}

func (h *AutoProvisioningHandler) TriggerApplicationProvisioning(w http.ResponseWriter, r *http.Request) {
	applicationID := r.PathValue("id")
	if applicationID == "" {
		response.BadRequest(w, "application ID is required")
		return
	}

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user ID required")
		return
	}

	job, err := h.autoProvisioningService.TriggerApplicationProvisioning(r.Context(), applicationID, userID)
	if err != nil {
		response.HandleServiceError(w, err)
		return
	}

	response.Created(w, job)
}

func (h *AutoProvisioningHandler) GetJob(w http.ResponseWriter, r *http.Request) {
	jobID := r.PathValue("id")
	if jobID == "" {
		response.BadRequest(w, "job ID is required")
		return
	}

	job, err := h.autoProvisioningService.GetJob(r.Context(), jobID)
	if err != nil {
		response.HandleServiceError(w, err)
		return
	}

	response.Success(w, job)
}

func (h *AutoProvisioningHandler) ListJobs(w http.ResponseWriter, r *http.Request) {
	filter := &models.ProvisioningJobFilter{}

	// Parse query parameters
	if jobType := r.URL.Query().Get("job_type"); jobType != "" {
		filter.JobType = &jobType
	}
	if status := r.URL.Query().Get("status"); status != "" {
		filter.Status = &status
	}
	if triggerType := r.URL.Query().Get("trigger_type"); triggerType != "" {
		filter.TriggerType = &triggerType
	}
	if executedBy := r.URL.Query().Get("executed_by"); executedBy != "" {
		filter.ExecutedBy = &executedBy
	}

	// Parse pagination
	pagination := parsePagination(r)

	jobs, total, err := h.autoProvisioningService.ListJobs(r.Context(), filter, pagination)
	if err != nil {
		response.HandleServiceError(w, err)
		return
	}

	response.Success(w, map[string]interface{}{
		"jobs":     jobs,
		"total":    total,
		"page":     pagination.Offset/pagination.Limit + 1,
		"per_page": pagination.Limit,
	})
}

func (h *AutoProvisioningHandler) GetJobEvents(w http.ResponseWriter, r *http.Request) {
	jobID := r.PathValue("id")
	if jobID == "" {
		response.BadRequest(w, "job ID is required")
		return
	}

	events, err := h.autoProvisioningService.GetJobEvents(r.Context(), jobID)
	if err != nil {
		response.HandleServiceError(w, err)
		return
	}

	response.Success(w, map[string]interface{}{
		"events": events,
	})
}

// Event Endpoints

func (h *AutoProvisioningHandler) ListEvents(w http.ResponseWriter, r *http.Request) {
	filter := &models.ProvisioningEventFilter{}

	// Parse query parameters
	if jobID := r.URL.Query().Get("job_id"); jobID != "" {
		filter.JobID = &jobID
	}
	if mappingID := r.URL.Query().Get("mapping_id"); mappingID != "" {
		filter.MappingID = &mappingID
	}
	if eventType := r.URL.Query().Get("event_type"); eventType != "" {
		filter.EventType = &eventType
	}
	if applicationID := r.URL.Query().Get("application_id"); applicationID != "" {
		filter.ApplicationID = &applicationID
	}
	if workspaceGroupID := r.URL.Query().Get("workspace_group_id"); workspaceGroupID != "" {
		filter.WorkspaceGroupID = &workspaceGroupID
	}
	if userID := r.URL.Query().Get("user_id"); userID != "" {
		filter.UserID = &userID
	}
	if successStr := r.URL.Query().Get("success"); successStr != "" {
		if success, err := strconv.ParseBool(successStr); err == nil {
			filter.Success = &success
		}
	}

	// Parse pagination
	pagination := parsePagination(r)

	events, total, err := h.autoProvisioningService.GetEvents(r.Context(), filter, pagination)
	if err != nil {
		response.HandleServiceError(w, err)
		return
	}

	response.Success(w, map[string]interface{}{
		"events":   events,
		"total":    total,
		"page":     pagination.Offset/pagination.Limit + 1,
		"per_page": pagination.Limit,
	})
}

// Analytics Endpoints

func (h *AutoProvisioningHandler) GetMappingStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.autoProvisioningService.GetMappingStats(r.Context())
	if err != nil {
		response.HandleServiceError(w, err)
		return
	}

	response.Success(w, stats)
}

func (h *AutoProvisioningHandler) GetJobStats(w http.ResponseWriter, r *http.Request) {
	days := 30 // default
	if daysStr := r.URL.Query().Get("days"); daysStr != "" {
		if parsedDays, err := strconv.Atoi(daysStr); err == nil && parsedDays > 0 {
			days = parsedDays
		}
	}

	stats, err := h.autoProvisioningService.GetJobStats(r.Context(), days)
	if err != nil {
		response.HandleServiceError(w, err)
		return
	}

	response.Success(w, stats)
}

// Helper functions are now in utils.go
