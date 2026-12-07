package repositories

import (
	"context"
	"time"

	"github.com/yourorg/gatekeeper/internal/models"
	"gorm.io/gorm"
)

// WorkspaceDeltaStateFilter contains filters for listing workspace delta states.
type WorkspaceDeltaStateFilter struct {
	ResourceType     models.WorkspaceDeltaResourceType
	SyncState        models.WorkspaceDeltaSyncState
	RequiresFullSync *bool
	LastSyncAfter    *time.Time
	LastSyncBefore   *time.Time
}

// WorkspaceDeltaChangeFilter contains filters for listing workspace delta changes.
type WorkspaceDeltaChangeFilter struct {
	SyncStatusID  string
	ResourceType  models.WorkspaceDeltaResourceType
	ChangeType    models.WorkspaceDeltaChangeType
	ProcessStatus models.WorkspaceDeltaProcessStatus
	DetectedAfter *time.Time
}

// WorkspaceDeltaStateRepository defines the interface for workspace delta state data access.
type WorkspaceDeltaStateRepository interface {
	Create(ctx context.Context, state *models.WorkspaceDeltaState) error
	GetByID(ctx context.Context, id string) (*models.WorkspaceDeltaState, error)
	GetByResourceType(ctx context.Context, resourceType models.WorkspaceDeltaResourceType) (*models.WorkspaceDeltaState, error)
	Update(ctx context.Context, state *models.WorkspaceDeltaState) error
	List(ctx context.Context, filter *WorkspaceDeltaStateFilter) ([]*models.WorkspaceDeltaState, error)
	Delete(ctx context.Context, id string) error

	// Delta sync specific methods
	GetReadyForDeltaSync(ctx context.Context) ([]*models.WorkspaceDeltaState, error)
	GetRequiringFullSync(ctx context.Context) ([]*models.WorkspaceDeltaState, error)
	InitializeResourceType(ctx context.Context, resourceType models.WorkspaceDeltaResourceType) (*models.WorkspaceDeltaState, error)
	ResetSyncToken(ctx context.Context, resourceType models.WorkspaceDeltaResourceType) error
}

// WorkspaceDeltaChangeRepository defines the interface for workspace delta change data access.
type WorkspaceDeltaChangeRepository interface {
	Create(ctx context.Context, change *models.WorkspaceDeltaChange) error
	GetByID(ctx context.Context, id string) (*models.WorkspaceDeltaChange, error)
	Update(ctx context.Context, change *models.WorkspaceDeltaChange) error
	List(ctx context.Context, filter *WorkspaceDeltaChangeFilter, page, perPage int) ([]*models.WorkspaceDeltaChange, int64, error)
	Delete(ctx context.Context, id string) error
	BulkCreate(ctx context.Context, changes []*models.WorkspaceDeltaChange) error

	// Change processing methods
	GetPendingChanges(ctx context.Context, syncStatusID string) ([]*models.WorkspaceDeltaChange, error)
	GetFailedChanges(ctx context.Context, syncStatusID string) ([]*models.WorkspaceDeltaChange, error)
	MarkChangesProcessed(ctx context.Context, changeIDs []string) error
	GetChangesCountBySyncStatus(ctx context.Context, syncStatusID string) (map[models.WorkspaceDeltaProcessStatus]int, error)
}

// WorkspaceDeltaSyncMetricsRepository defines the interface for workspace delta sync metrics data access.
type WorkspaceDeltaSyncMetricsRepository interface {
	Create(ctx context.Context, metrics *models.WorkspaceDeltaSyncMetrics) error
	GetByID(ctx context.Context, id string) (*models.WorkspaceDeltaSyncMetrics, error)
	GetBySyncStatus(ctx context.Context, syncStatusID string) ([]*models.WorkspaceDeltaSyncMetrics, error)
	Update(ctx context.Context, metrics *models.WorkspaceDeltaSyncMetrics) error
	Delete(ctx context.Context, id string) error

	// Analytics methods
	GetMetricsByResourceType(ctx context.Context, resourceType models.WorkspaceDeltaResourceType, since time.Time) ([]*models.WorkspaceDeltaSyncMetrics, error)
	GetAverageEfficiency(ctx context.Context, resourceType models.WorkspaceDeltaResourceType, since time.Time) (float64, error)
}

// workspaceDeltaStateRepository implements WorkspaceDeltaStateRepository using GORM.
type workspaceDeltaStateRepository struct {
	db *gorm.DB
}

// NewWorkspaceDeltaStateRepository creates a new WorkspaceDeltaStateRepository.
func NewWorkspaceDeltaStateRepository(db *gorm.DB) WorkspaceDeltaStateRepository {
	return &workspaceDeltaStateRepository{db: db}
}

func (r *workspaceDeltaStateRepository) Create(ctx context.Context, state *models.WorkspaceDeltaState) error {
	return r.db.WithContext(ctx).Create(state).Error
}

func (r *workspaceDeltaStateRepository) GetByID(ctx context.Context, id string) (*models.WorkspaceDeltaState, error) {
	var state models.WorkspaceDeltaState
	err := r.db.WithContext(ctx).First(&state, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &state, nil
}

func (r *workspaceDeltaStateRepository) GetByResourceType(ctx context.Context, resourceType models.WorkspaceDeltaResourceType) (*models.WorkspaceDeltaState, error) {
	var state models.WorkspaceDeltaState
	err := r.db.WithContext(ctx).First(&state, "resource_type = ?", resourceType).Error
	if err != nil {
		return nil, err
	}
	return &state, nil
}

func (r *workspaceDeltaStateRepository) Update(ctx context.Context, state *models.WorkspaceDeltaState) error {
	return r.db.WithContext(ctx).Save(state).Error
}

func (r *workspaceDeltaStateRepository) List(ctx context.Context, filter *WorkspaceDeltaStateFilter) ([]*models.WorkspaceDeltaState, error) {
	var states []*models.WorkspaceDeltaState
	query := r.db.WithContext(ctx).Model(&models.WorkspaceDeltaState{})

	if filter != nil {
		if filter.ResourceType != "" {
			query = query.Where("resource_type = ?", filter.ResourceType)
		}
		if filter.SyncState != "" {
			query = query.Where("sync_state = ?", filter.SyncState)
		}
		if filter.RequiresFullSync != nil {
			query = query.Where("is_full_sync_required = ?", *filter.RequiresFullSync)
		}
		if filter.LastSyncAfter != nil {
			query = query.Where("last_sync_time > ?", *filter.LastSyncAfter)
		}
		if filter.LastSyncBefore != nil {
			query = query.Where("last_sync_time < ?", *filter.LastSyncBefore)
		}
	}

	err := query.Find(&states).Error
	return states, err
}

func (r *workspaceDeltaStateRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.WorkspaceDeltaState{}, "id = ?", id).Error
}

func (r *workspaceDeltaStateRepository) GetReadyForDeltaSync(ctx context.Context) ([]*models.WorkspaceDeltaState, error) {
	var states []*models.WorkspaceDeltaState
	err := r.db.WithContext(ctx).
		Where("sync_state = ? AND is_full_sync_required = ?", models.DeltaSyncStateReady, false).
		Where("last_sync_token != ''").
		Find(&states).Error
	return states, err
}

func (r *workspaceDeltaStateRepository) GetRequiringFullSync(ctx context.Context) ([]*models.WorkspaceDeltaState, error) {
	var states []*models.WorkspaceDeltaState
	err := r.db.WithContext(ctx).
		Where("is_full_sync_required = ? OR sync_state = ?", true, models.DeltaSyncStateFullNeeded).
		Find(&states).Error
	return states, err
}

func (r *workspaceDeltaStateRepository) InitializeResourceType(ctx context.Context, resourceType models.WorkspaceDeltaResourceType) (*models.WorkspaceDeltaState, error) {
	state := &models.WorkspaceDeltaState{
		ResourceType:       resourceType,
		IsFullSyncRequired: true,
		SyncState:          models.DeltaSyncStateReady,
		ErrorCount:         0,
	}

	err := r.db.WithContext(ctx).FirstOrCreate(state, models.WorkspaceDeltaState{ResourceType: resourceType}).Error
	return state, err
}

func (r *workspaceDeltaStateRepository) ResetSyncToken(ctx context.Context, resourceType models.WorkspaceDeltaResourceType) error {
	return r.db.WithContext(ctx).
		Model(&models.WorkspaceDeltaState{}).
		Where("resource_type = ?", resourceType).
		Updates(map[string]interface{}{
			"last_sync_token":       "",
			"is_full_sync_required": true,
			"sync_state":            models.DeltaSyncStateReady,
			"error_count":           0,
			"last_error":            "",
		}).Error
}

// workspaceDeltaChangeRepository implements WorkspaceDeltaChangeRepository using GORM.
type workspaceDeltaChangeRepository struct {
	db *gorm.DB
}

// NewWorkspaceDeltaChangeRepository creates a new WorkspaceDeltaChangeRepository.
func NewWorkspaceDeltaChangeRepository(db *gorm.DB) WorkspaceDeltaChangeRepository {
	return &workspaceDeltaChangeRepository{db: db}
}

func (r *workspaceDeltaChangeRepository) Create(ctx context.Context, change *models.WorkspaceDeltaChange) error {
	return r.db.WithContext(ctx).Create(change).Error
}

func (r *workspaceDeltaChangeRepository) GetByID(ctx context.Context, id string) (*models.WorkspaceDeltaChange, error) {
	var change models.WorkspaceDeltaChange
	err := r.db.WithContext(ctx).
		Preload("SyncStatus").
		First(&change, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &change, nil
}

func (r *workspaceDeltaChangeRepository) Update(ctx context.Context, change *models.WorkspaceDeltaChange) error {
	return r.db.WithContext(ctx).Save(change).Error
}

func (r *workspaceDeltaChangeRepository) List(ctx context.Context, filter *WorkspaceDeltaChangeFilter, page, perPage int) ([]*models.WorkspaceDeltaChange, int64, error) {
	var changes []*models.WorkspaceDeltaChange
	var total int64
	query := r.db.WithContext(ctx).Model(&models.WorkspaceDeltaChange{})

	if filter != nil {
		if filter.SyncStatusID != "" {
			query = query.Where("sync_status_id = ?", filter.SyncStatusID)
		}
		if filter.ResourceType != "" {
			query = query.Where("resource_type = ?", filter.ResourceType)
		}
		if filter.ChangeType != "" {
			query = query.Where("change_type = ?", filter.ChangeType)
		}
		if filter.ProcessStatus != "" {
			query = query.Where("process_status = ?", filter.ProcessStatus)
		}
		if filter.DetectedAfter != nil {
			query = query.Where("detected_at > ?", *filter.DetectedAfter)
		}
	}

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	if page > 0 && perPage > 0 {
		offset := (page - 1) * perPage
		query = query.Offset(offset).Limit(perPage)
	}

	err := query.Preload("SyncStatus").Order("detected_at DESC").Find(&changes).Error
	return changes, total, err
}

func (r *workspaceDeltaChangeRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.WorkspaceDeltaChange{}, "id = ?", id).Error
}

func (r *workspaceDeltaChangeRepository) BulkCreate(ctx context.Context, changes []*models.WorkspaceDeltaChange) error {
	if len(changes) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(changes, 100).Error
}

func (r *workspaceDeltaChangeRepository) GetPendingChanges(ctx context.Context, syncStatusID string) ([]*models.WorkspaceDeltaChange, error) {
	var changes []*models.WorkspaceDeltaChange
	err := r.db.WithContext(ctx).
		Where("sync_status_id = ? AND process_status = ?", syncStatusID, models.DeltaProcessStatusPending).
		Order("detected_at ASC").
		Find(&changes).Error
	return changes, err
}

func (r *workspaceDeltaChangeRepository) GetFailedChanges(ctx context.Context, syncStatusID string) ([]*models.WorkspaceDeltaChange, error) {
	var changes []*models.WorkspaceDeltaChange
	err := r.db.WithContext(ctx).
		Where("sync_status_id = ? AND process_status = ?", syncStatusID, models.DeltaProcessStatusFailed).
		Order("detected_at ASC").
		Find(&changes).Error
	return changes, err
}

func (r *workspaceDeltaChangeRepository) MarkChangesProcessed(ctx context.Context, changeIDs []string) error {
	if len(changeIDs) == 0 {
		return nil
	}
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&models.WorkspaceDeltaChange{}).
		Where("id IN ?", changeIDs).
		Updates(map[string]interface{}{
			"process_status": models.DeltaProcessStatusProcessed,
			"processed_at":   now,
			"error_message":  "",
		}).Error
}

func (r *workspaceDeltaChangeRepository) GetChangesCountBySyncStatus(ctx context.Context, syncStatusID string) (map[models.WorkspaceDeltaProcessStatus]int, error) {
	var results []struct {
		ProcessStatus models.WorkspaceDeltaProcessStatus
		Count         int
	}

	err := r.db.WithContext(ctx).
		Model(&models.WorkspaceDeltaChange{}).
		Where("sync_status_id = ?", syncStatusID).
		Select("process_status, COUNT(*) as count").
		Group("process_status").
		Find(&results).Error

	if err != nil {
		return nil, err
	}

	counts := make(map[models.WorkspaceDeltaProcessStatus]int)
	for _, result := range results {
		counts[result.ProcessStatus] = result.Count
	}

	return counts, nil
}

// workspaceDeltaSyncMetricsRepository implements WorkspaceDeltaSyncMetricsRepository using GORM.
type workspaceDeltaSyncMetricsRepository struct {
	db *gorm.DB
}

// NewWorkspaceDeltaSyncMetricsRepository creates a new WorkspaceDeltaSyncMetricsRepository.
func NewWorkspaceDeltaSyncMetricsRepository(db *gorm.DB) WorkspaceDeltaSyncMetricsRepository {
	return &workspaceDeltaSyncMetricsRepository{db: db}
}

func (r *workspaceDeltaSyncMetricsRepository) Create(ctx context.Context, metrics *models.WorkspaceDeltaSyncMetrics) error {
	return r.db.WithContext(ctx).Create(metrics).Error
}

func (r *workspaceDeltaSyncMetricsRepository) GetByID(ctx context.Context, id string) (*models.WorkspaceDeltaSyncMetrics, error) {
	var metrics models.WorkspaceDeltaSyncMetrics
	err := r.db.WithContext(ctx).
		Preload("SyncStatus").
		First(&metrics, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &metrics, nil
}

func (r *workspaceDeltaSyncMetricsRepository) GetBySyncStatus(ctx context.Context, syncStatusID string) ([]*models.WorkspaceDeltaSyncMetrics, error) {
	var metrics []*models.WorkspaceDeltaSyncMetrics
	err := r.db.WithContext(ctx).
		Where("sync_status_id = ?", syncStatusID).
		Find(&metrics).Error
	return metrics, err
}

func (r *workspaceDeltaSyncMetricsRepository) Update(ctx context.Context, metrics *models.WorkspaceDeltaSyncMetrics) error {
	return r.db.WithContext(ctx).Save(metrics).Error
}

func (r *workspaceDeltaSyncMetricsRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.WorkspaceDeltaSyncMetrics{}, "id = ?", id).Error
}

func (r *workspaceDeltaSyncMetricsRepository) GetMetricsByResourceType(ctx context.Context, resourceType models.WorkspaceDeltaResourceType, since time.Time) ([]*models.WorkspaceDeltaSyncMetrics, error) {
	var metrics []*models.WorkspaceDeltaSyncMetrics
	err := r.db.WithContext(ctx).
		Where("resource_type = ? AND created_at > ?", resourceType, since).
		Order("created_at DESC").
		Find(&metrics).Error
	return metrics, err
}

func (r *workspaceDeltaSyncMetricsRepository) GetAverageEfficiency(ctx context.Context, resourceType models.WorkspaceDeltaResourceType, since time.Time) (float64, error) {
	var result struct {
		AverageEfficiency float64
	}

	err := r.db.WithContext(ctx).
		Model(&models.WorkspaceDeltaSyncMetrics{}).
		Where("resource_type = ? AND created_at > ?", resourceType, since).
		Select("AVG(percentage_saved) as average_efficiency").
		Scan(&result).Error

	return result.AverageEfficiency, err
}
