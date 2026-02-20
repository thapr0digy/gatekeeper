package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// User represents an employee in the system.
type User struct {
	ID               string     `json:"id" gorm:"type:uuid;primaryKey"`
	Email            string     `json:"email" gorm:"uniqueIndex;not null"`
	GoogleID         string     `json:"-" gorm:"uniqueIndex;not null"`
	RipplingID       *string    `json:"-" gorm:"uniqueIndex"`
	GitHubUsername   *string    `json:"github_username"`
	FirstName        string     `json:"first_name"`
	LastName         string     `json:"last_name"`
	Department       string     `json:"department"`
	JobTitle         string     `json:"job_title"`
	ManagerID        *string    `json:"manager_id" gorm:"type:uuid"`
	Manager          *User      `json:"manager,omitempty" gorm:"foreignKey:ManagerID"`
	EmploymentStatus string     `json:"employment_status"`
	StartDate        *time.Time `json:"start_date"`
	IsActive         bool       `json:"is_active" gorm:"default:true"`
	IsAdmin          bool       `json:"is_admin" gorm:"default:false"`

	// Google Workspace attributes
	EmployeeID       *string    `json:"employee_id"`
	Location         *string    `json:"location"`
	PhoneNumber      *string    `json:"phone_number"`
	OrgUnitID        *string    `json:"org_unit_id" gorm:"type:uuid"`
	OrgUnit          *WorkspaceOrgUnit `json:"org_unit,omitempty" gorm:"foreignKey:OrgUnitID"`
	LastWorkspaceSync *time.Time `json:"last_workspace_sync"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	// Associations
	Roles              []Role                   `json:"roles,omitempty" gorm:"many2many:user_roles;"`
	DirectReports      []User                   `json:"direct_reports,omitempty" gorm:"foreignKey:ManagerID"`
	AccessRequests     []AccessRequest          `json:"-" gorm:"foreignKey:RequesterID"`
	WorkspaceGroups    []WorkspaceGroupMember   `json:"workspace_groups,omitempty" gorm:"foreignKey:UserID"`
}

// BeforeCreate generates a UUID before creating a new user.
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = uuid.New().String()
	}
	return nil
}

// FullName returns the user's full name.
func (u *User) FullName() string {
	return u.FirstName + " " + u.LastName
}

// IsManager returns true if the user has direct reports.
func (u *User) IsManager() bool {
	return len(u.DirectReports) > 0
}

// IsTerminated returns true if the user has been terminated.
func (u *User) IsTerminated() bool {
	return u.EmploymentStatus == "terminated"
}

// HasOrgUnit returns true if the user is assigned to an organizational unit.
func (u *User) HasOrgUnit() bool {
	return u.OrgUnitID != nil && *u.OrgUnitID != ""
}

// GetWorkspaceGroupCount returns the number of workspace groups the user belongs to.
func (u *User) GetWorkspaceGroupCount() int {
	return len(u.WorkspaceGroups)
}

// IsInWorkspaceGroup checks if the user is a member of a specific workspace group.
func (u *User) IsInWorkspaceGroup(groupID string) bool {
	for _, membership := range u.WorkspaceGroups {
		if membership.GroupID == groupID {
			return true
		}
	}
	return false
}

// GetWorkspaceGroupRole returns the user's role in a specific workspace group.
func (u *User) GetWorkspaceGroupRole(groupID string) string {
	for _, membership := range u.WorkspaceGroups {
		if membership.GroupID == groupID {
			return membership.MemberType
		}
	}
	return ""
}

// AccessSource represents how the access was granted.
type AccessSource string

const (
	AccessSourceRequest        AccessSource = "request"         // Via access request workflow
	AccessSourceBaseAssignment AccessSource = "base_assignment" // Via job role/department assignment
	AccessSourceAdminGrant     AccessSource = "admin_grant"     // Direct admin grant
)

// UserRole represents the assignment of a role to a user.
type UserRole struct {
	ID        string     `json:"id" gorm:"type:uuid;primaryKey"`
	UserID    string     `json:"user_id" gorm:"type:uuid;not null"`
	RoleID    string     `json:"role_id" gorm:"type:uuid;not null"`
	GrantedBy *string    `json:"granted_by" gorm:"type:uuid"`
	GrantedAt time.Time  `json:"granted_at" gorm:"autoCreateTime"`
	ExpiresAt *time.Time `json:"expires_at"`
	IsActive  bool       `json:"is_active" gorm:"default:true"`

	// Access source tracking
	AccessSource     AccessSource `json:"access_source" gorm:"size:20;default:'request'"`
	BaseAssignmentID *string      `json:"base_assignment_id,omitempty" gorm:"type:uuid"`

	// Provisioning status for group membership operations
	ProvisioningStatus string `json:"provisioning_status" gorm:"size:30;default:'none'"`

	User           User                       `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Role           Role                       `json:"role,omitempty" gorm:"foreignKey:RoleID"`
	Granter        *User                      `json:"granter,omitempty" gorm:"foreignKey:GrantedBy"`
	BaseAssignment *BaseApplicationAssignment `json:"base_assignment,omitempty" gorm:"foreignKey:BaseAssignmentID"`
}

// IsBaseAccess returns true if this is permanent base access (no expiration).
func (ur *UserRole) IsBaseAccess() bool {
	return ur.AccessSource == AccessSourceBaseAssignment
}

// IsExpired returns true if the access has expired.
func (ur *UserRole) IsExpired() bool {
	if ur.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*ur.ExpiresAt)
}

// BeforeCreate generates a UUID before creating a new user role.
func (ur *UserRole) BeforeCreate(tx *gorm.DB) error {
	if ur.ID == "" {
		ur.ID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for UserRole.
func (UserRole) TableName() string {
	return "user_roles"
}
