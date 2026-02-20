package models

import (
	"database/sql/driver"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

// Permission represents a granular permission in the system.
type Permission string

// System-wide permissions
const (
	// User management permissions
	PermissionUserView   Permission = "user:view"
	PermissionUserEdit   Permission = "user:edit"
	PermissionUserDelete Permission = "user:delete"
	PermissionUserAdmin  Permission = "user:admin" // Can manage user permissions

	// Application management permissions
	PermissionApplicationView   Permission = "application:view"
	PermissionApplicationEdit   Permission = "application:edit"
	PermissionApplicationCreate Permission = "application:create"
	PermissionApplicationDelete Permission = "application:delete"
	PermissionApplicationAdmin  Permission = "application:admin"

	// Role management permissions
	PermissionRoleView   Permission = "role:view"
	PermissionRoleEdit   Permission = "role:edit"
	PermissionRoleCreate Permission = "role:create"
	PermissionRoleDelete Permission = "role:delete"
	PermissionRoleAssign Permission = "role:assign" // Can assign roles to users

	// Access request permissions
	PermissionAccessRequestView    Permission = "access_request:view"
	PermissionAccessRequestApprove Permission = "access_request:approve"
	PermissionAccessRequestAdmin   Permission = "access_request:admin"

	// Workspace permissions
	PermissionWorkspaceView         Permission = "workspace:view"
	PermissionWorkspaceSync         Permission = "workspace:sync"
	PermissionWorkspaceGroupManage  Permission = "workspace:group:manage"
	PermissionWorkspaceOrgUnitView  Permission = "workspace:orgunit:view"
	PermissionWorkspaceAdmin        Permission = "workspace:admin"

	// Audit and compliance permissions
	PermissionAuditLogView Permission = "audit:view"
	PermissionAuditAdmin   Permission = "audit:admin"

	// System administration permissions
	PermissionSystemConfig Permission = "system:config"
	PermissionSystemAdmin  Permission = "system:admin" // Super admin - all permissions

	// Terraform permissions
	PermissionTerraformView Permission = "terraform:view"
	PermissionTerraformSync Permission = "terraform:sync"
	PermissionTerraformAdmin Permission = "terraform:admin"
)

// PermissionSlice is a slice of permissions that implements sql.Scanner and driver.Valuer
type PermissionSlice []Permission

// Scan implements the sql.Scanner interface for reading from database
func (ps *PermissionSlice) Scan(value interface{}) error {
	if value == nil {
		*ps = nil
		return nil
	}

	switch v := value.(type) {
	case []byte:
		// Parse PostgreSQL array format: {value1,value2,value3}
		str := string(v)
		return ps.parseArray(str)
	case string:
		return ps.parseArray(v)
	case pq.StringArray:
		*ps = make(PermissionSlice, len(v))
		for i, s := range v {
			(*ps)[i] = Permission(s)
		}
		return nil
	default:
		return fmt.Errorf("cannot scan %T into PermissionSlice", value)
	}
}

// Value implements the driver.Valuer interface for writing to database
func (ps PermissionSlice) Value() (driver.Value, error) {
	if ps == nil {
		return nil, nil
	}

	// Convert to pq.StringArray for proper PostgreSQL array handling
	arr := make(pq.StringArray, len(ps))
	for i, p := range ps {
		arr[i] = string(p)
	}
	return arr.Value()
}

// parseArray parses PostgreSQL array format {value1,value2,value3}
func (ps *PermissionSlice) parseArray(s string) error {
	if s == "" || s == "{}" {
		*ps = PermissionSlice{}
		return nil
	}

	// Remove braces and split by comma
	s = strings.Trim(s, "{}")
	if s == "" {
		*ps = PermissionSlice{}
		return nil
	}

	parts := strings.Split(s, ",")
	*ps = make(PermissionSlice, len(parts))
	for i, part := range parts {
		(*ps)[i] = Permission(strings.Trim(part, `"`))
	}
	return nil
}

// PermissionScope defines the scope of a permission.
type PermissionScope string

const (
	ScopeGlobal       PermissionScope = "global"       // System-wide permission
	ScopeApplication  PermissionScope = "application"  // Specific application
	ScopeRole         PermissionScope = "role"         // Specific role
	ScopeGroup        PermissionScope = "group"        // Specific workspace group
	ScopeOrgUnit      PermissionScope = "orgunit"      // Specific organizational unit
	ScopeUser         PermissionScope = "user"         // Specific user
)

// UserPermission represents a permission granted to a user.
type UserPermission struct {
	ID           string          `json:"id" gorm:"type:uuid;primaryKey"`
	UserID       string          `json:"user_id" gorm:"type:uuid;not null;index"`
	Permission   Permission      `json:"permission" gorm:"size:100;not null"`
	Scope        PermissionScope `json:"scope" gorm:"size:20;not null;default:'global'"`
	ResourceID   *string         `json:"resource_id" gorm:"type:uuid;index"` // ID of the specific resource (app, role, etc.)
	GrantedBy    *string         `json:"granted_by" gorm:"type:uuid"`
	GrantedAt    time.Time       `json:"granted_at" gorm:"autoCreateTime"`
	ExpiresAt    *time.Time      `json:"expires_at"`
	IsActive     bool            `json:"is_active" gorm:"default:true"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`

	// Associations
	User     User  `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Granter  *User `json:"granter,omitempty" gorm:"foreignKey:GrantedBy"`
}

// BeforeCreate generates a UUID before creating a new user permission.
func (up *UserPermission) BeforeCreate(tx *gorm.DB) error {
	if up.ID == "" {
		up.ID = uuid.New().String()
	}
	return nil
}

// IsExpired returns true if the permission has expired.
func (up *UserPermission) IsExpired() bool {
	if up.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*up.ExpiresAt)
}

// IsValid returns true if the permission is active and not expired.
func (up *UserPermission) IsValid() bool {
	return up.IsActive && !up.IsExpired()
}

// PermissionGroup represents a predefined group of permissions.
type PermissionGroup struct {
	ID          string          `json:"id" gorm:"type:uuid;primaryKey"`
	Name        string          `json:"name" gorm:"uniqueIndex;not null"`
	Description string          `json:"description"`
	Permissions PermissionSlice `json:"permissions" gorm:"type:text[]"` // Array of permission strings
	IsActive    bool            `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// BeforeCreate generates a UUID before creating a new permission group.
func (pg *PermissionGroup) BeforeCreate(tx *gorm.DB) error {
	if pg.ID == "" {
		pg.ID = uuid.New().String()
	}
	return nil
}

// HasPermission checks if this group contains a specific permission.
func (pg *PermissionGroup) HasPermission(permission Permission) bool {
	for _, p := range pg.Permissions {
		if p == permission {
			return true
		}
	}
	return false
}

// UserPermissionGroup represents a user's assignment to a permission group.
type UserPermissionGroup struct {
	ID                string          `json:"id" gorm:"type:uuid;primaryKey"`
	UserID            string          `json:"user_id" gorm:"type:uuid;not null;index"`
	PermissionGroupID string          `json:"permission_group_id" gorm:"type:uuid;not null;index"`
	Scope             PermissionScope `json:"scope" gorm:"size:20;not null;default:'global'"`
	ResourceID        *string         `json:"resource_id" gorm:"type:uuid;index"`
	GrantedBy         *string         `json:"granted_by" gorm:"type:uuid"`
	GrantedAt         time.Time       `json:"granted_at" gorm:"autoCreateTime"`
	ExpiresAt         *time.Time      `json:"expires_at"`
	IsActive          bool            `json:"is_active" gorm:"default:true"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`

	// Associations
	User            User            `json:"user,omitempty" gorm:"foreignKey:UserID"`
	PermissionGroup PermissionGroup `json:"permission_group,omitempty" gorm:"foreignKey:PermissionGroupID"`
	Granter         *User           `json:"granter,omitempty" gorm:"foreignKey:GrantedBy"`
}

// BeforeCreate generates a UUID before creating a new user permission group.
func (upg *UserPermissionGroup) BeforeCreate(tx *gorm.DB) error {
	if upg.ID == "" {
		upg.ID = uuid.New().String()
	}
	return nil
}

// IsExpired returns true if the permission group assignment has expired.
func (upg *UserPermissionGroup) IsExpired() bool {
	if upg.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*upg.ExpiresAt)
}

// IsValid returns true if the permission group assignment is active and not expired.
func (upg *UserPermissionGroup) IsValid() bool {
	return upg.IsActive && !upg.IsExpired()
}

// Predefined permission groups
var (
	// Standard user - basic access
	StandardUserPermissions = PermissionSlice{
		PermissionUserView,
		PermissionApplicationView,
		PermissionRoleView,
		PermissionAccessRequestView,
		PermissionWorkspaceView,
	}

	// Application manager - can manage applications and roles
	ApplicationManagerPermissions = PermissionSlice{
		PermissionUserView,
		PermissionApplicationView,
		PermissionApplicationEdit,
		PermissionApplicationCreate,
		PermissionRoleView,
		PermissionRoleEdit,
		PermissionRoleCreate,
		PermissionRoleAssign,
		PermissionAccessRequestView,
		PermissionAccessRequestApprove,
		PermissionWorkspaceView,
		PermissionAuditLogView,
	}

	// Workspace admin - can manage workspace integration
	WorkspaceAdminPermissions = PermissionSlice{
		PermissionUserView,
		PermissionUserEdit,
		PermissionApplicationView,
		PermissionRoleView,
		PermissionAccessRequestView,
		PermissionWorkspaceView,
		PermissionWorkspaceSync,
		PermissionWorkspaceGroupManage,
		PermissionWorkspaceOrgUnitView,
		PermissionWorkspaceAdmin,
		PermissionAuditLogView,
	}

	// System administrator - full access
	SystemAdminPermissions = PermissionSlice{
		PermissionUserView,
		PermissionUserEdit,
		PermissionUserDelete,
		PermissionUserAdmin,
		PermissionApplicationView,
		PermissionApplicationEdit,
		PermissionApplicationCreate,
		PermissionApplicationDelete,
		PermissionApplicationAdmin,
		PermissionRoleView,
		PermissionRoleEdit,
		PermissionRoleCreate,
		PermissionRoleDelete,
		PermissionRoleAssign,
		PermissionAccessRequestView,
		PermissionAccessRequestApprove,
		PermissionAccessRequestAdmin,
		PermissionWorkspaceView,
		PermissionWorkspaceSync,
		PermissionWorkspaceGroupManage,
		PermissionWorkspaceOrgUnitView,
		PermissionWorkspaceAdmin,
		PermissionAuditLogView,
		PermissionAuditAdmin,
		PermissionSystemConfig,
		PermissionSystemAdmin,
		PermissionTerraformView,
		PermissionTerraformSync,
		PermissionTerraformAdmin,
	}
)

// TableName returns the table name for UserPermission.
func (UserPermission) TableName() string {
	return "user_permissions"
}

// TableName returns the table name for UserPermissionGroup.
func (UserPermissionGroup) TableName() string {
	return "user_permission_groups"
}