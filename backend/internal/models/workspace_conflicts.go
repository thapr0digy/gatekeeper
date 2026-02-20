package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// WorkspaceConflict represents a data conflict detected during workspace synchronization.
type WorkspaceConflict struct {
	ID           string                        `json:"id" gorm:"type:uuid;primaryKey"`
	SyncStatusID string                        `json:"sync_status_id" gorm:"type:uuid;not null;index"`
	ResourceType WorkspaceDeltaResourceType    `json:"resource_type" gorm:"size:20;not null"`
	ResourceID   string                        `json:"resource_id" gorm:"not null;index"`        // Google ID of conflicted resource
	ConflictType WorkspaceConflictType         `json:"conflict_type" gorm:"size:30;not null"`
	Severity     WorkspaceConflictSeverity     `json:"severity" gorm:"size:20;not null"`

	// Conflict sources and data
	SourceCount     int                           `json:"source_count" gorm:"not null"`                     // Number of conflicting sources
	ConflictData    string                        `json:"conflict_data"`                                     // JSON representation of conflict details
	ConflictSources string                        `json:"conflict_sources"`                                  // JSON array of source identifiers

	// Resolution tracking
	ResolutionStatus   WorkspaceConflictResolutionStatus `json:"resolution_status" gorm:"size:20;default:'pending'"` // Current resolution status
	ResolutionStrategy WorkspaceConflictResolutionStrategy `json:"resolution_strategy" gorm:"size:30"`               // Applied or planned resolution strategy
	ResolutionData     string                            `json:"resolution_data"`                                     // JSON representation of resolution details
	ResolvedAt         *time.Time                        `json:"resolved_at"`                                         // When conflict was resolved
	ResolvedBy         *string                           `json:"resolved_by" gorm:"type:uuid"`                        // User who resolved conflict

	// Auto-resolution tracking
	AutoResolution     bool      `json:"auto_resolution" gorm:"default:false"`     // Whether conflict was auto-resolved
	AutoResolutionRule string    `json:"auto_resolution_rule"`                     // Rule used for auto-resolution
	RetryCount         int       `json:"retry_count" gorm:"default:0"`              // Number of resolution attempts
	NextRetryAt        *time.Time `json:"next_retry_at"`                            // When to retry resolution

	// Escalation
	EscalationLevel    int        `json:"escalation_level" gorm:"default:0"`         // Current escalation level
	EscalatedAt        *time.Time `json:"escalated_at"`                             // When conflict was escalated
	EscalatedBy        *string    `json:"escalated_by" gorm:"type:uuid"`            // Who escalated the conflict
	EscalationReason   string     `json:"escalation_reason"`                        // Reason for escalation

	// Error tracking
	LastError     string     `json:"last_error"`     // Last error encountered during resolution
	ErrorCount    int        `json:"error_count" gorm:"default:0"`     // Number of consecutive errors

	// Metadata
	DetectedAt    time.Time  `json:"detected_at" gorm:"autoCreateTime"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	// Associations
	SyncStatus    WorkspaceSyncStatus `json:"sync_status" gorm:"foreignKey:SyncStatusID"`
	ResolverUser  *User              `json:"resolver_user,omitempty" gorm:"foreignKey:ResolvedBy"`
	EscalatorUser *User              `json:"escalator_user,omitempty" gorm:"foreignKey:EscalatedBy"`
}

// WorkspaceConflictType represents the type of conflict detected.
type WorkspaceConflictType string

const (
	ConflictTypeFieldMismatch     WorkspaceConflictType = "field_mismatch"     // Field values differ between sources
	ConflictTypeHierarchyLoop     WorkspaceConflictType = "hierarchy_loop"     // Circular dependency in org unit hierarchy
	ConflictTypeParentMismatch    WorkspaceConflictType = "parent_mismatch"    // Parent-child relationships conflict
	ConflictTypeDuplicate         WorkspaceConflictType = "duplicate"          // Duplicate resources detected
	ConflictTypeAccessDenied      WorkspaceConflictType = "access_denied"      // Permission conflicts
	ConflictTypeDataInconsistency WorkspaceConflictType = "data_inconsistency" // Data integrity violations
	ConflictTypeTimestamp         WorkspaceConflictType = "timestamp"          // Timestamp ordering conflicts
	ConflictTypeGroupNesting      WorkspaceConflictType = "group_nesting"      // Group membership nesting conflicts
	ConflictTypeMembershipLoop    WorkspaceConflictType = "membership_loop"    // Circular group membership
	ConflictTypeQuotaViolation    WorkspaceConflictType = "quota_violation"    // Resource quota limits exceeded
)

// WorkspaceConflictSeverity represents the severity level of a conflict.
type WorkspaceConflictSeverity string

const (
	ConflictSeverityLow      WorkspaceConflictSeverity = "low"      // Minor inconsistencies, can be auto-resolved
	ConflictSeverityMedium   WorkspaceConflictSeverity = "medium"   // Moderate conflicts requiring automated resolution
	ConflictSeverityHigh     WorkspaceConflictSeverity = "high"     // Significant conflicts requiring manual review
	ConflictSeverityCritical WorkspaceConflictSeverity = "critical" // Critical conflicts blocking operations
)

// WorkspaceConflictResolutionStatus represents the current status of conflict resolution.
type WorkspaceConflictResolutionStatus string

const (
	ConflictResolutionStatusPending    WorkspaceConflictResolutionStatus = "pending"     // Awaiting resolution
	ConflictResolutionStatusProcessing WorkspaceConflictResolutionStatus = "processing"  // Currently being resolved
	ConflictResolutionStatusResolved   WorkspaceConflictResolutionStatus = "resolved"    // Successfully resolved
	ConflictResolutionStatusFailed     WorkspaceConflictResolutionStatus = "failed"      // Resolution failed
	ConflictResolutionStatusSkipped    WorkspaceConflictResolutionStatus = "skipped"     // Resolution skipped
	ConflictResolutionStatusEscalated  WorkspaceConflictResolutionStatus = "escalated"   // Escalated for manual resolution
	ConflictResolutionStatusIgnored    WorkspaceConflictResolutionStatus = "ignored"     // Marked as ignore
)

// WorkspaceConflictResolutionStrategy represents different conflict resolution strategies.
type WorkspaceConflictResolutionStrategy string

const (
	ResolutionStrategyLastWriteWins    WorkspaceConflictResolutionStrategy = "last_write_wins"    // Use most recent data
	ResolutionStrategyPriorityBased    WorkspaceConflictResolutionStrategy = "priority_based"    // Use data from highest priority source
	ResolutionStrategyManualReview     WorkspaceConflictResolutionStrategy = "manual_review"     // Require manual intervention
	ResolutionStrategyMerge            WorkspaceConflictResolutionStrategy = "merge"             // Attempt to merge conflicting data
	ResolutionStrategySourcePreference WorkspaceConflictResolutionStrategy = "source_preference" // Prefer specific data source
	ResolutionStrategyFieldLevel       WorkspaceConflictResolutionStrategy = "field_level"       // Resolve at field level
	ResolutionStrategyIgnore           WorkspaceConflictResolutionStrategy = "ignore"            // Ignore conflict
	ResolutionStrategyFallback         WorkspaceConflictResolutionStrategy = "fallback"          // Use fallback value
)

// BeforeCreate generates a UUID before creating a new workspace conflict.
func (wc *WorkspaceConflict) BeforeCreate(tx *gorm.DB) error {
	if wc.ID == "" {
		wc.ID = uuid.New().String()
	}
	return nil
}

// IsResolved returns true if the conflict has been resolved.
func (wc *WorkspaceConflict) IsResolved() bool {
	return wc.ResolutionStatus == ConflictResolutionStatusResolved
}

// IsPending returns true if the conflict is awaiting resolution.
func (wc *WorkspaceConflict) IsPending() bool {
	return wc.ResolutionStatus == ConflictResolutionStatusPending
}

// IsEscalated returns true if the conflict has been escalated.
func (wc *WorkspaceConflict) IsEscalated() bool {
	return wc.ResolutionStatus == ConflictResolutionStatusEscalated
}

// IsCritical returns true if the conflict is critical severity.
func (wc *WorkspaceConflict) IsCritical() bool {
	return wc.Severity == ConflictSeverityCritical
}

// ShouldAutoResolve returns true if the conflict can be automatically resolved.
func (wc *WorkspaceConflict) ShouldAutoResolve() bool {
	return wc.Severity == ConflictSeverityLow && !wc.IsEscalated() && wc.ErrorCount < 3
}

// ShouldRetry returns true if the conflict should be retried for resolution.
func (wc *WorkspaceConflict) ShouldRetry() bool {
	if wc.NextRetryAt == nil {
		return false
	}
	return time.Now().After(*wc.NextRetryAt) && wc.RetryCount < 5
}

// MarkProcessing marks the conflict as currently being processed.
func (wc *WorkspaceConflict) MarkProcessing(strategy WorkspaceConflictResolutionStrategy) {
	wc.ResolutionStatus = ConflictResolutionStatusProcessing
	wc.ResolutionStrategy = strategy
}

// MarkResolved marks the conflict as resolved.
func (wc *WorkspaceConflict) MarkResolved(resolvedBy *string, resolutionData any) error {
	wc.ResolutionStatus = ConflictResolutionStatusResolved
	now := time.Now()
	wc.ResolvedAt = &now
	wc.ResolvedBy = resolvedBy
	wc.LastError = ""
	wc.ErrorCount = 0

	if resolutionData != nil {
		data, err := json.Marshal(resolutionData)
		if err != nil {
			return err
		}
		wc.ResolutionData = string(data)
	}

	return nil
}

// MarkFailed marks the conflict resolution as failed.
func (wc *WorkspaceConflict) MarkFailed(errorMessage string) {
	wc.ResolutionStatus = ConflictResolutionStatusFailed
	wc.LastError = errorMessage
	wc.ErrorCount++

	// Schedule retry with exponential backoff
	backoffMinutes := wc.calculateBackoffMinutes()
	nextRetry := time.Now().Add(time.Duration(backoffMinutes) * time.Minute)
	wc.NextRetryAt = &nextRetry
}

// MarkEscalated marks the conflict as escalated for manual resolution.
func (wc *WorkspaceConflict) MarkEscalated(escalatedBy *string, reason string) {
	wc.ResolutionStatus = ConflictResolutionStatusEscalated
	wc.EscalationLevel++
	now := time.Now()
	wc.EscalatedAt = &now
	wc.EscalatedBy = escalatedBy
	wc.EscalationReason = reason
}

// MarkIgnored marks the conflict as ignored.
func (wc *WorkspaceConflict) MarkIgnored(ignoredBy *string, reason string) {
	wc.ResolutionStatus = ConflictResolutionStatusIgnored
	now := time.Now()
	wc.ResolvedAt = &now
	wc.ResolvedBy = ignoredBy
	wc.EscalationReason = reason
}

// calculateBackoffMinutes calculates exponential backoff for retries.
func (wc *WorkspaceConflict) calculateBackoffMinutes() int {
	// Exponential backoff: 2^retry_count minutes, capped at 8 hours
	minutes := 1 << wc.RetryCount
	return min(minutes, 480) // 8 hours max
}

// GetConflictDataAsMap returns conflict data as a map.
func (wc *WorkspaceConflict) GetConflictDataAsMap() (map[string]any, error) {
	if wc.ConflictData == "" {
		return nil, nil
	}
	var data map[string]any
	err := json.Unmarshal([]byte(wc.ConflictData), &data)
	return data, err
}

// GetConflictSourcesAsSlice returns conflict sources as a slice.
func (wc *WorkspaceConflict) GetConflictSourcesAsSlice() ([]string, error) {
	if wc.ConflictSources == "" {
		return nil, nil
	}
	var sources []string
	err := json.Unmarshal([]byte(wc.ConflictSources), &sources)
	return sources, err
}

// GetResolutionDataAsMap returns resolution data as a map.
func (wc *WorkspaceConflict) GetResolutionDataAsMap() (map[string]any, error) {
	if wc.ResolutionData == "" {
		return nil, nil
	}
	var data map[string]any
	err := json.Unmarshal([]byte(wc.ResolutionData), &data)
	return data, err
}

// WorkspaceConflictRule represents a rule for automated conflict resolution.
type WorkspaceConflictRule struct {
	ID               string                              `json:"id" gorm:"type:uuid;primaryKey"`
	Name             string                              `json:"name" gorm:"not null;size:100"`
	Description      string                              `json:"description"`
	ResourceType     WorkspaceDeltaResourceType          `json:"resource_type" gorm:"size:20"`
	ConflictType     WorkspaceConflictType               `json:"conflict_type" gorm:"size:30;not null"`
	Strategy         WorkspaceConflictResolutionStrategy `json:"strategy" gorm:"size:30;not null"`
	Priority         int                                 `json:"priority" gorm:"default:0"`        // Higher priority rules are applied first
	IsActive         bool                                `json:"is_active" gorm:"default:true"`
	MaxSeverity      WorkspaceConflictSeverity           `json:"max_severity" gorm:"size:20"`      // Maximum severity this rule applies to

	// Rule configuration
	RuleConfig       string                              `json:"rule_config"`                      // JSON configuration for the rule
	SuccessCount     int                                 `json:"success_count" gorm:"default:0"`   // Number of successful applications
	FailureCount     int                                 `json:"failure_count" gorm:"default:0"`   // Number of failed applications
	LastAppliedAt    *time.Time                          `json:"last_applied_at"`                  // When rule was last applied

	// Metadata
	CreatedBy        string                              `json:"created_by" gorm:"type:uuid;not null"`
	CreatedAt        time.Time                           `json:"created_at"`
	UpdatedAt        time.Time                           `json:"updated_at"`

	// Associations
	Creator          User                                `json:"creator" gorm:"foreignKey:CreatedBy"`
}

// BeforeCreate generates a UUID before creating a new workspace conflict rule.
func (wcr *WorkspaceConflictRule) BeforeCreate(tx *gorm.DB) error {
	if wcr.ID == "" {
		wcr.ID = uuid.New().String()
	}
	return nil
}

// CanApplyToConflict returns true if this rule can be applied to the given conflict.
func (wcr *WorkspaceConflictRule) CanApplyToConflict(conflict *WorkspaceConflict) bool {
	if !wcr.IsActive {
		return false
	}

	if wcr.ConflictType != conflict.ConflictType {
		return false
	}

	if wcr.ResourceType != "" && wcr.ResourceType != conflict.ResourceType {
		return false
	}

	if wcr.MaxSeverity != "" && !wcr.isWithinSeverityLimit(conflict.Severity) {
		return false
	}

	return true
}

// isWithinSeverityLimit checks if the conflict severity is within the rule's limit.
func (wcr *WorkspaceConflictRule) isWithinSeverityLimit(severity WorkspaceConflictSeverity) bool {
	severityOrder := map[WorkspaceConflictSeverity]int{
		ConflictSeverityLow:      1,
		ConflictSeverityMedium:   2,
		ConflictSeverityHigh:     3,
		ConflictSeverityCritical: 4,
	}

	maxLevel, maxExists := severityOrder[wcr.MaxSeverity]
	currentLevel, currentExists := severityOrder[severity]

	if !maxExists || !currentExists {
		return false
	}

	return currentLevel <= maxLevel
}

// MarkApplied marks the rule as successfully applied.
func (wcr *WorkspaceConflictRule) MarkApplied() {
	wcr.SuccessCount++
	now := time.Now()
	wcr.LastAppliedAt = &now
}

// MarkFailed marks the rule application as failed.
func (wcr *WorkspaceConflictRule) MarkFailed() {
	wcr.FailureCount++
}

// GetSuccessRate returns the success rate of this rule.
func (wcr *WorkspaceConflictRule) GetSuccessRate() float64 {
	total := wcr.SuccessCount + wcr.FailureCount
	if total == 0 {
		return 0.0
	}
	return float64(wcr.SuccessCount) / float64(total) * 100.0
}

// GetRuleConfigAsMap returns rule configuration as a map.
func (wcr *WorkspaceConflictRule) GetRuleConfigAsMap() (map[string]any, error) {
	if wcr.RuleConfig == "" {
		return nil, nil
	}
	var config map[string]any
	err := json.Unmarshal([]byte(wcr.RuleConfig), &config)
	return config, err
}

// WorkspaceConflictNotification represents notifications for conflict escalations.
type WorkspaceConflictNotification struct {
	ID               string                              `json:"id" gorm:"type:uuid;primaryKey"`
	ConflictID       string                              `json:"conflict_id" gorm:"type:uuid;not null;index"`
	RecipientID      string                              `json:"recipient_id" gorm:"type:uuid;not null;index"`
	NotificationType WorkspaceConflictNotificationType   `json:"notification_type" gorm:"size:30;not null"`
	Status           WorkspaceConflictNotificationStatus `json:"status" gorm:"size:20;default:'pending'"`

	// Notification content
	Subject          string                              `json:"subject" gorm:"size:200"`
	Message          string                              `json:"message"`
	NotificationData string                              `json:"notification_data"`              // JSON additional data

	// Delivery tracking
	SentAt           *time.Time                          `json:"sent_at"`
	ReadAt           *time.Time                          `json:"read_at"`
	RespondedAt      *time.Time                          `json:"responded_at"`
	DeliveryAttempts int                                 `json:"delivery_attempts" gorm:"default:0"`
	LastError        string                              `json:"last_error"`

	// Metadata
	CreatedAt        time.Time                           `json:"created_at"`
	UpdatedAt        time.Time                           `json:"updated_at"`

	// Associations
	Conflict         WorkspaceConflict                   `json:"conflict" gorm:"foreignKey:ConflictID"`
	Recipient        User                                `json:"recipient" gorm:"foreignKey:RecipientID"`
}

// WorkspaceConflictNotificationType represents the type of conflict notification.
type WorkspaceConflictNotificationType string

const (
	NotificationTypeEscalation    WorkspaceConflictNotificationType = "escalation"     // Conflict escalated for review
	NotificationTypeCritical      WorkspaceConflictNotificationType = "critical"       // Critical conflict detected
	NotificationTypeResolved      WorkspaceConflictNotificationType = "resolved"       // Conflict resolved notification
	NotificationTypeRetryFailed   WorkspaceConflictNotificationType = "retry_failed"   // Auto-resolution retry failed
	NotificationTypeManualAction  WorkspaceConflictNotificationType = "manual_action"  // Manual action required
)

// WorkspaceConflictNotificationStatus represents the status of a notification.
type WorkspaceConflictNotificationStatus string

const (
	NotificationStatusPending   WorkspaceConflictNotificationStatus = "pending"   // Awaiting delivery
	NotificationStatusSent      WorkspaceConflictNotificationStatus = "sent"      // Successfully sent
	NotificationStatusRead      WorkspaceConflictNotificationStatus = "read"      // Recipient has read
	NotificationStatusResponded WorkspaceConflictNotificationStatus = "responded" // Recipient has responded
	NotificationStatusFailed    WorkspaceConflictNotificationStatus = "failed"    // Delivery failed
	NotificationStatusCancelled WorkspaceConflictNotificationStatus = "cancelled" // Notification cancelled
)

// BeforeCreate generates a UUID before creating a new workspace conflict notification.
func (wcn *WorkspaceConflictNotification) BeforeCreate(tx *gorm.DB) error {
	if wcn.ID == "" {
		wcn.ID = uuid.New().String()
	}
	return nil
}

// MarkSent marks the notification as sent.
func (wcn *WorkspaceConflictNotification) MarkSent() {
	wcn.Status = NotificationStatusSent
	now := time.Now()
	wcn.SentAt = &now
	wcn.DeliveryAttempts++
}

// MarkRead marks the notification as read.
func (wcn *WorkspaceConflictNotification) MarkRead() {
	if wcn.Status == NotificationStatusSent {
		wcn.Status = NotificationStatusRead
		now := time.Now()
		wcn.ReadAt = &now
	}
}

// MarkResponded marks the notification as responded to.
func (wcn *WorkspaceConflictNotification) MarkResponded() {
	if wcn.Status == NotificationStatusRead || wcn.Status == NotificationStatusSent {
		wcn.Status = NotificationStatusResponded
		now := time.Now()
		wcn.RespondedAt = &now
	}
}

// MarkFailed marks the notification delivery as failed.
func (wcn *WorkspaceConflictNotification) MarkFailed(errorMessage string) {
	wcn.Status = NotificationStatusFailed
	wcn.LastError = errorMessage
	wcn.DeliveryAttempts++
}

// ShouldRetryDelivery returns true if delivery should be retried.
func (wcn *WorkspaceConflictNotification) ShouldRetryDelivery() bool {
	return wcn.Status == NotificationStatusFailed && wcn.DeliveryAttempts < 3
}

// TableName returns the table name for WorkspaceConflict.
func (WorkspaceConflict) TableName() string {
	return "workspace_conflicts"
}

// TableName returns the table name for WorkspaceConflictRule.
func (WorkspaceConflictRule) TableName() string {
	return "workspace_conflict_rules"
}

// TableName returns the table name for WorkspaceConflictNotification.
func (WorkspaceConflictNotification) TableName() string {
	return "workspace_conflict_notifications"
}