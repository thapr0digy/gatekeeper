package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// GroupApplicationMapping defines how Google Workspace groups map to application roles
type GroupApplicationMapping struct {
	ID                 string     `json:"id" gorm:"type:uuid;primaryKey"`
	WorkspaceGroupID   string     `json:"workspace_group_id" gorm:"type:uuid;not null;index"`
	ApplicationID      string     `json:"application_id" gorm:"type:uuid;not null;index"`
	RoleID             *string    `json:"role_id" gorm:"type:uuid;index"` // NULL means create role from group
	AutoCreateRole     bool       `json:"auto_create_role" gorm:"default:false"`
	RoleNameTemplate   string     `json:"role_name_template" gorm:"default:'{group_name}'"`
	IsActive           bool       `json:"is_active" gorm:"default:true"`
	CreatedBy          string     `json:"created_by" gorm:"type:uuid;not null"`
	CreatedAt          time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt          time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
	LastProvisionedAt  *time.Time `json:"last_provisioned_at"`
	ProvisioningErrors int        `json:"provisioning_errors" gorm:"default:0"`
	LastError          *string    `json:"last_error"`

	// Relationships
	WorkspaceGroup *WorkspaceGroup `json:"workspace_group,omitempty" gorm:"foreignKey:WorkspaceGroupID"`
	Application    *Application    `json:"application,omitempty" gorm:"foreignKey:ApplicationID"`
	Role           *Role           `json:"role,omitempty" gorm:"foreignKey:RoleID"`
	Creator        *User           `json:"creator,omitempty" gorm:"foreignKey:CreatedBy"`
}

func (m *GroupApplicationMapping) BeforeCreate(tx *gorm.DB) error {
	if m.ID == "" {
		m.ID = uuid.New().String()
	}
	return nil
}

// ProvisioningRule defines rules for automatic provisioning
type ProvisioningRule struct {
	ID             string     `json:"id" gorm:"type:uuid;primaryKey"`
	Name           string     `json:"name" gorm:"not null"`
	Description    *string    `json:"description"`
	RuleType       string     `json:"rule_type" gorm:"not null"`    // "group_membership", "org_unit", "department"
	Conditions     string     `json:"conditions" gorm:"type:jsonb"` // JSON-encoded conditions
	Actions        string     `json:"actions" gorm:"type:jsonb"`    // JSON-encoded actions
	Priority       int        `json:"priority" gorm:"default:100"`
	IsActive       bool       `json:"is_active" gorm:"default:true"`
	CreatedBy      string     `json:"created_by" gorm:"type:uuid;not null"`
	CreatedAt      time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt      time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
	LastExecutedAt *time.Time `json:"last_executed_at"`
	ExecutionCount int        `json:"execution_count" gorm:"default:0"`
	SuccessCount   int        `json:"success_count" gorm:"default:0"`
	ErrorCount     int        `json:"error_count" gorm:"default:0"`
	LastError      *string    `json:"last_error"`

	// Relationships
	Creator *User `json:"creator,omitempty" gorm:"foreignKey:CreatedBy"`
}

func (r *ProvisioningRule) BeforeCreate(tx *gorm.DB) error {
	if r.ID == "" {
		r.ID = uuid.New().String()
	}
	return nil
}

// ProvisioningJob tracks bulk provisioning operations
type ProvisioningJob struct {
	ID                   string     `json:"id" gorm:"type:uuid;primaryKey"`
	JobType              string     `json:"job_type" gorm:"not null"`             // "sync_triggered", "manual", "scheduled"
	Status               string     `json:"status" gorm:"default:'pending'"`      // "pending", "running", "completed", "failed"
	TriggerType          string     `json:"trigger_type" gorm:"not null"`         // "group_sync", "manual", "rule_change"
	TriggerResourceID    *string    `json:"trigger_resource_id" gorm:"type:uuid"` // ID of triggering resource (group, rule, etc.)
	StartedAt            time.Time  `json:"started_at" gorm:"autoCreateTime"`
	CompletedAt          *time.Time `json:"completed_at"`
	TotalMappings        int        `json:"total_mappings" gorm:"default:0"`
	ProcessedMappings    int        `json:"processed_mappings" gorm:"default:0"`
	SuccessfulProvisions int        `json:"successful_provisions" gorm:"default:0"`
	FailedProvisions     int        `json:"failed_provisions" gorm:"default:0"`
	CreatedRoles         int        `json:"created_roles" gorm:"default:0"`
	AssignedUsers        int        `json:"assigned_users" gorm:"default:0"`
	RemovedUsers         int        `json:"removed_users" gorm:"default:0"`
	ErrorMessages        []string   `json:"error_messages" gorm:"type:jsonb"`
	ExecutedBy           string     `json:"executed_by" gorm:"type:uuid;not null"`

	// Relationships
	Executor *User `json:"executor,omitempty" gorm:"foreignKey:ExecutedBy"`
}

func (j *ProvisioningJob) BeforeCreate(tx *gorm.DB) error {
	if j.ID == "" {
		j.ID = uuid.New().String()
	}
	return nil
}

// ProvisioningEvent tracks individual provisioning actions for audit trail
type ProvisioningEvent struct {
	ID               string    `json:"id" gorm:"type:uuid;primaryKey"`
	JobID            string    `json:"job_id" gorm:"type:uuid;not null;index"`
	MappingID        string    `json:"mapping_id" gorm:"type:uuid;not null;index"`
	EventType        string    `json:"event_type" gorm:"not null"` // "role_created", "user_assigned", "user_removed", "error"
	UserID           *string   `json:"user_id" gorm:"type:uuid;index"`
	RoleID           *string   `json:"role_id" gorm:"type:uuid;index"`
	ApplicationID    string    `json:"application_id" gorm:"type:uuid;not null;index"`
	WorkspaceGroupID string    `json:"workspace_group_id" gorm:"type:uuid;not null;index"`
	Success          bool      `json:"success" gorm:"default:true"`
	ErrorMessage     *string   `json:"error_message"`
	Metadata         string    `json:"metadata" gorm:"type:jsonb"` // Additional event data
	CreatedAt        time.Time `json:"created_at" gorm:"autoCreateTime"`

	// Relationships
	Job            *ProvisioningJob         `json:"job,omitempty" gorm:"foreignKey:JobID"`
	Mapping        *GroupApplicationMapping `json:"mapping,omitempty" gorm:"foreignKey:MappingID"`
	User           *User                    `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Role           *Role                    `json:"role,omitempty" gorm:"foreignKey:RoleID"`
	Application    *Application             `json:"application,omitempty" gorm:"foreignKey:ApplicationID"`
	WorkspaceGroup *WorkspaceGroup          `json:"workspace_group,omitempty" gorm:"foreignKey:WorkspaceGroupID"`
}

func (e *ProvisioningEvent) BeforeCreate(tx *gorm.DB) error {
	if e.ID == "" {
		e.ID = uuid.New().String()
	}
	return nil
}

// Helper types for API requests/responses

type CreateMappingRequest struct {
	WorkspaceGroupID string  `json:"workspace_group_id" validate:"required,uuid"`
	ApplicationID    string  `json:"application_id" validate:"required,uuid"`
	RoleID           *string `json:"role_id" validate:"omitempty,uuid"`
	AutoCreateRole   bool    `json:"auto_create_role"`
	RoleNameTemplate string  `json:"role_name_template"`
}

type UpdateMappingRequest struct {
	RoleID           *string `json:"role_id" validate:"omitempty,uuid"`
	AutoCreateRole   *bool   `json:"auto_create_role"`
	RoleNameTemplate *string `json:"role_name_template"`
	IsActive         *bool   `json:"is_active"`
}

type ProvisioningJobRequest struct {
	JobType           string   `json:"job_type" validate:"required,oneof=sync_triggered manual scheduled"`
	TriggerType       string   `json:"trigger_type" validate:"required"`
	TriggerResourceID *string  `json:"trigger_resource_id" validate:"omitempty,uuid"`
	MappingIDs        []string `json:"mapping_ids" validate:"omitempty,dive,uuid"`
}

type ProvisioningJobResponse struct {
	Job    *ProvisioningJob     `json:"job"`
	Events []*ProvisioningEvent `json:"events,omitempty"`
}

// Filter types for API queries

type MappingFilter struct {
	ApplicationID    *string `json:"application_id" form:"application_id"`
	WorkspaceGroupID *string `json:"workspace_group_id" form:"workspace_group_id"`
	IsActive         *bool   `json:"is_active" form:"is_active"`
	AutoCreateRole   *bool   `json:"auto_create_role" form:"auto_create_role"`
}

type ProvisioningJobFilter struct {
	JobType     *string `json:"job_type" form:"job_type"`
	Status      *string `json:"status" form:"status"`
	TriggerType *string `json:"trigger_type" form:"trigger_type"`
	ExecutedBy  *string `json:"executed_by" form:"executed_by"`
}

type ProvisioningEventFilter struct {
	JobID            *string `json:"job_id" form:"job_id"`
	MappingID        *string `json:"mapping_id" form:"mapping_id"`
	EventType        *string `json:"event_type" form:"event_type"`
	ApplicationID    *string `json:"application_id" form:"application_id"`
	WorkspaceGroupID *string `json:"workspace_group_id" form:"workspace_group_id"`
	UserID           *string `json:"user_id" form:"user_id"`
	Success          *bool   `json:"success" form:"success"`
}

// Stats types for analytics

type MappingStats struct {
	TotalMappings      int64 `json:"total_mappings"`
	ActiveMappings     int64 `json:"active_mappings"`
	AutoCreateMappings int64 `json:"auto_create_mappings"`
}

type JobStats struct {
	TotalJobs         int64 `json:"total_jobs"`
	CompletedJobs     int64 `json:"completed_jobs"`
	FailedJobs        int64 `json:"failed_jobs"`
	TotalProvisioned  int64 `json:"total_provisioned"`
	TotalRemoved      int64 `json:"total_removed"`
	TotalRolesCreated int64 `json:"total_roles_created"`
}
