package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// TerraformResource represents an infrastructure resource managed by Terraform.
type TerraformResource struct {
	ID               string    `json:"id" gorm:"type:uuid;primaryKey"`
	Provider         string    `json:"provider" gorm:"not null;index;uniqueIndex:idx_provider_terraform_key,priority:1;uniqueIndex:idx_provider_external_id,priority:1"` // 'github', 'google_workspace'
	ResourceType     string    `json:"resource_type" gorm:"not null"`                                                                                                    // 'team', 'group', 'repository'
	TerraformKey     string    `json:"terraform_key" gorm:"not null;uniqueIndex:idx_provider_terraform_key,priority:2"`
	ExternalID       string    `json:"external_id" gorm:"not null;uniqueIndex:idx_provider_external_id,priority:2"`
	Name             string    `json:"name" gorm:"not null"`
	Description      string    `json:"description"`
	ParentResourceID *string   `json:"parent_resource_id" gorm:"type:uuid;index"`
	Metadata         JSONMap   `json:"metadata" gorm:"type:json"` // Provider-specific metadata
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	// Associations
	ParentResource *TerraformResource   `json:"parent_resource,omitempty" gorm:"foreignKey:ParentResourceID"`
	ChildResources []*TerraformResource `json:"child_resources,omitempty" gorm:"foreignKey:ParentResourceID"`
}

// BeforeCreate generates a UUID before creating a new terraform resource.
func (tr *TerraformResource) BeforeCreate(tx *gorm.DB) error {
	if tr.ID == "" {
		tr.ID = uuid.New().String()
	}
	return nil
}

// TerraformSyncOperation represents a sync operation between Terraform and Gatekeeper.
type TerraformSyncOperation struct {
	ID               string     `json:"id" gorm:"type:uuid;primaryKey"`
	OperationType    string     `json:"operation_type" gorm:"not null"`  // 'sync_all', 'sync_provider'
	Provider         *string    `json:"provider"`                        // specific provider or NULL for all
	Status           string     `json:"status" gorm:"default:'running'"` // 'running', 'completed', 'failed'
	StartedAt        time.Time  `json:"started_at"`
	CompletedAt      *time.Time `json:"completed_at"`
	DurationMs       *int       `json:"duration_ms"` // operation duration in milliseconds
	ResourcesCreated int        `json:"resources_created" gorm:"default:0"`
	ResourcesUpdated int        `json:"resources_updated" gorm:"default:0"`
	ResourcesDeleted int        `json:"resources_deleted" gorm:"default:0"`
	RolesCreated     int        `json:"roles_created" gorm:"default:0"`
	RolesUpdated     int        `json:"roles_updated" gorm:"default:0"`
	ErrorMessage     string     `json:"error_message" gorm:"type:text"`
	TriggeredBy      string     `json:"triggered_by" gorm:"default:'scheduled'"` // 'manual', 'scheduled', 'startup'
	Metadata         JSONMap    `json:"metadata" gorm:"type:json"`
}

// BeforeCreate generates a UUID before creating a new sync operation.
func (tso *TerraformSyncOperation) BeforeCreate(tx *gorm.DB) error {
	if tso.ID == "" {
		tso.ID = uuid.New().String()
	}
	return nil
}

// Complete marks the sync operation as completed and calculates duration.
func (tso *TerraformSyncOperation) Complete() {
	now := time.Now()
	tso.CompletedAt = &now
	tso.Status = "completed"
	durationMs := int(now.Sub(tso.StartedAt).Milliseconds())
	tso.DurationMs = &durationMs
}

// Fail marks the sync operation as failed with an error message.
func (tso *TerraformSyncOperation) Fail(err error) {
	now := time.Now()
	tso.CompletedAt = &now
	tso.Status = "failed"
	tso.ErrorMessage = err.Error()
	durationMs := int(now.Sub(tso.StartedAt).Milliseconds())
	tso.DurationMs = &durationMs
}

// IsCompleted returns true if the operation is in a terminal state.
func (tso *TerraformSyncOperation) IsCompleted() bool {
	return tso.Status == "completed" || tso.Status == "failed"
}

// GetDuration returns the operation duration as a time.Duration.
func (tso *TerraformSyncOperation) GetDuration() time.Duration {
	if tso.DurationMs != nil {
		return time.Duration(*tso.DurationMs) * time.Millisecond
	}
	if tso.CompletedAt != nil {
		return tso.CompletedAt.Sub(tso.StartedAt)
	}
	return time.Since(tso.StartedAt)
}

// JSONMap is a helper type for JSON metadata fields.
type JSONMap map[string]any

// Value implements the driver.Valuer interface for database storage.
func (j JSONMap) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan implements the sql.Scanner interface for database retrieval.
func (j *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("cannot scan %T into JSONMap", value)
	}

	return json.Unmarshal(bytes, j)
}
