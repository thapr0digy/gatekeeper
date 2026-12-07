package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ApprovalWorkflow defines approval chains for access requests
type ApprovalWorkflow struct {
	ID               string    `json:"id" gorm:"type:uuid;primaryKey"`
	Name             string    `json:"name" gorm:"not null"`
	Description      *string   `json:"description"`
	ApplicationID    *string   `json:"application_id" gorm:"type:uuid;index"`     // NULL means applies to all applications
	RoleID           *string   `json:"role_id" gorm:"type:uuid;index"`            // NULL means applies to all roles in application
	WorkspaceGroupID *string   `json:"workspace_group_id" gorm:"type:uuid;index"` // NULL means applies regardless of group membership
	OrgUnitID        *string   `json:"org_unit_id" gorm:"type:uuid;index"`        // NULL means applies regardless of org unit
	Priority         int       `json:"priority" gorm:"default:100"`               // Lower number = higher priority
	IsActive         bool      `json:"is_active" gorm:"default:true"`
	RequireAllSteps  bool      `json:"require_all_steps" gorm:"default:true"` // If false, any step approval is sufficient
	CreatedBy        string    `json:"created_by" gorm:"type:uuid;not null"`
	CreatedAt        time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt        time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	// Relationships
	Application    *Application      `json:"application,omitempty" gorm:"foreignKey:ApplicationID"`
	Role           *Role             `json:"role,omitempty" gorm:"foreignKey:RoleID"`
	WorkspaceGroup *WorkspaceGroup   `json:"workspace_group,omitempty" gorm:"foreignKey:WorkspaceGroupID"`
	OrgUnit        *WorkspaceOrgUnit `json:"org_unit,omitempty" gorm:"foreignKey:OrgUnitID"`
	Creator        *User             `json:"creator,omitempty" gorm:"foreignKey:CreatedBy"`
	Steps          []ApprovalStep    `json:"steps,omitempty" gorm:"foreignKey:WorkflowID;constraint:OnDelete:CASCADE"`
}

func (w *ApprovalWorkflow) BeforeCreate(tx *gorm.DB) error {
	if w.ID == "" {
		w.ID = uuid.New().String()
	}
	return nil
}

// ApprovalStep defines individual steps in an approval workflow
type ApprovalStep struct {
	ID           string    `json:"id" gorm:"type:uuid;primaryKey"`
	WorkflowID   string    `json:"workflow_id" gorm:"type:uuid;not null;index"`
	StepOrder    int       `json:"step_order" gorm:"not null"` // Order of execution (1, 2, 3...)
	Name         string    `json:"name" gorm:"not null"`
	Description  *string   `json:"description"`
	StepType     string    `json:"step_type" gorm:"not null"` // "manager", "group_owner", "org_unit_manager", "specific_user", "any_group_member"
	IsRequired   bool      `json:"is_required" gorm:"default:true"`
	TimeoutHours *int      `json:"timeout_hours"` // NULL means no timeout
	CreatedAt    time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	// Relationships
	Workflow  ApprovalWorkflow   `json:"workflow,omitempty" gorm:"foreignKey:WorkflowID"`
	Approvers []ApprovalApprover `json:"approvers,omitempty" gorm:"foreignKey:StepID;constraint:OnDelete:CASCADE"`
}

func (s *ApprovalStep) BeforeCreate(tx *gorm.DB) error {
	if s.ID == "" {
		s.ID = uuid.New().String()
	}
	return nil
}

// ApprovalApprover defines who can approve for each step
type ApprovalApprover struct {
	ID           string    `json:"id" gorm:"type:uuid;primaryKey"`
	StepID       string    `json:"step_id" gorm:"type:uuid;not null;index"`
	ApproverType string    `json:"approver_type" gorm:"not null"`         // "user", "group", "org_unit", "role"
	ApproverID   string    `json:"approver_id" gorm:"type:uuid;not null"` // ID of user, group, org_unit, or role
	CanDelegate  bool      `json:"can_delegate" gorm:"default:false"`
	IsActive     bool      `json:"is_active" gorm:"default:true"`
	CreatedAt    time.Time `json:"created_at" gorm:"autoCreateTime"`

	// Relationships
	Step ApprovalStep `json:"step,omitempty" gorm:"foreignKey:StepID"`
}

func (a *ApprovalApprover) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = uuid.New().String()
	}
	return nil
}

// AccessRequestApproval tracks individual approval steps for access requests
type AccessRequestApproval struct {
	ID              string     `json:"id" gorm:"type:uuid;primaryKey"`
	AccessRequestID string     `json:"access_request_id" gorm:"type:uuid;not null;index"`
	WorkflowID      string     `json:"workflow_id" gorm:"type:uuid;not null;index"`
	StepID          string     `json:"step_id" gorm:"type:uuid;not null;index"`
	Status          string     `json:"status" gorm:"default:'pending'"`     // "pending", "approved", "rejected", "timeout", "delegated"
	ApproverID      *string    `json:"approver_id" gorm:"type:uuid;index"`  // Who actually approved/rejected
	DelegatedTo     *string    `json:"delegated_to" gorm:"type:uuid;index"` // If delegated
	ApprovedAt      *time.Time `json:"approved_at"`
	RejectedAt      *time.Time `json:"rejected_at"`
	Notes           *string    `json:"notes"`
	TimeoutAt       *time.Time `json:"timeout_at"`
	CreatedAt       time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt       time.Time  `json:"updated_at" gorm:"autoUpdateTime"`

	// Relationships
	AccessRequest *AccessRequest    `json:"access_request,omitempty" gorm:"foreignKey:AccessRequestID"`
	Workflow      *ApprovalWorkflow `json:"workflow,omitempty" gorm:"foreignKey:WorkflowID"`
	Step          *ApprovalStep     `json:"step,omitempty" gorm:"foreignKey:StepID"`
	Approver      *User             `json:"approver,omitempty" gorm:"foreignKey:ApproverID"`
	DelegatedUser *User             `json:"delegated_user,omitempty" gorm:"foreignKey:DelegatedTo"`
}

func (a *AccessRequestApproval) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = uuid.New().String()
	}
	return nil
}

// ApprovalDelegation tracks delegation of approval authority
type ApprovalDelegation struct {
	ID            string    `json:"id" gorm:"type:uuid;primaryKey"`
	DelegatorID   string    `json:"delegator_id" gorm:"type:uuid;not null;index"`
	DelegateID    string    `json:"delegate_id" gorm:"type:uuid;not null;index"`
	WorkflowID    *string   `json:"workflow_id" gorm:"type:uuid;index"`    // NULL means all workflows
	ApplicationID *string   `json:"application_id" gorm:"type:uuid;index"` // NULL means all applications
	StartDate     time.Time `json:"start_date" gorm:"not null"`
	EndDate       time.Time `json:"end_date" gorm:"not null"`
	IsActive      bool      `json:"is_active" gorm:"default:true"`
	Reason        *string   `json:"reason"`
	CreatedBy     string    `json:"created_by" gorm:"type:uuid;not null"`
	CreatedAt     time.Time `json:"created_at" gorm:"autoCreateTime"`

	// Relationships
	Delegator   *User             `json:"delegator,omitempty" gorm:"foreignKey:DelegatorID"`
	Delegate    *User             `json:"delegate,omitempty" gorm:"foreignKey:DelegateID"`
	Workflow    *ApprovalWorkflow `json:"workflow,omitempty" gorm:"foreignKey:WorkflowID"`
	Application *Application      `json:"application,omitempty" gorm:"foreignKey:ApplicationID"`
	Creator     *User             `json:"creator,omitempty" gorm:"foreignKey:CreatedBy"`
}

func (d *ApprovalDelegation) BeforeCreate(tx *gorm.DB) error {
	if d.ID == "" {
		d.ID = uuid.New().String()
	}
	return nil
}

// Helper types for API requests/responses

type CreateWorkflowRequest struct {
	Name             string                      `json:"name" validate:"required"`
	Description      *string                     `json:"description"`
	ApplicationID    *string                     `json:"application_id" validate:"omitempty,uuid"`
	RoleID           *string                     `json:"role_id" validate:"omitempty,uuid"`
	WorkspaceGroupID *string                     `json:"workspace_group_id" validate:"omitempty,uuid"`
	OrgUnitID        *string                     `json:"org_unit_id" validate:"omitempty,uuid"`
	Priority         *int                        `json:"priority"`
	RequireAllSteps  *bool                       `json:"require_all_steps"`
	Steps            []CreateApprovalStepRequest `json:"steps" validate:"required,min=1,dive"`
}

type CreateApprovalStepRequest struct {
	StepOrder    int                             `json:"step_order" validate:"required,min=1"`
	Name         string                          `json:"name" validate:"required"`
	Description  *string                         `json:"description"`
	StepType     string                          `json:"step_type" validate:"required,oneof=manager group_owner org_unit_manager specific_user any_group_member"`
	IsRequired   *bool                           `json:"is_required"`
	TimeoutHours *int                            `json:"timeout_hours" validate:"omitempty,min=1,max=8760"`
	Approvers    []CreateApprovalApproverRequest `json:"approvers" validate:"required,min=1,dive"`
}

type CreateApprovalApproverRequest struct {
	ApproverType string `json:"approver_type" validate:"required,oneof=user group org_unit role"`
	ApproverID   string `json:"approver_id" validate:"required,uuid"`
	CanDelegate  *bool  `json:"can_delegate"`
}

type UpdateWorkflowRequest struct {
	Name             *string `json:"name"`
	Description      *string `json:"description"`
	ApplicationID    *string `json:"application_id" validate:"omitempty,uuid"`
	RoleID           *string `json:"role_id" validate:"omitempty,uuid"`
	WorkspaceGroupID *string `json:"workspace_group_id" validate:"omitempty,uuid"`
	OrgUnitID        *string `json:"org_unit_id" validate:"omitempty,uuid"`
	Priority         *int    `json:"priority"`
	RequireAllSteps  *bool   `json:"require_all_steps"`
	IsActive         *bool   `json:"is_active"`
}

type ApprovalActionRequest struct {
	Action     string  `json:"action" validate:"required,oneof=approve reject delegate"`
	Notes      *string `json:"notes"`
	DelegateTo *string `json:"delegate_to" validate:"required_if=Action delegate,omitempty,uuid"`
}

type CreateDelegationRequest struct {
	DelegateID    string    `json:"delegate_id" validate:"required,uuid"`
	WorkflowID    *string   `json:"workflow_id" validate:"omitempty,uuid"`
	ApplicationID *string   `json:"application_id" validate:"omitempty,uuid"`
	StartDate     time.Time `json:"start_date" validate:"required"`
	EndDate       time.Time `json:"end_date" validate:"required"`
	Reason        *string   `json:"reason"`
}

// Filter types for API queries

type WorkflowFilter struct {
	ApplicationID    *string `json:"application_id" form:"application_id"`
	RoleID           *string `json:"role_id" form:"role_id"`
	WorkspaceGroupID *string `json:"workspace_group_id" form:"workspace_group_id"`
	OrgUnitID        *string `json:"org_unit_id" form:"org_unit_id"`
	IsActive         *bool   `json:"is_active" form:"is_active"`
	CreatedBy        *string `json:"created_by" form:"created_by"`
}

type ApprovalFilter struct {
	AccessRequestID *string `json:"access_request_id" form:"access_request_id"`
	WorkflowID      *string `json:"workflow_id" form:"workflow_id"`
	StepID          *string `json:"step_id" form:"step_id"`
	Status          *string `json:"status" form:"status"`
	ApproverID      *string `json:"approver_id" form:"approver_id"`
}

type DelegationFilter struct {
	DelegatorID   *string `json:"delegator_id" form:"delegator_id"`
	DelegateID    *string `json:"delegate_id" form:"delegate_id"`
	WorkflowID    *string `json:"workflow_id" form:"workflow_id"`
	ApplicationID *string `json:"application_id" form:"application_id"`
	IsActive      *bool   `json:"is_active" form:"is_active"`
}

// Stats types for analytics

type WorkflowStats struct {
	TotalWorkflows          int64   `json:"total_workflows"`
	ActiveWorkflows         int64   `json:"active_workflows"`
	TotalSteps              int64   `json:"total_steps"`
	AverageStepsPerWorkflow float64 `json:"average_steps_per_workflow"`
}

type ApprovalStats struct {
	TotalApprovals      int64   `json:"total_approvals"`
	PendingApprovals    int64   `json:"pending_approvals"`
	ApprovedCount       int64   `json:"approved_count"`
	RejectedCount       int64   `json:"rejected_count"`
	TimeoutCount        int64   `json:"timeout_count"`
	AverageApprovalTime float64 `json:"average_approval_time_hours"`
}
