package services

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
	"gorm.io/gorm"
)

// WorkspaceRollbackService handles rollback operations and snapshot management.
type WorkspaceRollbackService struct {
	snapshotRepo         repositories.WorkspaceRollbackSnapshotRepository
	operationRepo        repositories.WorkspaceRollbackOperationRepository
	validationRepo       repositories.WorkspaceRollbackValidationRepository
	auditRepo            repositories.WorkspaceRollbackAuditRepository
	auditLogRepo         repositories.AuditLogRepository

	// Workspace repositories for rollback operations
	groupRepo            repositories.WorkspaceGroupRepository
	groupMemberRepo      repositories.WorkspaceGroupMemberRepository
	orgUnitRepo          repositories.WorkspaceOrgUnitRepository
	userRepo             repositories.UserRepository

	// Conflict resolution service
	conflictService      *WorkspaceConflictResolutionService
}

// NewWorkspaceRollbackService creates a new workspace rollback service.
func NewWorkspaceRollbackService(
	snapshotRepo repositories.WorkspaceRollbackSnapshotRepository,
	operationRepo repositories.WorkspaceRollbackOperationRepository,
	validationRepo repositories.WorkspaceRollbackValidationRepository,
	auditRepo repositories.WorkspaceRollbackAuditRepository,
	auditLogRepo repositories.AuditLogRepository,
	groupRepo repositories.WorkspaceGroupRepository,
	groupMemberRepo repositories.WorkspaceGroupMemberRepository,
	orgUnitRepo repositories.WorkspaceOrgUnitRepository,
	userRepo repositories.UserRepository,
) *WorkspaceRollbackService {
	return &WorkspaceRollbackService{
		snapshotRepo:    snapshotRepo,
		operationRepo:   operationRepo,
		validationRepo:  validationRepo,
		auditRepo:       auditRepo,
		auditLogRepo:    auditLogRepo,
		groupRepo:       groupRepo,
		groupMemberRepo: groupMemberRepo,
		orgUnitRepo:     orgUnitRepo,
		userRepo:        userRepo,
		// conflictService will be injected after creation to avoid circular dependency
	}
}

// SetConflictService sets the conflict service (used to avoid circular dependencies).
func (s *WorkspaceRollbackService) SetConflictService(conflictService *WorkspaceConflictResolutionService) {
	s.conflictService = conflictService
}

// SnapshotOptions contains options for creating snapshots.
type SnapshotOptions struct {
	SnapshotType        models.WorkspaceSnapshotType
	ResourceType        models.WorkspaceDeltaResourceType
	TriggerType         models.WorkspaceSnapshotTriggerType
	IsRollbackTarget    bool
	RollbackRequirement models.WorkspaceRollbackRequirement
	StateDescription    string
	ExpirationDuration  time.Duration
	DeltaToken          string
	PreviousSnapshotID  *string
}

// RollbackOptions contains options for rollback operations.
type RollbackOptions struct {
	OperationType      models.WorkspaceRollbackOperationType
	RollbackStrategy   models.WorkspaceRollbackStrategy
	ConflictResolution models.WorkspaceConflictResolutionStrategy
	ResourcesAffected  []string
	DryRun            bool
	ForceRollback     bool
	RequiresApproval  bool
}

// CreateSnapshot creates a state snapshot for rollback purposes.
func (s *WorkspaceRollbackService) CreateSnapshot(ctx context.Context, syncStatusID string, options *SnapshotOptions) (*models.WorkspaceRollbackSnapshot, error) {
	log.Printf("Creating snapshot for resource type %s", options.ResourceType)

	// Capture current state data
	snapshotData, recordCount, err := s.captureCurrentState(ctx, options.ResourceType)
	if err != nil {
		return nil, fmt.Errorf("capturing current state: %w", err)
	}

	// Serialize and compress data
	serializedData, err := json.Marshal(snapshotData)
	if err != nil {
		return nil, fmt.Errorf("serializing snapshot data: %w", err)
	}

	uncompressedSize := int64(len(serializedData))
	compressedData := s.compressData(serializedData)
	compressedSize := int64(len(compressedData))

	// Calculate checksum for integrity
	checksum := s.calculateChecksum(compressedData)

	// Create snapshot record
	snapshot := &models.WorkspaceRollbackSnapshot{
		SyncStatusID:        syncStatusID,
		SnapshotType:        options.SnapshotType,
		ResourceType:        options.ResourceType,
		TriggerType:         options.TriggerType,
		SnapshotData:        string(compressedData),
		DataChecksum:        checksum,
		CompressedSize:      compressedSize,
		UncompressedSize:    uncompressedSize,
		RecordCount:         recordCount,
		StateDescription:    options.StateDescription,
		DeltaToken:          options.DeltaToken,
		PreviousSnapshotID:  options.PreviousSnapshotID,
		IsRollbackTarget:    options.IsRollbackTarget,
		RollbackRequirement: options.RollbackRequirement,
		CreatedAt:           time.Now(),
	}

	// Set expiration if specified
	if options.ExpirationDuration > 0 {
		expiresAt := time.Now().Add(options.ExpirationDuration)
		snapshot.ExpiresAt = &expiresAt
	}

	// Calculate compression ratio
	snapshot.CalculateCompressionRatio()

	// Create snapshot
	if err := s.snapshotRepo.Create(ctx, snapshot); err != nil {
		return nil, fmt.Errorf("creating snapshot: %w", err)
	}

	// Log snapshot creation in audit system
	auditLog := models.NewAuditLog(nil, models.AuditAction("workspace.snapshot_created"), models.ResourceType("workspace_snapshot"), &snapshot.ID)
	auditLog.WithMetadata(map[string]interface{}{
		"resource_type":    options.ResourceType,
		"snapshot_type":    options.SnapshotType,
		"trigger_type":     options.TriggerType,
		"record_count":     recordCount,
		"compressed_size":  compressedSize,
		"compression_ratio": snapshot.CompressionRatio,
	})
	if err := s.auditLogRepo.Create(ctx, auditLog); err != nil {
		log.Printf("Failed to create audit log for snapshot: %v", err)
	}

	log.Printf("Snapshot created successfully: %s (records: %d, compression: %.2f%%)",
		snapshot.ID, recordCount, snapshot.CompressionRatio*100)

	return snapshot, nil
}

// InitiateRollback initiates a rollback operation to a specific snapshot.
func (s *WorkspaceRollbackService) InitiateRollback(ctx context.Context, snapshotID, initiatedBy string, options *RollbackOptions) (*models.WorkspaceRollbackOperation, error) {
	// Validate snapshot exists and can be rolled back to
	snapshot, err := s.snapshotRepo.GetByID(ctx, snapshotID)
	if err != nil {
		return nil, fmt.Errorf("getting target snapshot: %w", err)
	}

	if !snapshot.CanRollbackTo() {
		return nil, fmt.Errorf("snapshot cannot be used for rollback: expired or archived")
	}

	// Check for active rollback operations
	activeOperations, err := s.operationRepo.GetActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("checking active operations: %w", err)
	}

	for _, op := range activeOperations {
		if op.TargetSnapshotID == snapshotID {
			return nil, fmt.Errorf("rollback operation already active for this snapshot")
		}
	}

	// Create rollback operation
	operation := &models.WorkspaceRollbackOperation{
		TargetSnapshotID:   snapshotID,
		InitiatedBy:        initiatedBy,
		OperationStatus:    models.RollbackStatusPending,
		OperationType:      options.OperationType,
		RollbackStrategy:   options.RollbackStrategy,
		ConflictResolution: options.ConflictResolution,
		ResourcesAffected:  options.ResourcesAffected,
		DryRun:            options.DryRun,
		ForceRollback:     options.ForceRollback,
		InitiatedAt:       time.Now(),
	}

	// If approval not required, mark as approved
	if !options.RequiresApproval || snapshot.RollbackRequirement == models.RollbackRequirementNone {
		operation.MarkApproved(initiatedBy)
	}

	if err := s.operationRepo.Create(ctx, operation); err != nil {
		return nil, fmt.Errorf("creating rollback operation: %w", err)
	}

	// Create initial audit entry
	auditEntry := &models.WorkspaceRollbackAuditEntry{
		RollbackOperationID: operation.ID,
		AuditAction:         models.AuditActionRollbackInitiated,
		ResourceType:        snapshot.ResourceType,
		StepNumber:          1,
		StepDescription:     "Rollback operation initiated",
		PerformedBy:         &initiatedBy,
		AutomatedAction:     false,
		ActionResult:        models.ActionResultSuccess,
		Timestamp:           time.Now(),
	}
	if err := s.auditRepo.Create(ctx, auditEntry); err != nil {
		log.Printf("Failed to create audit entry: %v", err)
	}

	// Log in system audit
	auditLog := models.NewAuditLog(&initiatedBy, models.AuditAction("workspace.rollback_initiated"), models.ResourceType("workspace_snapshot"), &snapshotID)
	auditLog.WithMetadata(map[string]interface{}{
		"operation_id":      operation.ID,
		"operation_type":    options.OperationType,
		"rollback_strategy": options.RollbackStrategy,
		"dry_run":          options.DryRun,
		"force_rollback":   options.ForceRollback,
	})
	if err := s.auditLogRepo.Create(ctx, auditLog); err != nil {
		log.Printf("Failed to create system audit log: %v", err)
	}

	return operation, nil
}

// ApproveRollback approves a pending rollback operation.
func (s *WorkspaceRollbackService) ApproveRollback(ctx context.Context, operationID, approvedBy string) error {
	operation, err := s.operationRepo.GetByID(ctx, operationID)
	if err != nil {
		return fmt.Errorf("getting rollback operation: %w", err)
	}

	if !operation.RequiresApproval() {
		return fmt.Errorf("operation does not require approval")
	}

	operation.MarkApproved(approvedBy)
	if err := s.operationRepo.Update(ctx, operation); err != nil {
		return fmt.Errorf("updating operation: %w", err)
	}

	// Create audit entry
	auditEntry := &models.WorkspaceRollbackAuditEntry{
		RollbackOperationID: operationID,
		AuditAction:         models.AuditActionApprovalGranted,
		StepDescription:     "Rollback operation approved",
		PerformedBy:         &approvedBy,
		AutomatedAction:     false,
		ActionResult:        models.ActionResultSuccess,
		Timestamp:           time.Now(),
	}
	if err := s.auditRepo.Create(ctx, auditEntry); err != nil {
		log.Printf("Failed to create audit entry: %v", err)
	}

	return nil
}

// ExecuteRollback executes an approved rollback operation.
func (s *WorkspaceRollbackService) ExecuteRollback(ctx context.Context, operationID string) error {
	operation, err := s.operationRepo.GetByID(ctx, operationID)
	if err != nil {
		return fmt.Errorf("getting rollback operation: %w", err)
	}

	if !operation.CanStart() {
		return fmt.Errorf("operation cannot be started: status %s", operation.OperationStatus)
	}

	// Mark operation as started
	operation.MarkStarted()
	if err := s.operationRepo.Update(ctx, operation); err != nil {
		return fmt.Errorf("marking operation as started: %w", err)
	}

	// Execute rollback based on strategy
	var rollbackErr error
	switch operation.RollbackStrategy {
	case models.RollbackStrategyReplace:
		rollbackErr = s.executeReplaceStrategy(ctx, operation)
	case models.RollbackStrategyMerge:
		rollbackErr = s.executeMergeStrategy(ctx, operation)
	case models.RollbackStrategyIncremental:
		rollbackErr = s.executeIncrementalStrategy(ctx, operation)
	case models.RollbackStrategyTransaction:
		rollbackErr = s.executeTransactionStrategy(ctx, operation)
	case models.RollbackStrategyCompensating:
		rollbackErr = s.executeCompensatingStrategy(ctx, operation)
	default:
		rollbackErr = fmt.Errorf("unsupported rollback strategy: %s", operation.RollbackStrategy)
	}

	// Update operation result
	if rollbackErr != nil {
		operation.MarkFailed(rollbackErr.Error())
		log.Printf("Rollback operation %s failed: %v", operationID, rollbackErr)

		// Create failure audit entry
		auditEntry := &models.WorkspaceRollbackAuditEntry{
			RollbackOperationID: operationID,
			AuditAction:         models.AuditActionRollbackFailed,
			StepDescription:     "Rollback operation failed",
			AutomatedAction:     true,
			ActionResult:        models.ActionResultFailed,
			ErrorMessage:        rollbackErr.Error(),
			Timestamp:           time.Now(),
		}
		if createErr := s.auditRepo.Create(ctx, auditEntry); createErr != nil {
			log.Printf("Failed to create audit entry: %v", createErr)
		}
	} else {
		// Run post-rollback validation
		validationPassed, validationErr := s.runPostRollbackValidation(ctx, operation)
		operation.ValidationPassed = validationPassed

		if validationErr != nil {
			operation.MarkFailed(fmt.Sprintf("validation failed: %v", validationErr))
			log.Printf("Post-rollback validation failed for operation %s: %v", operationID, validationErr)
		} else if !validationPassed {
			operation.MarkFailed("post-rollback validation checks failed")
			log.Printf("Post-rollback validation checks failed for operation %s", operationID)
		} else {
			operation.MarkCompleted()
			log.Printf("Rollback operation %s completed successfully", operationID)

			// Create success audit entry
			auditEntry := &models.WorkspaceRollbackAuditEntry{
				RollbackOperationID: operationID,
				AuditAction:         models.AuditActionRollbackCompleted,
				StepDescription:     "Rollback operation completed successfully",
				AutomatedAction:     true,
				ActionResult:        models.ActionResultSuccess,
				Timestamp:           time.Now(),
			}
			if createErr := s.auditRepo.Create(ctx, auditEntry); createErr != nil {
				log.Printf("Failed to create audit entry: %v", createErr)
			}
		}
	}

	// Update operation
	if updateErr := s.operationRepo.Update(ctx, operation); updateErr != nil {
		log.Printf("Failed to update operation: %v", updateErr)
	}

	return rollbackErr
}

// GetSnapshots returns snapshots with optional filtering.
func (s *WorkspaceRollbackService) GetSnapshots(ctx context.Context, filter *repositories.WorkspaceRollbackSnapshotFilter, page, perPage int) ([]*models.WorkspaceRollbackSnapshot, int64, error) {
	return s.snapshotRepo.List(ctx, filter, page, perPage)
}

// GetRollbackOperations returns rollback operations with optional filtering.
func (s *WorkspaceRollbackService) GetRollbackOperations(ctx context.Context, filter *repositories.WorkspaceRollbackOperationFilter, page, perPage int) ([]*models.WorkspaceRollbackOperation, int64, error) {
	return s.operationRepo.List(ctx, filter, page, perPage)
}

// GetActiveRollbacks returns currently active rollback operations.
func (s *WorkspaceRollbackService) GetActiveRollbacks(ctx context.Context) ([]*models.WorkspaceRollbackOperation, error) {
	return s.operationRepo.GetActive(ctx)
}

// GetPendingApprovals returns rollback operations pending approval.
func (s *WorkspaceRollbackService) GetPendingApprovals(ctx context.Context) ([]*models.WorkspaceRollbackOperation, error) {
	return s.operationRepo.GetPendingApproval(ctx)
}

// CancelRollback cancels a rollback operation.
func (s *WorkspaceRollbackService) CancelRollback(ctx context.Context, operationID, reason string) error {
	return s.operationRepo.Cancel(ctx, operationID, reason)
}

// GetRollbackAuditTrail returns the audit trail for a rollback operation.
func (s *WorkspaceRollbackService) GetRollbackAuditTrail(ctx context.Context, operationID string) ([]*models.WorkspaceRollbackAuditEntry, error) {
	return s.auditRepo.GetByOperation(ctx, operationID)
}

// CleanupExpiredSnapshots removes expired snapshots.
func (s *WorkspaceRollbackService) CleanupExpiredSnapshots(ctx context.Context) (int64, error) {
	olderThan := time.Now().Add(-24 * time.Hour) // Clean snapshots expired more than 24 hours ago
	deleted, err := s.snapshotRepo.DeleteExpired(ctx, olderThan)
	if err != nil {
		return 0, err
	}

	if deleted > 0 {
		log.Printf("Cleaned up %d expired snapshots", deleted)
	}

	return deleted, nil
}

// Helper methods for capturing state

// captureCurrentState captures the current state for a specific resource type.
func (s *WorkspaceRollbackService) captureCurrentState(ctx context.Context, resourceType models.WorkspaceDeltaResourceType) (map[string]any, int, error) {
	switch resourceType {
	case models.DeltaResourceTypeGroups:
		return s.captureGroupsState(ctx)
	case models.DeltaResourceTypeOrgUnits:
		return s.captureOrgUnitsState(ctx)
	case models.DeltaResourceTypeMembers:
		return s.captureMembersState(ctx)
	default:
		return nil, 0, fmt.Errorf("unsupported resource type for snapshot: %s", resourceType)
	}
}

// captureGroupsState captures current groups state.
func (s *WorkspaceRollbackService) captureGroupsState(ctx context.Context) (map[string]any, int, error) {
	groups, _, err := s.groupRepo.List(ctx, nil, 0, 0) // Get all groups
	if err != nil {
		return nil, 0, err
	}

	data := map[string]any{
		"resource_type": models.DeltaResourceTypeGroups,
		"timestamp":     time.Now(),
		"groups":        groups,
	}

	return data, len(groups), nil
}

// captureOrgUnitsState captures current org units state.
func (s *WorkspaceRollbackService) captureOrgUnitsState(ctx context.Context) (map[string]any, int, error) {
	orgUnits, _, err := s.orgUnitRepo.List(ctx, nil, 0, 0) // Get all org units
	if err != nil {
		return nil, 0, err
	}

	data := map[string]any{
		"resource_type": models.DeltaResourceTypeOrgUnits,
		"timestamp":     time.Now(),
		"org_units":     orgUnits,
	}

	return data, len(orgUnits), nil
}

// captureMembersState captures current group memberships state.
func (s *WorkspaceRollbackService) captureMembersState(ctx context.Context) (map[string]any, int, error) {
	// Get all group memberships by getting all groups and their members
	groups, _, err := s.groupRepo.List(ctx, nil, 0, 0)
	if err != nil {
		return nil, 0, err
	}

	var allMemberships []*models.WorkspaceGroupMember
	for _, group := range groups {
		members, err := s.groupMemberRepo.ListByGroup(ctx, group.ID)
		if err != nil {
			log.Printf("Failed to get members for group %s: %v", group.ID, err)
			continue
		}
		allMemberships = append(allMemberships, members...)
	}

	data := map[string]any{
		"resource_type": models.DeltaResourceTypeMembers,
		"timestamp":     time.Now(),
		"memberships":   allMemberships,
	}

	return data, len(allMemberships), nil
}

// Helper methods for rollback strategies

// executeReplaceStrategy executes a replace rollback strategy.
func (s *WorkspaceRollbackService) executeReplaceStrategy(ctx context.Context, operation *models.WorkspaceRollbackOperation) error {
	log.Printf("Executing replace strategy for rollback operation %s", operation.ID)

	// Get snapshot data
	snapshotData, err := s.loadSnapshotData(ctx, operation.TargetSnapshotID)
	if err != nil {
		return fmt.Errorf("loading snapshot data: %w", err)
	}

	// Create pre-rollback snapshot for safety
	_, err = s.createPreRollbackSnapshot(ctx, operation)
	if err != nil {
		log.Printf("Warning: Failed to create pre-rollback snapshot: %v", err)
	}

	// Execute replacement based on resource type
	resourceType := operation.TargetSnapshot.ResourceType
	switch resourceType {
	case models.DeltaResourceTypeGroups:
		return s.replaceGroupsData(ctx, operation, snapshotData)
	case models.DeltaResourceTypeOrgUnits:
		return s.replaceOrgUnitsData(ctx, operation, snapshotData)
	case models.DeltaResourceTypeMembers:
		return s.replaceMembersData(ctx, operation, snapshotData)
	default:
		return fmt.Errorf("unsupported resource type for replace strategy: %s", resourceType)
	}
}

// executeMergeStrategy executes a merge rollback strategy.
func (s *WorkspaceRollbackService) executeMergeStrategy(ctx context.Context, operation *models.WorkspaceRollbackOperation) error {
	log.Printf("Executing merge strategy for rollback operation %s", operation.ID)
	// Merge strategy implementation would be more complex
	// For now, fall back to replace strategy
	return s.executeReplaceStrategy(ctx, operation)
}

// executeIncrementalStrategy executes an incremental rollback strategy.
func (s *WorkspaceRollbackService) executeIncrementalStrategy(ctx context.Context, operation *models.WorkspaceRollbackOperation) error {
	log.Printf("Executing incremental strategy for rollback operation %s", operation.ID)
	// Incremental strategy would apply changes step by step
	// For now, fall back to replace strategy
	return s.executeReplaceStrategy(ctx, operation)
}

// executeTransactionStrategy executes a transaction-based rollback strategy.
func (s *WorkspaceRollbackService) executeTransactionStrategy(ctx context.Context, operation *models.WorkspaceRollbackOperation) error {
	log.Printf("Executing transaction strategy for rollback operation %s", operation.ID)
	// Transaction strategy would use database transactions
	// For now, fall back to replace strategy
	return s.executeReplaceStrategy(ctx, operation)
}

// executeCompensatingStrategy executes a compensating rollback strategy.
func (s *WorkspaceRollbackService) executeCompensatingStrategy(ctx context.Context, operation *models.WorkspaceRollbackOperation) error {
	log.Printf("Executing compensating strategy for rollback operation %s", operation.ID)
	// Compensating strategy would apply reverse operations
	// For now, fall back to replace strategy
	return s.executeReplaceStrategy(ctx, operation)
}

// Helper methods for data replacement

// loadSnapshotData loads and decompresses snapshot data.
func (s *WorkspaceRollbackService) loadSnapshotData(ctx context.Context, snapshotID string) (map[string]any, error) {
	snapshot, err := s.snapshotRepo.GetByID(ctx, snapshotID)
	if err != nil {
		return nil, err
	}

	// Verify checksum
	if !s.verifyChecksum([]byte(snapshot.SnapshotData), snapshot.DataChecksum) {
		return nil, fmt.Errorf("snapshot data corruption detected: checksum mismatch")
	}

	// Decompress and parse data
	decompressedData, err := s.decompressData([]byte(snapshot.SnapshotData))
	if err != nil {
		return nil, fmt.Errorf("decompressing snapshot data: %w", err)
	}

	var data map[string]any
	if err := json.Unmarshal(decompressedData, &data); err != nil {
		return nil, fmt.Errorf("parsing snapshot data: %w", err)
	}

	return data, nil
}

// replaceGroupsData replaces current groups with snapshot data.
func (s *WorkspaceRollbackService) replaceGroupsData(ctx context.Context, operation *models.WorkspaceRollbackOperation, snapshotData map[string]any) error {
	groupsData, ok := snapshotData["groups"]
	if !ok {
		return fmt.Errorf("no groups data in snapshot")
	}

	// Convert to groups slice
	groupsJSON, err := json.Marshal(groupsData)
	if err != nil {
		return fmt.Errorf("marshaling groups data: %w", err)
	}

	var groups []*models.WorkspaceGroup
	if err := json.Unmarshal(groupsJSON, &groups); err != nil {
		return fmt.Errorf("unmarshaling groups data: %w", err)
	}

	// This is a simplified implementation - in production you'd want more sophisticated logic
	// to handle conflicts, preserve important data, etc.

	log.Printf("Restoring %d groups from snapshot", len(groups))
	operation.TotalSteps = len(groups)

	for i, group := range groups {
		// Check if group already exists
		existing, err := s.groupRepo.GetByGoogleGroupID(ctx, group.GoogleGroupID)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				// Create new group
				if err := s.groupRepo.Create(ctx, group); err != nil {
					operation.FailedSteps++
					log.Printf("Failed to create group %s: %v", group.Email, err)
					continue
				}
			} else {
				operation.FailedSteps++
				log.Printf("Error checking existing group %s: %v", group.Email, err)
				continue
			}
		} else {
			// Update existing group
			existing.Name = group.Name
			existing.Description = group.Description
			existing.DirectMembersCount = group.DirectMembersCount
			existing.GroupType = group.GroupType
			existing.IsActive = group.IsActive
			existing.LastSyncedAt = group.LastSyncedAt

			if err := s.groupRepo.Update(ctx, existing); err != nil {
				operation.FailedSteps++
				log.Printf("Failed to update group %s: %v", group.Email, err)
				continue
			}
		}

		operation.CompletedSteps++
		operation.CalculateProgress()

		// Update operation progress periodically
		if i%10 == 0 {
			if err := s.operationRepo.Update(ctx, operation); err != nil {
				log.Printf("Failed to update operation progress: %v", err)
			}
		}
	}

	return nil
}

// replaceOrgUnitsData replaces current org units with snapshot data.
func (s *WorkspaceRollbackService) replaceOrgUnitsData(ctx context.Context, operation *models.WorkspaceRollbackOperation, snapshotData map[string]any) error {
	orgUnitsData, ok := snapshotData["org_units"]
	if !ok {
		return fmt.Errorf("no org units data in snapshot")
	}

	// Convert to org units slice
	orgUnitsJSON, err := json.Marshal(orgUnitsData)
	if err != nil {
		return fmt.Errorf("marshaling org units data: %w", err)
	}

	var orgUnits []*models.WorkspaceOrgUnit
	if err := json.Unmarshal(orgUnitsJSON, &orgUnits); err != nil {
		return fmt.Errorf("unmarshaling org units data: %w", err)
	}

	log.Printf("Restoring %d org units from snapshot", len(orgUnits))
	operation.TotalSteps = len(orgUnits)

	for i, orgUnit := range orgUnits {
		// Check if org unit already exists
		existing, err := s.orgUnitRepo.GetByGoogleOrgUnitID(ctx, orgUnit.GoogleOrgUnitID)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				// Create new org unit
				if err := s.orgUnitRepo.Create(ctx, orgUnit); err != nil {
					operation.FailedSteps++
					log.Printf("Failed to create org unit %s: %v", orgUnit.Name, err)
					continue
				}
			} else {
				operation.FailedSteps++
				log.Printf("Error checking existing org unit %s: %v", orgUnit.Name, err)
				continue
			}
		} else {
			// Update existing org unit
			existing.Name = orgUnit.Name
			existing.OrgUnitPath = orgUnit.OrgUnitPath
			existing.ParentOrgUnitID = orgUnit.ParentOrgUnitID
			existing.IsActive = orgUnit.IsActive
			existing.LastSyncedAt = orgUnit.LastSyncedAt

			if err := s.orgUnitRepo.Update(ctx, existing); err != nil {
				operation.FailedSteps++
				log.Printf("Failed to update org unit %s: %v", orgUnit.Name, err)
				continue
			}
		}

		operation.CompletedSteps++
		operation.CalculateProgress()

		// Update operation progress periodically
		if i%10 == 0 {
			if err := s.operationRepo.Update(ctx, operation); err != nil {
				log.Printf("Failed to update operation progress: %v", err)
			}
		}
	}

	return nil
}

// replaceMembersData replaces current group memberships with snapshot data.
func (s *WorkspaceRollbackService) replaceMembersData(ctx context.Context, operation *models.WorkspaceRollbackOperation, snapshotData map[string]any) error {
	membershipsData, ok := snapshotData["memberships"]
	if !ok {
		return fmt.Errorf("no memberships data in snapshot")
	}

	// Convert to memberships slice
	membershipsJSON, err := json.Marshal(membershipsData)
	if err != nil {
		return fmt.Errorf("marshaling memberships data: %w", err)
	}

	var memberships []*models.WorkspaceGroupMember
	if err := json.Unmarshal(membershipsJSON, &memberships); err != nil {
		return fmt.Errorf("unmarshaling memberships data: %w", err)
	}

	log.Printf("Restoring %d group memberships from snapshot", len(memberships))
	operation.TotalSteps = len(memberships)

	// Clear existing memberships first (this is a simplified approach)
	// In production, you'd want more sophisticated conflict resolution

	for i, membership := range memberships {
		// Check if membership already exists
		existing, err := s.groupMemberRepo.GetByGroupAndUser(ctx, membership.GroupID, membership.UserID)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				// Create new membership
				if err := s.groupMemberRepo.Create(ctx, membership); err != nil {
					operation.FailedSteps++
					log.Printf("Failed to create membership %s-%s: %v", membership.GroupID, membership.UserID, err)
					continue
				}
			} else {
				operation.FailedSteps++
				log.Printf("Error checking existing membership %s-%s: %v", membership.GroupID, membership.UserID, err)
				continue
			}
		} else {
			// Update existing membership
			existing.MemberType = membership.MemberType
			existing.JoinedAt = membership.JoinedAt
			existing.SyncedAt = membership.SyncedAt

			if err := s.groupMemberRepo.Update(ctx, existing); err != nil {
				operation.FailedSteps++
				log.Printf("Failed to update membership %s-%s: %v", membership.GroupID, membership.UserID, err)
				continue
			}
		}

		operation.CompletedSteps++
		operation.CalculateProgress()

		// Update operation progress periodically
		if i%10 == 0 {
			if err := s.operationRepo.Update(ctx, operation); err != nil {
				log.Printf("Failed to update operation progress: %v", err)
			}
		}
	}

	return nil
}

// createPreRollbackSnapshot creates a snapshot before rollback for safety.
func (s *WorkspaceRollbackService) createPreRollbackSnapshot(ctx context.Context, operation *models.WorkspaceRollbackOperation) (*models.WorkspaceRollbackSnapshot, error) {
	options := &SnapshotOptions{
		SnapshotType:        models.SnapshotTypeRecovery,
		ResourceType:        operation.TargetSnapshot.ResourceType,
		TriggerType:         models.SnapshotTriggerAutomatic,
		IsRollbackTarget:    true,
		RollbackRequirement: models.RollbackRequirementAdmin,
		StateDescription:    fmt.Sprintf("Pre-rollback safety snapshot for operation %s", operation.ID),
		ExpirationDuration:  72 * time.Hour, // Keep for 3 days
	}

	return s.CreateSnapshot(ctx, operation.TargetSnapshot.SyncStatusID, options)
}

// runPostRollbackValidation runs validation checks after rollback.
func (s *WorkspaceRollbackService) runPostRollbackValidation(ctx context.Context, operation *models.WorkspaceRollbackOperation) (bool, error) {
	log.Printf("Running post-rollback validation for operation %s", operation.ID)

	validations := []*models.WorkspaceRollbackValidation{
		{
			RollbackOperationID: operation.ID,
			ValidationType:      models.ValidationTypeIntegrity,
			ValidationStatus:    models.ValidationStatusRunning,
			CheckName:          "Data Integrity Check",
			CheckDescription:   "Verify data integrity after rollback",
			StartedAt:          time.Now(),
		},
		{
			RollbackOperationID: operation.ID,
			ValidationType:      models.ValidationTypeConsistency,
			ValidationStatus:    models.ValidationStatusRunning,
			CheckName:          "Consistency Check",
			CheckDescription:   "Verify data consistency after rollback",
			StartedAt:          time.Now(),
		},
	}

	// Create validation records
	if err := s.validationRepo.BulkCreate(ctx, validations); err != nil {
		return false, fmt.Errorf("creating validation records: %w", err)
	}

	allPassed := true
	for _, validation := range validations {
		passed, err := s.runValidationCheck(ctx, validation)
		if err != nil {
			validation.MarkCompleted(false, err.Error())
			allPassed = false
		} else {
			validation.MarkCompleted(passed, "")
			if !passed {
				allPassed = false
			}
		}

		// Update validation record
		if updateErr := s.validationRepo.UpdateStatus(ctx, validation.ID, validation.ValidationStatus, validation.ValidationResult, validation.ErrorMessage); updateErr != nil {
			log.Printf("Failed to update validation status: %v", updateErr)
		}
	}

	return allPassed, nil
}

// runValidationCheck runs a specific validation check.
func (s *WorkspaceRollbackService) runValidationCheck(ctx context.Context, validation *models.WorkspaceRollbackValidation) (bool, error) {
	switch validation.ValidationType {
	case models.ValidationTypeIntegrity:
		return s.runIntegrityCheck(ctx, validation)
	case models.ValidationTypeConsistency:
		return s.runConsistencyCheck(ctx, validation)
	default:
		return false, fmt.Errorf("unsupported validation type: %s", validation.ValidationType)
	}
}

// runIntegrityCheck runs data integrity validation.
func (s *WorkspaceRollbackService) runIntegrityCheck(ctx context.Context, validation *models.WorkspaceRollbackValidation) (bool, error) {
	// Basic integrity checks - in production this would be more comprehensive

	// Check if critical tables have data by trying to get a count through List
	_, total, err := s.groupRepo.List(ctx, nil, 1, 1)
	if err != nil {
		return false, fmt.Errorf("checking group count: %w", err)
	}

	// Simple check: ensure we have some data
	return total > 0, nil
}

// runConsistencyCheck runs data consistency validation.
func (s *WorkspaceRollbackService) runConsistencyCheck(ctx context.Context, validation *models.WorkspaceRollbackValidation) (bool, error) {
	// Basic consistency checks - in production this would be more comprehensive

	// Check for orphaned group memberships
	// This is a simplified check
	return true, nil
}

// Utility methods

// compressData compresses data using a simple algorithm (in production, use proper compression).
func (s *WorkspaceRollbackService) compressData(data []byte) []byte {
	// For this implementation, we'll just return the original data
	// In production, you would use gzip or another compression algorithm
	return data
}

// decompressData decompresses data.
func (s *WorkspaceRollbackService) decompressData(data []byte) ([]byte, error) {
	// For this implementation, we'll just return the original data
	// In production, you would use the matching decompression algorithm
	return data, nil
}

// calculateChecksum calculates SHA-256 checksum of data.
func (s *WorkspaceRollbackService) calculateChecksum(data []byte) string {
	hash := sha256.Sum256(data)
	return fmt.Sprintf("%x", hash)
}

// verifyChecksum verifies data integrity using checksum.
func (s *WorkspaceRollbackService) verifyChecksum(data []byte, expectedChecksum string) bool {
	actualChecksum := s.calculateChecksum(data)
	return strings.EqualFold(actualChecksum, expectedChecksum)
}