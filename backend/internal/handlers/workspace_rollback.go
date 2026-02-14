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

// WorkspaceRollbackHandler handles workspace rollback-related HTTP requests.
type WorkspaceRollbackHandler struct {
	rollbackService *services.WorkspaceRollbackService
	auditLogRepo    repositories.AuditLogRepository
}

// NewWorkspaceRollbackHandler creates a new WorkspaceRollbackHandler.
func NewWorkspaceRollbackHandler(
	rollbackService *services.WorkspaceRollbackService,
	auditLogRepo repositories.AuditLogRepository,
) *WorkspaceRollbackHandler {
	return &WorkspaceRollbackHandler{
		rollbackService: rollbackService,
		auditLogRepo:    auditLogRepo,
	}
}

// CreateSnapshot handles POST /api/v1/workspace/rollback/snapshots
func (h *WorkspaceRollbackHandler) CreateSnapshot(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	// Parse create snapshot request
	var req struct {
		SyncStatusID        string                                  `json:"sync_status_id"`
		SnapshotType        models.WorkspaceSnapshotType            `json:"snapshot_type"`
		ResourceType        models.WorkspaceDeltaResourceType       `json:"resource_type"`
		TriggerType         models.WorkspaceSnapshotTriggerType     `json:"trigger_type"`
		IsRollbackTarget    bool                                    `json:"is_rollback_target"`
		RollbackRequirement models.WorkspaceRollbackRequirement     `json:"rollback_requirement"`
		StateDescription    string                                  `json:"state_description"`
		ExpirationHours     *int                                    `json:"expiration_hours"`
		DeltaToken          string                                  `json:"delta_token"`
		PreviousSnapshotID  *string                                 `json:"previous_snapshot_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	// Validate required fields
	if req.SyncStatusID == "" || req.SnapshotType == "" || req.ResourceType == "" {
		response.BadRequest(w, "sync_status_id, snapshot_type, and resource_type are required")
		return
	}

	// Prepare options
	options := &services.SnapshotOptions{
		SnapshotType:        req.SnapshotType,
		ResourceType:        req.ResourceType,
		TriggerType:         req.TriggerType,
		IsRollbackTarget:    req.IsRollbackTarget,
		RollbackRequirement: req.RollbackRequirement,
		StateDescription:    req.StateDescription,
		DeltaToken:          req.DeltaToken,
		PreviousSnapshotID:  req.PreviousSnapshotID,
	}

	if req.ExpirationHours != nil {
		options.ExpirationDuration = time.Duration(*req.ExpirationHours) * time.Hour
	}

	// Create snapshot
	snapshot, err := h.rollbackService.CreateSnapshot(r.Context(), req.SyncStatusID, options)
	if err != nil {
		response.InternalServerError(w, "failed to create snapshot")
		return
	}

	// Log the operation
	auditLog := models.NewAuditLog(&userID, models.AuditAction("workspace.snapshot_created"), models.ResourceType("workspace_snapshot"), &snapshot.ID)
	auditLog.WithMetadata(map[string]interface{}{
		"resource_type":   req.ResourceType,
		"snapshot_type":   req.SnapshotType,
		"trigger_type":    req.TriggerType,
		"is_manual":       true,
	}).WithRequest(r.RemoteAddr, r.UserAgent())
	if err := h.auditLogRepo.Create(r.Context(), auditLog); err != nil {
		// Log error but don't fail the request
		// Log error and continue - audit logging failure shouldn't stop the operation
	}

	response.Success(w, map[string]interface{}{
		"snapshot": snapshot,
		"message":  "Snapshot created successfully",
	})
}

// ListSnapshots handles GET /api/v1/workspace/rollback/snapshots
func (h *WorkspaceRollbackHandler) ListSnapshots(w http.ResponseWriter, r *http.Request) {
	page, perPage := h.getPagination(r)

	// Parse filters
	filter := &repositories.WorkspaceRollbackSnapshotFilter{}
	if syncStatusID := r.URL.Query().Get("sync_status_id"); syncStatusID != "" {
		filter.SyncStatusID = &syncStatusID
	}
	if snapshotType := r.URL.Query().Get("snapshot_type"); snapshotType != "" {
		filter.SnapshotType = models.WorkspaceSnapshotType(snapshotType)
	}
	if resourceType := r.URL.Query().Get("resource_type"); resourceType != "" {
		filter.ResourceType = models.WorkspaceDeltaResourceType(resourceType)
	}
	if triggerType := r.URL.Query().Get("trigger_type"); triggerType != "" {
		filter.TriggerType = models.WorkspaceSnapshotTriggerType(triggerType)
	}
	if isRollbackTargetStr := r.URL.Query().Get("is_rollback_target"); isRollbackTargetStr != "" {
		if isRollbackTarget, err := strconv.ParseBool(isRollbackTargetStr); err == nil {
			filter.IsRollbackTarget = &isRollbackTarget
		}
	}
	if isArchivedStr := r.URL.Query().Get("is_archived"); isArchivedStr != "" {
		if isArchived, err := strconv.ParseBool(isArchivedStr); err == nil {
			filter.IsArchived = &isArchived
		}
	}

	snapshots, total, err := h.rollbackService.GetSnapshots(r.Context(), filter, page, perPage)
	if err != nil {
		response.InternalServerError(w, "failed to fetch snapshots")
		return
	}

	response.Success(w, map[string]interface{}{
		"snapshots":  snapshots,
		"pagination": h.createPagination(page, perPage, total),
	})
}

// GetSnapshot handles GET /api/v1/workspace/rollback/snapshots/{id}
func (h *WorkspaceRollbackHandler) GetSnapshot(w http.ResponseWriter, r *http.Request) {
	snapshotID := r.PathValue("id")
	if snapshotID == "" {
		response.BadRequest(w, "snapshot ID required")
		return
	}

	// Get snapshot (through service to ensure we use the service layer)
	filter := &repositories.WorkspaceRollbackSnapshotFilter{}
	snapshots, _, err := h.rollbackService.GetSnapshots(r.Context(), filter, 1, 1)
	if err != nil || len(snapshots) == 0 {
		response.NotFound(w, "snapshot not found")
		return
	}

	var snapshot *models.WorkspaceRollbackSnapshot
	for _, s := range snapshots {
		if s.ID == snapshotID {
			snapshot = s
			break
		}
	}

	if snapshot == nil {
		response.NotFound(w, "snapshot not found")
		return
	}

	response.Success(w, snapshot)
}

// InitiateRollback handles POST /api/v1/workspace/rollback/operations
func (h *WorkspaceRollbackHandler) InitiateRollback(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	// Parse rollback request
	var req struct {
		SnapshotID         string                                          `json:"snapshot_id"`
		OperationType      models.WorkspaceRollbackOperationType           `json:"operation_type"`
		RollbackStrategy   models.WorkspaceRollbackStrategy                `json:"rollback_strategy"`
		ConflictResolution models.WorkspaceConflictResolutionStrategy      `json:"conflict_resolution"`
		ResourcesAffected  []string                                        `json:"resources_affected"`
		DryRun            bool                                             `json:"dry_run"`
		ForceRollback     bool                                             `json:"force_rollback"`
		RequiresApproval  bool                                             `json:"requires_approval"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	// Validate required fields
	if req.SnapshotID == "" {
		response.BadRequest(w, "snapshot_id is required")
		return
	}

	// Set defaults
	if req.OperationType == "" {
		req.OperationType = models.RollbackTypeComplete
	}
	if req.RollbackStrategy == "" {
		req.RollbackStrategy = models.RollbackStrategyReplace
	}
	if req.ConflictResolution == "" {
		req.ConflictResolution = models.ResolutionStrategyLastWriteWins
	}

	// Prepare options
	options := &services.RollbackOptions{
		OperationType:      req.OperationType,
		RollbackStrategy:   req.RollbackStrategy,
		ConflictResolution: req.ConflictResolution,
		ResourcesAffected:  req.ResourcesAffected,
		DryRun:            req.DryRun,
		ForceRollback:     req.ForceRollback,
		RequiresApproval:  req.RequiresApproval,
	}

	// Initiate rollback
	operation, err := h.rollbackService.InitiateRollback(r.Context(), req.SnapshotID, userID, options)
	if err != nil {
		response.BadRequest(w, err.Error())
		return
	}

	// Log the operation
	auditLog := models.NewAuditLog(&userID, models.AuditAction("workspace.rollback_initiated"), models.ResourceType("workspace_snapshot"), &req.SnapshotID)
	auditLog.WithMetadata(map[string]interface{}{
		"operation_id":       operation.ID,
		"operation_type":     req.OperationType,
		"rollback_strategy":  req.RollbackStrategy,
		"dry_run":           req.DryRun,
		"force_rollback":    req.ForceRollback,
		"requires_approval": req.RequiresApproval,
	}).WithRequest(r.RemoteAddr, r.UserAgent())
	if err := h.auditLogRepo.Create(r.Context(), auditLog); err != nil {
		// Log error and continue - audit logging failure shouldn't stop the operation
	}

	response.Success(w, map[string]interface{}{
		"operation": operation,
		"message":   "Rollback operation initiated",
	})
}

// ListRollbackOperations handles GET /api/v1/workspace/rollback/operations
func (h *WorkspaceRollbackHandler) ListRollbackOperations(w http.ResponseWriter, r *http.Request) {
	page, perPage := h.getPagination(r)

	// Parse filters
	filter := &repositories.WorkspaceRollbackOperationFilter{}
	if initiatedBy := r.URL.Query().Get("initiated_by"); initiatedBy != "" {
		filter.InitiatedBy = &initiatedBy
	}
	if approvedBy := r.URL.Query().Get("approved_by"); approvedBy != "" {
		filter.ApprovedBy = &approvedBy
	}
	if operationStatus := r.URL.Query().Get("operation_status"); operationStatus != "" {
		filter.OperationStatus = models.WorkspaceRollbackOperationStatus(operationStatus)
	}
	if operationType := r.URL.Query().Get("operation_type"); operationType != "" {
		filter.OperationType = models.WorkspaceRollbackOperationType(operationType)
	}
	if targetSnapshotID := r.URL.Query().Get("target_snapshot_id"); targetSnapshotID != "" {
		filter.TargetSnapshotID = &targetSnapshotID
	}
	if isCompletedStr := r.URL.Query().Get("is_completed"); isCompletedStr != "" {
		if isCompleted, err := strconv.ParseBool(isCompletedStr); err == nil {
			filter.IsCompleted = &isCompleted
		}
	}

	operations, total, err := h.rollbackService.GetRollbackOperations(r.Context(), filter, page, perPage)
	if err != nil {
		response.InternalServerError(w, "failed to fetch rollback operations")
		return
	}

	response.Success(w, map[string]interface{}{
		"operations": operations,
		"pagination": h.createPagination(page, perPage, total),
	})
}

// GetRollbackOperation handles GET /api/v1/workspace/rollback/operations/{id}
func (h *WorkspaceRollbackHandler) GetRollbackOperation(w http.ResponseWriter, r *http.Request) {
	operationID := r.PathValue("id")
	if operationID == "" {
		response.BadRequest(w, "operation ID required")
		return
	}

	// Get operation (through service to find by ID)
	filter := &repositories.WorkspaceRollbackOperationFilter{}
	operations, _, err := h.rollbackService.GetRollbackOperations(r.Context(), filter, 1, 1000)
	if err != nil {
		response.InternalServerError(w, "failed to fetch rollback operation")
		return
	}

	var operation *models.WorkspaceRollbackOperation
	for _, op := range operations {
		if op.ID == operationID {
			operation = op
			break
		}
	}

	if operation == nil {
		response.NotFound(w, "rollback operation not found")
		return
	}

	// Get audit trail for this operation
	auditTrail, err := h.rollbackService.GetRollbackAuditTrail(r.Context(), operationID)
	if err != nil {
		// Log error and continue - audit trail fetching is non-critical
	}

	response.Success(w, map[string]interface{}{
		"operation":   operation,
		"audit_trail": auditTrail,
	})
}

// ApproveRollback handles POST /api/v1/workspace/rollback/operations/{id}/approve
func (h *WorkspaceRollbackHandler) ApproveRollback(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	operationID := r.PathValue("id")
	if operationID == "" {
		response.BadRequest(w, "operation ID required")
		return
	}

	// Approve rollback
	if err := h.rollbackService.ApproveRollback(r.Context(), operationID, userID); err != nil {
		response.BadRequest(w, err.Error())
		return
	}

	// Log the approval
	auditLog := models.NewAuditLog(&userID, models.AuditAction("workspace.rollback_approved"), models.ResourceType("workspace_rollback"), &operationID)
	auditLog.WithRequest(r.RemoteAddr, r.UserAgent())
	if err := h.auditLogRepo.Create(r.Context(), auditLog); err != nil {
		// Log error and continue - audit logging failure shouldn't stop the operation
	}

	response.Success(w, map[string]interface{}{
		"message": "Rollback operation approved",
	})
}

// ExecuteRollback handles POST /api/v1/workspace/rollback/operations/{id}/execute
func (h *WorkspaceRollbackHandler) ExecuteRollback(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	operationID := r.PathValue("id")
	if operationID == "" {
		response.BadRequest(w, "operation ID required")
		return
	}

	// Execute rollback
	if err := h.rollbackService.ExecuteRollback(r.Context(), operationID); err != nil {
		response.InternalServerError(w, err.Error())
		return
	}

	// Log the execution
	auditLog := models.NewAuditLog(&userID, models.AuditAction("workspace.rollback_executed"), models.ResourceType("workspace_rollback"), &operationID)
	auditLog.WithRequest(r.RemoteAddr, r.UserAgent())
	if err := h.auditLogRepo.Create(r.Context(), auditLog); err != nil {
		// Log error and continue - audit logging failure shouldn't stop the operation
	}

	response.Success(w, map[string]interface{}{
		"message": "Rollback operation started",
	})
}

// CancelRollback handles POST /api/v1/workspace/rollback/operations/{id}/cancel
func (h *WorkspaceRollbackHandler) CancelRollback(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	operationID := r.PathValue("id")
	if operationID == "" {
		response.BadRequest(w, "operation ID required")
		return
	}

	// Parse cancel request for reason
	var req struct {
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		req.Reason = "Cancelled by user"
	}

	// Cancel rollback
	if err := h.rollbackService.CancelRollback(r.Context(), operationID, req.Reason); err != nil {
		response.BadRequest(w, err.Error())
		return
	}

	// Log the cancellation
	auditLog := models.NewAuditLog(&userID, models.AuditAction("workspace.rollback_cancelled"), models.ResourceType("workspace_rollback"), &operationID)
	auditLog.WithMetadata(map[string]interface{}{
		"reason": req.Reason,
	}).WithRequest(r.RemoteAddr, r.UserAgent())
	if err := h.auditLogRepo.Create(r.Context(), auditLog); err != nil {
		// Log error and continue - audit logging failure shouldn't stop the operation
	}

	response.Success(w, map[string]interface{}{
		"message": "Rollback operation cancelled",
	})
}

// GetActiveRollbacks handles GET /api/v1/workspace/rollback/active
func (h *WorkspaceRollbackHandler) GetActiveRollbacks(w http.ResponseWriter, r *http.Request) {
	operations, err := h.rollbackService.GetActiveRollbacks(r.Context())
	if err != nil {
		response.InternalServerError(w, "failed to fetch active rollbacks")
		return
	}

	response.Success(w, map[string]interface{}{
		"active_operations": operations,
		"count":            len(operations),
	})
}

// GetPendingApprovals handles GET /api/v1/workspace/rollback/pending-approvals
func (h *WorkspaceRollbackHandler) GetPendingApprovals(w http.ResponseWriter, r *http.Request) {
	operations, err := h.rollbackService.GetPendingApprovals(r.Context())
	if err != nil {
		response.InternalServerError(w, "failed to fetch pending approvals")
		return
	}

	response.Success(w, map[string]interface{}{
		"pending_operations": operations,
		"count":             len(operations),
	})
}

// GetRollbackStatus handles GET /api/v1/workspace/rollback/status
func (h *WorkspaceRollbackHandler) GetRollbackStatus(w http.ResponseWriter, r *http.Request) {
	// Get active operations
	activeOperations, err := h.rollbackService.GetActiveRollbacks(r.Context())
	if err != nil {
		response.InternalServerError(w, "failed to get active rollbacks")
		return
	}

	// Get pending approvals
	pendingApprovals, err := h.rollbackService.GetPendingApprovals(r.Context())
	if err != nil {
		response.InternalServerError(w, "failed to get pending approvals")
		return
	}

	// Get recent operations
	filter := &repositories.WorkspaceRollbackOperationFilter{}
	recentOperations, totalOperations, err := h.rollbackService.GetRollbackOperations(r.Context(), filter, 1, 10)
	if err != nil {
		response.InternalServerError(w, "failed to get recent operations")
		return
	}

	// Get recent snapshots
	snapshotFilter := &repositories.WorkspaceRollbackSnapshotFilter{}
	recentSnapshots, totalSnapshots, err := h.rollbackService.GetSnapshots(r.Context(), snapshotFilter, 1, 10)
	if err != nil {
		response.InternalServerError(w, "failed to get recent snapshots")
		return
	}

	response.Success(w, map[string]interface{}{
		"active_operations":   activeOperations,
		"pending_approvals":   pendingApprovals,
		"recent_operations":   recentOperations,
		"recent_snapshots":    recentSnapshots,
		"total_operations":    totalOperations,
		"total_snapshots":     totalSnapshots,
		"system_health": map[string]interface{}{
			"active_count":   len(activeOperations),
			"pending_count":  len(pendingApprovals),
			"total_ops":      totalOperations,
			"total_snaps":    totalSnapshots,
		},
	})
}

// GetRollbackMetrics handles GET /api/v1/workspace/rollback/metrics
func (h *WorkspaceRollbackHandler) GetRollbackMetrics(w http.ResponseWriter, r *http.Request) {
	// Parse time range
	var since time.Time
	if sinceStr := r.URL.Query().Get("since"); sinceStr != "" {
		if parsedTime, err := time.Parse(time.RFC3339, sinceStr); err == nil {
			since = parsedTime
		} else {
			since = time.Now().Add(-24 * time.Hour) // Default to 24 hours ago
		}
	} else {
		since = time.Now().Add(-24 * time.Hour)
	}

	// Get metrics by querying operations
	filter := &repositories.WorkspaceRollbackOperationFilter{
		CreatedAfter: &since,
	}
	operations, _, err := h.rollbackService.GetRollbackOperations(r.Context(), filter, 0, 0) // Get all
	if err != nil {
		response.InternalServerError(w, "failed to fetch rollback metrics")
		return
	}

	// Calculate metrics
	metrics := calculateRollbackMetrics(operations, since)

	response.Success(w, metrics)
}

// CleanupExpiredSnapshots handles POST /api/v1/workspace/rollback/cleanup
func (h *WorkspaceRollbackHandler) CleanupExpiredSnapshots(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	// Run cleanup
	deleted, err := h.rollbackService.CleanupExpiredSnapshots(r.Context())
	if err != nil {
		response.InternalServerError(w, "failed to cleanup expired snapshots")
		return
	}

	// Log the cleanup
	auditLog := models.NewAuditLog(&userID, models.AuditAction("workspace.snapshot_cleanup"), models.ResourceType("workspace_snapshot"), nil)
	auditLog.WithMetadata(map[string]interface{}{
		"snapshots_deleted": deleted,
	}).WithRequest(r.RemoteAddr, r.UserAgent())
	if err := h.auditLogRepo.Create(r.Context(), auditLog); err != nil {
		// Log error and continue - audit logging failure shouldn't stop the operation
	}

	response.Success(w, map[string]interface{}{
		"message":           "Cleanup completed",
		"snapshots_deleted": deleted,
	})
}

// Helper functions

// getPagination extracts page and per_page from request query parameters.
func (h *WorkspaceRollbackHandler) getPagination(r *http.Request) (int, int) {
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
func (h *WorkspaceRollbackHandler) createPagination(page, perPage int, total int64) map[string]interface{} {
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

// calculateRollbackMetrics calculates rollback operation metrics.
func calculateRollbackMetrics(operations []*models.WorkspaceRollbackOperation, since time.Time) map[string]interface{} {
	metrics := map[string]interface{}{
		"time_period": map[string]interface{}{
			"since": since,
			"until": time.Now(),
		},
		"operations": map[string]interface{}{
			"total":     len(operations),
			"completed": 0,
			"failed":    0,
			"cancelled": 0,
			"active":    0,
			"pending":   0,
		},
		"performance": map[string]interface{}{
			"avg_duration_minutes":  0.0,
			"success_rate_percent":  0.0,
			"fastest_duration_minutes": 0.0,
			"slowest_duration_minutes": 0.0,
		},
		"resource_types": map[string]int{},
		"strategies":     map[string]int{},
	}

	if len(operations) == 0 {
		return metrics
	}

	var totalDuration time.Duration
	var completedCount, failedCount, cancelledCount, activeCount, pendingCount int
	var fastestDuration, slowestDuration time.Duration
	resourceTypeCounts := make(map[string]int)
	strategyCounts := make(map[string]int)

	for _, op := range operations {
		// Count by status
		switch op.OperationStatus {
		case models.RollbackStatusCompleted:
			completedCount++
		case models.RollbackStatusFailed:
			failedCount++
		case models.RollbackStatusCancelled:
			cancelledCount++
		case models.RollbackStatusInProgress, models.RollbackStatusValidating, models.RollbackStatusPaused:
			activeCount++
		case models.RollbackStatusPending, models.RollbackStatusApproved:
			pendingCount++
		}

		// Calculate durations for completed operations
		if op.IsCompleted() && op.ActualDuration > 0 {
			totalDuration += op.ActualDuration
			if fastestDuration == 0 || op.ActualDuration < fastestDuration {
				fastestDuration = op.ActualDuration
			}
			if op.ActualDuration > slowestDuration {
				slowestDuration = op.ActualDuration
			}
		}

		// Count by resource type
		if op.TargetSnapshot.ResourceType != "" {
			resourceTypeCounts[string(op.TargetSnapshot.ResourceType)]++
		}

		// Count by strategy
		strategyCounts[string(op.RollbackStrategy)]++
	}

	// Update metrics
	operationsMetrics := metrics["operations"].(map[string]interface{})
	operationsMetrics["completed"] = completedCount
	operationsMetrics["failed"] = failedCount
	operationsMetrics["cancelled"] = cancelledCount
	operationsMetrics["active"] = activeCount
	operationsMetrics["pending"] = pendingCount

	// Calculate performance metrics
	performanceMetrics := metrics["performance"].(map[string]interface{})
	if completedOperations := completedCount + failedCount; completedOperations > 0 {
		successRate := float64(completedCount) / float64(completedOperations) * 100.0
		performanceMetrics["success_rate_percent"] = successRate

		if completedCount > 0 {
			avgDuration := totalDuration / time.Duration(completedCount)
			performanceMetrics["avg_duration_minutes"] = avgDuration.Minutes()
		}

		if fastestDuration > 0 {
			performanceMetrics["fastest_duration_minutes"] = fastestDuration.Minutes()
		}
		if slowestDuration > 0 {
			performanceMetrics["slowest_duration_minutes"] = slowestDuration.Minutes()
		}
	}

	metrics["resource_types"] = resourceTypeCounts
	metrics["strategies"] = strategyCounts

	return metrics
}