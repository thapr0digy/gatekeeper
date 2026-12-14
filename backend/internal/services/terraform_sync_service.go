package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os/exec"
	"strings"
	"time"

	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
)

// TerraformSyncService manages syncing terraform outputs to Gatekeeper database.
type TerraformSyncService struct {
	terraformResourceRepo repositories.TerraformResourceRepository
	syncOperationRepo     repositories.TerraformSyncOperationRepository
	roleRepo              repositories.RoleRepository
	applicationRepo       repositories.ApplicationRepository
	auditRepo             repositories.AuditLogRepository
	appGroupMappingRepo   repositories.ApplicationGroupMappingRepository
	config                *TerraformSyncConfig
	logger                *slog.Logger
}

// TerraformSyncConfig contains configuration for terraform sync operations.
type TerraformSyncConfig struct {
	TerraformDir    string        `env:"TERRAFORM_DIR" default:"./terraform"`
	SyncInterval    time.Duration `env:"TERRAFORM_SYNC_INTERVAL" default:"5m"`
	AutoCreateApps  bool          `env:"TERRAFORM_AUTO_CREATE_APPS" default:"true"`
	DryRun          bool          `env:"TERRAFORM_SYNC_DRY_RUN" default:"false"`
	TerraformBinary string        `env:"TERRAFORM_BINARY" default:"terraform"`
}

// SyncResult contains the results of a terraform sync operation.
type SyncResult struct {
	Operation        *models.TerraformSyncOperation
	StartTime        time.Time
	EndTime          time.Time
	Duration         time.Duration
	Provider         string
	ResourcesCreated int
	ResourcesUpdated int
	ResourcesDeleted int
	RolesCreated     int
	RolesUpdated     int
	Errors           []string
}

// NewTerraformSyncService creates a new TerraformSyncService.
func NewTerraformSyncService(
	terraformResourceRepo repositories.TerraformResourceRepository,
	syncOperationRepo repositories.TerraformSyncOperationRepository,
	roleRepo repositories.RoleRepository,
	applicationRepo repositories.ApplicationRepository,
	auditRepo repositories.AuditLogRepository,
	appGroupMappingRepo repositories.ApplicationGroupMappingRepository,
	config *TerraformSyncConfig,
	logger *slog.Logger,
) *TerraformSyncService {
	if logger == nil {
		logger = slog.Default()
	}

	return &TerraformSyncService{
		terraformResourceRepo: terraformResourceRepo,
		syncOperationRepo:     syncOperationRepo,
		roleRepo:              roleRepo,
		applicationRepo:       applicationRepo,
		auditRepo:             auditRepo,
		appGroupMappingRepo:   appGroupMappingRepo,
		config:                config,
		logger:                logger,
	}
}

// SyncFromTerraform reads terraform outputs by shelling out to the terraform
// binary and then delegates to SyncFromOutputs for the actual reconciliation.
func (s *TerraformSyncService) SyncFromTerraform(ctx context.Context) (*SyncResult, error) {
	s.logger.Info("Starting terraform sync", "terraform_dir", s.config.TerraformDir)

	outputs, err := s.getTerraformOutputs(ctx)
	if err != nil {
		// Record a failed operation so there is an audit trail
		operation := &models.TerraformSyncOperation{
			OperationType: "sync_all",
			StartedAt:     time.Now(),
			TriggeredBy:   "manual",
		}
		if createErr := s.syncOperationRepo.Create(ctx, operation); createErr != nil {
			return nil, fmt.Errorf("failed to create sync operation: %w (original: %v)", createErr, err)
		}
		operation.Fail(fmt.Errorf("failed to get terraform outputs: %w", err))
		s.syncOperationRepo.Update(ctx, operation)
		return nil, err
	}

	return s.SyncFromOutputs(ctx, outputs, "manual")
}

// SyncFromOutputs reconciles pre-parsed terraform outputs against the database.
// It creates an operation record, syncs each provider, and completes the operation.
// The triggeredBy parameter should be one of: "manual", "scheduled", "webhook".
func (s *TerraformSyncService) SyncFromOutputs(ctx context.Context, outputs map[string]any, triggeredBy string) (*SyncResult, error) {
	s.logger.Info("Starting terraform output sync", "triggered_by", triggeredBy)

	result := &SyncResult{
		StartTime: time.Now(),
		Provider:  "all",
	}

	// Create sync operation record
	operation := &models.TerraformSyncOperation{
		OperationType: "sync_all",
		StartedAt:     result.StartTime,
		TriggeredBy:   triggeredBy,
	}

	if err := s.syncOperationRepo.Create(ctx, operation); err != nil {
		return nil, fmt.Errorf("failed to create sync operation: %w", err)
	}
	result.Operation = operation

	// Sync each provider
	if err := s.syncGitHub(ctx, outputs, result); err != nil {
		s.logger.Error("GitHub sync failed", "error", err)
		result.Errors = append(result.Errors, fmt.Sprintf("GitHub: %v", err))
	}

	if err := s.syncGoogleWorkspace(ctx, outputs, result); err != nil {
		s.logger.Error("Google Workspace sync failed", "error", err)
		result.Errors = append(result.Errors, fmt.Sprintf("Google Workspace: %v", err))
	}

	// Complete the operation
	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)

	operation.ResourcesCreated = result.ResourcesCreated
	operation.ResourcesUpdated = result.ResourcesUpdated
	operation.ResourcesDeleted = result.ResourcesDeleted
	operation.RolesCreated = result.RolesCreated
	operation.RolesUpdated = result.RolesUpdated

	if len(result.Errors) > 0 {
		operation.Fail(fmt.Errorf("sync completed with errors: %s", strings.Join(result.Errors, "; ")))
	} else {
		operation.Complete()
	}

	if err := s.syncOperationRepo.Update(ctx, operation); err != nil {
		s.logger.Error("Failed to update sync operation", "error", err)
	}

	s.logger.Info("Terraform output sync completed",
		"triggered_by", triggeredBy,
		"duration", result.Duration,
		"resources_created", result.ResourcesCreated,
		"resources_updated", result.ResourcesUpdated,
		"resources_deleted", result.ResourcesDeleted,
		"roles_created", result.RolesCreated,
		"roles_updated", result.RolesUpdated,
		"errors", len(result.Errors))

	return result, nil
}

// getTerraformOutputs executes terraform output command and returns parsed JSON.
func (s *TerraformSyncService) getTerraformOutputs(ctx context.Context) (map[string]any, error) {
	s.logger.Debug("Getting terraform outputs", "dir", s.config.TerraformDir)

	cmd := exec.CommandContext(ctx, s.config.TerraformBinary, "output", "-json")
	cmd.Dir = s.config.TerraformDir

	output, err := cmd.Output()
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("terraform output failed: %w\nstderr: %s", err, exitError.Stderr)
		}
		return nil, fmt.Errorf("failed to execute terraform output: %w", err)
	}

	var outputs map[string]any
	if err := json.Unmarshal(output, &outputs); err != nil {
		return nil, fmt.Errorf("failed to parse terraform output JSON: %w", err)
	}

	return outputs, nil
}

// syncGitHub syncs GitHub teams from terraform outputs.
func (s *TerraformSyncService) syncGitHub(ctx context.Context, outputs map[string]any, result *SyncResult) error {
	githubTeamsOutput, exists := outputs["github_teams"]
	if !exists {
		s.logger.Debug("No github_teams output found, skipping GitHub sync")
		return nil
	}

	// Parse terraform output structure
	githubTeamsValue, ok := githubTeamsOutput.(map[string]any)["value"]
	if !ok {
		return fmt.Errorf("invalid github_teams output structure")
	}

	githubTeams, ok := githubTeamsValue.(map[string]any)
	if !ok {
		return fmt.Errorf("github_teams output value is not a map")
	}

	s.logger.Info("Syncing GitHub teams", "count", len(githubTeams))

	// Get existing resources for comparison
	existingResources, err := s.terraformResourceRepo.GetExistingResourcesByProvider(ctx, "github")
	if err != nil {
		return fmt.Errorf("failed to get existing GitHub resources: %w", err)
	}

	// Process each team from terraform
	for terraformKey, teamDataRaw := range githubTeams {
		teamData, ok := teamDataRaw.(map[string]any)
		if !ok {
			s.logger.Warn("Invalid team data format", "terraform_key", terraformKey)
			continue
		}

		if err := s.syncGitHubTeam(ctx, terraformKey, teamData, existingResources, result); err != nil {
			s.logger.Error("Failed to sync GitHub team",
				"terraform_key", terraformKey,
				"error", err)
			result.Errors = append(result.Errors, fmt.Sprintf("GitHub team %s: %v", terraformKey, err))
		}
	}

	// Handle deleted teams (in DB but not in terraform outputs)
	for terraformKey, existingResource := range existingResources {
		if _, stillExists := githubTeams[terraformKey]; !stillExists {
			if err := s.handleDeletedResource(ctx, existingResource, result); err != nil {
				s.logger.Error("Failed to handle deleted GitHub team",
					"terraform_key", terraformKey,
					"error", err)
			}
		}
	}

	return nil
}

// syncGitHubTeam syncs a single GitHub team.
func (s *TerraformSyncService) syncGitHubTeam(
	ctx context.Context,
	terraformKey string,
	teamData map[string]any,
	existingResources map[string]*models.TerraformResource,
	result *SyncResult,
) error {
	// Extract team information from terraform output
	teamID, _ := teamData["id"].(string)
	teamName, _ := teamData["name"].(string)
	description, _ := teamData["description"].(string)

	if teamID == "" || teamName == "" {
		return fmt.Errorf("missing required team data (id or name)")
	}

	s.logger.Debug("Processing GitHub team",
		"terraform_key", terraformKey,
		"team_name", teamName,
		"team_id", teamID)

	existingResource, isUpdate := existingResources[terraformKey]

	if isUpdate {
		// Update existing resource
		existingResource.Name = teamName
		existingResource.Description = description
		existingResource.ExternalID = teamID
		existingResource.UpdatedAt = time.Now()

		// Update metadata
		existingResource.Metadata = models.JSONMap{
			"terraform_output": teamData,
		}

		if err := s.terraformResourceRepo.Update(ctx, existingResource); err != nil {
			return fmt.Errorf("failed to update terraform resource: %w", err)
		}

		result.ResourcesUpdated++
		s.logger.Info("Updated GitHub team", "name", teamName)

		// Update corresponding role
		if err := s.updateRoleFromTerraformResource(ctx, existingResource, teamData); err != nil {
			return fmt.Errorf("failed to update role: %w", err)
		}

		result.RolesUpdated++

	} else {
		// Create new resource
		newResource := &models.TerraformResource{
			Provider:     "github",
			ResourceType: "team",
			TerraformKey: terraformKey,
			ExternalID:   teamID,
			Name:         teamName,
			Description:  description,
			Metadata: models.JSONMap{
				"terraform_output": teamData,
			},
		}

		if err := s.terraformResourceRepo.Create(ctx, newResource); err != nil {
			return fmt.Errorf("failed to create terraform resource: %w", err)
		}

		result.ResourcesCreated++
		s.logger.Info("Created GitHub team resource", "name", teamName)

		// Create corresponding role and application
		if err := s.createRoleAndApplicationFromTerraformResource(ctx, newResource, teamData); err != nil {
			return fmt.Errorf("failed to create role and application: %w", err)
		}

		result.RolesCreated++

		// Remove from existing map so we don't mark it as deleted
		delete(existingResources, terraformKey)
	}

	return nil
}

// syncGoogleWorkspace syncs Google Workspace groups from terraform outputs.
func (s *TerraformSyncService) syncGoogleWorkspace(ctx context.Context, outputs map[string]any, result *SyncResult) error {
	googleGroupsOutput, exists := outputs["google_workspace_groups"]
	if !exists {
		s.logger.Debug("No google_workspace_groups output found, skipping Google Workspace sync")
		return nil
	}

	// Parse terraform output structure
	googleGroupsValue, ok := googleGroupsOutput.(map[string]any)["value"]
	if !ok {
		return fmt.Errorf("invalid google_workspace_groups output structure")
	}

	googleGroups, ok := googleGroupsValue.(map[string]any)
	if !ok {
		return fmt.Errorf("google_workspace_groups output value is not a map")
	}

	s.logger.Info("Syncing Google Workspace groups", "count", len(googleGroups))

	// Get existing resources for comparison
	existingResources, err := s.terraformResourceRepo.GetExistingResourcesByProvider(ctx, "google_workspace")
	if err != nil {
		return fmt.Errorf("failed to get existing Google Workspace resources: %w", err)
	}

	// Process each group from terraform
	for terraformKey, groupDataRaw := range googleGroups {
		groupData, ok := groupDataRaw.(map[string]any)
		if !ok {
			s.logger.Warn("Invalid group data format", "terraform_key", terraformKey)
			continue
		}

		if err := s.syncGoogleWorkspaceGroup(ctx, terraformKey, groupData, existingResources, result); err != nil {
			s.logger.Error("Failed to sync Google Workspace group",
				"terraform_key", terraformKey,
				"error", err)
			result.Errors = append(result.Errors, fmt.Sprintf("Google Workspace group %s: %v", terraformKey, err))
		}
	}

	return nil
}

// syncGoogleWorkspaceGroup syncs a single Google Workspace group.
func (s *TerraformSyncService) syncGoogleWorkspaceGroup(
	ctx context.Context,
	terraformKey string,
	groupData map[string]any,
	existingResources map[string]*models.TerraformResource,
	result *SyncResult,
) error {
	// Extract group information from terraform output
	groupID, _ := groupData["id"].(string)
	groupEmail, _ := groupData["email"].(string)
	groupName, _ := groupData["name"].(string)
	description, _ := groupData["description"].(string)

	if groupID == "" || groupEmail == "" {
		return fmt.Errorf("missing required group data (id or email)")
	}

	s.logger.Debug("Processing Google Workspace group",
		"terraform_key", terraformKey,
		"group_name", groupName,
		"group_email", groupEmail)

	existingResource, isUpdate := existingResources[terraformKey]

	if isUpdate {
		// Update existing resource
		existingResource.Name = groupName
		existingResource.Description = description
		existingResource.ExternalID = groupID
		existingResource.UpdatedAt = time.Now()
		existingResource.Metadata = models.JSONMap{
			"email":            groupEmail,
			"terraform_output": groupData,
		}

		if err := s.terraformResourceRepo.Update(ctx, existingResource); err != nil {
			return fmt.Errorf("failed to update terraform resource: %w", err)
		}

		result.ResourcesUpdated++
		s.logger.Info("Updated Google Workspace group", "name", groupName, "email", groupEmail)

		// Update corresponding role
		if err := s.updateRoleFromTerraformResource(ctx, existingResource, groupData); err != nil {
			return fmt.Errorf("failed to update role: %w", err)
		}

		result.RolesUpdated++

		// Ensure group mapping exists for existing roles
		s.ensureGroupMapping(ctx, existingResource.Name, groupEmail)

	} else {
		// Create new resource
		newResource := &models.TerraformResource{
			Provider:     "google_workspace",
			ResourceType: "group",
			TerraformKey: terraformKey,
			ExternalID:   groupID,
			Name:         groupName,
			Description:  description,
			Metadata: models.JSONMap{
				"email":            groupEmail,
				"terraform_output": groupData,
			},
		}

		if err := s.terraformResourceRepo.Create(ctx, newResource); err != nil {
			return fmt.Errorf("failed to create terraform resource: %w", err)
		}

		result.ResourcesCreated++
		s.logger.Info("Created Google Workspace group resource", "name", groupName, "email", groupEmail)

		// Create corresponding role and application
		if err := s.createRoleAndApplicationFromTerraformResource(ctx, newResource, groupData); err != nil {
			return fmt.Errorf("failed to create role and application: %w", err)
		}

		result.RolesCreated++

		// Auto-create group mapping for the new role
		s.ensureGroupMapping(ctx, newResource.Name, groupEmail)

		// Remove from existing map so we don't mark it as deleted
		delete(existingResources, terraformKey)
	}

	return nil
}

// createRoleAndApplicationFromTerraformResource creates a role and finds/creates an application.
func (s *TerraformSyncService) createRoleAndApplicationFromTerraformResource(
	ctx context.Context,
	resource *models.TerraformResource,
	terraformData map[string]any,
) error {
	// Find or create application for this provider
	app, err := s.findOrCreateApplicationForProvider(ctx, resource.Provider)
	if err != nil {
		return fmt.Errorf("failed to find/create application for provider %s: %w", resource.Provider, err)
	}

	// Create role
	role := &models.Role{
		ApplicationID:      app.ID,
		Name:               resource.Name,
		Description:        resource.Description,
		TerraformKey:       &resource.TerraformKey,
		ExternalResourceID: &resource.ExternalID,
		TerraformResource:  resource.ExternalID, // Keep existing field for backward compatibility
		SyncStatus:         "synced",
		LastSyncedAt:       timePtr(time.Now()),
	}

	if err := s.roleRepo.Create(ctx, role); err != nil {
		return fmt.Errorf("failed to create role: %w", err)
	}

	// Create audit log
	auditLog := models.NewAuditLog(nil, "role.created_from_terraform", "role", &role.ID)
	auditLog.WithMetadata(map[string]any{
		"role_name":     role.Name,
		"terraform_key": resource.TerraformKey,
		"external_id":   resource.ExternalID,
		"provider":      resource.Provider,
		"resource_type": resource.ResourceType,
		"details": fmt.Sprintf("Role '%s' created from terraform sync (%s: %s)",
			role.Name, resource.Provider, resource.ExternalID),
	})

	if err := s.auditRepo.Create(ctx, auditLog); err != nil {
		s.logger.Warn("Failed to create audit log", "error", err)
	}

	s.logger.Info("Created role from terraform",
		"role_name", role.Name,
		"terraform_key", resource.TerraformKey,
		"provider", resource.Provider)

	return nil
}

// updateRoleFromTerraformResource updates an existing role from terraform resource.
func (s *TerraformSyncService) updateRoleFromTerraformResource(
	ctx context.Context,
	resource *models.TerraformResource,
	terraformData map[string]any,
) error {
	// Find role by terraform key
	role, err := s.getRoleByTerraformKey(ctx, *resource)
	if err != nil {
		return fmt.Errorf("failed to find role for terraform resource: %w", err)
	}

	// Update role fields
	role.Name = resource.Name
	role.Description = resource.Description
	role.ExternalResourceID = &resource.ExternalID
	role.SyncStatus = "synced"
	role.LastSyncedAt = timePtr(time.Now())

	if err := s.roleRepo.Update(ctx, role); err != nil {
		return fmt.Errorf("failed to update role: %w", err)
	}

	s.logger.Debug("Updated role from terraform",
		"role_id", role.ID,
		"role_name", role.Name,
		"terraform_key", resource.TerraformKey)

	return nil
}

// findOrCreateApplicationForProvider finds or creates an application for the given provider.
func (s *TerraformSyncService) findOrCreateApplicationForProvider(ctx context.Context, provider string) (*models.Application, error) {
	// Try to find existing application
	apps, err := s.applicationRepo.GetByType(ctx, provider)
	if err == nil && len(apps) > 0 {
		return apps[0], nil // Return first application of this type
	}

	if !s.config.AutoCreateApps {
		return nil, fmt.Errorf("no application found for provider %s and auto-creation is disabled", provider)
	}

	// Create application based on provider
	var app *models.Application
	switch provider {
	case "github":
		app = &models.Application{
			Name:                "GitHub",
			Description:         "GitHub organization and repository access",
			AppType:             models.AppTypeGitHub,
			DataSensitivity:     models.DataSensitivitySourceCode,
			ToolType:            models.ToolTypeExternal,
			BusinessCriticality: models.BusinessCriticalityImportant,
		}
	case "google_workspace":
		app = &models.Application{
			Name:                "Google Workspace",
			Description:         "Google Workspace groups and directory access",
			AppType:             models.AppTypeGoogleWorkspace,
			DataSensitivity:     models.DataSensitivityInternalBiz,
			ToolType:            models.ToolTypeExternal,
			BusinessCriticality: models.BusinessCriticalityImportant,
		}
	default:
		return nil, fmt.Errorf("unknown provider: %s", provider)
	}

	if err := s.applicationRepo.Create(ctx, app); err != nil {
		return nil, fmt.Errorf("failed to create application for provider %s: %w", provider, err)
	}

	s.logger.Info("Created application for provider",
		"provider", provider,
		"app_name", app.Name,
		"app_id", app.ID)

	return app, nil
}

// getRoleByTerraformKey finds a role by terraform key.
func (s *TerraformSyncService) getRoleByTerraformKey(ctx context.Context, resource models.TerraformResource) (*models.Role, error) {
	// This would need to be implemented in the role repository
	// For now, we'll search by name as a fallback
	return s.roleRepo.GetByName(ctx, resource.Name)
}

// handleDeletedResource marks a terraform resource as deleted.
func (s *TerraformSyncService) handleDeletedResource(
	ctx context.Context,
	resource *models.TerraformResource,
	result *SyncResult,
) error {
	s.logger.Info("Terraform resource deleted",
		"terraform_key", resource.TerraformKey,
		"provider", resource.Provider,
		"name", resource.Name)

	// For now, we'll keep the resource but could mark it as deleted
	// In the future, you might want to:
	// 1. Mark associated roles as inactive
	// 2. Create audit logs
	// 3. Send alerts
	// 4. Actually delete the resource

	result.ResourcesDeleted++

	return nil
}

// ensureGroupMapping creates an ApplicationGroupMapping linking the role
// (found by name under the Google Workspace application) to the given group email.
// If a mapping already exists for this application+role pair, it is skipped.
func (s *TerraformSyncService) ensureGroupMapping(ctx context.Context, roleName, groupEmail string) {
	if s.appGroupMappingRepo == nil {
		return
	}

	app, err := s.findOrCreateApplicationForProvider(ctx, "google_workspace")
	if err != nil {
		s.logger.Warn("Cannot ensure group mapping: failed to find application", "error", err)
		return
	}

	role, err := s.roleRepo.GetByName(ctx, roleName)
	if err != nil {
		s.logger.Warn("Cannot ensure group mapping: role not found", "role_name", roleName, "error", err)
		return
	}

	// Check if mapping already exists
	existing, err := s.appGroupMappingRepo.GetByApplicationRole(ctx, app.ID, role.ID)
	if err != nil && !repositories.IsNotFound(err) {
		s.logger.Warn("Cannot ensure group mapping: failed to look up existing mapping", "role_name", roleName, "error", err)
		return
	}
	if existing != nil {
		if existing.GoogleGroupEmail != groupEmail {
			existing.GoogleGroupEmail = groupEmail
			if err := s.appGroupMappingRepo.Update(ctx, existing); err != nil {
				s.logger.Warn("Failed to update group mapping", "error", err)
			} else {
				s.logger.Info("Updated group mapping", "role", roleName, "group_email", groupEmail)
			}
		}
		return
	}

	mapping := &models.ApplicationGroupMapping{
		ApplicationID:    app.ID,
		RoleID:           role.ID,
		GoogleGroupEmail: groupEmail,
	}
	if err := s.appGroupMappingRepo.Create(ctx, mapping); err != nil {
		s.logger.Warn("Failed to create group mapping", "role", roleName, "group_email", groupEmail, "error", err)
		return
	}

	s.logger.Info("Created group mapping", "role", roleName, "group_email", groupEmail, "application", app.Name)
}

// timePtr returns a pointer to a time.Time value.
func timePtr(t time.Time) *time.Time {
	return &t
}
