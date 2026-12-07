package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/yourorg/gatekeeper/internal/middleware"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
	"github.com/yourorg/gatekeeper/internal/services"
	"github.com/yourorg/gatekeeper/pkg/response"
)

// WorkspaceHandler handles workspace-related HTTP requests.
type WorkspaceHandler struct {
	groupRepo       repositories.WorkspaceGroupRepository
	groupMemberRepo repositories.WorkspaceGroupMemberRepository
	orgUnitRepo     repositories.WorkspaceOrgUnitRepository
	syncStatusRepo  repositories.WorkspaceSyncStatusRepository
	syncService     *services.WorkspaceSyncService
	userRepo        repositories.UserRepository
}

// NewWorkspaceHandler creates a new WorkspaceHandler.
func NewWorkspaceHandler(
	groupRepo repositories.WorkspaceGroupRepository,
	groupMemberRepo repositories.WorkspaceGroupMemberRepository,
	orgUnitRepo repositories.WorkspaceOrgUnitRepository,
	syncStatusRepo repositories.WorkspaceSyncStatusRepository,
	syncService *services.WorkspaceSyncService,
	userRepo repositories.UserRepository,
) *WorkspaceHandler {
	return &WorkspaceHandler{
		groupRepo:       groupRepo,
		groupMemberRepo: groupMemberRepo,
		orgUnitRepo:     orgUnitRepo,
		syncStatusRepo:  syncStatusRepo,
		syncService:     syncService,
		userRepo:        userRepo,
	}
}

// ListGroups handles GET /api/v1/workspace/groups
func (h *WorkspaceHandler) ListGroups(w http.ResponseWriter, r *http.Request) {
	page, perPage := h.getPagination(r)

	// Parse filters
	filter := &repositories.WorkspaceGroupFilter{}
	if email := r.URL.Query().Get("email"); email != "" {
		filter.Email = email
	}
	if groupType := r.URL.Query().Get("group_type"); groupType != "" {
		filter.GroupType = groupType
	}
	if isActiveStr := r.URL.Query().Get("is_active"); isActiveStr != "" {
		if isActive, err := strconv.ParseBool(isActiveStr); err == nil {
			filter.IsActive = &isActive
		}
	}

	groups, total, err := h.groupRepo.List(r.Context(), filter, page, perPage)
	if err != nil {
		response.InternalServerError(w, "failed to fetch groups")
		return
	}

	response.Success(w, map[string]interface{}{
		"groups":     groups,
		"pagination": h.createPagination(page, perPage, total),
	})
}

// GetGroup handles GET /api/v1/workspace/groups/{id}
func (h *WorkspaceHandler) GetGroup(w http.ResponseWriter, r *http.Request) {
	groupID := r.PathValue("id")
	if groupID == "" {
		response.BadRequest(w, "group ID required")
		return
	}

	group, err := h.groupRepo.GetByID(r.Context(), groupID)
	if err != nil {
		response.NotFound(w, "group not found")
		return
	}

	response.Success(w, group)
}

// GetGroupMembers handles GET /api/v1/workspace/groups/{id}/members
func (h *WorkspaceHandler) GetGroupMembers(w http.ResponseWriter, r *http.Request) {
	groupID := r.PathValue("id")
	if groupID == "" {
		response.BadRequest(w, "group ID required")
		return
	}

	// Verify group exists
	_, err := h.groupRepo.GetByID(r.Context(), groupID)
	if err != nil {
		response.NotFound(w, "group not found")
		return
	}

	members, err := h.groupMemberRepo.ListByGroup(r.Context(), groupID)
	if err != nil {
		response.InternalServerError(w, "failed to fetch group members")
		return
	}

	response.Success(w, map[string]interface{}{
		"members": members,
		"count":   len(members),
	})
}

// GetUserGroups handles GET /api/v1/users/{id}/groups
func (h *WorkspaceHandler) GetUserGroups(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("id")
	if userID == "" {
		response.BadRequest(w, "user ID required")
		return
	}

	// Verify user exists
	_, err := h.userRepo.GetByID(r.Context(), userID)
	if err != nil {
		response.NotFound(w, "user not found")
		return
	}

	groups, err := h.groupRepo.GetGroupsForUser(r.Context(), userID)
	if err != nil {
		response.InternalServerError(w, "failed to fetch user groups")
		return
	}

	response.Success(w, map[string]interface{}{
		"groups": groups,
		"count":  len(groups),
	})
}

// ListOrgUnits handles GET /api/v1/workspace/org-units
func (h *WorkspaceHandler) ListOrgUnits(w http.ResponseWriter, r *http.Request) {
	page, perPage := h.getPagination(r)

	// Parse filters
	filter := &repositories.WorkspaceOrgUnitFilter{}
	if parentID := r.URL.Query().Get("parent_id"); parentID != "" {
		filter.ParentOrgUnitID = &parentID
	}
	if pathPrefix := r.URL.Query().Get("path_prefix"); pathPrefix != "" {
		filter.OrgUnitPath = pathPrefix
	}
	if isActiveStr := r.URL.Query().Get("is_active"); isActiveStr != "" {
		if isActive, err := strconv.ParseBool(isActiveStr); err == nil {
			filter.IsActive = &isActive
		}
	}

	orgUnits, total, err := h.orgUnitRepo.List(r.Context(), filter, page, perPage)
	if err != nil {
		response.InternalServerError(w, "failed to fetch organizational units")
		return
	}

	response.Success(w, map[string]interface{}{
		"org_units":  orgUnits,
		"pagination": h.createPagination(page, perPage, total),
	})
}

// GetOrgUnit handles GET /api/v1/workspace/org-units/{id}
func (h *WorkspaceHandler) GetOrgUnit(w http.ResponseWriter, r *http.Request) {
	orgUnitID := r.PathValue("id")
	if orgUnitID == "" {
		response.BadRequest(w, "organizational unit ID required")
		return
	}

	orgUnit, err := h.orgUnitRepo.GetByID(r.Context(), orgUnitID)
	if err != nil {
		response.NotFound(w, "organizational unit not found")
		return
	}

	response.Success(w, orgUnit)
}

// CreateManualSnapshot handles POST /api/v1/workspace/snapshot
func (h *WorkspaceHandler) CreateManualSnapshot(w http.ResponseWriter, r *http.Request) {
	_, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	// Parse snapshot request
	var snapshotRequest struct {
		ResourceType string `json:"resource_type"`
		Description  string `json:"description"`
	}

	if err := json.NewDecoder(r.Body).Decode(&snapshotRequest); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	// Validate resource type
	var resourceType models.WorkspaceDeltaResourceType
	switch snapshotRequest.ResourceType {
	case string(models.DeltaResourceTypeGroups):
		resourceType = models.DeltaResourceTypeGroups
	case string(models.DeltaResourceTypeOrgUnits):
		resourceType = models.DeltaResourceTypeOrgUnits
	case string(models.DeltaResourceTypeMembers):
		resourceType = models.DeltaResourceTypeMembers
	default:
		response.BadRequest(w, "invalid resource type")
		return
	}

	if snapshotRequest.Description == "" {
		snapshotRequest.Description = fmt.Sprintf("Manual snapshot of %s requested by user", resourceType)
	}

	// Create manual snapshot
	snapshot, err := h.syncService.CreateManualSnapshot(r.Context(), resourceType, snapshotRequest.Description)
	if err != nil {
		response.InternalServerError(w, "failed to create manual snapshot")
		return
	}

	response.Success(w, map[string]interface{}{
		"message":  "Manual snapshot created successfully",
		"snapshot": snapshot,
	})
}

// TriggerSync handles POST /api/v1/workspace/sync
// Note: Permission checking is now handled by middleware - see main.go for RequireWorkspaceSync middleware
func (h *WorkspaceHandler) TriggerSync(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	// Parse sync request
	var syncRequest struct {
		SyncType     string `json:"sync_type"`
		ForceRefresh bool   `json:"force_refresh"`
	}

	if err := json.NewDecoder(r.Body).Decode(&syncRequest); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	// Validate sync type
	var syncType models.WorkspaceSyncType
	switch syncRequest.SyncType {
	case string(models.SyncTypeFullSync):
		syncType = models.SyncTypeFullSync
	case string(models.SyncTypeGroupsOnly):
		syncType = models.SyncTypeGroupsOnly
	case string(models.SyncTypeOrgUnitsOnly):
		syncType = models.SyncTypeOrgUnitsOnly
	default:
		response.BadRequest(w, "invalid sync type")
		return
	}

	// Check for active syncs
	activeSyncs, err := h.syncService.GetActiveSyncs(r.Context())
	if err != nil {
		response.InternalServerError(w, "failed to check active syncs")
		return
	}
	if len(activeSyncs) > 0 {
		response.BadRequest(w, "sync operation already in progress")
		return
	}

	// Start sync operation
	options := &services.SyncOptions{
		SyncType:     syncType,
		TriggerUser:  &userID,
		ForceRefresh: syncRequest.ForceRefresh,
	}

	var result *services.WorkspaceSyncResult
	switch syncType {
	case models.SyncTypeFullSync:
		result, err = h.syncService.PerformFullSync(r.Context(), options)
	case models.SyncTypeGroupsOnly:
		result, err = h.syncService.SyncGroups(r.Context(), options)
	case models.SyncTypeOrgUnitsOnly:
		result, err = h.syncService.SyncOrgUnits(r.Context(), options)
	default:
		response.BadRequest(w, "sync type not yet supported")
		return
	}

	if err != nil {
		writeSyncError(w, err)
		return
	}

	response.Success(w, map[string]interface{}{
		"message":    "sync operation completed",
		"sync_id":    result.SyncStatus.ID,
		"status":     result.SyncStatus.Status,
		"processed":  result.SyncStatus.ProcessedRecords,
		"failed":     result.SyncStatus.FailedRecords,
		"errors":     result.ErrorsEncountered,
	})
}

// writeSyncError maps a workspace sync service error to its HTTP response:
// 400 when the Google Workspace integration is not configured, 500 otherwise.
func writeSyncError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, services.ErrWorkspaceNotConfigured):
		response.BadRequest(w, "Google Workspace integration is not configured")
	default:
		response.InternalServerError(w, "sync operation failed")
	}
}

// GetSyncDetail handles GET /api/v1/workspace/sync/{id}
func (h *WorkspaceHandler) GetSyncDetail(w http.ResponseWriter, r *http.Request) {
	syncID := r.PathValue("id")
	if syncID == "" {
		response.BadRequest(w, "sync ID required")
		return
	}

	syncStatus, err := h.syncStatusRepo.GetByID(r.Context(), syncID)
	if err != nil {
		response.NotFound(w, "sync record not found")
		return
	}

	response.Success(w, syncStatus)
}

// GetSyncStatus handles GET /api/v1/workspace/sync/status
// Note: Permission checking is now handled by middleware - see main.go for RequireWorkspaceAdmin middleware
func (h *WorkspaceHandler) GetSyncStatus(w http.ResponseWriter, r *http.Request) {

	// Get active syncs
	activeSyncs, err := h.syncService.GetActiveSyncs(r.Context())
	if err != nil {
		response.InternalServerError(w, "failed to get active syncs")
		return
	}

	// Get paginated sync history (default 10 per page)
	page, perPage := h.getPagination(r)
	if perPage > 10 {
		perPage = 10
	}
	syncHistory, total, err := h.syncService.GetSyncHistory(r.Context(), page, perPage)
	if err != nil {
		response.InternalServerError(w, "failed to get sync history")
		return
	}

	// Get latest sync by type
	latestFullSync, _ := h.syncService.GetLatestSyncByType(r.Context(), models.SyncTypeFullSync)
	latestGroupSync, _ := h.syncService.GetLatestSyncByType(r.Context(), models.SyncTypeGroupsOnly)

	response.Success(w, map[string]interface{}{
		"active_syncs":        activeSyncs,
		"recent_history":      syncHistory,
		"history_count":       total,
		"pagination":          h.createPagination(page, perPage, total),
		"latest_full_sync":    latestFullSync,
		"latest_group_sync":   latestGroupSync,
	})
}

// Helper functions

// getPagination extracts page and per_page from request query parameters.
func (h *WorkspaceHandler) getPagination(r *http.Request) (int, int) {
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
func (h *WorkspaceHandler) createPagination(page, perPage int, total int64) map[string]interface{} {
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