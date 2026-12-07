package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// WorkspaceDeltaState tracks the state of delta synchronization for each resource type.
// This allows us to perform incremental syncs by remembering the last successful sync point.
type WorkspaceDeltaState struct {
	ID           string                     `json:"id" gorm:"type:uuid;primaryKey"`
	ResourceType WorkspaceDeltaResourceType `json:"resource_type" gorm:"size:20;uniqueIndex;not null"`

	// Delta sync tracking
	LastSyncToken    string     `json:"last_sync_token"`     // Google API sync token for incremental queries
	LastSyncTime     *time.Time `json:"last_sync_time"`      // Timestamp of last successful sync
	LastFullSyncTime *time.Time `json:"last_full_sync_time"` // Timestamp of last full sync

	// State management
	IsFullSyncRequired bool                    `json:"is_full_sync_required" gorm:"default:true"` // Whether a full sync is needed
	SyncState          WorkspaceDeltaSyncState `json:"sync_state" gorm:"size:20;default:'ready'"` // Current state
	ErrorCount         int                     `json:"error_count" gorm:"default:0"`              // Consecutive error count
	LastError          string                  `json:"last_error"`                                // Last error message

	// Metadata
	SyncDetails string    `json:"sync_details"` // JSON metadata about sync configuration
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// WorkspaceDeltaResourceType represents the type of workspace resource being synchronized.
type WorkspaceDeltaResourceType string

const (
	DeltaResourceTypeUsers    WorkspaceDeltaResourceType = "users"
	DeltaResourceTypeGroups   WorkspaceDeltaResourceType = "groups"
	DeltaResourceTypeOrgUnits WorkspaceDeltaResourceType = "org_units"
	DeltaResourceTypeMembers  WorkspaceDeltaResourceType = "members" // Group memberships
)

// WorkspaceDeltaSyncState represents the current state of a delta sync for a resource type.
type WorkspaceDeltaSyncState string

const (
	DeltaSyncStateReady      WorkspaceDeltaSyncState = "ready"       // Ready for delta sync
	DeltaSyncStateSyncing    WorkspaceDeltaSyncState = "syncing"     // Currently syncing
	DeltaSyncStateError      WorkspaceDeltaSyncState = "error"       // Error state requiring intervention
	DeltaSyncStateFullNeeded WorkspaceDeltaSyncState = "full_needed" // Full sync required
)

// BeforeCreate generates a UUID before creating a new workspace delta state.
func (wds *WorkspaceDeltaState) BeforeCreate(tx *gorm.DB) error {
	if wds.ID == "" {
		wds.ID = uuid.New().String()
	}
	return nil
}

// IsReady returns true if the resource is ready for delta sync.
func (wds *WorkspaceDeltaState) IsReady() bool {
	return wds.SyncState == DeltaSyncStateReady && !wds.IsFullSyncRequired
}

// RequiresFullSync returns true if a full sync is required.
func (wds *WorkspaceDeltaState) RequiresFullSync() bool {
	return wds.IsFullSyncRequired || wds.SyncState == DeltaSyncStateFullNeeded
}

// MarkSyncStarted marks the resource as currently syncing.
func (wds *WorkspaceDeltaState) MarkSyncStarted() {
	wds.SyncState = DeltaSyncStateSyncing
}

// MarkSyncCompleted marks a successful sync completion.
func (wds *WorkspaceDeltaState) MarkSyncCompleted(syncToken string, isFullSync bool) {
	now := time.Now()
	wds.SyncState = DeltaSyncStateReady
	wds.LastSyncToken = syncToken
	wds.LastSyncTime = &now
	wds.ErrorCount = 0
	wds.LastError = ""

	if isFullSync {
		wds.IsFullSyncRequired = false
		wds.LastFullSyncTime = &now
	}
}

// MarkSyncFailed marks a sync failure and increments error count.
func (wds *WorkspaceDeltaState) MarkSyncFailed(errorMessage string) {
	wds.SyncState = DeltaSyncStateError
	wds.ErrorCount++
	wds.LastError = errorMessage

	// After multiple failures, require a full sync
	if wds.ErrorCount >= 3 {
		wds.SyncState = DeltaSyncStateFullNeeded
		wds.IsFullSyncRequired = true
		wds.LastSyncToken = "" // Clear sync token to force full sync
	}
}

// RequiresFullSyncDueToAge returns true if too much time has passed since last full sync.
func (wds *WorkspaceDeltaState) RequiresFullSyncDueToAge(maxAge time.Duration) bool {
	if wds.LastFullSyncTime == nil {
		return true
	}
	return time.Since(*wds.LastFullSyncTime) > maxAge
}

// WorkspaceDeltaChange represents a single change detected during delta synchronization.
type WorkspaceDeltaChange struct {
	ID           string                     `json:"id" gorm:"type:uuid;primaryKey"`
	SyncStatusID string                     `json:"sync_status_id" gorm:"type:uuid;not null;index"`
	ResourceType WorkspaceDeltaResourceType `json:"resource_type" gorm:"size:20;not null"`
	ResourceID   string                     `json:"resource_id" gorm:"not null"` // Google ID of the changed resource
	ChangeType   WorkspaceDeltaChangeType   `json:"change_type" gorm:"size:20;not null"`

	// Change details
	ChangeData    string                      `json:"change_data"`                                     // JSON representation of the change
	ProcessedAt   *time.Time                  `json:"processed_at"`                                    // When the change was processed
	ProcessStatus WorkspaceDeltaProcessStatus `json:"process_status" gorm:"size:20;default:'pending'"` // Processing status
	ErrorMessage  string                      `json:"error_message"`                                   // Error message if processing failed

	// Metadata
	DetectedAt time.Time `json:"detected_at" gorm:"autoCreateTime"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	// Associations
	SyncStatus WorkspaceSyncStatus `json:"sync_status,omitempty" gorm:"foreignKey:SyncStatusID"`
}

// WorkspaceDeltaChangeType represents the type of change that occurred.
type WorkspaceDeltaChangeType string

const (
	DeltaChangeTypeCreated WorkspaceDeltaChangeType = "created"
	DeltaChangeTypeUpdated WorkspaceDeltaChangeType = "updated"
	DeltaChangeTypeDeleted WorkspaceDeltaChangeType = "deleted"
	DeltaChangeTypeMoved   WorkspaceDeltaChangeType = "moved" // For organizational unit moves
)

// WorkspaceDeltaProcessStatus represents the processing status of a delta change.
type WorkspaceDeltaProcessStatus string

const (
	DeltaProcessStatusPending   WorkspaceDeltaProcessStatus = "pending"
	DeltaProcessStatusProcessed WorkspaceDeltaProcessStatus = "processed"
	DeltaProcessStatusFailed    WorkspaceDeltaProcessStatus = "failed"
	DeltaProcessStatusSkipped   WorkspaceDeltaProcessStatus = "skipped" // Skipped due to business logic
)

// BeforeCreate generates a UUID before creating a new workspace delta change.
func (wdc *WorkspaceDeltaChange) BeforeCreate(tx *gorm.DB) error {
	if wdc.ID == "" {
		wdc.ID = uuid.New().String()
	}
	return nil
}

// IsProcessed returns true if the change has been successfully processed.
func (wdc *WorkspaceDeltaChange) IsProcessed() bool {
	return wdc.ProcessStatus == DeltaProcessStatusProcessed
}

// MarkProcessed marks the change as successfully processed.
func (wdc *WorkspaceDeltaChange) MarkProcessed() {
	now := time.Now()
	wdc.ProcessStatus = DeltaProcessStatusProcessed
	wdc.ProcessedAt = &now
	wdc.ErrorMessage = ""
}

// MarkFailed marks the change as failed to process.
func (wdc *WorkspaceDeltaChange) MarkFailed(errorMessage string) {
	wdc.ProcessStatus = DeltaProcessStatusFailed
	wdc.ErrorMessage = errorMessage
}

// MarkSkipped marks the change as skipped.
func (wdc *WorkspaceDeltaChange) MarkSkipped(reason string) {
	now := time.Now()
	wdc.ProcessStatus = DeltaProcessStatusSkipped
	wdc.ProcessedAt = &now
	wdc.ErrorMessage = reason
}

// WorkspaceDeltaSyncMetrics provides metrics about delta synchronization performance.
type WorkspaceDeltaSyncMetrics struct {
	ID           string                     `json:"id" gorm:"type:uuid;primaryKey"`
	SyncStatusID string                     `json:"sync_status_id" gorm:"type:uuid;not null;index"`
	ResourceType WorkspaceDeltaResourceType `json:"resource_type" gorm:"size:20;not null"`

	// Performance metrics
	DeltaQueryDuration time.Duration `json:"delta_query_duration"` // Time to query Google API
	ProcessingDuration time.Duration `json:"processing_duration"`  // Time to process changes
	TotalDuration      time.Duration `json:"total_duration"`       // Total sync time

	// Change counts
	ChangesDetected int `json:"changes_detected"` // Total changes detected
	ChangesCreated  int `json:"changes_created"`  // Resources created
	ChangesUpdated  int `json:"changes_updated"`  // Resources updated
	ChangesDeleted  int `json:"changes_deleted"`  // Resources deleted
	ChangesSkipped  int `json:"changes_skipped"`  // Changes skipped
	ChangesFailed   int `json:"changes_failed"`   // Changes that failed to process

	// Efficiency metrics
	PercentageSaved    float64 `json:"percentage_saved"`    // Percentage of work saved vs full sync
	ResourcesProcessed int     `json:"resources_processed"` // Total resources that would be in full sync
	ApiCallsSaved      int     `json:"api_calls_saved"`     // API calls saved vs full sync

	CreatedAt time.Time `json:"created_at"`

	// Associations
	SyncStatus WorkspaceSyncStatus `json:"sync_status,omitempty" gorm:"foreignKey:SyncStatusID"`
}

// BeforeCreate generates a UUID before creating new workspace delta sync metrics.
func (wdsm *WorkspaceDeltaSyncMetrics) BeforeCreate(tx *gorm.DB) error {
	if wdsm.ID == "" {
		wdsm.ID = uuid.New().String()
	}
	return nil
}

// CalculateEfficiency calculates the efficiency gain from delta sync vs full sync.
func (wdsm *WorkspaceDeltaSyncMetrics) CalculateEfficiency() {
	if wdsm.ResourcesProcessed > 0 {
		changesProcessed := wdsm.ChangesCreated + wdsm.ChangesUpdated + wdsm.ChangesDeleted
		wdsm.PercentageSaved = float64(wdsm.ResourcesProcessed-changesProcessed) / float64(wdsm.ResourcesProcessed) * 100

		// Estimate API calls saved (assuming 1 call per resource in full sync)
		wdsm.ApiCallsSaved = wdsm.ResourcesProcessed - changesProcessed
	}
}

// TableName returns the table name for WorkspaceDeltaChange.
func (WorkspaceDeltaChange) TableName() string {
	return "workspace_delta_changes"
}

// TableName returns the table name for WorkspaceDeltaSyncMetrics.
func (WorkspaceDeltaSyncMetrics) TableName() string {
	return "workspace_delta_sync_metrics"
}
