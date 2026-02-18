package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
)

// TerraformConfig holds configuration for Terraform operations.
type TerraformConfig struct {
	WorkDir     string // Path to terraform environment directory
	GitHubOrg   string
	GitHubToken string
	AutoApply   bool   // If true, automatically apply after plan
	Environment string // dev, staging, prod
}

// TerraformService manages Terraform operations for role provisioning.
type TerraformService struct {
	config      *TerraformConfig
	userRepo    repositories.UserRepository
	roleRepo    repositories.RoleRepository
	auditRepo   repositories.AuditLogRepository
}

// NewTerraformService creates a new TerraformService.
func NewTerraformService(
	config *TerraformConfig,
	userRepo repositories.UserRepository,
	roleRepo repositories.RoleRepository,
	auditRepo repositories.AuditLogRepository,
) *TerraformService {
	return &TerraformService{
		config:    config,
		userRepo:  userRepo,
		roleRepo:  roleRepo,
		auditRepo: auditRepo,
	}
}

// GitHubRoleAssignments represents the structure for GitHub role assignments.
type GitHubRoleAssignments struct {
	UserRoleAssignments map[string][]string `json:"user_role_assignments"`
	TeamMaintainers     map[string][]string `json:"team_maintainers"`
}

// GenerateGitHubTfvars generates a terraform.tfvars.json file from current database state.
func (s *TerraformService) GenerateGitHubTfvars(ctx context.Context) (*GitHubRoleAssignments, error) {
	// Get all active users with their roles
	isActive := true
	users, _, err := s.userRepo.List(ctx, &repositories.UserFilter{IsActive: &isActive}, 1, 1000)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	assignments := &GitHubRoleAssignments{
		UserRoleAssignments: make(map[string][]string),
		TeamMaintainers:     make(map[string][]string),
	}

	for _, user := range users {
		// Skip users without GitHub username
		if user.GitHubUsername == nil || *user.GitHubUsername == "" {
			continue
		}

		// Get user's roles
		roles, err := s.roleRepo.GetUserRoles(ctx, user.ID)
		if err != nil {
			continue // Skip users with role fetch errors
		}

		if len(roles) > 0 {
			roleNames := make([]string, len(roles))
			for i, role := range roles {
				roleNames[i] = role.Name
			}
			assignments.UserRoleAssignments[*user.GitHubUsername] = roleNames
		}
	}

	return assignments, nil
}

// WriteTfvarsFile writes the assignments to a terraform.tfvars.json file.
func (s *TerraformService) WriteTfvarsFile(assignments *GitHubRoleAssignments) error {
	tfvarsPath := filepath.Join(s.config.WorkDir, "terraform.tfvars.json")

	// Build the complete tfvars structure
	tfvars := map[string]interface{}{
		"github_owner":          s.config.GitHubOrg,
		"user_role_assignments": assignments.UserRoleAssignments,
		"team_maintainers":      assignments.TeamMaintainers,
	}

	data, err := json.MarshalIndent(tfvars, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal tfvars: %w", err)
	}

	if err := os.WriteFile(tfvarsPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write tfvars file: %w", err)
	}

	return nil
}

// TerraformResult holds the result of a Terraform operation.
type TerraformResult struct {
	Success   bool      `json:"success"`
	Operation string    `json:"operation"` // init, plan, apply
	Output    string    `json:"output"`
	Error     string    `json:"error,omitempty"`
	StartedAt time.Time `json:"started_at"`
	EndedAt   time.Time `json:"ended_at"`
}

// Init runs terraform init.
func (s *TerraformService) Init(ctx context.Context) (*TerraformResult, error) {
	return s.runTerraform(ctx, "init", "-input=false")
}

// Plan runs terraform plan.
func (s *TerraformService) Plan(ctx context.Context) (*TerraformResult, error) {
	return s.runTerraform(ctx, "plan", "-input=false", "-out=tfplan")
}

// Apply runs terraform apply.
func (s *TerraformService) Apply(ctx context.Context) (*TerraformResult, error) {
	return s.runTerraform(ctx, "apply", "-input=false", "-auto-approve", "tfplan")
}

// ApplyWithoutPlan runs terraform apply without a saved plan.
func (s *TerraformService) ApplyWithoutPlan(ctx context.Context) (*TerraformResult, error) {
	return s.runTerraform(ctx, "apply", "-input=false", "-auto-approve")
}

// runTerraform executes a terraform command.
func (s *TerraformService) runTerraform(ctx context.Context, args ...string) (*TerraformResult, error) {
	result := &TerraformResult{
		Operation: args[0],
		StartedAt: time.Now(),
	}

	cmd := exec.CommandContext(ctx, "terraform", args...)
	cmd.Dir = s.config.WorkDir

	// Set environment variables
	cmd.Env = append(os.Environ(),
		"TF_VAR_github_token="+s.config.GitHubToken,
		"TF_IN_AUTOMATION=true",
	)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	result.EndedAt = time.Now()
	result.Output = stdout.String()

	if err != nil {
		result.Success = false
		result.Error = stderr.String()
		if result.Error == "" {
			result.Error = err.Error()
		}
		return result, fmt.Errorf("terraform %s failed: %w", args[0], err)
	}

	result.Success = true
	return result, nil
}

// SyncGitHubRoles performs a full sync of GitHub roles from database to GitHub.
func (s *TerraformService) SyncGitHubRoles(ctx context.Context, triggeredBy *string) error {
	// Generate assignments from database
	assignments, err := s.GenerateGitHubTfvars(ctx)
	if err != nil {
		return fmt.Errorf("failed to generate assignments: %w", err)
	}

	// Write tfvars file
	if err := s.WriteTfvarsFile(assignments); err != nil {
		return fmt.Errorf("failed to write tfvars: %w", err)
	}

	// Run terraform init
	if _, err := s.Init(ctx); err != nil {
		return fmt.Errorf("terraform init failed: %w", err)
	}

	// Run terraform plan
	planResult, err := s.Plan(ctx)
	if err != nil {
		return fmt.Errorf("terraform plan failed: %w", err)
	}

	// Check if there are changes to apply
	if strings.Contains(planResult.Output, "No changes") {
		// No changes needed
		return nil
	}

	// Apply changes if auto-apply is enabled
	if s.config.AutoApply {
		if _, err := s.Apply(ctx); err != nil {
			return fmt.Errorf("terraform apply failed: %w", err)
		}

		// Create audit log
		auditLog := models.NewAuditLog(
			triggeredBy,
			"terraform.github_sync",
			"",
			nil,
		).WithMetadata(map[string]interface{}{
			"environment":    s.config.Environment,
			"user_count":     len(assignments.UserRoleAssignments),
			"github_org":     s.config.GitHubOrg,
		})

		if err := s.auditRepo.Create(ctx, auditLog); err != nil {
			// Log but don't fail
			fmt.Printf("Failed to create audit log: %v\n", err)
		}
	}

	return nil
}

// RevokeUserAccess removes a user from all GitHub roles.
func (s *TerraformService) RevokeUserAccess(ctx context.Context, githubUsername string, triggeredBy *string) error {
	// Generate current assignments
	assignments, err := s.GenerateGitHubTfvars(ctx)
	if err != nil {
		return fmt.Errorf("failed to generate assignments: %w", err)
	}

	// Remove the user from assignments
	delete(assignments.UserRoleAssignments, githubUsername)

	// Also remove from maintainers
	for role := range assignments.TeamMaintainers {
		maintainers := assignments.TeamMaintainers[role]
		filtered := make([]string, 0, len(maintainers))
		for _, m := range maintainers {
			if m != githubUsername {
				filtered = append(filtered, m)
			}
		}
		assignments.TeamMaintainers[role] = filtered
	}

	// Write and apply
	if err := s.WriteTfvarsFile(assignments); err != nil {
		return fmt.Errorf("failed to write tfvars: %w", err)
	}

	if s.config.AutoApply {
		if _, err := s.Init(ctx); err != nil {
			return err
		}
		if _, err := s.ApplyWithoutPlan(ctx); err != nil {
			return err
		}
	}

	// Audit log
	auditLog := models.NewAuditLog(
		triggeredBy,
		models.AuditActionGitHubAccessRevoke,
		models.ResourceTypeUser,
		nil,
	).WithMetadata(map[string]interface{}{
		"github_username": githubUsername,
		"github_org":      s.config.GitHubOrg,
	})

	s.auditRepo.Create(ctx, auditLog)

	return nil
}

