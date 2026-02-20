package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// WorkspaceGroup represents a Google Workspace group.
type WorkspaceGroup struct {
	ID                 string                  `json:"id" gorm:"type:uuid;primaryKey"`
	GoogleGroupID      string                  `json:"google_group_id" gorm:"uniqueIndex;not null"`
	Email              string                  `json:"email" gorm:"uniqueIndex;not null"`
	Name               string                  `json:"name" gorm:"not null"`
	Description        string                  `json:"description"`
	DirectMembersCount int                     `json:"direct_members_count" gorm:"default:0"`
	GroupType          string                  `json:"group_type" gorm:"size:50;default:'user'"`
	IsActive           bool                    `json:"is_active" gorm:"default:true"`
	LastSyncedAt       *time.Time              `json:"last_synced_at"`
	CreatedAt          time.Time               `json:"created_at"`
	UpdatedAt          time.Time               `json:"updated_at"`

	// Associations
	Members []WorkspaceGroupMember `json:"members,omitempty" gorm:"foreignKey:GroupID"`
}

// BeforeCreate generates a UUID before creating a new workspace group.
func (wg *WorkspaceGroup) BeforeCreate(tx *gorm.DB) error {
	if wg.ID == "" {
		wg.ID = uuid.New().String()
	}
	return nil
}

// IsUserMember checks if a user is a member of this group.
func (wg *WorkspaceGroup) IsUserMember(userID string) bool {
	for _, member := range wg.Members {
		if member.UserID == userID {
			return true
		}
	}
	return false
}

// WorkspaceGroupMember represents a user's membership in a Google Workspace group.
type WorkspaceGroupMember struct {
	ID         string    `json:"id" gorm:"type:uuid;primaryKey"`
	GroupID    string    `json:"group_id" gorm:"type:uuid;not null;index"`
	UserID     string    `json:"user_id" gorm:"type:uuid;not null;index"`
	MemberType string    `json:"member_type" gorm:"size:20;default:'MEMBER'"` // MEMBER, MANAGER, OWNER
	JoinedAt   time.Time `json:"joined_at" gorm:"autoCreateTime"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	// Associations
	Group WorkspaceGroup `json:"group,omitempty" gorm:"foreignKey:GroupID"`
	User  User           `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// BeforeCreate generates a UUID before creating a new workspace group member.
func (wgm *WorkspaceGroupMember) BeforeCreate(tx *gorm.DB) error {
	if wgm.ID == "" {
		wgm.ID = uuid.New().String()
	}
	return nil
}

// IsOwner returns true if the member is an owner of the group.
func (wgm *WorkspaceGroupMember) IsOwner() bool {
	return wgm.MemberType == "OWNER"
}

// IsManager returns true if the member is a manager of the group.
func (wgm *WorkspaceGroupMember) IsManager() bool {
	return wgm.MemberType == "MANAGER"
}

// WorkspaceOrgUnit represents a Google Workspace organizational unit.
type WorkspaceOrgUnit struct {
	ID               string              `json:"id" gorm:"type:uuid;primaryKey"`
	GoogleOrgUnitID  string              `json:"google_org_unit_id" gorm:"uniqueIndex;not null"`
	Name             string              `json:"name" gorm:"not null"`
	OrgUnitPath      string              `json:"org_unit_path" gorm:"not null;index"`
	ParentOrgUnitID  *string             `json:"parent_org_unit_id" gorm:"type:uuid"`
	IsActive         bool                `json:"is_active" gorm:"default:true"`
	LastSyncedAt     *time.Time          `json:"last_synced_at"`
	CreatedAt        time.Time           `json:"created_at"`
	UpdatedAt        time.Time           `json:"updated_at"`

	// Associations
	ParentOrgUnit *WorkspaceOrgUnit   `json:"parent_org_unit,omitempty" gorm:"foreignKey:ParentOrgUnitID"`
	ChildOrgUnits []WorkspaceOrgUnit  `json:"child_org_units,omitempty" gorm:"foreignKey:ParentOrgUnitID"`
	Users         []User              `json:"users,omitempty" gorm:"foreignKey:OrgUnitID"`
}

// BeforeCreate generates a UUID before creating a new workspace org unit.
func (wou *WorkspaceOrgUnit) BeforeCreate(tx *gorm.DB) error {
	if wou.ID == "" {
		wou.ID = uuid.New().String()
	}
	return nil
}

// IsRootOrgUnit returns true if this is the root organizational unit.
func (wou *WorkspaceOrgUnit) IsRootOrgUnit() bool {
	return wou.ParentOrgUnitID == nil
}

// GetDepth returns the depth level of this org unit in the hierarchy.
func (wou *WorkspaceOrgUnit) GetDepth() int {
	// Count forward slashes in the path, excluding the leading "/"
	if wou.OrgUnitPath == "/" {
		return 0
	}
	depth := 0
	for _, char := range wou.OrgUnitPath {
		if char == '/' {
			depth++
		}
	}
	return depth - 1 // Subtract 1 because root "/" doesn't count
}

// WorkspaceSyncStatus represents the status of a workspace synchronization operation.
type WorkspaceSyncStatus struct {
	ID                 string                 `json:"id" gorm:"type:uuid;primaryKey"`
	SyncType           WorkspaceSyncType      `json:"sync_type" gorm:"size:20;not null"`
	Status             WorkspaceSyncStatusEnum `json:"status" gorm:"size:20;not null"`
	StartedAt          time.Time              `json:"started_at" gorm:"autoCreateTime"`
	CompletedAt        *time.Time             `json:"completed_at"`
	LastActivity       time.Time              `json:"last_activity" gorm:"autoUpdateTime"`
	ErrorMessage       string                 `json:"error_message"`

	// Progress tracking
	TotalRecords       int                    `json:"total_records" gorm:"default:0"`
	ProcessedRecords   int                    `json:"processed_records" gorm:"default:0"`
	FailedRecords      int                    `json:"failed_records" gorm:"default:0"`

	// Metadata for the sync operation
	TriggerUser        *string                `json:"trigger_user" gorm:"type:uuid"` // User who initiated the sync
	SyncDetails        string                 `json:"sync_details"` // JSON metadata about the sync

	CreatedAt          time.Time              `json:"created_at"`
	UpdatedAt          time.Time              `json:"updated_at"`

	// Associations
	Trigger            *User                  `json:"trigger,omitempty" gorm:"foreignKey:TriggerUser"`
}

// WorkspaceSyncType represents the type of workspace synchronization.
type WorkspaceSyncType string

const (
	SyncTypeFullSync     WorkspaceSyncType = "full_sync"     // Complete sync of all workspace data
	SyncTypeUsersOnly    WorkspaceSyncType = "users_only"    // Sync users only
	SyncTypeGroupsOnly   WorkspaceSyncType = "groups_only"   // Sync groups only
	SyncTypeOrgUnitsOnly WorkspaceSyncType = "org_units_only" // Sync organizational units only
	SyncTypeDeltaSync    WorkspaceSyncType = "delta_sync"    // Incremental sync of changes only
)

// WorkspaceSyncStatusEnum represents the status of a sync operation.
type WorkspaceSyncStatusEnum string

const (
	SyncStatusPending    WorkspaceSyncStatusEnum = "pending"     // Sync is queued
	SyncStatusRunning    WorkspaceSyncStatusEnum = "running"     // Sync is in progress
	SyncStatusCompleted  WorkspaceSyncStatusEnum = "completed"   // Sync completed successfully
	SyncStatusFailed     WorkspaceSyncStatusEnum = "failed"      // Sync failed
	SyncStatusCancelled  WorkspaceSyncStatusEnum = "cancelled"   // Sync was cancelled
)

// BeforeCreate generates a UUID before creating a new workspace sync status.
func (wss *WorkspaceSyncStatus) BeforeCreate(tx *gorm.DB) error {
	if wss.ID == "" {
		wss.ID = uuid.New().String()
	}
	return nil
}

// IsCompleted returns true if the sync has completed (successfully or with failure).
func (wss *WorkspaceSyncStatus) IsCompleted() bool {
	return wss.Status == SyncStatusCompleted || wss.Status == SyncStatusFailed || wss.Status == SyncStatusCancelled
}

// IsRunning returns true if the sync is currently in progress.
func (wss *WorkspaceSyncStatus) IsRunning() bool {
	return wss.Status == SyncStatusRunning
}

// GetProgressPercentage returns the completion percentage of the sync.
func (wss *WorkspaceSyncStatus) GetProgressPercentage() float64 {
	if wss.TotalRecords == 0 {
		return 0.0
	}
	return (float64(wss.ProcessedRecords) / float64(wss.TotalRecords)) * 100.0
}

// GetSuccessRate returns the success rate of processed records.
func (wss *WorkspaceSyncStatus) GetSuccessRate() float64 {
	if wss.ProcessedRecords == 0 {
		return 0.0
	}
	successfulRecords := wss.ProcessedRecords - wss.FailedRecords
	return (float64(successfulRecords) / float64(wss.ProcessedRecords)) * 100.0
}

// MarkCompleted marks the sync as completed and sets the completion time.
func (wss *WorkspaceSyncStatus) MarkCompleted() {
	wss.Status = SyncStatusCompleted
	now := time.Now()
	wss.CompletedAt = &now
}

// MarkFailed marks the sync as failed and sets the completion time with error message.
func (wss *WorkspaceSyncStatus) MarkFailed(errorMessage string) {
	wss.Status = SyncStatusFailed
	wss.ErrorMessage = errorMessage
	now := time.Now()
	wss.CompletedAt = &now
}

// TableName returns the table name for WorkspaceGroupMember.
func (WorkspaceGroupMember) TableName() string {
	return "workspace_group_members"
}