package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DriftType string

const (
	DriftTypeUnauthorizedAccess DriftType = "unauthorized_access"
	DriftTypeMissingAccess      DriftType = "missing_access"
)

type DriftRemediationStatus string

const (
	DriftStatusPending  DriftRemediationStatus = "pending"
	DriftStatusRemoved  DriftRemediationStatus = "removed"
	DriftStatusApproved DriftRemediationStatus = "approved"
	DriftStatusIgnored  DriftRemediationStatus = "ignored"
)

type DriftEvent struct {
	ID                string                 `json:"id" gorm:"type:uuid;primaryKey"`
	Provider          string                 `json:"provider" gorm:"size:50;not null;default:'github'"`
	DriftType         DriftType              `json:"drift_type" gorm:"size:50;not null"`
	ExternalUser      string                 `json:"external_user" gorm:"size:255;not null"`
	ExternalResource  string                 `json:"external_resource" gorm:"size:255;not null"`
	GoogleGroupEmail  string                 `json:"google_group_email" gorm:"size:255"`
	RoleID            *string                `json:"role_id" gorm:"type:uuid"`
	ApplicationID     *string                `json:"application_id" gorm:"type:uuid"`
	DetectedAt        time.Time              `json:"detected_at" gorm:"not null;default:CURRENT_TIMESTAMP"`
	RemediationStatus DriftRemediationStatus `json:"remediation_status" gorm:"size:50;not null;default:'pending'"`
	RemediationAction string                 `json:"remediation_action" gorm:"size:50"`
	RemediatedAt      *time.Time             `json:"remediated_at"`
	RemediatedBy      *string                `json:"remediated_by" gorm:"type:uuid"`
	Notes             string                 `json:"notes" gorm:"type:text"`
	CreatedAt         time.Time              `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt         time.Time              `json:"updated_at" gorm:"autoUpdateTime"`

	Role        *Role        `json:"role,omitempty" gorm:"foreignKey:RoleID"`
	Application *Application `json:"application,omitempty" gorm:"foreignKey:ApplicationID"`
}

func (DriftEvent) TableName() string {
	return "drift_events"
}

func (d *DriftEvent) BeforeCreate(tx *gorm.DB) error {
	if d.ID == "" {
		d.ID = uuid.New().String()
	}
	return nil
}

type DriftEventFilter struct {
	Status    string
	Provider  string
	DriftType string
	StartDate *time.Time
	EndDate   *time.Time
}

type DriftSummary struct {
	TotalPending   int64      `json:"total_pending"`
	TotalRemoved   int64      `json:"total_removed"`
	TotalApproved  int64      `json:"total_approved"`
	TotalIgnored   int64      `json:"total_ignored"`
	PendingLast24h int64      `json:"pending_last_24h"`
	LastScanAt     *time.Time `json:"last_scan_at"`
}
