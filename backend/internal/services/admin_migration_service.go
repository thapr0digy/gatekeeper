package services

import (
	"context"
	"fmt"
	"time"

	"github.com/yourorg/gatekeeper/internal/repositories"
)

// AdminMigrationService provides tools for migrating from boolean admin flags to workspace group-based access.
type AdminMigrationService struct {
	userRepo                repositories.UserRepository
	workspaceAuthService   *WorkspaceAuthorizationService
	adminGroupEmail        string
}

// NewAdminMigrationService creates a new admin migration service.
func NewAdminMigrationService(
	userRepo repositories.UserRepository,
	workspaceAuthService *WorkspaceAuthorizationService,
	adminGroupEmail string,
) *AdminMigrationService {
	return &AdminMigrationService{
		userRepo:             userRepo,
		workspaceAuthService: workspaceAuthService,
		adminGroupEmail:      adminGroupEmail,
	}
}

// MigrationStatus represents the status of admin migration for a user.
type MigrationStatus struct {
	UserID                 string `json:"user_id"`
	Email                  string `json:"email"`
	FirstName              string `json:"first_name"`
	LastName               string `json:"last_name"`
	LegacyIsAdmin          bool   `json:"legacy_is_admin"`          // Current database is_admin flag
	WorkspaceHasAccess     bool   `json:"workspace_has_access"`     // Has access via workspace group
	WorkspaceCheckError    string `json:"workspace_check_error"`    // Error when checking workspace access
	ConsistencyStatus      string `json:"consistency_status"`       // "consistent", "inconsistent", "error"
	RecommendedAction      string `json:"recommended_action"`       // "none", "grant_workspace", "revoke_legacy", "investigate"
}

// GetMigrationStatus returns the migration status comparing database admin flags to workspace group membership.
func (s *AdminMigrationService) GetMigrationStatus(ctx context.Context) ([]MigrationStatus, error) {
	// Get all users (no filter, no pagination)
	users, _, err := s.userRepo.List(ctx, nil, 0, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	var statuses []MigrationStatus

	for _, user := range users {
		status := MigrationStatus{
			UserID:            user.ID,
			Email:             user.Email,
			FirstName:         user.FirstName,
			LastName:          user.LastName,
			LegacyIsAdmin:     user.IsAdmin,
		}

		// Check workspace group membership if service is available
		if s.workspaceAuthService != nil && s.adminGroupEmail != "" {
			hasAccess, err := s.workspaceAuthService.CheckAdminAccess(ctx, user.Email)
			if err != nil {
				status.WorkspaceCheckError = err.Error()
				status.ConsistencyStatus = "error"
				status.RecommendedAction = "investigate"
			} else {
				status.WorkspaceHasAccess = hasAccess

				// Determine consistency
				if status.LegacyIsAdmin == status.WorkspaceHasAccess {
					status.ConsistencyStatus = "consistent"
					status.RecommendedAction = "none"
				} else {
					status.ConsistencyStatus = "inconsistent"
					if status.LegacyIsAdmin && !status.WorkspaceHasAccess {
						status.RecommendedAction = "grant_workspace"
					} else if !status.LegacyIsAdmin && status.WorkspaceHasAccess {
						status.RecommendedAction = "revoke_legacy" // Actually should grant legacy for backward compatibility
					}
				}
			}
		} else {
			status.ConsistencyStatus = "unknown"
			status.RecommendedAction = "none"
		}

		statuses = append(statuses, status)
	}

	return statuses, nil
}

// SyncAdminFlagFromGroup updates the is_admin database flag based on workspace group membership.
func (s *AdminMigrationService) SyncAdminFlagFromGroup(ctx context.Context, dryRun bool) (*AdminMigrationResult, error) {
	if s.workspaceAuthService == nil || s.adminGroupEmail == "" {
		return nil, fmt.Errorf("workspace authorization service not configured")
	}

	statuses, err := s.GetMigrationStatus(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get migration status: %w", err)
	}

	result := &AdminMigrationResult{
		TotalUsers:    len(statuses),
		StartTime:     time.Now(),
		DryRun:        dryRun,
	}

	for _, status := range statuses {
		if status.ConsistencyStatus == "error" {
			result.ErrorUsers++
			result.Errors = append(result.Errors, fmt.Sprintf("User %s (%s): %s", status.Email, status.UserID, status.WorkspaceCheckError))
			continue
		}

		if status.ConsistencyStatus == "inconsistent" {
			if status.RecommendedAction == "grant_workspace" {
				// User has legacy admin but not in workspace group - this suggests we should keep the legacy flag
				// since they were manually granted admin access
				result.SkippedUsers++
				result.Messages = append(result.Messages, fmt.Sprintf("Skipped %s (%s): has legacy admin but not in workspace group", status.Email, status.UserID))
			} else if status.RecommendedAction == "revoke_legacy" {
				// User is in workspace group but doesn't have legacy flag - update the flag
				if !dryRun {
					user, err := s.userRepo.GetByID(ctx, status.UserID)
					if err != nil {
						result.ErrorUsers++
						result.Errors = append(result.Errors, fmt.Sprintf("Failed to get user %s: %v", status.UserID, err))
						continue
					}
					user.IsAdmin = true
					if err := s.userRepo.Update(ctx, user); err != nil {
						result.ErrorUsers++
						result.Errors = append(result.Errors, fmt.Sprintf("Failed to update user %s: %v", status.UserID, err))
						continue
					}
				}
				result.UpdatedUsers++
				action := "Would update"
				if !dryRun {
					action = "Updated"
				}
				result.Messages = append(result.Messages, fmt.Sprintf("%s %s (%s): granted legacy admin flag based on workspace group membership", action, status.Email, status.UserID))
			}
		} else {
			result.ConsistentUsers++
		}
	}

	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)

	return result, nil
}

// DryRun performs a dry run of the admin flag sync without making changes.
func (s *AdminMigrationService) DryRun(ctx context.Context) (*AdminMigrationResult, error) {
	return s.SyncAdminFlagFromGroup(ctx, true)
}

// AdminMigrationResult represents the result of an admin migration sync operation.
type AdminMigrationResult struct {
	TotalUsers      int           `json:"total_users"`
	UpdatedUsers    int           `json:"updated_users"`
	ConsistentUsers int           `json:"consistent_users"`
	SkippedUsers    int           `json:"skipped_users"`
	ErrorUsers      int           `json:"error_users"`
	DryRun          bool          `json:"dry_run"`
	StartTime       time.Time     `json:"start_time"`
	EndTime         time.Time     `json:"end_time"`
	Duration        time.Duration `json:"duration"`
	Messages        []string      `json:"messages"`
	Errors          []string      `json:"errors"`
}

// GetSummary returns a human-readable summary of the sync result.
func (r *AdminMigrationResult) GetSummary() string {
	action := "Updated"
	if r.DryRun {
		action = "Would update"
	}

	summary := fmt.Sprintf("Migration sync completed in %v:\n", r.Duration)
	summary += fmt.Sprintf("- Total users: %d\n", r.TotalUsers)
	summary += fmt.Sprintf("- %s: %d\n", action, r.UpdatedUsers)
	summary += fmt.Sprintf("- Already consistent: %d\n", r.ConsistentUsers)
	summary += fmt.Sprintf("- Skipped: %d\n", r.SkippedUsers)
	summary += fmt.Sprintf("- Errors: %d\n", r.ErrorUsers)

	return summary
}

// HasErrors returns true if there were any errors during the sync.
func (r *AdminMigrationResult) HasErrors() bool {
	return r.ErrorUsers > 0
}

// HasChanges returns true if any users would be updated.
func (r *AdminMigrationResult) HasChanges() bool {
	return r.UpdatedUsers > 0
}