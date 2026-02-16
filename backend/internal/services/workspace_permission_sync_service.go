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
	roleRepo                 repositories.RoleRepository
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
	roleRepo repositories.RoleRepository,
	workspaceAdminGroupEmail string,
) *WorkspacePermissionSyncService {
	return &WorkspacePermissionSyncService{
		permissionService:        permissionService,
		workspaceAuthService:     workspaceAuthService,
		userRepo:                 userRepo,
		permissionGroupRepo:      permissionGroupRepo,
		roleRepo:                 roleRepo,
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

		// Update the legacy IsAdmin flag so JWT and /users/me reflect admin status
		if err := s.setUserAdminFlag(ctx, userID, true); err != nil {
			return fmt.Errorf("failed to update user admin flag: %w", err)
		}
	} else if !isInWorkspaceGroup && hasPermissionGroup {
		// User is not in workspace group but has permission group - remove
		log.Printf("Removing system admin permissions from user %s (not found in workspace group %s)", userEmail, s.workspaceAdminGroupEmail)
		err = s.permissionService.RemoveUserFromGroup(ctx, userID, systemAdminGroup.ID, models.ScopeGlobal, nil)
		if err != nil {
			return fmt.Errorf("failed to remove user from system admin group: %w", err)
		}

		// Clear the legacy IsAdmin flag
		if err := s.setUserAdminFlag(ctx, userID, false); err != nil {
			return fmt.Errorf("failed to update user admin flag: %w", err)
		}
	}

	// Ensure legacy IsAdmin flag is consistent even when permission group is already correct.
	// This handles users who were synced before the flag update was added.
	if err := s.ensureAdminFlagConsistent(ctx, userID, isInWorkspaceGroup); err != nil {
		log.Printf("Warning: failed to ensure admin flag consistency for user %s: %v", userEmail, err)
	}

	// Sync Gatekeeper application role (Admin vs User)
	if err := s.syncGatekeeperAppRole(ctx, userID, isInWorkspaceGroup); err != nil {
		log.Printf("Warning: failed to sync Gatekeeper app role for user %s: %v", userEmail, err)
	}

	return nil
}

// setUserAdminFlag updates the legacy IsAdmin boolean on the user record.
func (s *WorkspacePermissionSyncService) setUserAdminFlag(ctx context.Context, userID string, isAdmin bool) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	if user.IsAdmin == isAdmin {
		return nil
	}

	user.IsAdmin = isAdmin
	return s.userRepo.Update(ctx, user)
}

// ensureAdminFlagConsistent corrects the IsAdmin flag if it drifted from the workspace group state.
func (s *WorkspacePermissionSyncService) ensureAdminFlagConsistent(ctx context.Context, userID string, shouldBeAdmin bool) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	if user.IsAdmin != shouldBeAdmin {
		log.Printf("Correcting stale admin flag for user %s: was %v, should be %v", user.Email, user.IsAdmin, shouldBeAdmin)
		user.IsAdmin = shouldBeAdmin
		return s.userRepo.Update(ctx, user)
	}

	return nil
}

// syncGatekeeperAppRole ensures the user has the correct Gatekeeper application role
// based on their admin status. Admins get "Gatekeeper Admin", non-admins get "Gatekeeper User".
func (s *WorkspacePermissionSyncService) syncGatekeeperAppRole(ctx context.Context, userID string, shouldBeAdmin bool) error {
	if s.roleRepo == nil {
		return nil
	}

	adminRoleName := "Gatekeeper Admin"
	userRoleName := "Gatekeeper User"

	adminRole, err := s.roleRepo.GetByName(ctx, adminRoleName)
	if err != nil {
		return fmt.Errorf("failed to find %s role: %w", adminRoleName, err)
	}

	userRole, err := s.roleRepo.GetByName(ctx, userRoleName)
	if err != nil {
		return fmt.Errorf("failed to find %s role: %w", userRoleName, err)
	}

	currentRoles, err := s.roleRepo.GetUserRoles(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user roles: %w", err)
	}

	hasAdminRole := false
	hasUserRole := false
	for _, role := range currentRoles {
		if role.ID == adminRole.ID {
			hasAdminRole = true
		}
		if role.ID == userRole.ID {
			hasUserRole = true
		}
	}

	if shouldBeAdmin && !hasAdminRole {
		log.Printf("Assigning Gatekeeper Admin role to user %s", userID)
		if err := s.roleRepo.AssignToUserBySystem(ctx, userID, adminRole.ID); err != nil {
			return fmt.Errorf("failed to assign admin role: %w", err)
		}
		if hasUserRole {
			_ = s.roleRepo.RevokeFromUser(ctx, userID, userRole.ID)
		}
	} else if !shouldBeAdmin && hasAdminRole {
		log.Printf("Revoking Gatekeeper Admin role from user %s", userID)
		_ = s.roleRepo.RevokeFromUser(ctx, userID, adminRole.ID)
		if !hasUserRole {
			_ = s.roleRepo.AssignToUserBySystem(ctx, userID, userRole.ID)
		}
	}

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