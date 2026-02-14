package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/yourorg/gatekeeper/internal/middleware"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
	"github.com/yourorg/gatekeeper/internal/services"
	"github.com/yourorg/gatekeeper/pkg/response"
)

// WorkspaceConflictHandler handles workspace conflict-related HTTP requests.
type WorkspaceConflictHandler struct {
	conflictRepo         repositories.WorkspaceConflictRepository
	ruleRepo             repositories.WorkspaceConflictRuleRepository
	notificationRepo     repositories.WorkspaceConflictNotificationRepository
	resolutionService    *services.WorkspaceConflictResolutionService
}

// NewWorkspaceConflictHandler creates a new WorkspaceConflictHandler.
func NewWorkspaceConflictHandler(
	conflictRepo repositories.WorkspaceConflictRepository,
	ruleRepo repositories.WorkspaceConflictRuleRepository,
	notificationRepo repositories.WorkspaceConflictNotificationRepository,
	resolutionService *services.WorkspaceConflictResolutionService,
) *WorkspaceConflictHandler {
	return &WorkspaceConflictHandler{
		conflictRepo:      conflictRepo,
		ruleRepo:          ruleRepo,
		notificationRepo:  notificationRepo,
		resolutionService: resolutionService,
	}
}

// ListConflicts handles GET /api/v1/workspace/conflicts
func (h *WorkspaceConflictHandler) ListConflicts(w http.ResponseWriter, r *http.Request) {
	page, perPage := h.getPagination(r)

	// Parse filters
	filter := &repositories.WorkspaceConflictFilter{}
	if syncStatusID := r.URL.Query().Get("sync_status_id"); syncStatusID != "" {
		filter.SyncStatusID = syncStatusID
	}
	if resourceType := r.URL.Query().Get("resource_type"); resourceType != "" {
		filter.ResourceType = models.WorkspaceDeltaResourceType(resourceType)
	}
	if resourceID := r.URL.Query().Get("resource_id"); resourceID != "" {
		filter.ResourceID = resourceID
	}
	if conflictType := r.URL.Query().Get("conflict_type"); conflictType != "" {
		filter.ConflictType = models.WorkspaceConflictType(conflictType)
	}
	if severity := r.URL.Query().Get("severity"); severity != "" {
		filter.Severity = models.WorkspaceConflictSeverity(severity)
	}
	if resolutionStatus := r.URL.Query().Get("resolution_status"); resolutionStatus != "" {
		filter.ResolutionStatus = models.WorkspaceConflictResolutionStatus(resolutionStatus)
	}
	if autoResolutionStr := r.URL.Query().Get("auto_resolution"); autoResolutionStr != "" {
		if autoResolution, err := strconv.ParseBool(autoResolutionStr); err == nil {
			filter.AutoResolution = &autoResolution
		}
	}
	if escalationLevelStr := r.URL.Query().Get("escalation_level"); escalationLevelStr != "" {
		if escalationLevel, err := strconv.Atoi(escalationLevelStr); err == nil {
			filter.EscalationLevel = &escalationLevel
		}
	}
	if detectedAfter := r.URL.Query().Get("detected_after"); detectedAfter != "" {
		if t, err := time.Parse(time.RFC3339, detectedAfter); err == nil {
			filter.DetectedAfter = &t
		}
	}

	conflicts, total, err := h.conflictRepo.List(r.Context(), filter, page, perPage)
	if err != nil {
		response.InternalServerError(w, "failed to fetch conflicts")
		return
	}

	response.Success(w, map[string]interface{}{
		"conflicts":  conflicts,
		"pagination": h.createPagination(page, perPage, total),
	})
}

// GetConflict handles GET /api/v1/workspace/conflicts/{id}
func (h *WorkspaceConflictHandler) GetConflict(w http.ResponseWriter, r *http.Request) {
	conflictID := r.PathValue("id")
	if conflictID == "" {
		response.BadRequest(w, "conflict ID required")
		return
	}

	conflict, err := h.conflictRepo.GetByID(r.Context(), conflictID)
	if err != nil {
		response.NotFound(w, "conflict not found")
		return
	}

	response.Success(w, conflict)
}

// GetPendingConflicts handles GET /api/v1/workspace/conflicts/pending
func (h *WorkspaceConflictHandler) GetPendingConflicts(w http.ResponseWriter, r *http.Request) {
	conflicts, err := h.conflictRepo.GetPendingConflicts(r.Context())
	if err != nil {
		response.InternalServerError(w, "failed to fetch pending conflicts")
		return
	}

	response.Success(w, map[string]interface{}{
		"conflicts": conflicts,
		"count":     len(conflicts),
	})
}

// GetCriticalConflicts handles GET /api/v1/workspace/conflicts/critical
func (h *WorkspaceConflictHandler) GetCriticalConflicts(w http.ResponseWriter, r *http.Request) {
	conflicts, err := h.conflictRepo.GetCriticalConflicts(r.Context())
	if err != nil {
		response.InternalServerError(w, "failed to fetch critical conflicts")
		return
	}

	response.Success(w, map[string]interface{}{
		"conflicts": conflicts,
		"count":     len(conflicts),
	})
}

// GetEscalatedConflicts handles GET /api/v1/workspace/conflicts/escalated
func (h *WorkspaceConflictHandler) GetEscalatedConflicts(w http.ResponseWriter, r *http.Request) {
	conflicts, err := h.conflictRepo.GetEscalatedConflicts(r.Context())
	if err != nil {
		response.InternalServerError(w, "failed to fetch escalated conflicts")
		return
	}

	response.Success(w, map[string]interface{}{
		"conflicts": conflicts,
		"count":     len(conflicts),
	})
}

// DetectConflicts handles POST /api/v1/workspace/conflicts/detect
func (h *WorkspaceConflictHandler) DetectConflicts(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	// Parse detection request
	var detectRequest struct {
		SyncStatusID     string                               `json:"sync_status_id"`
		ResourceType     models.WorkspaceDeltaResourceType    `json:"resource_type"`
		CheckHierarchy   bool                                 `json:"check_hierarchy"`
		CheckDuplicates  bool                                 `json:"check_duplicates"`
		CheckConstraints bool                                 `json:"check_constraints"`
		MaxConflicts     int                                  `json:"max_conflicts"`
	}

	if err := json.NewDecoder(r.Body).Decode(&detectRequest); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	// Validate required fields
	if detectRequest.SyncStatusID == "" {
		response.BadRequest(w, "sync_status_id is required")
		return
	}

	if detectRequest.ResourceType == "" {
		response.BadRequest(w, "resource_type is required")
		return
	}

	options := &services.ConflictDetectionOptions{
		SyncStatusID:     detectRequest.SyncStatusID,
		ResourceType:     detectRequest.ResourceType,
		CheckHierarchy:   detectRequest.CheckHierarchy,
		CheckDuplicates:  detectRequest.CheckDuplicates,
		CheckConstraints: detectRequest.CheckConstraints,
		MaxConflicts:     detectRequest.MaxConflicts,
	}

	conflicts, err := h.resolutionService.DetectConflicts(r.Context(), options)
	if err != nil {
		response.InternalServerError(w, "conflict detection failed")
		return
	}

	response.Success(w, map[string]interface{}{
		"message":         "conflict detection completed",
		"conflicts_found": len(conflicts),
		"conflicts":       conflicts,
		"triggered_by":    userID,
	})
}

// ResolveConflicts handles POST /api/v1/workspace/conflicts/resolve
func (h *WorkspaceConflictHandler) ResolveConflicts(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	// Parse resolution request
	var resolveRequest struct {
		ConflictIDs      []string                                          `json:"conflict_ids"`
		Strategy         models.WorkspaceConflictResolutionStrategy        `json:"strategy"`
		AutoResolve      bool                                              `json:"auto_resolve"`
		ResolutionData   map[string]interface{}                            `json:"resolution_data"`
		NotifyOnFailure  bool                                              `json:"notify_on_failure"`
		MaxRetries       int                                               `json:"max_retries"`
	}

	if err := json.NewDecoder(r.Body).Decode(&resolveRequest); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	// Validate required fields
	if len(resolveRequest.ConflictIDs) == 0 {
		response.BadRequest(w, "conflict_ids is required")
		return
	}

	if resolveRequest.Strategy == "" {
		response.BadRequest(w, "resolution strategy is required")
		return
	}

	options := &services.ConflictResolutionOptions{
		Strategy:        resolveRequest.Strategy,
		AutoResolve:     resolveRequest.AutoResolve,
		UserID:          &userID,
		ResolutionData:  resolveRequest.ResolutionData,
		NotifyOnFailure: resolveRequest.NotifyOnFailure,
		MaxRetries:      resolveRequest.MaxRetries,
	}

	results, err := h.resolutionService.ResolveConflicts(r.Context(), resolveRequest.ConflictIDs, options)
	if err != nil {
		response.InternalServerError(w, "conflict resolution failed")
		return
	}

	// Count successful resolutions
	successCount := 0
	for _, result := range results {
		if result.Success {
			successCount++
		}
	}

	response.Success(w, map[string]interface{}{
		"message":            "conflict resolution completed",
		"total_conflicts":    len(resolveRequest.ConflictIDs),
		"successful_resolutions": successCount,
		"failed_resolutions": len(resolveRequest.ConflictIDs) - successCount,
		"results":           results,
		"resolved_by":       userID,
	})
}

// EscalateConflict handles POST /api/v1/workspace/conflicts/{id}/escalate
func (h *WorkspaceConflictHandler) EscalateConflict(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	conflictID := r.PathValue("id")
	if conflictID == "" {
		response.BadRequest(w, "conflict ID required")
		return
	}

	// Parse escalation request
	var escalateRequest struct {
		Reason string `json:"reason"`
	}

	if err := json.NewDecoder(r.Body).Decode(&escalateRequest); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if escalateRequest.Reason == "" {
		response.BadRequest(w, "escalation reason is required")
		return
	}

	err := h.resolutionService.EscalateConflict(r.Context(), conflictID, &userID, escalateRequest.Reason)
	if err != nil {
		response.InternalServerError(w, "failed to escalate conflict")
		return
	}

	response.Success(w, map[string]interface{}{
		"message":     "conflict escalated successfully",
		"conflict_id": conflictID,
		"reason":      escalateRequest.Reason,
		"escalated_by": userID,
	})
}

// ProcessAutomaticResolution handles POST /api/v1/workspace/conflicts/auto-resolve
func (h *WorkspaceConflictHandler) ProcessAutomaticResolution(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	result, err := h.resolutionService.ProcessAutomaticConflictResolution(r.Context())
	if err != nil {
		response.InternalServerError(w, "automatic conflict resolution failed")
		return
	}

	response.Success(w, map[string]interface{}{
		"message":             "automatic conflict resolution completed",
		"total_conflicts":     result.TotalConflicts,
		"resolved_conflicts":  result.ResolvedConflicts,
		"failed_conflicts":    result.FailedConflicts,
		"duration_seconds":    result.Duration.Seconds(),
		"triggered_by":        userID,
	})
}

// RetryFailedConflicts handles POST /api/v1/workspace/conflicts/retry
func (h *WorkspaceConflictHandler) RetryFailedConflicts(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	result, err := h.resolutionService.RetryFailedConflicts(r.Context())
	if err != nil {
		response.InternalServerError(w, "failed conflict retry failed")
		return
	}

	response.Success(w, map[string]interface{}{
		"message":             "conflict retry completed",
		"total_conflicts":     result.TotalConflicts,
		"resolved_conflicts":  result.ResolvedConflicts,
		"failed_conflicts":    result.FailedConflicts,
		"duration_seconds":    result.Duration.Seconds(),
		"triggered_by":        userID,
	})
}

// GetConflictAnalytics handles GET /api/v1/workspace/conflicts/analytics
func (h *WorkspaceConflictHandler) GetConflictAnalytics(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	resourceTypeStr := r.URL.Query().Get("resource_type")
	var resourceType models.WorkspaceDeltaResourceType
	if resourceTypeStr != "" {
		resourceType = models.WorkspaceDeltaResourceType(resourceTypeStr)
	}

	sinceStr := r.URL.Query().Get("since")
	var since time.Time
	if sinceStr != "" {
		var err error
		since, err = time.Parse(time.RFC3339, sinceStr)
		if err != nil {
			response.BadRequest(w, "invalid 'since' parameter format (use RFC3339)")
			return
		}
	} else {
		// Default to last 7 days
		since = time.Now().AddDate(0, 0, -7)
	}

	analytics, err := h.resolutionService.GetConflictAnalytics(r.Context(), resourceType, since)
	if err != nil {
		response.InternalServerError(w, "failed to fetch conflict analytics")
		return
	}

	response.Success(w, analytics)
}

// Conflict Rule Management

// ListConflictRules handles GET /api/v1/workspace/conflicts/rules
func (h *WorkspaceConflictHandler) ListConflictRules(w http.ResponseWriter, r *http.Request) {
	page, perPage := h.getPagination(r)

	// Parse filters
	filter := &repositories.WorkspaceConflictRuleFilter{}
	if resourceType := r.URL.Query().Get("resource_type"); resourceType != "" {
		filter.ResourceType = models.WorkspaceDeltaResourceType(resourceType)
	}
	if conflictType := r.URL.Query().Get("conflict_type"); conflictType != "" {
		filter.ConflictType = models.WorkspaceConflictType(conflictType)
	}
	if strategy := r.URL.Query().Get("strategy"); strategy != "" {
		filter.Strategy = models.WorkspaceConflictResolutionStrategy(strategy)
	}
	if isActiveStr := r.URL.Query().Get("is_active"); isActiveStr != "" {
		if isActive, err := strconv.ParseBool(isActiveStr); err == nil {
			filter.IsActive = &isActive
		}
	}

	rules, total, err := h.ruleRepo.List(r.Context(), filter, page, perPage)
	if err != nil {
		response.InternalServerError(w, "failed to fetch conflict rules")
		return
	}

	response.Success(w, map[string]interface{}{
		"rules":      rules,
		"pagination": h.createPagination(page, perPage, total),
	})
}

// GetConflictRule handles GET /api/v1/workspace/conflicts/rules/{id}
func (h *WorkspaceConflictHandler) GetConflictRule(w http.ResponseWriter, r *http.Request) {
	ruleID := r.PathValue("id")
	if ruleID == "" {
		response.BadRequest(w, "rule ID required")
		return
	}

	rule, err := h.ruleRepo.GetByID(r.Context(), ruleID)
	if err != nil {
		response.NotFound(w, "rule not found")
		return
	}

	response.Success(w, rule)
}

// CreateConflictRule handles POST /api/v1/workspace/conflicts/rules
func (h *WorkspaceConflictHandler) CreateConflictRule(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	// Parse rule creation request
	var ruleRequest struct {
		Name        string                                          `json:"name"`
		Description string                                          `json:"description"`
		ResourceType models.WorkspaceDeltaResourceType             `json:"resource_type"`
		ConflictType models.WorkspaceConflictType                  `json:"conflict_type"`
		Strategy    models.WorkspaceConflictResolutionStrategy     `json:"strategy"`
		Priority    int                                             `json:"priority"`
		MaxSeverity models.WorkspaceConflictSeverity               `json:"max_severity"`
		RuleConfig  map[string]interface{}                          `json:"rule_config"`
	}

	if err := json.NewDecoder(r.Body).Decode(&ruleRequest); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	// Validate required fields
	if ruleRequest.Name == "" {
		response.BadRequest(w, "name is required")
		return
	}
	if ruleRequest.ConflictType == "" {
		response.BadRequest(w, "conflict_type is required")
		return
	}
	if ruleRequest.Strategy == "" {
		response.BadRequest(w, "strategy is required")
		return
	}

	// Convert rule config to JSON
	var ruleConfigJSON string
	if ruleRequest.RuleConfig != nil {
		configData, err := json.Marshal(ruleRequest.RuleConfig)
		if err != nil {
			response.BadRequest(w, "invalid rule_config format")
			return
		}
		ruleConfigJSON = string(configData)
	}

	rule := &models.WorkspaceConflictRule{
		Name:         ruleRequest.Name,
		Description:  ruleRequest.Description,
		ResourceType: ruleRequest.ResourceType,
		ConflictType: ruleRequest.ConflictType,
		Strategy:     ruleRequest.Strategy,
		Priority:     ruleRequest.Priority,
		MaxSeverity:  ruleRequest.MaxSeverity,
		RuleConfig:   ruleConfigJSON,
		CreatedBy:    userID,
		IsActive:     true,
	}

	if err := h.ruleRepo.Create(r.Context(), rule); err != nil {
		response.InternalServerError(w, "failed to create conflict rule")
		return
	}

	response.Success(w, map[string]interface{}{
		"message": "conflict rule created successfully",
		"rule":    rule,
	})
}

// UpdateConflictRule handles PUT /api/v1/workspace/conflicts/rules/{id}
func (h *WorkspaceConflictHandler) UpdateConflictRule(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	ruleID := r.PathValue("id")
	if ruleID == "" {
		response.BadRequest(w, "rule ID required")
		return
	}

	// Get existing rule
	rule, err := h.ruleRepo.GetByID(r.Context(), ruleID)
	if err != nil {
		response.NotFound(w, "rule not found")
		return
	}

	// Parse update request
	var updateRequest struct {
		Name        *string                                         `json:"name"`
		Description *string                                         `json:"description"`
		Priority    *int                                            `json:"priority"`
		MaxSeverity *models.WorkspaceConflictSeverity               `json:"max_severity"`
		IsActive    *bool                                           `json:"is_active"`
		RuleConfig  map[string]interface{}                          `json:"rule_config"`
	}

	if err := json.NewDecoder(r.Body).Decode(&updateRequest); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	// Update fields if provided
	if updateRequest.Name != nil {
		rule.Name = *updateRequest.Name
	}
	if updateRequest.Description != nil {
		rule.Description = *updateRequest.Description
	}
	if updateRequest.Priority != nil {
		rule.Priority = *updateRequest.Priority
	}
	if updateRequest.MaxSeverity != nil {
		rule.MaxSeverity = *updateRequest.MaxSeverity
	}
	if updateRequest.IsActive != nil {
		rule.IsActive = *updateRequest.IsActive
	}
	if updateRequest.RuleConfig != nil {
		configData, err := json.Marshal(updateRequest.RuleConfig)
		if err != nil {
			response.BadRequest(w, "invalid rule_config format")
			return
		}
		rule.RuleConfig = string(configData)
	}

	if err := h.ruleRepo.Update(r.Context(), rule); err != nil {
		response.InternalServerError(w, "failed to update conflict rule")
		return
	}

	response.Success(w, map[string]interface{}{
		"message":    "conflict rule updated successfully",
		"rule":       rule,
		"updated_by": userID,
	})
}

// DeleteConflictRule handles DELETE /api/v1/workspace/conflicts/rules/{id}
func (h *WorkspaceConflictHandler) DeleteConflictRule(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	ruleID := r.PathValue("id")
	if ruleID == "" {
		response.BadRequest(w, "rule ID required")
		return
	}

	if err := h.ruleRepo.Delete(r.Context(), ruleID); err != nil {
		response.InternalServerError(w, "failed to delete conflict rule")
		return
	}

	response.Success(w, map[string]interface{}{
		"message":    "conflict rule deleted successfully",
		"rule_id":    ruleID,
		"deleted_by": userID,
	})
}

// Notification Management

// ListConflictNotifications handles GET /api/v1/workspace/conflicts/notifications
func (h *WorkspaceConflictHandler) ListConflictNotifications(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	page, perPage := h.getPagination(r)

	// Parse filters
	filter := &repositories.WorkspaceConflictNotificationFilter{
		RecipientID: userID, // Only show notifications for current user
	}

	if conflictID := r.URL.Query().Get("conflict_id"); conflictID != "" {
		filter.ConflictID = conflictID
	}
	if notificationType := r.URL.Query().Get("notification_type"); notificationType != "" {
		filter.NotificationType = models.WorkspaceConflictNotificationType(notificationType)
	}
	if status := r.URL.Query().Get("status"); status != "" {
		filter.Status = models.WorkspaceConflictNotificationStatus(status)
	}
	if unreadStr := r.URL.Query().Get("unread"); unreadStr != "" {
		if unread, err := strconv.ParseBool(unreadStr); err == nil {
			filter.Unread = &unread
		}
	}

	notifications, total, err := h.notificationRepo.List(r.Context(), filter, page, perPage)
	if err != nil {
		response.InternalServerError(w, "failed to fetch notifications")
		return
	}

	response.Success(w, map[string]interface{}{
		"notifications": notifications,
		"pagination":    h.createPagination(page, perPage, total),
	})
}

// MarkNotificationAsRead handles PUT /api/v1/workspace/conflicts/notifications/{id}/read
func (h *WorkspaceConflictHandler) MarkNotificationAsRead(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	notificationID := r.PathValue("id")
	if notificationID == "" {
		response.BadRequest(w, "notification ID required")
		return
	}

	notification, err := h.notificationRepo.GetByID(r.Context(), notificationID)
	if err != nil {
		response.NotFound(w, "notification not found")
		return
	}

	// Verify user owns this notification
	if notification.RecipientID != userID {
		response.Forbidden(w, "access denied")
		return
	}

	notification.MarkRead()
	if err := h.notificationRepo.Update(r.Context(), notification); err != nil {
		response.InternalServerError(w, "failed to mark notification as read")
		return
	}

	response.Success(w, map[string]interface{}{
		"message":         "notification marked as read",
		"notification_id": notificationID,
	})
}

// Helper functions

// getPagination extracts page and per_page from request query parameters.
func (h *WorkspaceConflictHandler) getPagination(r *http.Request) (int, int) {
	page := 1
	perPage := 20

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if perPageStr := r.URL.Query().Get("per_page"); perPageStr != "" {
		if pp, err := strconv.Atoi(perPageStr); err == nil && pp > 0 && pp <= 100 {
			perPage = pp
		}
	}

	return page, perPage
}

// createPagination creates pagination metadata.
func (h *WorkspaceConflictHandler) createPagination(page, perPage int, total int64) map[string]interface{} {
	totalPages := (int(total) + perPage - 1) / perPage

	return map[string]interface{}{
		"current_page": page,
		"per_page":     perPage,
		"total_count":  total,
		"total_pages":  totalPages,
		"has_next":     page < totalPages,
		"has_prev":     page > 1,
	}
}