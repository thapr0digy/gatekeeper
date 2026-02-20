package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AssignmentType represents the type of base assignment (job title or department).
type AssignmentType string

const (
	AssignmentTypeJobTitle   AssignmentType = "job_title"
	AssignmentTypeDepartment AssignmentType = "department"
)

// BaseApplicationAssignment represents an application assigned as base for a job role/department.
// Users matching the assignment criteria receive permanent access (no expiration).
type BaseApplicationAssignment struct {
	ID              string         `json:"id" gorm:"type:uuid;primaryKey"`
	ApplicationID   string         `json:"application_id" gorm:"type:uuid;not null;index"`
	AssignmentType  AssignmentType `json:"assignment_type" gorm:"size:20;not null"`
	AssignmentValue string         `json:"assignment_value" gorm:"size:255;not null"`
	AccessLevel     string         `json:"access_level" gorm:"size:50;default:'read'"`
	AssignedBy      *string        `json:"assigned_by" gorm:"type:uuid"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`

	// Associations
	Application *Application `json:"application,omitempty" gorm:"foreignKey:ApplicationID"`
	Assigner    *User        `json:"assigner,omitempty" gorm:"foreignKey:AssignedBy"`
}

// BeforeCreate generates a UUID before creating a new base assignment.
func (b *BaseApplicationAssignment) BeforeCreate(tx *gorm.DB) error {
	if b.ID == "" {
		b.ID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for BaseApplicationAssignment.
func (BaseApplicationAssignment) TableName() string {
	return "base_application_assignments"
}

// MatchesUser returns true if this assignment matches the user's attributes.
func (b *BaseApplicationAssignment) MatchesUser(user *User) bool {
	switch b.AssignmentType {
	case AssignmentTypeJobTitle:
		return user.JobTitle == b.AssignmentValue
	case AssignmentTypeDepartment:
		return user.Department == b.AssignmentValue
	default:
		return false
	}
}
