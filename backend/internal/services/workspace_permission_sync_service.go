package services

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
)

// WorkspacePermissionSyncService syncs Google Workspace group memberships to permission groups.
type WorkspacePermissionSyncService struct {
	permissionService        *PermissionService
	workspaceAuthService     *WorkspaceAuthorizationService
	userRepo                 repositories.UserRepository
	permissionGroupRepo      repositories.PermissionGroupRepository
	systemAdminGroupName     string
	workspaceAdminGroupEmail string
	syncInterval             time.Duration
	stopCh                   chan struct{}
	isRunning                bool
}

// NewWorkspacePermissionSyncService creates a new workspace permission sync service.
func NewWorkspacePermissionSyncService(
	permissionService *PermissionService,
	workspaceAuthService *WorkspaceAuthorizationService,
	userRepo repositories.UserRepository,
	permissionGroupRepo repositories.PermissionGroupRepository,
	workspaceAdminGroupEmail string,
) *WorkspacePermissionSyncService {
	return &WorkspacePermissionSyncService{
		permissionService:        permissionService,
		workspaceAuthService:     workspaceAuthService,
		userRepo:                 userRepo,
		permissionGroupRepo:      permissionGroupRepo,
		systemAdminGroupName:     "System Administrator",
		workspaceAdminGroupEmail: workspaceAdminGroupEmail,
		syncInterval:             time.Hour, // Sync every hour
		stopCh:                   make(chan struct{}),
	}
}

// SyncUserPermissions syncs a single user's workspace group memberships to permission groups.
// This is the core sync logic that only updates when there's an inconsistency.
func (s *WorkspacePermissionSyncService) SyncUserPermissions(ctx context.Context, userID, userEmail string) error {
	if s.workspaceAuthService == nil || s.workspaceAdminGroupEmail == "" {
		log.Printf("Workspace permission sync disabled - no workspace authorization service or admin group configured")
		return nil
	}

	// Check if user is in the "gatekeeper-admins" workspace group
	isInWorkspaceGroup, err := s.workspaceAuthService.CheckGroupMembership(ctx, userEmail, s.workspaceAdminGroupEmail)
	if err != nil {
		log.Printf("Warning: failed to check workspace group membership for user %s: %v", userEmail, err)
		// Don't fail the sync for workspace API errors, just log and continue
		return nil
	}

	// Get the "System Administrator" permission group
	systemAdminGroup, err := s.permissionGroupRepo.GetByName(ctx, s.systemAdminGroupName)
	if err != nil {
		return fmt.Errorf("failed to find system administrator permission group: %w", err)
	}

	// Check if user has "System Administrator" permission group assignment
	hasPermissionGroup, err := s.hasSystemAdminPermissionGroup(ctx, userID, systemAdminGroup.ID)
	if err != nil {
		return fmt.Errorf("failed to check permission group assignment: %w", err)
	}

	// Only update if there's a mismatch (efficiency optimization)
	if isInWorkspaceGroup && !hasPermissionGroup {
		// User is in workspace group but not in permission group - grant
		log.Printf("Granting system admin permissions to user %s (found in workspace group %s)", userEmail, s.workspaceAdminGroupEmail)
		err = s.permissionService.AssignUserToGroupBySystem(ctx, userID, systemAdminGroup.ID, models.ScopeGlobal, nil)
		if err != nil {
			return fmt.Errorf("failed to assign user to system admin group: %w", err)
		}
	} else if !isInWorkspaceGroup && hasPermissionGroup {
		// User is not in workspace group but has permission group - remove
		log.Printf("Removing system admin permissions from user %s (not found in workspace group %s)", userEmail, s.workspaceAdminGroupEmail)
		err = s.permissionService.RemoveUserFromGroup(ctx, userID, systemAdminGroup.ID, models.ScopeGlobal, nil)
		if err != nil {
			return fmt.Errorf("failed to remove user from system admin group: %w", err)
		}
	}
	// If states match (both true or both false), no action needed

	return nil
}

// SyncAllUserPermissions syncs all active users' workspace group memberships.
// This is used for background cleanup and consistency maintenance.
func (s *WorkspacePermissionSyncService) SyncAllUserPermissions(ctx context.Context) error {
	if s.workspaceAuthService == nil {
		log.Printf("Workspace permission sync disabled - no workspace authorization service configured")
		return nil
	}

	log.Printf("Starting full workspace permission sync for all users")
	startTime := time.Now()

	// Get all active users
	isActive := true
	userFilter := &repositories.UserFilter{IsActive: &isActive}
	users, _, err := s.userRepo.List(ctx, userFilter, 0, 0)
	if err != nil {
		return fmt.Errorf("failed to list users: %w", err)
	}

	var successCount, errorCount int

	for _, user := range users {
		err := s.SyncUserPermissions(ctx, user.ID, user.Email)
		if err != nil {
			log.Printf("Error syncing permissions for user %s (%s): %v", user.Email, user.ID, err)
			errorCount++
		} else {
			successCount++
		}
	}

	duration := time.Since(startTime)
	log.Printf("Completed full workspace permission sync: %d successful, %d errors, %v duration",
		successCount, errorCount, duration)

	return nil
}

// Start begins the background sync service.
func (s *WorkspacePermissionSyncService) Start(ctx context.Context) {
	if s.isRunning {
		log.Printf("Workspace permission sync service already running")
		return
	}

	s.isRunning = true
	log.Printf("Starting workspace permission sync service (interval: %v)", s.syncInterval)

	go func() {
		ticker := time.NewTicker(s.syncInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				log.Printf("Workspace permission sync service stopped due to context cancellation")
				return
			case <-s.stopCh:
				log.Printf("Workspace permission sync service stopped")
				return
			case <-ticker.C:
				if err := s.SyncAllUserPermissions(ctx); err != nil {
					log.Printf("Background workspace permission sync failed: %v", err)
				}
			}
		}
	}()
}

// Stop stops the background sync service.
func (s *WorkspacePermissionSyncService) Stop() {
	if !s.isRunning {
		return
	}

	close(s.stopCh)
	s.isRunning = false
}

// hasSystemAdminPermissionGroup checks if a user has the System Administrator permission group assignment.
func (s *WorkspacePermissionSyncService) hasSystemAdminPermissionGroup(ctx context.Context, userID, systemAdminGroupID string) (bool, error) {
	userGroups, err := s.permissionService.userPermissionGroupRepo.GetUserGroups(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("failed to get user permission groups: %w", err)
	}

	for _, userGroup := range userGroups {
		if userGroup.PermissionGroupID == systemAdminGroupID && userGroup.Scope == models.ScopeGlobal {
			return true, nil
		}
	}

	return false, nil
}

// GetSyncStatus returns the current status of the sync service.
func (s *WorkspacePermissionSyncService) GetSyncStatus() map[string]interface{} {
	return map[string]interface{}{
		"is_running":                  s.isRunning,
		"sync_interval":              s.syncInterval.String(),
		"workspace_admin_group":       s.workspaceAdminGroupEmail,
		"system_admin_group":          s.systemAdminGroupName,
		"workspace_auth_configured":   s.workspaceAuthService != nil,
	}
}