package handlers

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
	"github.com/yourorg/gatekeeper/internal/services"
	"github.com/yourorg/gatekeeper/pkg/response"
)

// TerraformSyncHandler handles terraform sync API endpoints.
type TerraformSyncHandler struct {
	syncService           *services.TerraformSyncService
	syncWorker            *services.TerraformSyncWorker
	syncOperationRepo     repositories.TerraformSyncOperationRepository
	terraformResourceRepo repositories.TerraformResourceRepository
	webhookSecret         string
	logger                *slog.Logger
}

// NewTerraformSyncHandler creates a new TerraformSyncHandler.
func NewTerraformSyncHandler(
	syncService *services.TerraformSyncService,
	syncWorker *services.TerraformSyncWorker,
	syncOperationRepo repositories.TerraformSyncOperationRepository,
	terraformResourceRepo repositories.TerraformResourceRepository,
	webhookSecret string,
	logger *slog.Logger,
) *TerraformSyncHandler {
	if logger == nil {
		logger = slog.Default()
	}

	return &TerraformSyncHandler{
		syncService:           syncService,
		syncWorker:            syncWorker,
		syncOperationRepo:     syncOperationRepo,
		terraformResourceRepo: terraformResourceRepo,
		webhookSecret:         webhookSecret,
		logger:                logger,
	}
}

// TriggerSync manually triggers a terraform sync operation.
// POST /api/v1/admin/integrations/sync
func (h *TerraformSyncHandler) TriggerSync(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	h.logger.Info("Manual terraform sync triggered",
		"user_id", getUserIDFromContext(r),
		"user_agent", r.UserAgent(),
		"remote_addr", r.RemoteAddr)

	// Run sync synchronously for manual triggers so we can return results
	result, err := h.syncService.SyncFromTerraform(ctx)
	if err != nil {
		h.logger.Error("Manual terraform sync failed", "error", err)
		response.InternalServerError(w, fmt.Sprintf("Sync failed: %v", err))
		return
	}

	// Prepare response
	responseData := map[string]any{
		"status":            "completed",
		"operation_id":      result.Operation.ID,
		"duration":          result.Duration.String(),
		"resources_created": result.ResourcesCreated,
		"resources_updated": result.ResourcesUpdated,
		"resources_deleted": result.ResourcesDeleted,
		"roles_created":     result.RolesCreated,
		"roles_updated":     result.RolesUpdated,
		"errors":            result.Errors,
		"sync_time":         result.EndTime.Format("2006-01-02T15:04:05Z07:00"),
	}

	// Log success
	h.logger.Info("Manual terraform sync completed",
		"operation_id", result.Operation.ID,
		"duration", result.Duration,
		"resources_created", result.ResourcesCreated,
		"resources_updated", result.ResourcesUpdated,
		"roles_created", result.RolesCreated,
		"roles_updated", result.RolesUpdated,
		"errors", len(result.Errors))

	response.JSON(w, http.StatusOK, responseData)
}

// GetSyncStatus returns the current terraform sync status.
// GET /api/v1/admin/integrations/sync/status
func (h *TerraformSyncHandler) GetSyncStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Get latest sync operations
	operations, err := h.syncOperationRepo.List(ctx, 5)
	if err != nil {
		h.logger.Error("Failed to get sync operations", "error", err)
		response.InternalServerError(w, "Failed to get sync status")
		return
	}

	// Get terraform resources by provider
	resources, err := h.terraformResourceRepo.GetAll(ctx)
	if err != nil {
		h.logger.Error("Failed to get terraform resources", "error", err)
		response.InternalServerError(w, "Failed to get sync status")
		return
	}

	// Group resources by provider
	byProvider := make(map[string][]map[string]any)
	for _, resource := range resources {
		if byProvider[resource.Provider] == nil {
			byProvider[resource.Provider] = make([]map[string]any, 0)
		}

		byProvider[resource.Provider] = append(byProvider[resource.Provider], map[string]any{
			"id":            resource.ID,
			"terraform_key": resource.TerraformKey,
			"name":          resource.Name,
			"resource_type": resource.ResourceType,
			"external_id":   resource.ExternalID,
			"description":   resource.Description,
			"created_at":    resource.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			"updated_at":    resource.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	// Format operations
	formattedOperations := make([]map[string]any, len(operations))
	for i, op := range operations {
		formattedOperations[i] = map[string]any{
			"id":                op.ID,
			"operation_type":    op.OperationType,
			"provider":          op.Provider,
			"status":            op.Status,
			"started_at":        op.StartedAt.Format("2006-01-02T15:04:05Z07:00"),
			"completed_at":      formatTimePtr(op.CompletedAt),
			"duration":          formatDurationMs(op.DurationMs),
			"resources_created": op.ResourcesCreated,
			"resources_updated": op.ResourcesUpdated,
			"resources_deleted": op.ResourcesDeleted,
			"roles_created":     op.RolesCreated,
			"roles_updated":     op.RolesUpdated,
			"error_message":     op.ErrorMessage,
			"triggered_by":      op.TriggeredBy,
		}
	}

	// Worker status
	workerStatus := map[string]any{
		"running": h.syncWorker.IsRunning(),
	}

	responseData := map[string]any{
		"resources":         byProvider,
		"total_resources":   len(resources),
		"recent_operations": formattedOperations,
		"worker_status":     workerStatus,
	}

	response.JSON(w, http.StatusOK, responseData)
}

// ListResources lists terraform resources with optional filtering.
// GET /api/v1/admin/integrations/resources?provider=github&resource_type=team
func (h *TerraformSyncHandler) ListResources(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse query parameters
	provider := r.URL.Query().Get("provider")
	resourceType := r.URL.Query().Get("resource_type")

	var resources []*models.TerraformResource
	var err error

	if provider != "" && resourceType != "" {
		resources, err = h.terraformResourceRepo.GetByResourceType(ctx, provider, resourceType)
	} else if provider != "" {
		resources, err = h.terraformResourceRepo.GetByProvider(ctx, provider)
	} else {
		resources, err = h.terraformResourceRepo.GetAll(ctx)
	}

	if err != nil {
		h.logger.Error("Failed to get terraform resources", "error", err)
		response.InternalServerError(w, "Failed to get resources")
		return
	}

	// Format resources for response
	formattedResources := make([]map[string]any, len(resources))
	for i, resource := range resources {
		formattedResources[i] = map[string]any{
			"id":                 resource.ID,
			"provider":           resource.Provider,
			"resource_type":      resource.ResourceType,
			"terraform_key":      resource.TerraformKey,
			"external_id":        resource.ExternalID,
			"name":               resource.Name,
			"description":        resource.Description,
			"parent_resource_id": resource.ParentResourceID,
			"metadata":           resource.Metadata,
			"created_at":         resource.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			"updated_at":         resource.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"resources": formattedResources,
		"count":     len(resources),
		"filters": map[string]any{
			"provider":      provider,
			"resource_type": resourceType,
		},
	})
}

// ListOperations lists terraform sync operations with pagination.
// GET /api/v1/admin/integrations/operations?limit=20
func (h *TerraformSyncHandler) ListOperations(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse limit parameter
	limit := 20 // default
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 && parsedLimit <= 100 {
			limit = parsedLimit
		}
	}

	operations, err := h.syncOperationRepo.List(ctx, limit)
	if err != nil {
		h.logger.Error("Failed to get sync operations", "error", err)
		response.InternalServerError(w, "Failed to get operations")
		return
	}

	// Format operations
	formattedOperations := make([]map[string]any, len(operations))
	for i, op := range operations {
		formattedOperations[i] = map[string]any{
			"id":                op.ID,
			"operation_type":    op.OperationType,
			"provider":          op.Provider,
			"status":            op.Status,
			"started_at":        op.StartedAt.Format("2006-01-02T15:04:05Z07:00"),
			"completed_at":      formatTimePtr(op.CompletedAt),
			"duration":          formatDurationMs(op.DurationMs),
			"resources_created": op.ResourcesCreated,
			"resources_updated": op.ResourcesUpdated,
			"resources_deleted": op.ResourcesDeleted,
			"roles_created":     op.RolesCreated,
			"roles_updated":     op.RolesUpdated,
			"error_message":     op.ErrorMessage,
			"triggered_by":      op.TriggeredBy,
			"metadata":          op.Metadata,
		}
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"operations": formattedOperations,
		"count":      len(operations),
		"limit":      limit,
	})
}

// GetOperation gets details for a specific terraform sync operation.
// GET /api/v1/admin/integrations/operations/{id}
func (h *TerraformSyncHandler) GetOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Extract operation ID from URL path
	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) < 5 {
		response.BadRequest(w, "Invalid operation ID")
		return
	}
	operationID := pathParts[len(pathParts)-1]

	operation, err := h.syncOperationRepo.GetByID(ctx, operationID)
	if err != nil {
		if err.Error() == "record not found" {
			response.NotFound(w, "Operation not found")
		} else {
			h.logger.Error("Failed to get sync operation", "operation_id", operationID, "error", err)
			response.InternalServerError(w, "Failed to get operation")
		}
		return
	}

	formattedOperation := map[string]any{
		"id":                operation.ID,
		"operation_type":    operation.OperationType,
		"provider":          operation.Provider,
		"status":            operation.Status,
		"started_at":        operation.StartedAt.Format("2006-01-02T15:04:05Z07:00"),
		"completed_at":      formatTimePtr(operation.CompletedAt),
		"duration":          formatDurationMs(operation.DurationMs),
		"resources_created": operation.ResourcesCreated,
		"resources_updated": operation.ResourcesUpdated,
		"resources_deleted": operation.ResourcesDeleted,
		"roles_created":     operation.RolesCreated,
		"roles_updated":     operation.RolesUpdated,
		"error_message":     operation.ErrorMessage,
		"triggered_by":      operation.TriggeredBy,
		"metadata":          operation.Metadata,
	}

	response.JSON(w, http.StatusOK, formattedOperation)
}

// WebhookSync receives terraform outputs from CI pipelines and triggers a sync.
// POST /api/v1/admin/integrations/sync/webhook
func (h *TerraformSyncHandler) WebhookSync(w http.ResponseWriter, r *http.Request) {
	if h.webhookSecret == "" {
		response.Forbidden(w, "Webhook not configured")
		return
	}

	providedSecret := r.Header.Get("X-Webhook-Secret")
	if subtle.ConstantTimeCompare([]byte(providedSecret), []byte(h.webhookSecret)) != 1 {
		response.Unauthorized(w, "Invalid webhook secret")
		return
	}

	var outputs map[string]any
	if err := json.NewDecoder(r.Body).Decode(&outputs); err != nil {
		response.BadRequest(w, fmt.Sprintf("Invalid JSON body: %v", err))
		return
	}

	h.logger.Info("Webhook terraform sync triggered",
		"remote_addr", r.RemoteAddr,
		"user_agent", r.UserAgent())

	result, err := h.syncService.SyncFromOutputs(r.Context(), outputs, "webhook")
	if err != nil {
		h.logger.Error("Webhook terraform sync failed", "error", err)
		response.InternalServerError(w, fmt.Sprintf("Sync failed: %v", err))
		return
	}

	responseData := map[string]any{
		"status":            "completed",
		"operation_id":      result.Operation.ID,
		"duration":          result.Duration.String(),
		"resources_created": result.ResourcesCreated,
		"resources_updated": result.ResourcesUpdated,
		"resources_deleted": result.ResourcesDeleted,
		"roles_created":     result.RolesCreated,
		"roles_updated":     result.RolesUpdated,
		"errors":            result.Errors,
		"sync_time":         result.EndTime.Format("2006-01-02T15:04:05Z07:00"),
	}

	h.logger.Info("Webhook terraform sync completed",
		"operation_id", result.Operation.ID,
		"duration", result.Duration,
		"resources_created", result.ResourcesCreated,
		"resources_updated", result.ResourcesUpdated)

	response.JSON(w, http.StatusOK, responseData)
}

// providerLabels maps provider identifiers to human-readable display names.
var providerLabels = map[string]string{
	"github":           "GitHub",
	"google_workspace": "Google Workspace",
}

// GetIntegrationStatus returns per-provider integration health and sync status.
// GET /api/v1/admin/integrations/status
func (h *TerraformSyncHandler) GetIntegrationStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	resources, err := h.terraformResourceRepo.GetAll(ctx)
	if err != nil {
		h.logger.Error("Failed to get terraform resources for integration status", "error", err)
		response.InternalServerError(w, "Failed to get integration status")
		return
	}

	providerCounts := make(map[string]int)
	for _, resource := range resources {
		providerCounts[resource.Provider]++
	}

	type integrationEntry struct {
		Provider      string `json:"provider"`
		Label         string `json:"label"`
		Status        string `json:"status"`
		ResourceCount int    `json:"resource_count"`
		LastSyncAt    string `json:"last_sync_at,omitempty"`
	}

	integrations := make([]integrationEntry, 0, len(providerCounts))
	for provider, count := range providerCounts {
		label, ok := providerLabels[provider]
		if !ok {
			label = provider
		}

		entry := integrationEntry{
			Provider:      provider,
			Label:         label,
			ResourceCount: count,
			Status:        "no_data",
		}

		latestOp, err := h.syncOperationRepo.GetLatestByProvider(ctx, provider)
		if err == nil && latestOp != nil {
			entry.Status = mapOperationStatus(latestOp.Status)
			if latestOp.CompletedAt != nil {
				entry.LastSyncAt = latestOp.CompletedAt.Format("2006-01-02T15:04:05Z07:00")
			} else {
				entry.LastSyncAt = latestOp.StartedAt.Format("2006-01-02T15:04:05Z07:00")
			}
		}

		integrations = append(integrations, entry)
	}

	// Get the most recent operation across all providers
	var lastOperation map[string]any
	latestOp, err := h.syncOperationRepo.GetLatest(ctx, nil)
	if err == nil && latestOp != nil {
		lastOperation = map[string]any{
			"id":           latestOp.ID,
			"status":       latestOp.Status,
			"started_at":   latestOp.StartedAt.Format("2006-01-02T15:04:05Z07:00"),
			"triggered_by": latestOp.TriggeredBy,
		}
	}

	responseData := map[string]any{
		"integrations":   integrations,
		"last_operation": lastOperation,
		"worker_running": h.syncWorker != nil && h.syncWorker.IsRunning(),
	}

	response.JSON(w, http.StatusOK, responseData)
}

// Helper functions

// mapOperationStatus converts raw DB operation statuses to the integration
// status enum expected by the frontend: in_sync, error, drift, no_data.
func mapOperationStatus(opStatus string) string {
	switch opStatus {
	case "completed":
		return "in_sync"
	case "failed":
		return "error"
	case "running", "pending":
		return "in_sync"
	default:
		return "no_data"
	}
}

func getUserIDFromContext(r *http.Request) string {
	if userID := r.Context().Value("user_id"); userID != nil {
		if uid, ok := userID.(string); ok {
			return uid
		}
	}
	return ""
}

func formatTimePtr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02T15:04:05Z07:00")
}

func formatDurationMs(durationMs *int) string {
	if durationMs == nil {
		return ""
	}
	duration := time.Duration(*durationMs) * time.Millisecond
	return duration.String()
}
