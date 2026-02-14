package repositories

import (
	"context"
	"time"

	"github.com/yourorg/gatekeeper/internal/models"
	"gorm.io/gorm"
)

// WorkspaceRollbackSnapshotFilter contains filters for listing snapshots.
type WorkspaceRollbackSnapshotFilter struct {
	SyncStatusID     *string
	SnapshotType     models.WorkspaceSnapshotType
	ResourceType     models.WorkspaceDeltaResourceType
	TriggerType      models.WorkspaceSnapshotTriggerType
	IsRollbackTarget *bool
	IsArchived       *bool
	IsExpired        *bool
	CreatedAfter     *time.Time
	CreatedBefore    *time.Time
}

// WorkspaceRollbackOperationFilter contains filters for listing rollback operations.
type WorkspaceRollbackOperationFilter struct {
	InitiatedBy       *string
	ApprovedBy        *string
	OperationStatus   models.WorkspaceRollbackOperationStatus
	OperationType     models.WorkspaceRollbackOperationType
	TargetSnapshotID  *string
	CreatedAfter      *time.Time
	CreatedBefore     *time.Time
	IsCompleted       *bool
	RequiresApproval  *bool
}

// WorkspaceRollbackSnapshotRepository defines the interface for snapshot data access.
type WorkspaceRollbackSnapshotRepository interface {
	Create(ctx context.Context, snapshot *models.WorkspaceRollbackSnapshot) error
	GetByID(ctx context.Context, id string) (*models.WorkspaceRollbackSnapshot, error)
	List(ctx context.Context, filter *WorkspaceRollbackSnapshotFilter, page, perPage int) ([]*models.WorkspaceRollbackSnapshot, int64, error)
	GetBySyncStatus(ctx context.Context, syncStatusID string, snapshotType models.WorkspaceSnapshotType) ([]*models.WorkspaceRollbackSnapshot, error)
	GetLatestByResourceType(ctx context.Context, resourceType models.WorkspaceDeltaResourceType, isRollbackTarget bool) (*models.WorkspaceRollbackSnapshot, error)
	GetChainFromSnapshot(ctx context.Context, snapshotID string, maxDepth int) ([]*models.WorkspaceRollbackSnapshot, error)
	MarkArchived(ctx context.Context, id string) error
	DeleteExpired(ctx context.Context, olderThan time.Time) (int64, error)
	Update(ctx context.Context, snapshot *models.WorkspaceRollbackSnapshot) error
	BulkCreate(ctx context.Context, snapshots []*models.WorkspaceRollbackSnapshot) error
}

// WorkspaceRollbackOperationRepository defines the interface for rollback operation data access.
type WorkspaceRollbackOperationRepository interface {
	Create(ctx context.Context, operation *models.WorkspaceRollbackOperation) error
	GetByID(ctx context.Context, id string) (*models.WorkspaceRollbackOperation, error)
	List(ctx context.Context, filter *WorkspaceRollbackOperationFilter, page, perPage int) ([]*models.WorkspaceRollbackOperation, int64, error)
	GetActive(ctx context.Context) ([]*models.WorkspaceRollbackOperation, error)
	GetPendingApproval(ctx context.Context) ([]*models.WorkspaceRollbackOperation, error)
	GetBySnapshot(ctx context.Context, snapshotID string) ([]*models.WorkspaceRollbackOperation, error)
	GetByUser(ctx context.Context, userID string, limit int) ([]*models.WorkspaceRollbackOperation, error)
	Update(ctx context.Context, operation *models.WorkspaceRollbackOperation) error
	Cancel(ctx context.Context, id string, reason string) error
}

// WorkspaceRollbackValidationRepository defines the interface for rollback validation data access.
type WorkspaceRollbackValidationRepository interface {
	Create(ctx context.Context, validation *models.WorkspaceRollbackValidation) error
	GetByID(ctx context.Context, id string) (*models.WorkspaceRollbackValidation, error)
	GetByOperation(ctx context.Context, operationID string) ([]*models.WorkspaceRollbackValidation, error)
	UpdateStatus(ctx context.Context, id string, status models.WorkspaceRollbackValidationStatus, result bool, message string) error
	BulkCreate(ctx context.Context, validations []*models.WorkspaceRollbackValidation) error
}

// WorkspaceRollbackAuditRepository defines the interface for rollback audit data access.
type WorkspaceRollbackAuditRepository interface {
	Create(ctx context.Context, entry *models.WorkspaceRollbackAuditEntry) error
	GetByOperation(ctx context.Context, operationID string) ([]*models.WorkspaceRollbackAuditEntry, error)
	GetByResource(ctx context.Context, resourceType models.WorkspaceDeltaResourceType, resourceID string) ([]*models.WorkspaceRollbackAuditEntry, error)
	List(ctx context.Context, filter *WorkspaceRollbackAuditFilter, page, perPage int) ([]*models.WorkspaceRollbackAuditEntry, int64, error)
	BulkCreate(ctx context.Context, entries []*models.WorkspaceRollbackAuditEntry) error
}

// WorkspaceRollbackAuditFilter contains filters for listing audit entries.
type WorkspaceRollbackAuditFilter struct {
	RollbackOperationID *string
	AuditAction         models.WorkspaceRollbackAuditAction
	ResourceType        models.WorkspaceDeltaResourceType
	ResourceID          *string
	PerformedBy         *string
	ActionResult        models.WorkspaceRollbackActionResult
	TimestampAfter      *time.Time
	TimestampBefore     *time.Time
}

// Implementations

// workspaceRollbackSnapshotRepository implements WorkspaceRollbackSnapshotRepository using GORM.
type workspaceRollbackSnapshotRepository struct {
	db *gorm.DB
}

// NewWorkspaceRollbackSnapshotRepository creates a new WorkspaceRollbackSnapshotRepository.
func NewWorkspaceRollbackSnapshotRepository(db *gorm.DB) WorkspaceRollbackSnapshotRepository {
	return &workspaceRollbackSnapshotRepository{db: db}
}

func (r *workspaceRollbackSnapshotRepository) Create(ctx context.Context, snapshot *models.WorkspaceRollbackSnapshot) error {
	return r.db.WithContext(ctx).Create(snapshot).Error
}

func (r *workspaceRollbackSnapshotRepository) GetByID(ctx context.Context, id string) (*models.WorkspaceRollbackSnapshot, error) {
	var snapshot models.WorkspaceRollbackSnapshot
	err := r.db.WithContext(ctx).
		Preload("SyncStatus").
		Preload("PreviousSnapshot").
		First(&snapshot, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &snapshot, nil
}

func (r *workspaceRollbackSnapshotRepository) List(ctx context.Context, filter *WorkspaceRollbackSnapshotFilter, page, perPage int) ([]*models.WorkspaceRollbackSnapshot, int64, error) {
	var snapshots []*models.WorkspaceRollbackSnapshot
	var total int64

	query := r.db.WithContext(ctx).Model(&models.WorkspaceRollbackSnapshot{})

	if filter != nil {
		if filter.SyncStatusID != nil {
			query = query.Where("sync_status_id = ?", *filter.SyncStatusID)
		}
		if filter.SnapshotType != "" {
			query = query.Where("snapshot_type = ?", filter.SnapshotType)
		}
		if filter.ResourceType != "" {
			query = query.Where("resource_type = ?", filter.ResourceType)
		}
		if filter.TriggerType != "" {
			query = query.Where("trigger_type = ?", filter.TriggerType)
		}
		if filter.IsRollbackTarget != nil {
			query = query.Where("is_rollback_target = ?", *filter.IsRollbackTarget)
		}
		if filter.IsArchived != nil {
			if *filter.IsArchived {
				query = query.Where("archived_at IS NOT NULL")
			} else {
				query = query.Where("archived_at IS NULL")
			}
		}
		if filter.IsExpired != nil {
			if *filter.IsExpired {
				query = query.Where("expires_at IS NOT NULL AND expires_at < NOW()")
			} else {
				query = query.Where("expires_at IS NULL OR expires_at > NOW()")
			}
		}
		if filter.CreatedAfter != nil {
			query = query.Where("created_at >= ?", *filter.CreatedAfter)
		}
		if filter.CreatedBefore != nil {
			query = query.Where("created_at <= ?", *filter.CreatedBefore)
		}
	}

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	if perPage > 0 {
		offset := (page - 1) * perPage
		query = query.Offset(offset).Limit(perPage)
	}

	err := query.
		Preload("SyncStatus").
		Preload("PreviousSnapshot").
		Order("created_at DESC").
		Find(&snapshots).Error

	return snapshots, total, err
}

func (r *workspaceRollbackSnapshotRepository) GetBySyncStatus(ctx context.Context, syncStatusID string, snapshotType models.WorkspaceSnapshotType) ([]*models.WorkspaceRollbackSnapshot, error) {
	var snapshots []*models.WorkspaceRollbackSnapshot
	query := r.db.WithContext(ctx).Where("sync_status_id = ?", syncStatusID)

	if snapshotType != "" {
		query = query.Where("snapshot_type = ?", snapshotType)
	}

	err := query.
		Preload("SyncStatus").
		Order("created_at DESC").
		Find(&snapshots).Error
	return snapshots, err
}

func (r *workspaceRollbackSnapshotRepository) GetLatestByResourceType(ctx context.Context, resourceType models.WorkspaceDeltaResourceType, isRollbackTarget bool) (*models.WorkspaceRollbackSnapshot, error) {
	var snapshot models.WorkspaceRollbackSnapshot
	query := r.db.WithContext(ctx).
		Where("resource_type = ? AND archived_at IS NULL", resourceType)

	if isRollbackTarget {
		query = query.Where("is_rollback_target = ?", isRollbackTarget)
	}

	err := query.
		Preload("SyncStatus").
		Order("created_at DESC").
		First(&snapshot).Error
	if err != nil {
		return nil, err
	}
	return &snapshot, nil
}

func (r *workspaceRollbackSnapshotRepository) GetChainFromSnapshot(ctx context.Context, snapshotID string, maxDepth int) ([]*models.WorkspaceRollbackSnapshot, error) {
	var snapshots []*models.WorkspaceRollbackSnapshot
	currentID := snapshotID

	for i := 0; i < maxDepth; i++ {
		var snapshot models.WorkspaceRollbackSnapshot
		err := r.db.WithContext(ctx).
			Preload("SyncStatus").
			Preload("PreviousSnapshot").
			First(&snapshot, "id = ?", currentID).Error
		if err != nil {
			if err == gorm.ErrRecordNotFound && i > 0 {
				break // End of chain
			}
			return nil, err
		}

		snapshots = append(snapshots, &snapshot)

		if snapshot.PreviousSnapshotID == nil {
			break // Reached beginning of chain
		}
		currentID = *snapshot.PreviousSnapshotID
	}

	return snapshots, nil
}

func (r *workspaceRollbackSnapshotRepository) MarkArchived(ctx context.Context, id string) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&models.WorkspaceRollbackSnapshot{}).
		Where("id = ?", id).
		Update("archived_at", now).Error
}

func (r *workspaceRollbackSnapshotRepository) DeleteExpired(ctx context.Context, olderThan time.Time) (int64, error) {
	result := r.db.WithContext(ctx).
		Where("expires_at IS NOT NULL AND expires_at < ?", olderThan).
		Delete(&models.WorkspaceRollbackSnapshot{})
	return result.RowsAffected, result.Error
}

func (r *workspaceRollbackSnapshotRepository) Update(ctx context.Context, snapshot *models.WorkspaceRollbackSnapshot) error {
	return r.db.WithContext(ctx).Save(snapshot).Error
}

func (r *workspaceRollbackSnapshotRepository) BulkCreate(ctx context.Context, snapshots []*models.WorkspaceRollbackSnapshot) error {
	if len(snapshots) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(snapshots, 100).Error
}

// workspaceRollbackOperationRepository implements WorkspaceRollbackOperationRepository using GORM.
type workspaceRollbackOperationRepository struct {
	db *gorm.DB
}

// NewWorkspaceRollbackOperationRepository creates a new WorkspaceRollbackOperationRepository.
func NewWorkspaceRollbackOperationRepository(db *gorm.DB) WorkspaceRollbackOperationRepository {
	return &workspaceRollbackOperationRepository{db: db}
}

func (r *workspaceRollbackOperationRepository) Create(ctx context.Context, operation *models.WorkspaceRollbackOperation) error {
	return r.db.WithContext(ctx).Create(operation).Error
}

func (r *workspaceRollbackOperationRepository) GetByID(ctx context.Context, id string) (*models.WorkspaceRollbackOperation, error) {
	var operation models.WorkspaceRollbackOperation
	err := r.db.WithContext(ctx).
		Preload("TargetSnapshot").
		Preload("TargetSnapshot.SyncStatus").
		Preload("Initiator").
		Preload("Approver").
		Preload("ValidationResults").
		Preload("AuditTrail").
		First(&operation, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &operation, nil
}

func (r *workspaceRollbackOperationRepository) List(ctx context.Context, filter *WorkspaceRollbackOperationFilter, page, perPage int) ([]*models.WorkspaceRollbackOperation, int64, error) {
	var operations []*models.WorkspaceRollbackOperation
	var total int64

	query := r.db.WithContext(ctx).Model(&models.WorkspaceRollbackOperation{})

	if filter != nil {
		if filter.InitiatedBy != nil {
			query = query.Where("initiated_by = ?", *filter.InitiatedBy)
		}
		if filter.ApprovedBy != nil {
			query = query.Where("approved_by = ?", *filter.ApprovedBy)
		}
		if filter.OperationStatus != "" {
			query = query.Where("operation_status = ?", filter.OperationStatus)
		}
		if filter.OperationType != "" {
			query = query.Where("operation_type = ?", filter.OperationType)
		}
		if filter.TargetSnapshotID != nil {
			query = query.Where("target_snapshot_id = ?", *filter.TargetSnapshotID)
		}
		if filter.CreatedAfter != nil {
			query = query.Where("initiated_at >= ?", *filter.CreatedAfter)
		}
		if filter.CreatedBefore != nil {
			query = query.Where("initiated_at <= ?", *filter.CreatedBefore)
		}
		if filter.IsCompleted != nil {
			if *filter.IsCompleted {
				query = query.Where("operation_status IN ?", []models.WorkspaceRollbackOperationStatus{
					models.RollbackStatusCompleted,
					models.RollbackStatusFailed,
					models.RollbackStatusCancelled,
				})
			} else {
				query = query.Where("operation_status NOT IN ?", []models.WorkspaceRollbackOperationStatus{
					models.RollbackStatusCompleted,
					models.RollbackStatusFailed,
					models.RollbackStatusCancelled,
				})
			}
		}
		if filter.RequiresApproval != nil && *filter.RequiresApproval {
			query = query.Where("operation_status = ?", models.RollbackStatusPending)
		}
	}

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	if perPage > 0 {
		offset := (page - 1) * perPage
		query = query.Offset(offset).Limit(perPage)
	}

	err := query.
		Preload("TargetSnapshot").
		Preload("Initiator").
		Preload("Approver").
		Order("initiated_at DESC").
		Find(&operations).Error

	return operations, total, err
}

func (r *workspaceRollbackOperationRepository) GetActive(ctx context.Context) ([]*models.WorkspaceRollbackOperation, error) {
	var operations []*models.WorkspaceRollbackOperation
	err := r.db.WithContext(ctx).
		Where("operation_status IN ?", []models.WorkspaceRollbackOperationStatus{
			models.RollbackStatusInProgress,
			models.RollbackStatusValidating,
			models.RollbackStatusPaused,
		}).
		Preload("TargetSnapshot").
		Preload("Initiator").
		Order("initiated_at DESC").
		Find(&operations).Error
	return operations, err
}

func (r *workspaceRollbackOperationRepository) GetPendingApproval(ctx context.Context) ([]*models.WorkspaceRollbackOperation, error) {
	var operations []*models.WorkspaceRollbackOperation
	err := r.db.WithContext(ctx).
		Where("operation_status = ?", models.RollbackStatusPending).
		Preload("TargetSnapshot").
		Preload("Initiator").
		Order("initiated_at ASC").
		Find(&operations).Error
	return operations, err
}

func (r *workspaceRollbackOperationRepository) GetBySnapshot(ctx context.Context, snapshotID string) ([]*models.WorkspaceRollbackOperation, error) {
	var operations []*models.WorkspaceRollbackOperation
	err := r.db.WithContext(ctx).
		Where("target_snapshot_id = ?", snapshotID).
		Preload("Initiator").
		Preload("Approver").
		Order("initiated_at DESC").
		Find(&operations).Error
	return operations, err
}

func (r *workspaceRollbackOperationRepository) GetByUser(ctx context.Context, userID string, limit int) ([]*models.WorkspaceRollbackOperation, error) {
	var operations []*models.WorkspaceRollbackOperation
	query := r.db.WithContext(ctx).
		Where("initiated_by = ? OR approved_by = ?", userID, userID).
		Preload("TargetSnapshot").
		Order("initiated_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&operations).Error
	return operations, err
}

func (r *workspaceRollbackOperationRepository) Update(ctx context.Context, operation *models.WorkspaceRollbackOperation) error {
	return r.db.WithContext(ctx).Save(operation).Error
}

func (r *workspaceRollbackOperationRepository) Cancel(ctx context.Context, id string, reason string) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&models.WorkspaceRollbackOperation{}).
		Where("id = ? AND operation_status NOT IN ?", id, []models.WorkspaceRollbackOperationStatus{
			models.RollbackStatusCompleted,
			models.RollbackStatusFailed,
			models.RollbackStatusCancelled,
		}).
		Updates(map[string]any{
			"operation_status": models.RollbackStatusCancelled,
			"completed_at":     now,
			"last_error":       reason,
			"updated_at":       now,
		}).Error
}

// workspaceRollbackValidationRepository implements WorkspaceRollbackValidationRepository using GORM.
type workspaceRollbackValidationRepository struct {
	db *gorm.DB
}

// NewWorkspaceRollbackValidationRepository creates a new WorkspaceRollbackValidationRepository.
func NewWorkspaceRollbackValidationRepository(db *gorm.DB) WorkspaceRollbackValidationRepository {
	return &workspaceRollbackValidationRepository{db: db}
}

func (r *workspaceRollbackValidationRepository) Create(ctx context.Context, validation *models.WorkspaceRollbackValidation) error {
	return r.db.WithContext(ctx).Create(validation).Error
}

func (r *workspaceRollbackValidationRepository) GetByID(ctx context.Context, id string) (*models.WorkspaceRollbackValidation, error) {
	var validation models.WorkspaceRollbackValidation
	err := r.db.WithContext(ctx).
		Preload("RollbackOperation").
		First(&validation, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &validation, nil
}

func (r *workspaceRollbackValidationRepository) GetByOperation(ctx context.Context, operationID string) ([]*models.WorkspaceRollbackValidation, error) {
	var validations []*models.WorkspaceRollbackValidation
	err := r.db.WithContext(ctx).
		Where("rollback_operation_id = ?", operationID).
		Order("started_at ASC").
		Find(&validations).Error
	return validations, err
}

func (r *workspaceRollbackValidationRepository) UpdateStatus(ctx context.Context, id string, status models.WorkspaceRollbackValidationStatus, result bool, message string) error {
	updates := map[string]any{
		"validation_status": status,
		"validation_result": result,
	}
	if message != "" {
		updates["error_message"] = message
	}
	if status == models.ValidationStatusPassed || status == models.ValidationStatusFailed {
		updates["completed_at"] = time.Now()
	}

	return r.db.WithContext(ctx).
		Model(&models.WorkspaceRollbackValidation{}).
		Where("id = ?", id).
		Updates(updates).Error
}

func (r *workspaceRollbackValidationRepository) BulkCreate(ctx context.Context, validations []*models.WorkspaceRollbackValidation) error {
	if len(validations) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(validations, 100).Error
}

// workspaceRollbackAuditRepository implements WorkspaceRollbackAuditRepository using GORM.
type workspaceRollbackAuditRepository struct {
	db *gorm.DB
}

// NewWorkspaceRollbackAuditRepository creates a new WorkspaceRollbackAuditRepository.
func NewWorkspaceRollbackAuditRepository(db *gorm.DB) WorkspaceRollbackAuditRepository {
	return &workspaceRollbackAuditRepository{db: db}
}

func (r *workspaceRollbackAuditRepository) Create(ctx context.Context, entry *models.WorkspaceRollbackAuditEntry) error {
	return r.db.WithContext(ctx).Create(entry).Error
}

func (r *workspaceRollbackAuditRepository) GetByOperation(ctx context.Context, operationID string) ([]*models.WorkspaceRollbackAuditEntry, error) {
	var entries []*models.WorkspaceRollbackAuditEntry
	err := r.db.WithContext(ctx).
		Where("rollback_operation_id = ?", operationID).
		Preload("PerformedByUser").
		Order("timestamp ASC, step_number ASC").
		Find(&entries).Error
	return entries, err
}

func (r *workspaceRollbackAuditRepository) GetByResource(ctx context.Context, resourceType models.WorkspaceDeltaResourceType, resourceID string) ([]*models.WorkspaceRollbackAuditEntry, error) {
	var entries []*models.WorkspaceRollbackAuditEntry
	err := r.db.WithContext(ctx).
		Where("resource_type = ? AND resource_id = ?", resourceType, resourceID).
		Preload("RollbackOperation").
		Preload("PerformedByUser").
		Order("timestamp DESC").
		Find(&entries).Error
	return entries, err
}

func (r *workspaceRollbackAuditRepository) List(ctx context.Context, filter *WorkspaceRollbackAuditFilter, page, perPage int) ([]*models.WorkspaceRollbackAuditEntry, int64, error) {
	var entries []*models.WorkspaceRollbackAuditEntry
	var total int64

	query := r.db.WithContext(ctx).Model(&models.WorkspaceRollbackAuditEntry{})

	if filter != nil {
		if filter.RollbackOperationID != nil {
			query = query.Where("rollback_operation_id = ?", *filter.RollbackOperationID)
		}
		if filter.AuditAction != "" {
			query = query.Where("audit_action = ?", filter.AuditAction)
		}
		if filter.ResourceType != "" {
			query = query.Where("resource_type = ?", filter.ResourceType)
		}
		if filter.ResourceID != nil {
			query = query.Where("resource_id = ?", *filter.ResourceID)
		}
		if filter.PerformedBy != nil {
			query = query.Where("performed_by = ?", *filter.PerformedBy)
		}
		if filter.ActionResult != "" {
			query = query.Where("action_result = ?", filter.ActionResult)
		}
		if filter.TimestampAfter != nil {
			query = query.Where("timestamp >= ?", *filter.TimestampAfter)
		}
		if filter.TimestampBefore != nil {
			query = query.Where("timestamp <= ?", *filter.TimestampBefore)
		}
	}

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	if perPage > 0 {
		offset := (page - 1) * perPage
		query = query.Offset(offset).Limit(perPage)
	}

	err := query.
		Preload("RollbackOperation").
		Preload("PerformedByUser").
		Order("timestamp DESC, step_number ASC").
		Find(&entries).Error

	return entries, total, err
}

func (r *workspaceRollbackAuditRepository) BulkCreate(ctx context.Context, entries []*models.WorkspaceRollbackAuditEntry) error {
	if len(entries) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(entries, 100).Error
}