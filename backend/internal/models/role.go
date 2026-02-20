package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Role represents an access role in the system.
type Role struct {
	ID                  string     `json:"id" gorm:"type:uuid;primaryKey"`
	ApplicationID       string     `json:"application_id" gorm:"type:uuid;index"`
	Name                string     `json:"name" gorm:"not null"`
	Description         string     `json:"description"`
	TerraformResource   string     `json:"terraform_resource"`
	Permission          string     `json:"permission" gorm:"default:pull"`
	IsActive            bool       `json:"is_active" gorm:"default:true"`

	// Terraform sync fields
	TerraformKey        *string    `json:"terraform_key" gorm:"index"`           // Key from terraform outputs
	ExternalResourceID  *string    `json:"external_resource_id" gorm:"index"`    // Provider's external ID
	ParentRoleID        *string    `json:"parent_role_id" gorm:"type:uuid;index"`          // Parent role reference
	SyncStatus          string     `json:"sync_status" gorm:"default:'pending'"` // 'pending', 'synced', 'error'
	LastSyncedAt        *time.Time `json:"last_synced_at"`

	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`

	// Associations
	Application *Application `json:"application,omitempty" gorm:"foreignKey:ApplicationID"`
	Users       []User       `json:"users,omitempty" gorm:"many2many:user_roles;"`
	ParentRole  *Role        `json:"parent_role,omitempty" gorm:"foreignKey:ParentRoleID"`
	ChildRoles  []Role       `json:"child_roles,omitempty" gorm:"foreignKey:ParentRoleID"`
}

// BeforeCreate generates a UUID before creating a new role.
func (r *Role) BeforeCreate(tx *gorm.DB) error {
	if r.ID == "" {
		r.ID = uuid.New().String()
	}
	return nil
}
