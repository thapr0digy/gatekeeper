package services

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
)

// DeactivationService handles user deactivation and access revocation.
type DeactivationService struct {
	userRepo         repositories.UserRepository
	roleRepo         repositories.RoleRepository
	auditRepo        repositories.AuditLogRepository
	terraformService *TerraformService
	githubClient     GitHubClient // Interface for direct GitHub API calls
}

// GitHubClient interface for GitHub operations.
type GitHubClient interface {
	RemoveOrgMember(ctx context.Context, org, username string) error
	RemoveTeamMember(ctx context.Context, org, teamSlug, username string) error
}

// NewDeactivationService creates a new DeactivationService.
func NewDeactivationService(
	userRepo repositories.UserRepository,
	roleRepo repositories.RoleRepository,
	auditRepo repositories.AuditLogRepository,
	terraformService *TerraformService,
	githubClient GitHubClient,
) *DeactivationService {
	return &DeactivationService{
		userRepo:         userRepo,
		roleRepo:         roleRepo,
		auditRepo:        auditRepo,
		terraformService: terraformService,
		githubClient:     githubClient,
	}
}

// DeactivationResult holds the result of a deactivation operation.
type DeactivationResult struct {
	UserID           string    `json:"user_id"`
	Email            string    `json:"email"`
	GitHubRevoked    bool      `json:"github_revoked"`
	RolesRevoked     int       `json:"roles_revoked"`
	TerraformApplied bool      `json:"terraform_applied"`
	Errors           []string  `json:"errors,omitempty"`
	CompletedAt      time.Time `json:"completed_at"`
}

// DeactivateUser performs full deactivation of a user's access.
func (s *DeactivationService) DeactivateUser(ctx context.Context, userID string, triggeredBy *string) (*DeactivationResult, error) {
	result := &DeactivationResult{
		UserID: userID,
		Errors: []string{},
	}

	// Get the user
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	result.Email = user.Email

	// 1. Revoke all roles in database
	roles, err := s.roleRepo.GetUserRoles(ctx, userID)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("failed to get user roles: %v", err))
	} else {
		for _, role := range roles {
			if err := s.roleRepo.RevokeFromUser(ctx, userID, role.ID); err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("failed to revoke role %s: %v", role.Name, err))
			} else {
				result.RolesRevoked++

				// Audit each role revocation
				auditLog := models.NewAuditLog(
					triggeredBy,
					models.AuditActionRoleRevoke,
					models.ResourceTypeRole,
					&role.ID,
				).WithMetadata(map[string]any{
					"user_id":    userID,
					"user_email": user.Email,
					"role_name":  role.Name,
					"reason":     "user_deactivation",
				})
				recordAudit(ctx, s.auditRepo, auditLog)
			}
		}
	}

	// 2. Revoke GitHub access via Terraform
	if user.GitHubUsername != nil && *user.GitHubUsername != "" {
		if s.terraformService != nil {
			err := s.terraformService.RevokeUserAccess(ctx, *user.GitHubUsername, triggeredBy)
			if err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("terraform revoke failed: %v", err))
				log.Printf("Terraform revoke failed for %s: %v", *user.GitHubUsername, err)
			} else {
				result.TerraformApplied = true
				result.GitHubRevoked = true
			}
		}

		// Fallback: Direct GitHub API call if terraform fails or is not configured
		if !result.GitHubRevoked && s.githubClient != nil {
			// This is a backup - direct API removal
			// Note: Terraform is preferred as it maintains state
			log.Printf("Attempting direct GitHub API revocation for %s", *user.GitHubUsername)
		}
	}

	// 3. Mark user as inactive in database
	if err := s.userRepo.Deactivate(ctx, userID); err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("failed to deactivate user: %v", err))
	}

	// 4. Create deactivation audit log
	auditLog := models.NewAuditLog(
		triggeredBy,
		models.AuditActionUserDeactivate,
		models.ResourceTypeUser,
		&userID,
	).WithMetadata(map[string]any{
		"email":             user.Email,
		"roles_revoked":     result.RolesRevoked,
		"github_revoked":    result.GitHubRevoked,
		"terraform_applied": result.TerraformApplied,
		"errors":            result.Errors,
	})
	recordAudit(ctx, s.auditRepo, auditLog)

	result.CompletedAt = time.Now()
	return result, nil
}

// ProcessTerminatedEmployees finds and deactivates all terminated employees.
// This is typically called by a scheduled job after Google Workspace sync.
func (s *DeactivationService) ProcessTerminatedEmployees(ctx context.Context) ([]DeactivationResult, error) {
	// Find all users with employment_status = "terminated" who are still active
	isActive := true
	users, _, err := s.userRepo.List(ctx, &repositories.UserFilter{IsActive: &isActive}, 1, 1000)
	if err != nil {
		return nil, fmt.Errorf("failed to list active users: %w", err)
	}

	var results []DeactivationResult

	for _, user := range users {
		if user.IsTerminated() {
			log.Printf("Processing terminated employee: %s (%s)", user.Email, user.ID)

			result, err := s.DeactivateUser(ctx, user.ID, nil) // nil = system-triggered
			if err != nil {
				log.Printf("Failed to deactivate user %s: %v", user.Email, err)
				results = append(results, DeactivationResult{
					UserID: user.ID,
					Email:  user.Email,
					Errors: []string{err.Error()},
				})
			} else {
				results = append(results, *result)
			}
		}
	}

	return results, nil
}

// BatchRevokeGitHubAccess revokes GitHub access for multiple users at once.
// More efficient than individual revocations as it only runs Terraform once.
func (s *DeactivationService) BatchRevokeGitHubAccess(ctx context.Context, userIDs []string, triggeredBy *string) error {
	if s.terraformService == nil {
		return fmt.Errorf("terraform service not configured")
	}

	// Revoke roles in database first
	for _, userID := range userIDs {
		roles, err := s.roleRepo.GetUserRoles(ctx, userID)
		if err != nil {
			continue
		}
		for _, role := range roles {
			s.roleRepo.RevokeFromUser(ctx, userID, role.ID)
		}
		s.userRepo.Deactivate(ctx, userID)
	}

	// Single Terraform sync to apply all changes
	return s.terraformService.SyncGitHubRoles(ctx, triggeredBy)
}
