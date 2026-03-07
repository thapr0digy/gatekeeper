package models

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

// AppType represents the type of application.
type AppType string

const (
	AppTypeGitHub          AppType = "github"
	AppTypeCustom          AppType = "custom"
	AppTypeGoogleWorkspace AppType = "google_workspace"
)

// CriticalityLevel represents the criticality classification of an application.
type CriticalityLevel string

const (
	CriticalityStandard  CriticalityLevel = "standard"
	CriticalitySensitive CriticalityLevel = "sensitive"
	CriticalityCritical  CriticalityLevel = "critical"
)

// DataSensitivity represents the type of data accessed by the application.
type DataSensitivity string

const (
	DataSensitivityPII            DataSensitivity = "pii"
	DataSensitivityPHI            DataSensitivity = "phi"
	DataSensitivityFinancial      DataSensitivity = "financial"
	DataSensitivityCredentials    DataSensitivity = "credentials"
	DataSensitivitySourceCode     DataSensitivity = "source_code"
	DataSensitivityInternalBiz    DataSensitivity = "internal_business"
	DataSensitivityInfraConfig    DataSensitivity = "infrastructure"
	DataSensitivityPublic         DataSensitivity = "public"
	DataSensitivityNone           DataSensitivity = "none"
)

// ToolType represents whether the application is internal or external.
type ToolType string

const (
	ToolTypeInternal ToolType = "internal"
	ToolTypeExternal ToolType = "external"
)

// BusinessCriticality represents the business impact of the application.
type BusinessCriticality string

const (
	BusinessCriticalityMission    BusinessCriticality = "mission_critical"
	BusinessCriticalityImportant  BusinessCriticality = "important"
	BusinessCriticalityNiceToHave BusinessCriticality = "nice_to_have"
)

// CriticalityConfig holds the duration constraints for a criticality level.
type CriticalityConfig struct {
	MaxHours     int   `json:"max_hours"`
	DefaultHours int   `json:"default_hours"`
	Options      []int `json:"options"` // Recommended options in hours
}

// CriticalityConfigs maps criticality levels to their duration constraints.
var CriticalityConfigs = map[CriticalityLevel]CriticalityConfig{
	CriticalityCritical:  {MaxHours: 24, DefaultHours: 8, Options: []int{4, 8, 24}},
	CriticalitySensitive: {MaxHours: 168, DefaultHours: 72, Options: []int{24, 72, 168}},   // 7 days, 3 days
	CriticalityStandard:  {MaxHours: 336, DefaultHours: 168, Options: []int{72, 168, 336}}, // 14 days, 7 days
}

// GetCriticalityConfig returns the configuration for a criticality level.
func GetCriticalityConfig(level CriticalityLevel) CriticalityConfig {
	if cfg, ok := CriticalityConfigs[level]; ok {
		return cfg
	}
	return CriticalityConfigs[CriticalityStandard]
}

// BaseCriticalityMatrix determines base criticality from data sensitivity + tool type
var BaseCriticalityMatrix = map[DataSensitivity]map[ToolType]CriticalityLevel{
	DataSensitivityPII:         {ToolTypeInternal: CriticalityCritical, ToolTypeExternal: CriticalityCritical},
	DataSensitivityPHI:         {ToolTypeInternal: CriticalityCritical, ToolTypeExternal: CriticalityCritical},
	DataSensitivityFinancial:   {ToolTypeInternal: CriticalityCritical, ToolTypeExternal: CriticalityCritical},
	DataSensitivityCredentials: {ToolTypeInternal: CriticalityCritical, ToolTypeExternal: CriticalityCritical},
	DataSensitivitySourceCode:  {ToolTypeInternal: CriticalitySensitive, ToolTypeExternal: CriticalityCritical},
	DataSensitivityInternalBiz: {ToolTypeInternal: CriticalitySensitive, ToolTypeExternal: CriticalityCritical},
	DataSensitivityInfraConfig: {ToolTypeInternal: CriticalitySensitive, ToolTypeExternal: CriticalityCritical},
	DataSensitivityPublic:      {ToolTypeInternal: CriticalityStandard, ToolTypeExternal: CriticalitySensitive},
	DataSensitivityNone:        {ToolTypeInternal: CriticalityStandard, ToolTypeExternal: CriticalityStandard},
}

// DetermineCriticality calculates the final criticality level and duration from three factors.
func DetermineCriticality(dataSensitivity DataSensitivity, toolType ToolType, businessCriticality BusinessCriticality) (CriticalityLevel, time.Duration) {
	// Step 1: Get base criticality
	baseCriticality := CriticalityStandard
	if sensitivityMap, ok := BaseCriticalityMatrix[dataSensitivity]; ok {
		if level, ok := sensitivityMap[toolType]; ok {
			baseCriticality = level
		}
	}

	// Step 2: Apply business criticality modifier
	finalCriticality := baseCriticality
	if businessCriticality == BusinessCriticalityMission {
		// Elevate by one level
		if baseCriticality == CriticalityStandard {
			finalCriticality = CriticalitySensitive
		} else if baseCriticality == CriticalitySensitive {
			finalCriticality = CriticalityCritical
		}
	}

	// Step 3: Determine duration
	duration := calculateDuration(finalCriticality, businessCriticality, dataSensitivity, toolType)

	return finalCriticality, duration
}

func calculateDuration(criticality CriticalityLevel, businessCriticality BusinessCriticality, dataSensitivity DataSensitivity, toolType ToolType) time.Duration {
	var baseDuration time.Duration

	switch criticality {
	case CriticalityCritical:
		// External regulatory data gets 12h, others get 24h
		if toolType == ToolTypeExternal && isRegulatoryData(dataSensitivity) {
			baseDuration = 12 * time.Hour
		} else {
			baseDuration = 24 * time.Hour
		}
	case CriticalitySensitive:
		baseDuration = 7 * 24 * time.Hour // 7 days
	case CriticalityStandard:
		baseDuration = 14 * 24 * time.Hour // 14 days
	}

	// Apply business criticality duration modifiers
	switch businessCriticality {
	case BusinessCriticalityMission:
		// Shortened durations for mission-critical apps
		switch criticality {
		case CriticalitySensitive:
			return 3 * 24 * time.Hour // 3 days instead of 1 week
		default:
			return time.Duration(float64(baseDuration) * 0.5) // -50% for Critical/Standard
		}
	case BusinessCriticalityNiceToHave:
		// Extended durations for nice-to-have apps
		switch criticality {
		case CriticalityStandard:
			return 3 * 7 * 24 * time.Hour // 3 weeks instead of 2 weeks
		case CriticalitySensitive:
			return 10 * 24 * time.Hour // 10 days instead of 1 week
		default:
			return time.Duration(float64(baseDuration) * 1.5) // +50% for Critical
		}
	default: // Important
		return baseDuration
	}
}

func isRegulatoryData(dataSensitivity DataSensitivity) bool {
	return dataSensitivity == DataSensitivityPII ||
		dataSensitivity == DataSensitivityPHI ||
		dataSensitivity == DataSensitivityFinancial ||
		dataSensitivity == DataSensitivityCredentials
}

// Application represents a third-party application that users can request access to.
type Application struct {
	ID                string          `json:"id" gorm:"type:uuid;primaryKey"`
	Name              string          `json:"name" gorm:"not null"`
	Description       string          `json:"description"`
	AppType           AppType         `json:"app_type"`
	ExternalID        string          `json:"external_id"`

	// Multiple owners replace single owner
	OwnerIDs          pq.StringArray  `json:"owner_ids" gorm:"type:text[]"`
	Owners            []*User         `json:"owners,omitempty" gorm:"many2many:application_owners;"`

	RequiresApproval  bool            `json:"requires_approval" gorm:"default:true"`
	AutoApprovalRules json.RawMessage `json:"auto_approval_rules" gorm:"type:text"`
	IsActive          bool            `json:"is_active" gorm:"default:true"`

	// Three-factor criticality classification
	DataSensitivity    DataSensitivity    `json:"data_sensitivity" gorm:"default:'none'"`
	ToolType           ToolType           `json:"tool_type" gorm:"default:'external'"`
	BusinessCriticality BusinessCriticality `json:"business_criticality" gorm:"default:'important'"`

	// Derived criticality (calculated from three factors above)
	CriticalityLevel           CriticalityLevel `json:"criticality_level" gorm:"default:'standard'"`
	MaxAccessDurationHours     int              `json:"max_access_duration_hours" gorm:"default:336"`
	DefaultAccessDurationHours int              `json:"default_access_duration_hours" gorm:"default:168"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Associations
	Roles []Role `json:"roles,omitempty" gorm:"foreignKey:ApplicationID"`
}

// Validate checks if the Application has valid data.
func (a *Application) Validate() error {
	if len(a.OwnerIDs) == 0 {
		return fmt.Errorf("at least one owner required")
	}
	return nil
}

// HasOwner checks if the given user ID is one of the application owners.
func (a *Application) HasOwner(userID string) bool {
	for _, ownerID := range a.OwnerIDs {
		if ownerID == userID {
			return true
		}
	}
	return false
}

// GetFirstOwnerID returns the first owner ID for backwards compatibility.
// Returns nil if no owners exist.
func (a *Application) GetFirstOwnerID() *string {
	if len(a.OwnerIDs) == 0 {
		return nil
	}
	return &a.OwnerIDs[0]
}

// ExpirationOption represents a recommended expiration option for the UI.
type ExpirationOption struct {
	Hours     int    `json:"hours"`
	Label     string `json:"label"`
	IsDefault bool   `json:"is_default,omitempty"`
}

// GetExpirationOptions returns the recommended expiration options for this application.
// Options are filtered to not exceed the application's MaxAccessDurationHours.
func (a *Application) GetExpirationOptions() []ExpirationOption {
	config := GetCriticalityConfig(a.CriticalityLevel)
	maxHours := a.MaxAccessDurationHours

	var options []ExpirationOption
	for _, hours := range config.Options {
		if hours > maxHours {
			continue
		}
		label := formatDuration(hours)
		if hours == maxHours {
			label += " (maximum)"
		}
		options = append(options, ExpirationOption{
			Hours:     hours,
			Label:     label,
			IsDefault: hours == a.DefaultAccessDurationHours,
		})
	}

	// If no preset options fit, add the max as the only option
	if len(options) == 0 {
		options = append(options, ExpirationOption{
			Hours:     maxHours,
			Label:     formatDuration(maxHours) + " (maximum)",
			IsDefault: true,
		})
	}

	// Ensure at least one option is marked as default
	// If no exact match, pick the smallest option >= default duration
	hasDefault := false
	for _, o := range options {
		if o.IsDefault {
			hasDefault = true
			break
		}
	}
	if !hasDefault && len(options) > 0 {
		bestIdx := 0
		for i, o := range options {
			if o.Hours >= a.DefaultAccessDurationHours {
				bestIdx = i
				break
			}
			bestIdx = i
		}
		options[bestIdx].IsDefault = true
	}

	return options
}

// formatDuration formats hours into a human-readable duration string.
func formatDuration(hours int) string {
	if hours < 24 {
		return fmt.Sprintf("%d hours", hours)
	}
	days := hours / 24
	if days == 1 {
		return "1 day"
	}
	return fmt.Sprintf("%d days", days)
}


// SetCriticalityDefaults sets the max and default duration based on criticality level.
func (a *Application) SetCriticalityDefaults() {
	config := GetCriticalityConfig(a.CriticalityLevel)
	a.MaxAccessDurationHours = config.MaxHours
	a.DefaultAccessDurationHours = config.DefaultHours
}

// BeforeCreate generates a UUID before creating a new application.
func (a *Application) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = uuid.New().String()
	}
	return nil
}

// ApplicationRole represents the mapping between applications and roles.
type ApplicationRole struct {
	ID            string    `json:"id" gorm:"type:uuid;primaryKey"`
	ApplicationID string    `json:"application_id" gorm:"type:uuid;not null"`
	RoleID        string    `json:"role_id" gorm:"type:uuid;not null"`
	AccessLevel   string    `json:"access_level"`
	CreatedAt     time.Time `json:"created_at"`

	Application Application `json:"application,omitempty" gorm:"foreignKey:ApplicationID"`
	Role        Role        `json:"role,omitempty" gorm:"foreignKey:RoleID"`
}

// BeforeCreate generates a UUID before creating a new application role.
func (ar *ApplicationRole) BeforeCreate(tx *gorm.DB) error {
	if ar.ID == "" {
		ar.ID = uuid.New().String()
	}
	return nil
}

// TableName returns the table name for ApplicationRole.
func (ApplicationRole) TableName() string {
	return "application_roles"
}