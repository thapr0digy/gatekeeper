package models

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ApplicationGroupMapping links an application role to a Google Workspace group.
// When a user is granted a role, they are added to the corresponding group.
type ApplicationGroupMapping struct {
	ID               string      `json:"id" gorm:"type:uuid;primaryKey"`
	ApplicationID    string      `json:"application_id" gorm:"type:uuid;not null;uniqueIndex:idx_app_role_unique"`
	RoleID           string      `json:"role_id" gorm:"type:uuid;not null;uniqueIndex:idx_app_role_unique"`
	GoogleGroupEmail string      `json:"google_group_email" gorm:"not null;index:idx_group_email"`
	CreatedAt        time.Time   `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt        time.Time   `json:"updated_at" gorm:"autoUpdateTime"`

	Application *Application `json:"application,omitempty" gorm:"foreignKey:ApplicationID"`
	Role        *Role        `json:"role,omitempty" gorm:"foreignKey:RoleID"`
}

// TableName returns the table name for ApplicationGroupMapping.
func (ApplicationGroupMapping) TableName() string {
	return "application_group_mappings"
}

// BeforeCreate generates a UUID before creating a new application group mapping.
func (m *ApplicationGroupMapping) BeforeCreate(tx *gorm.DB) error {
	if m.ID == "" {
		m.ID = uuid.New().String()
	}
	return nil
}

// Validate checks if the ApplicationGroupMapping has valid data.
func (m *ApplicationGroupMapping) Validate() error {
	if m.ApplicationID == "" {
		return fmt.Errorf("application_id is required")
	}
	if m.RoleID == "" {
		return fmt.Errorf("role_id is required")
	}
	if m.GoogleGroupEmail == "" {
		return fmt.Errorf("google_group_email is required")
	}
	if !isValidEmail(m.GoogleGroupEmail) {
		return fmt.Errorf("google_group_email is not a valid email address")
	}
	return nil
}

// isValidEmail performs a basic email format check.
func isValidEmail(email string) bool {
	parts := strings.SplitN(email, "@", 2)
	if len(parts) != 2 {
		return false
	}
	local, domain := parts[0], parts[1]
	if local == "" || domain == "" {
		return false
	}
	if !strings.Contains(domain, ".") {
		return false
	}
	return true
}
