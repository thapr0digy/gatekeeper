package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// WorkspaceRollbackSnapshot represents a state snapshot that can be used for rollback operations.
type WorkspaceRollbackSnapshot struct {
	ID                  string                       `json:"id" gorm:"type:uuid;primaryKey"`
	SyncStatusID        string                       `json:"sync_status_id" gorm:"type:uuid;not null;index"`
	SnapshotType        WorkspaceSnapshotType        `json:"snapshot_type" gorm:"size:30;not null"`
	ResourceType        WorkspaceDeltaResourceType   `json:"resource_type" gorm:"size:20;not null"`
	TriggerType         WorkspaceSnapshotTriggerType `json:"trigger_type" gorm:"size:20;not null"`

	// Snapshot data
	SnapshotData        string                       `json:"snapshot_data"`              // JSON compressed snapshot of the state
	DataChecksum        string                       `json:"data_checksum" gorm:"size:64"` // SHA-256 checksum for integrity
	CompressedSize      int64                        `json:"compressed_size"`            // Size in bytes of compressed data
	UncompressedSize    int64                        `json:"uncompressed_size"`          // Size in bytes before compression
	CompressionRatio    float64                      `json:"compression_ratio"`          // Compression efficiency

	// State metadata
	RecordCount         int                          `json:"record_count"`               // Number of records in snapshot
	StateDescription    string                       `json:"state_description"`          // Human readable description
	DeltaToken          string                       `json:"delta_token"`                // Google sync token at time of snapshot
	PreviousSnapshotID  *string                      `json:"previous_snapshot_id" gorm:"type:uuid"`       // Link to previous snapshot for chain

	// Rollback metadata
	IsRollbackTarget    bool                         `json:"is_rollback_target" gorm:"default:false"` // Whether this can be rolled back to
	RollbackRequirement WorkspaceRollbackRequirement `json:"rollback_requirement" gorm:"size:20"`      // Requirement level for rollback

	// Lifecycle tracking
	CreatedAt           time.Time                    `json:"created_at"`
	ExpiresAt           *time.Time                   `json:"expires_at"`                 // When snapshot expires and can be cleaned up
	ArchivedAt          *time.Time                   `json:"archived_at"`                // When snapshot was archived

	// Associations
	SyncStatus          WorkspaceSyncStatus          `json:"sync_status" gorm:"foreignKey:SyncStatusID"`
	PreviousSnapshot    *WorkspaceRollbackSnapshot   `json:"previous_snapshot,omitempty" gorm:"foreignKey:PreviousSnapshotID"`
	SubsequentSnapshots []WorkspaceRollbackSnapshot  `json:"subsequent_snapshots,omitempty" gorm:"foreignKey:PreviousSnapshotID"`
	RollbackOperations  []WorkspaceRollbackOperation `json:"rollback_operations,omitempty" gorm:"foreignKey:TargetSnapshotID"`
}

// WorkspaceSnapshotType represents the type of snapshot.
type WorkspaceSnapshotType string

const (
	SnapshotTypePreSync         WorkspaceSnapshotType = "pre_sync"         // Before sync operation
	SnapshotTypePostSync        WorkspaceSnapshotType = "post_sync"        // After successful sync
	SnapshotTypeConflictState   WorkspaceSnapshotType = "conflict_state"   // When conflicts detected
	SnapshotTypeManual          WorkspaceSnapshotType = "manual"           // Manually triggered
	SnapshotTypeMilestone       WorkspaceSnapshotType = "milestone"        // Important milestones
	SnapshotTypeScheduled       WorkspaceSnapshotType = "scheduled"        // Scheduled automatic snapshots
	SnapshotTypeRecovery        WorkspaceSnapshotType = "recovery"         // Recovery point before risky operations
)

// WorkspaceSnapshotTriggerType represents what triggered the snapshot.
type WorkspaceSnapshotTriggerType string

const (
	SnapshotTriggerAutomatic   WorkspaceSnapshotTriggerType = "automatic"   // Automatically triggered by system
	SnapshotTriggerManual      WorkspaceSnapshotTriggerType = "manual"      // Manually triggered by user
	SnapshotTriggerScheduled   WorkspaceSnapshotTriggerType = "scheduled"   // Triggered by schedule
	SnapshotTriggerConflict    WorkspaceSnapshotTriggerType = "conflict"    // Triggered by conflict detection
	SnapshotTriggerError       WorkspaceSnapshotTriggerType = "error"       // Triggered by error condition
	SnapshotTriggerMilestone   WorkspaceSnapshotTriggerType = "milestone"   // Triggered at milestone
)

// WorkspaceRollbackRequirement represents the level of authorization required for rollback.
type WorkspaceRollbackRequirement string

const (
	RollbackRequirementNone     WorkspaceRollbackRequirement = "none"      // No special requirements
	RollbackRequirementApproval WorkspaceRollbackRequirement = "approval"  // Requires approval
	RollbackRequirementAdmin    WorkspaceRollbackRequirement = "admin"     // Requires admin privileges
	RollbackRequirementCritical WorkspaceRollbackRequirement = "critical"  // Requires critical approval workflow
)

// BeforeCreate generates a UUID before creating a new workspace rollback snapshot.
func (wrs *WorkspaceRollbackSnapshot) BeforeCreate(tx *gorm.DB) error {
	if wrs.ID == "" {
		wrs.ID = uuid.New().String()
	}
	return nil
}

// CalculateCompressionRatio calculates the compression ratio.
func (wrs *WorkspaceRollbackSnapshot) CalculateCompressionRatio() {
	if wrs.UncompressedSize > 0 {
		wrs.CompressionRatio = 1.0 - (float64(wrs.CompressedSize) / float64(wrs.UncompressedSize))
	}
}

// IsExpired returns true if the snapshot has expired.
func (wrs *WorkspaceRollbackSnapshot) IsExpired() bool {
	if wrs.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*wrs.ExpiresAt)
}

// IsArchived returns true if the snapshot has been archived.
func (wrs *WorkspaceRollbackSnapshot) IsArchived() bool {
	return wrs.ArchivedAt != nil
}

// CanRollbackTo returns true if this snapshot can be used as a rollback target.
func (wrs *WorkspaceRollbackSnapshot) CanRollbackTo() bool {
	return wrs.IsRollbackTarget && !wrs.IsExpired() && !wrs.IsArchived()
}

// GetSnapshotDataAsMap returns snapshot data as a map.
func (wrs *WorkspaceRollbackSnapshot) GetSnapshotDataAsMap() (map[string]any, error) {
	if wrs.SnapshotData == "" {
		return nil, nil
	}
	var data map[string]any
	err := json.Unmarshal([]byte(wrs.SnapshotData), &data)
	return data, err
}

// MarkArchived marks the snapshot as archived.
func (wrs *WorkspaceRollbackSnapshot) MarkArchived() {
	now := time.Now()
	wrs.ArchivedAt = &now
}

// WorkspaceRollbackOperation represents a rollback operation.
type WorkspaceRollbackOperation struct {
	ID                    string                           `json:"id" gorm:"type:uuid;primaryKey"`
	TargetSnapshotID      string                           `json:"target_snapshot_id" gorm:"type:uuid;not null;index"`
	InitiatedBy           string                           `json:"initiated_by" gorm:"type:uuid;not null;index"`
	ApprovedBy            *string                          `json:"approved_by" gorm:"type:uuid"`
	OperationStatus       WorkspaceRollbackOperationStatus `json:"operation_status" gorm:"size:20;not null"`
	OperationType         WorkspaceRollbackOperationType   `json:"operation_type" gorm:"size:30;not null"`

	// Operation details
	RollbackStrategy      WorkspaceRollbackStrategy        `json:"rollback_strategy" gorm:"size:30;not null"`
	ResourcesAffected     []string                         `json:"resources_affected" gorm:"type:text[]"`      // Array of resource IDs
	ConflictResolution    WorkspaceConflictResolutionStrategy `json:"conflict_resolution" gorm:"size:30"`     // How to handle conflicts during rollback
	DryRun               bool                              `json:"dry_run" gorm:"default:false"`               // Whether this is a test run
	ForceRollback        bool                              `json:"force_rollback" gorm:"default:false"`        // Whether to ignore safety checks

	// Progress tracking
	TotalSteps           int                               `json:"total_steps" gorm:"default:0"`               // Total rollback steps
	CompletedSteps       int                               `json:"completed_steps" gorm:"default:0"`           // Completed steps
	FailedSteps          int                               `json:"failed_steps" gorm:"default:0"`              // Failed steps
	ProgressPercentage   float64                           `json:"progress_percentage" gorm:"default:0"`       // Overall progress
	EstimatedDuration    time.Duration                     `json:"estimated_duration"`                         // Estimated time to complete
	ActualDuration       time.Duration                     `json:"actual_duration"`                            // Actual time taken

	// Error tracking
	ErrorCount           int                               `json:"error_count" gorm:"default:0"`               // Number of errors encountered
	LastError            string                            `json:"last_error"`                                  // Last error message
	ErrorDetails         string                            `json:"error_details"`                              // Detailed error information (JSON)

	// Rollback results
	ResultSummary        string                            `json:"result_summary"`                             // Summary of rollback results
	DataChanges          string                            `json:"data_changes"`                               // JSON record of what was changed
	ConflictsDetected    int                               `json:"conflicts_detected" gorm:"default:0"`       // Number of conflicts during rollback
	ConflictsResolved    int                               `json:"conflicts_resolved" gorm:"default:0"`       // Number of conflicts resolved

	// Validation and safety
	PreRollbackChecksum  string                            `json:"pre_rollback_checksum"`                      // Checksum before rollback
	PostRollbackChecksum string                            `json:"post_rollback_checksum"`                     // Checksum after rollback
	ValidationPassed     bool                              `json:"validation_passed" gorm:"default:false"`    // Whether post-rollback validation passed
	SafetyChecksPassed   bool                              `json:"safety_checks_passed" gorm:"default:false"` // Whether safety checks passed

	// Timing
	InitiatedAt          time.Time                         `json:"initiated_at" gorm:"autoCreateTime"`
	ApprovedAt           *time.Time                        `json:"approved_at"`
	StartedAt            *time.Time                        `json:"started_at"`
	CompletedAt          *time.Time                        `json:"completed_at"`
	UpdatedAt            time.Time                         `json:"updated_at"`

	// Associations
	TargetSnapshot       WorkspaceRollbackSnapshot         `json:"target_snapshot" gorm:"foreignKey:TargetSnapshotID"`
	Initiator            User                             `json:"initiator" gorm:"foreignKey:InitiatedBy"`
	Approver             *User                            `json:"approver,omitempty" gorm:"foreignKey:ApprovedBy"`
	ValidationResults    []WorkspaceRollbackValidation     `json:"validation_results,omitempty" gorm:"foreignKey:RollbackOperationID"`
	AuditTrail          []WorkspaceRollbackAuditEntry     `json:"audit_trail,omitempty" gorm:"foreignKey:RollbackOperationID"`
}

// WorkspaceRollbackOperationStatus represents the status of a rollback operation.
type WorkspaceRollbackOperationStatus string

const (
	RollbackStatusPending     WorkspaceRollbackOperationStatus = "pending"      // Awaiting approval
	RollbackStatusApproved    WorkspaceRollbackOperationStatus = "approved"     // Approved, ready to execute
	RollbackStatusInProgress  WorkspaceRollbackOperationStatus = "in_progress"  // Currently executing
	RollbackStatusCompleted   WorkspaceRollbackOperationStatus = "completed"    // Successfully completed
	RollbackStatusFailed      WorkspaceRollbackOperationStatus = "failed"       // Failed to complete
	RollbackStatusCancelled   WorkspaceRollbackOperationStatus = "cancelled"    // Cancelled before execution
	RollbackStatusPaused      WorkspaceRollbackOperationStatus = "paused"       // Paused for manual intervention
	RollbackStatusValidating  WorkspaceRollbackOperationStatus = "validating"   // Running post-rollback validation
)

// WorkspaceRollbackOperationType represents the type of rollback operation.
type WorkspaceRollbackOperationType string

const (
	RollbackTypeComplete    WorkspaceRollbackOperationType = "complete"      // Complete rollback to snapshot
	RollbackTypePartial     WorkspaceRollbackOperationType = "partial"       // Partial rollback of specific resources
	RollbackTypeIncremental WorkspaceRollbackOperationType = "incremental"   // Incremental rollback steps
	RollbackTypeTransaction WorkspaceRollbackOperationType = "transaction"   // Transaction-level rollback
	RollbackTypeConflict    WorkspaceRollbackOperationType = "conflict"      // Rollback to resolve conflicts
	RollbackTypeEmergency   WorkspaceRollbackOperationType = "emergency"     // Emergency rollback
)

// WorkspaceRollbackStrategy represents the strategy for performing rollback.
type WorkspaceRollbackStrategy string

const (
	RollbackStrategyReplace      WorkspaceRollbackStrategy = "replace"       // Replace current data with snapshot
	RollbackStrategyMerge        WorkspaceRollbackStrategy = "merge"         // Merge snapshot data with current
	RollbackStrategyIncremental  WorkspaceRollbackStrategy = "incremental"   // Apply incremental changes
	RollbackStrategyTransaction  WorkspaceRollbackStrategy = "transaction"   // Use database transactions
	RollbackStrategyCompensating WorkspaceRollbackStrategy = "compensating"  // Apply compensating actions
)

// BeforeCreate generates a UUID before creating a new workspace rollback operation.
func (wro *WorkspaceRollbackOperation) BeforeCreate(tx *gorm.DB) error {
	if wro.ID == "" {
		wro.ID = uuid.New().String()
	}
	return nil
}

// IsCompleted returns true if the rollback operation has completed.
func (wro *WorkspaceRollbackOperation) IsCompleted() bool {
	return wro.OperationStatus == RollbackStatusCompleted ||
		wro.OperationStatus == RollbackStatusFailed ||
		wro.OperationStatus == RollbackStatusCancelled
}

// IsInProgress returns true if the rollback operation is currently running.
func (wro *WorkspaceRollbackOperation) IsInProgress() bool {
	return wro.OperationStatus == RollbackStatusInProgress ||
		wro.OperationStatus == RollbackStatusValidating
}

// RequiresApproval returns true if the rollback requires approval.
func (wro *WorkspaceRollbackOperation) RequiresApproval() bool {
	return wro.OperationStatus == RollbackStatusPending
}

// CanStart returns true if the rollback can be started.
func (wro *WorkspaceRollbackOperation) CanStart() bool {
	return wro.OperationStatus == RollbackStatusApproved && wro.StartedAt == nil
}

// CalculateProgress calculates the current progress percentage.
func (wro *WorkspaceRollbackOperation) CalculateProgress() {
	if wro.TotalSteps > 0 {
		wro.ProgressPercentage = float64(wro.CompletedSteps) / float64(wro.TotalSteps) * 100.0
	}
}

// MarkApproved marks the rollback as approved.
func (wro *WorkspaceRollbackOperation) MarkApproved(approvedBy string) {
	wro.OperationStatus = RollbackStatusApproved
	wro.ApprovedBy = &approvedBy
	now := time.Now()
	wro.ApprovedAt = &now
}

// MarkStarted marks the rollback as started.
func (wro *WorkspaceRollbackOperation) MarkStarted() {
	wro.OperationStatus = RollbackStatusInProgress
	now := time.Now()
	wro.StartedAt = &now
}

// MarkCompleted marks the rollback as completed.
func (wro *WorkspaceRollbackOperation) MarkCompleted() {
	wro.OperationStatus = RollbackStatusCompleted
	now := time.Now()
	wro.CompletedAt = &now
	if wro.StartedAt != nil {
		wro.ActualDuration = time.Since(*wro.StartedAt)
	}
	wro.CalculateProgress()
}

// MarkFailed marks the rollback as failed.
func (wro *WorkspaceRollbackOperation) MarkFailed(errorMessage string) {
	wro.OperationStatus = RollbackStatusFailed
	wro.LastError = errorMessage
	wro.ErrorCount++
	now := time.Now()
	wro.CompletedAt = &now
	if wro.StartedAt != nil {
		wro.ActualDuration = time.Since(*wro.StartedAt)
	}
}

// MarkCancelled marks the rollback as cancelled.
func (wro *WorkspaceRollbackOperation) MarkCancelled() {
	wro.OperationStatus = RollbackStatusCancelled
	now := time.Now()
	wro.CompletedAt = &now
	if wro.StartedAt != nil {
		wro.ActualDuration = time.Since(*wro.StartedAt)
	}
}

// GetResourcesAffectedCount returns the number of resources affected.
func (wro *WorkspaceRollbackOperation) GetResourcesAffectedCount() int {
	return len(wro.ResourcesAffected)
}

// GetSuccessRate returns the success rate of the rollback operation.
func (wro *WorkspaceRollbackOperation) GetSuccessRate() float64 {
	if wro.TotalSteps == 0 {
		return 0.0
	}
	successfulSteps := wro.CompletedSteps - wro.FailedSteps
	return float64(successfulSteps) / float64(wro.TotalSteps) * 100.0
}

// WorkspaceRollbackValidation represents validation results for rollback operations.
type WorkspaceRollbackValidation struct {
	ID                   string                            `json:"id" gorm:"type:uuid;primaryKey"`
	RollbackOperationID  string                            `json:"rollback_operation_id" gorm:"type:uuid;not null;index"`
	ValidationType       WorkspaceRollbackValidationType   `json:"validation_type" gorm:"size:30;not null"`
	ValidationStatus     WorkspaceRollbackValidationStatus `json:"validation_status" gorm:"size:20;not null"`

	// Validation details
	CheckName            string                            `json:"check_name" gorm:"not null"`
	CheckDescription     string                            `json:"check_description"`
	ExpectedValue        string                            `json:"expected_value"`
	ActualValue          string                            `json:"actual_value"`
	ValidationResult     bool                              `json:"validation_result"`
	ErrorMessage         string                            `json:"error_message"`

	// Timing
	StartedAt            time.Time                         `json:"started_at" gorm:"autoCreateTime"`
	CompletedAt          *time.Time                        `json:"completed_at"`
	Duration             time.Duration                     `json:"duration"`

	// Associations
	RollbackOperation    WorkspaceRollbackOperation        `json:"rollback_operation" gorm:"foreignKey:RollbackOperationID"`
}

// WorkspaceRollbackValidationType represents the type of validation.
type WorkspaceRollbackValidationType string

const (
	ValidationTypeIntegrity    WorkspaceRollbackValidationType = "integrity"     // Data integrity checks
	ValidationTypeChecksum     WorkspaceRollbackValidationType = "checksum"      // Checksum validation
	ValidationTypeConsistency  WorkspaceRollbackValidationType = "consistency"   // Data consistency checks
	ValidationTypeConstraints  WorkspaceRollbackValidationType = "constraints"   // Database constraint validation
	ValidationTypeReferences   WorkspaceRollbackValidationType = "references"    // Reference integrity
	ValidationTypeBusiness     WorkspaceRollbackValidationType = "business"      // Business rule validation
	ValidationTypePerformance  WorkspaceRollbackValidationType = "performance"   // Performance impact validation
)

// WorkspaceRollbackValidationStatus represents the status of validation.
type WorkspaceRollbackValidationStatus string

const (
	ValidationStatusPending    WorkspaceRollbackValidationStatus = "pending"     // Waiting to start
	ValidationStatusRunning    WorkspaceRollbackValidationStatus = "running"     // Currently running
	ValidationStatusPassed     WorkspaceRollbackValidationStatus = "passed"      // Validation passed
	ValidationStatusFailed     WorkspaceRollbackValidationStatus = "failed"      // Validation failed
	ValidationStatusSkipped    WorkspaceRollbackValidationStatus = "skipped"     // Validation skipped
	ValidationStatusError      WorkspaceRollbackValidationStatus = "error"       // Error during validation
)

// BeforeCreate generates a UUID before creating a new workspace rollback validation.
func (wrv *WorkspaceRollbackValidation) BeforeCreate(tx *gorm.DB) error {
	if wrv.ID == "" {
		wrv.ID = uuid.New().String()
	}
	return nil
}

// MarkCompleted marks the validation as completed.
func (wrv *WorkspaceRollbackValidation) MarkCompleted(result bool, message string) {
	wrv.ValidationResult = result
	if result {
		wrv.ValidationStatus = ValidationStatusPassed
	} else {
		wrv.ValidationStatus = ValidationStatusFailed
		wrv.ErrorMessage = message
	}
	now := time.Now()
	wrv.CompletedAt = &now
	wrv.Duration = time.Since(wrv.StartedAt)
}

// WorkspaceRollbackAuditEntry represents detailed audit trail for rollback operations.
type WorkspaceRollbackAuditEntry struct {
	ID                   string                         `json:"id" gorm:"type:uuid;primaryKey"`
	RollbackOperationID  string                         `json:"rollback_operation_id" gorm:"type:uuid;not null;index"`
	AuditAction          WorkspaceRollbackAuditAction   `json:"audit_action" gorm:"size:30;not null"`
	ResourceType         WorkspaceDeltaResourceType     `json:"resource_type" gorm:"size:20"`
	ResourceID           string                         `json:"resource_id"`

	// Change tracking
	ChangeType           WorkspaceDeltaChangeType       `json:"change_type" gorm:"size:20"`
	PreviousState        string                         `json:"previous_state"`           // JSON snapshot of previous state
	NewState             string                         `json:"new_state"`                // JSON snapshot of new state
	ChangeMetadata       string                         `json:"change_metadata"`          // JSON additional metadata

	// Context
	StepNumber           int                            `json:"step_number"`              // Step in rollback process
	StepDescription      string                         `json:"step_description"`         // Description of this step
	PerformedBy          *string                        `json:"performed_by" gorm:"type:uuid"`             // Who performed this action
	AutomatedAction      bool                           `json:"automated_action" gorm:"default:true"` // Whether action was automated

	// Result tracking
	ActionResult         WorkspaceRollbackActionResult  `json:"action_result" gorm:"size:20;not null"`
	ErrorMessage         string                         `json:"error_message"`
	RetryCount           int                            `json:"retry_count" gorm:"default:0"`

	// Timing
	Timestamp            time.Time                      `json:"timestamp" gorm:"autoCreateTime"`
	Duration             time.Duration                  `json:"duration"`

	// Associations
	RollbackOperation    WorkspaceRollbackOperation     `json:"rollback_operation" gorm:"foreignKey:RollbackOperationID"`
	PerformedByUser      *User                         `json:"performed_by_user,omitempty" gorm:"foreignKey:PerformedBy"`
}

// WorkspaceRollbackAuditAction represents the type of audit action.
type WorkspaceRollbackAuditAction string

const (
	AuditActionRollbackInitiated    WorkspaceRollbackAuditAction = "rollback_initiated"     // Rollback operation started
	AuditActionSnapshotCreated      WorkspaceRollbackAuditAction = "snapshot_created"       // Snapshot created
	AuditActionDataRestored         WorkspaceRollbackAuditAction = "data_restored"          // Data restored from snapshot
	AuditActionConflictResolved     WorkspaceRollbackAuditAction = "conflict_resolved"      // Conflict resolved during rollback
	AuditActionValidationPerformed  WorkspaceRollbackAuditAction = "validation_performed"   // Validation check performed
	AuditActionRollbackCompleted    WorkspaceRollbackAuditAction = "rollback_completed"     // Rollback operation completed
	AuditActionRollbackFailed       WorkspaceRollbackAuditAction = "rollback_failed"        // Rollback operation failed
	AuditActionManualIntervention   WorkspaceRollbackAuditAction = "manual_intervention"    // Manual intervention required
	AuditActionApprovalGranted      WorkspaceRollbackAuditAction = "approval_granted"       // Approval granted
	AuditActionOperationCancelled   WorkspaceRollbackAuditAction = "operation_cancelled"    // Operation cancelled
)

// WorkspaceRollbackActionResult represents the result of a rollback action.
type WorkspaceRollbackActionResult string

const (
	ActionResultSuccess   WorkspaceRollbackActionResult = "success"    // Action completed successfully
	ActionResultFailed    WorkspaceRollbackActionResult = "failed"     // Action failed
	ActionResultSkipped   WorkspaceRollbackActionResult = "skipped"    // Action was skipped
	ActionResultPending   WorkspaceRollbackActionResult = "pending"    // Action is pending
	ActionResultRetrying  WorkspaceRollbackActionResult = "retrying"   // Action is being retried
)

// BeforeCreate generates a UUID before creating a new workspace rollback audit entry.
func (wrae *WorkspaceRollbackAuditEntry) BeforeCreate(tx *gorm.DB) error {
	if wrae.ID == "" {
		wrae.ID = uuid.New().String()
	}
	return nil
}

// MarkSuccess marks the audit entry as successful.
func (wrae *WorkspaceRollbackAuditEntry) MarkSuccess(duration time.Duration) {
	wrae.ActionResult = ActionResultSuccess
	wrae.Duration = duration
}

// MarkFailed marks the audit entry as failed.
func (wrae *WorkspaceRollbackAuditEntry) MarkFailed(errorMessage string, duration time.Duration) {
	wrae.ActionResult = ActionResultFailed
	wrae.ErrorMessage = errorMessage
	wrae.Duration = duration
}

// GetPreviousStateAsMap returns previous state as a map.
func (wrae *WorkspaceRollbackAuditEntry) GetPreviousStateAsMap() (map[string]any, error) {
	if wrae.PreviousState == "" {
		return nil, nil
	}
	var state map[string]any
	err := json.Unmarshal([]byte(wrae.PreviousState), &state)
	return state, err
}

// GetNewStateAsMap returns new state as a map.
func (wrae *WorkspaceRollbackAuditEntry) GetNewStateAsMap() (map[string]any, error) {
	if wrae.NewState == "" {
		return nil, nil
	}
	var state map[string]any
	err := json.Unmarshal([]byte(wrae.NewState), &state)
	return state, err
}

// TableName returns the table name for WorkspaceRollbackSnapshot.
func (WorkspaceRollbackSnapshot) TableName() string {
	return "workspace_rollback_snapshots"
}

// TableName returns the table name for WorkspaceRollbackOperation.
func (WorkspaceRollbackOperation) TableName() string {
	return "workspace_rollback_operations"
}

// TableName returns the table name for WorkspaceRollbackValidation.
func (WorkspaceRollbackValidation) TableName() string {
	return "workspace_rollback_validations"
}

// TableName returns the table name for WorkspaceRollbackAuditEntry.
func (WorkspaceRollbackAuditEntry) TableName() string {
	return "workspace_rollback_audit_entries"
}