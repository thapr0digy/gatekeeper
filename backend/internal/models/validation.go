package models

import (
	"errors"
	"fmt"
	"time"
)

// ValidationError represents a validation error with field details.
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// ExpirationValidationDetails provides context about expiration validation failures.
type ExpirationValidationDetails struct {
	MaxDurationHours int              `json:"max_duration_hours"`
	CriticalityLevel CriticalityLevel `json:"criticality_level"`
	RequestedHours   float64          `json:"requested_hours,omitempty"`
}

// ValidateAccessRequestExpiration validates the expiration time for an access request.
// If expiresAt is nil, it sets it to the application's default duration.
// Returns an error if validation fails.
func ValidateAccessRequestExpiration(expiresAt *time.Time, app *Application) (*time.Time, error) {
	now := time.Now()
	minExpiry := now.Add(1 * time.Hour)
	maxExpiry := now.Add(time.Duration(app.MaxAccessDurationHours) * time.Hour)

	// Apply default if not specified
	if expiresAt == nil || expiresAt.IsZero() {
		defaultExpiry := now.Add(time.Duration(app.DefaultAccessDurationHours) * time.Hour)
		return &defaultExpiry, nil
	}

	// Validate minimum (at least 1 hour)
	if expiresAt.Before(minExpiry) {
		return nil, &ValidationError{
			Field:   "expires_at",
			Message: "expiration must be at least 1 hour from now",
		}
	}

	// Validate maximum
	if expiresAt.After(maxExpiry) {
		requestedHours := time.Until(*expiresAt).Hours()
		return nil, &ValidationError{
			Field:   "expires_at",
			Message: fmt.Sprintf("expiration cannot exceed %d hours for %s applications", app.MaxAccessDurationHours, app.CriticalityLevel),
			Details: ExpirationValidationDetails{
				MaxDurationHours: app.MaxAccessDurationHours,
				CriticalityLevel: app.CriticalityLevel,
				RequestedHours:   requestedHours,
			},
		}
	}

	return expiresAt, nil
}

// ValidateCriticalityLevel validates that the criticality level is valid.
func ValidateCriticalityLevel(level CriticalityLevel) error {
	switch level {
	case CriticalityStandard, CriticalitySensitive, CriticalityCritical:
		return nil
	default:
		return errors.New("invalid criticality level: must be 'standard', 'sensitive', or 'critical'")
	}
}

// ValidateAccessLevel validates that the access level is valid.
func ValidateAccessLevel(level string) error {
	switch level {
	case "read", "write", "admin":
		return nil
	default:
		return errors.New("invalid access level: must be 'read', 'write', or 'admin'")
	}
}

// ValidateAssignmentType validates that the assignment type is valid.
func ValidateAssignmentType(t AssignmentType) error {
	switch t {
	case AssignmentTypeJobTitle, AssignmentTypeDepartment:
		return nil
	default:
		return errors.New("invalid assignment type: must be 'job_title' or 'department'")
	}
}

// ValidateDataSensitivity validates a data sensitivity value.
func ValidateDataSensitivity(ds DataSensitivity) error {
	switch ds {
	case DataSensitivityPII, DataSensitivityPHI, DataSensitivityFinancial, DataSensitivityCredentials,
		DataSensitivitySourceCode, DataSensitivityInternalBiz, DataSensitivityInfraConfig,
		DataSensitivityPublic, DataSensitivityNone:
		return nil
	default:
		return fmt.Errorf("invalid data sensitivity: %s", ds)
	}
}

// ValidateToolType validates a tool type value.
func ValidateToolType(tt ToolType) error {
	switch tt {
	case ToolTypeInternal, ToolTypeExternal:
		return nil
	default:
		return fmt.Errorf("invalid tool type: %s", tt)
	}
}

// ValidateBusinessCriticality validates a business criticality value.
func ValidateBusinessCriticality(bc BusinessCriticality) error {
	switch bc {
	case BusinessCriticalityMission, BusinessCriticalityImportant, BusinessCriticalityNiceToHave:
		return nil
	default:
		return fmt.Errorf("invalid business criticality: %s", bc)
	}
}
