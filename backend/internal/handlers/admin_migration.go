package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/yourorg/gatekeeper/internal/services"
	"github.com/yourorg/gatekeeper/pkg/response"
)

// AdminMigrationHandler handles admin migration endpoints.
type AdminMigrationHandler struct {
	migrationService *services.AdminMigrationService
}

// NewAdminMigrationHandler creates a new admin migration handler.
func NewAdminMigrationHandler(migrationService *services.AdminMigrationService) *AdminMigrationHandler {
	return &AdminMigrationHandler{
		migrationService: migrationService,
	}
}

// GetMigrationStatus returns the migration status comparing database admin flags to workspace group membership.
func (h *AdminMigrationHandler) GetMigrationStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	statuses, err := h.migrationService.GetMigrationStatus(ctx)
	if err != nil {
		response.InternalServerError(w, "failed to get migration status")
		return
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"migration_statuses": statuses,
		"summary": map[string]interface{}{
			"total_users":        len(statuses),
			"consistent_users":   countByConsistency(statuses, "consistent"),
			"inconsistent_users": countByConsistency(statuses, "inconsistent"),
			"error_users":        countByConsistency(statuses, "error"),
			"unknown_users":      countByConsistency(statuses, "unknown"),
		},
	})
}

// DryRun performs a dry run of the admin flag sync without making changes.
func (h *AdminMigrationHandler) DryRun(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	result, err := h.migrationService.DryRun(ctx)
	if err != nil {
		response.InternalServerError(w, "failed to perform dry run")
		return
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"result":  result,
		"summary": result.GetSummary(),
	})
}

// SyncFromGroups syncs admin flags from workspace groups.
func (h *AdminMigrationHandler) SyncFromGroups(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req struct {
		DryRun bool `json:"dry_run"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	result, err := h.migrationService.SyncAdminFlagFromGroup(ctx, req.DryRun)
	if err != nil {
		response.InternalServerError(w, "failed to sync admin flags")
		return
	}

	status := http.StatusOK
	if !req.DryRun && result.HasChanges() {
		status = http.StatusAccepted // Changes were made
	}

	response.JSON(w, status, map[string]interface{}{
		"result":  result,
		"summary": result.GetSummary(),
	})
}

// countByConsistency counts statuses by their consistency status.
func countByConsistency(statuses []services.MigrationStatus, consistency string) int {
	count := 0
	for _, status := range statuses {
		if status.ConsistencyStatus == consistency {
			count++
		}
	}
	return count
}
