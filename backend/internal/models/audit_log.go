package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AuditAction represents the type of action being logged.
type AuditAction string

const (
	// Authentication actions
	AuditActionLogin  AuditAction = "user.login"
	AuditActionLogout AuditAction = "user.logout"

	// User actions
	AuditActionUserCreate     AuditAction = "user.create"
	AuditActionUserUpdate     AuditAction = "user.update"
	AuditActionUserDeactivate AuditAction = "user.deactivate"
	AuditActionUserActivate   AuditAction = "user.activate"

	// Access request actions
	AuditActionAccessRequestCreate  AuditAction = "access_request.create"
	AuditActionAccessRequestCancel  AuditAction = "access_request.cancel"
	AuditActionAccessRequestApprove AuditAction = "access_request.approve"
	AuditActionAccessRequestReject  AuditAction = "access_request.reject"

	// Role actions
	AuditActionRoleGrant   AuditAction = "role.grant"
	AuditActionRoleRevoke  AuditAction = "role.revoke"
	AuditActionRoleExpired AuditAction = "role.expired"

	// Application actions
	AuditActionApplicationCreate AuditAction = "application.create"
	AuditActionApplicationUpdate AuditAction = "application.update"
	AuditActionApplicationDelete AuditAction = "application.delete"

	// Integration actions
	AuditActionGitHubAccessRevoke AuditAction = "github.access_revoke"
	AuditActionRipplingSync       AuditAction = "rippling.sync"

	// Terraform actions
	AuditActionTerraformGenerate AuditAction = "terraform.generate"

	// Workspace rollback actions
	AuditActionWorkspaceSnapshotCreated     AuditAction = "workspace.snapshot_created"
	AuditActionWorkspaceSnapshotCleanup     AuditAction = "workspace.snapshot_cleanup"
	AuditActionWorkspaceRollbackInitiated   AuditAction = "workspace.rollback_initiated"
	AuditActionWorkspaceRollbackApproved    AuditAction = "workspace.rollback_approved"
	AuditActionWorkspaceRollbackExecuted    AuditAction = "workspace.rollback_executed"
	AuditActionWorkspaceRollbackCompleted   AuditAction = "workspace.rollback_completed"
	AuditActionWorkspaceRollbackFailed      AuditAction = "workspace.rollback_failed"
	AuditActionWorkspaceRollbackCancelled   AuditAction = "workspace.rollback_cancelled"

	// Group access actions
	AuditActionGroupAccessGranted       AuditAction = "group.access_granted"
	AuditActionGroupAccessRevoked       AuditAction = "group.access_revoked"
	AuditActionGroupAccessExpired       AuditAction = "group.access_expired"
	AuditActionGroupProvisioningPending AuditAction = "group.provisioning_pending"

	// Revocation actions
	AuditActionRevocationQueued    AuditAction = "revocation.queued"
	AuditActionRevocationCompleted AuditAction = "revocation.completed"
	AuditActionRevocationFailed    AuditAction = "revocation.failed"
	AuditActionRevocationSkipped   AuditAction = "revocation.skipped"
	AuditActionRevocationResolved  AuditAction = "revocation.resolved"

	// Drift detection actions
	AuditActionDriftDetected   AuditAction = "drift.detected"
	AuditActionDriftRemediated AuditAction = "drift.remediated"
	AuditActionDriftScanRun    AuditAction = "drift.scan_run"
)

// ResourceType represents the type of resource being audited.
type ResourceType string

const (
	ResourceTypeUser             ResourceType = "user"
	ResourceTypeApplication      ResourceType = "application"
	ResourceTypeRole             ResourceType = "role"
	ResourceTypeAccessRequest    ResourceType = "access_request"
	ResourceTypeWorkspaceSnapshot ResourceType = "workspace_snapshot"
	ResourceTypeWorkspaceRollback ResourceType = "workspace_rollback"
	ResourceTypeSystem           ResourceType = "system"
	ResourceTypeGroupMembership  ResourceType = "group_membership"
	ResourceTypeRevocationTask   ResourceType = "revocation_task"
	ResourceTypeDriftEvent       ResourceType = "drift_event"
)

// AuditLog represents an audit log entry.
type AuditLog struct {
	ID           string          `json:"id" gorm:"type:uuid;primaryKey"`
	UserID       *string         `json:"user_id" gorm:"type:uuid"`
	User         *User           `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Action       AuditAction     `json:"action" gorm:"not null"`
	ResourceType ResourceType    `json:"resource_type"`
	ResourceID   *string         `json:"resource_id"`
	Metadata     json.RawMessage `json:"metadata" gorm:"type:text"`
	IPAddress    string          `json:"ip_address"`
	UserAgent    string          `json:"user_agent"`
	CreatedAt    time.Time       `json:"created_at" gorm:"autoCreateTime"`
}

// BeforeCreate generates a UUID and sets defaults before creating a new audit log.
func (a *AuditLog) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = uuid.New().String()
	}
	// The ip_address column may be INET type which rejects empty strings.
	// Default to loopback for system-initiated operations.
	if a.IPAddress == "" {
		a.IPAddress = "127.0.0.1"
	}
	return nil
}

// NewAuditLog creates a new audit log entry.
func NewAuditLog(userID *string, action AuditAction, resourceType ResourceType, resourceID *string) *AuditLog {
	return &AuditLog{
		UserID:       userID,
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		CreatedAt:    time.Now(),
	}
}

// WithMetadata adds metadata to the audit log.
func (a *AuditLog) WithMetadata(metadata map[string]any) *AuditLog {
	data, _ := json.Marshal(metadata)
	a.Metadata = data
	return a
}

// WithRequest adds request information to the audit log.
func (a *AuditLog) WithRequest(ipAddress, userAgent string) *AuditLog {
	a.IPAddress = ipAddress
	a.UserAgent = userAgent
	return a
}
