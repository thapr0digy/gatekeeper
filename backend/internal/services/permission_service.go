package services

import (
	"context"
	"fmt"
	"time"

	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
)

// PermissionService provides high-level permission management functionality.
type PermissionService struct {
	userPermissionRepo      repositories.UserPermissionRepository
	permissionGroupRepo     repositories.PermissionGroupRepository
	userPermissionGroupRepo repositories.UserPermissionGroupRepository
	userRepo                repositories.UserRepository
}

// NewPermissionService creates a new PermissionService.
func NewPermissionService(
	userPermissionRepo repositories.UserPermissionRepository,
	permissionGroupRepo repositories.PermissionGroupRepository,
	userPermissionGroupRepo repositories.UserPermissionGroupRepository,
	userRepo repositories.UserRepository,
) *PermissionService {
	return &PermissionService{
		userPermissionRepo:      userPermissionRepo,
		permissionGroupRepo:     permissionGroupRepo,
		userPermissionGroupRepo: userPermissionGroupRepo,
		userRepo:                userRepo,
	}
}

// PermissionCheckResult contains the result of a permission check.
type PermissionCheckResult struct {
	HasPermission   bool                          `json:"has_permission"`
	DirectGrants    []*models.UserPermission      `json:"direct_grants,omitempty"`
	GroupGrants     []*models.UserPermissionGroup `json:"group_grants,omitempty"`
	LegacyAdmin     bool                          `json:"legacy_admin,omitempty"`
	CheckedAt       time.Time                     `json:"checked_at"`
}

// HasPermission checks if a user has a specific permission.
// This is the main permission checking method that considers both direct grants and group memberships.
func (s *PermissionService) HasPermission(ctx context.Context, userID string, permission models.Permission, scope models.PermissionScope, resourceID *string) (*PermissionCheckResult, error) {
	result := &PermissionCheckResult{
		CheckedAt: time.Now(),
	}

	// Check for legacy admin status first (backward compatibility)
	user, err := s.userRepo.GetByID(ctx, userID)
	if err == nil && user.IsAdmin {
		result.LegacyAdmin = true
		result.HasPermission = true
		return result, nil
	}

	// Check for system admin permission (grants all permissions)
	hasSystemAdmin, err := s.userPermissionRepo.HasPermission(ctx, userID, models.PermissionSystemAdmin, models.ScopeGlobal, nil)
	if err != nil {
		return nil, fmt.Errorf("checking system admin permission: %w", err)
	}
	if hasSystemAdmin {
		result.HasPermission = true
		return result, nil
	}

	// Check direct permission grants
	hasDirectPermission, err := s.userPermissionRepo.HasPermission(ctx, userID, permission, scope, resourceID)
	if err != nil {
		return nil, fmt.Errorf("checking direct permission: %w", err)
	}

	if hasDirectPermission {
		// Get the actual permission records for debugging
		filter := &repositories.UserPermissionFilter{
			UserID:     userID,
			Permission: permission,
			Scope:      scope,
			ResourceID: resourceID,
			IsActive:   boolPtr(true),
			IsExpired:  boolPtr(false),
		}
		directGrants, _, err := s.userPermissionRepo.List(ctx, filter, 0, 0)
		if err == nil {
			result.DirectGrants = directGrants
		}
		result.HasPermission = true
		return result, nil
	}

	// Check permission groups
	userGroups, err := s.userPermissionGroupRepo.GetUserGroups(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("getting user permission groups: %w", err)
	}

	for _, userGroup := range userGroups {
		// Check scope match
		if userGroup.Scope != scope {
			continue
		}

		// Check resource ID match
		if !resourceMatches(userGroup.ResourceID, resourceID) {
			continue
		}

		// Check if the group contains the permission
		if userGroup.PermissionGroup.HasPermission(permission) {
			result.GroupGrants = append(result.GroupGrants, userGroup)
			result.HasPermission = true
		}
	}

	return result, nil
}

// GrantPermission grants a specific permission to a user.
func (s *PermissionService) GrantPermission(ctx context.Context, userID string, permission models.Permission, scope models.PermissionScope, resourceID *string, grantedBy string, expiresAt *time.Time) error {
	userPermission := &models.UserPermission{
		UserID:     userID,
		Permission: permission,
		Scope:      scope,
		ResourceID: resourceID,
		GrantedBy:  &grantedBy,
		ExpiresAt:  expiresAt,
		IsActive:   true,
	}

	return s.userPermissionRepo.Create(ctx, userPermission)
}

// RevokePermission revokes a specific permission from a user.
func (s *PermissionService) RevokePermission(ctx context.Context, userID string, permission models.Permission, scope models.PermissionScope, resourceID *string) error {
	return s.userPermissionRepo.RevokeUserPermissions(ctx, userID, []models.Permission{permission})
}

// AssignUserToGroup assigns a user to a permission group.
func (s *PermissionService) AssignUserToGroup(ctx context.Context, userID, groupID string, scope models.PermissionScope, resourceID *string, grantedBy string) error {
	return s.userPermissionGroupRepo.AssignUserToGroup(ctx, userID, groupID, scope, resourceID, grantedBy)
}

// AssignUserToGroupBySystem assigns a user to a permission group by system (no granter).
func (s *PermissionService) AssignUserToGroupBySystem(ctx context.Context, userID, groupID string, scope models.PermissionScope, resourceID *string) error {
	return s.userPermissionGroupRepo.AssignUserToGroupBySystem(ctx, userID, groupID, scope, resourceID)
}

// RemoveUserFromGroup removes a user from a permission group.
func (s *PermissionService) RemoveUserFromGroup(ctx context.Context, userID, groupID string, scope models.PermissionScope, resourceID *string) error {
	return s.userPermissionGroupRepo.RemoveUserFromGroup(ctx, userID, groupID, scope, resourceID)
}

// GetUserPermissions returns all permissions for a user (direct and group-based).
func (s *PermissionService) GetUserPermissions(ctx context.Context, userID string) (map[string]*PermissionCheckResult, error) {
	permissions := make(map[string]*PermissionCheckResult)

	// Get all direct permissions
	directPerms, err := s.userPermissionRepo.GetUserPermissions(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("getting direct permissions: %w", err)
	}

	for _, perm := range directPerms {
		key := s.createPermissionKey(perm.Permission, perm.Scope, perm.ResourceID)
		permissions[key] = &PermissionCheckResult{
			HasPermission: true,
			DirectGrants:  []*models.UserPermission{perm},
			CheckedAt:     time.Now(),
		}
	}

	// Get all group-based permissions
	userGroups, err := s.userPermissionGroupRepo.GetUserGroups(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("getting user groups: %w", err)
	}

	for _, userGroup := range userGroups {
		for _, groupPermission := range userGroup.PermissionGroup.Permissions {
			key := s.createPermissionKey(groupPermission, userGroup.Scope, userGroup.ResourceID)
			if existing, ok := permissions[key]; ok {
				existing.GroupGrants = append(existing.GroupGrants, userGroup)
			} else {
				permissions[key] = &PermissionCheckResult{
					HasPermission: true,
					GroupGrants:   []*models.UserPermissionGroup{userGroup},
					CheckedAt:     time.Now(),
				}
			}
		}
	}

	return permissions, nil
}

// CreatePermissionGroup creates a new permission group.
func (s *PermissionService) CreatePermissionGroup(ctx context.Context, name, description string, permissions []models.Permission) (*models.PermissionGroup, error) {
	group := &models.PermissionGroup{
		Name:        name,
		Description: description,
		Permissions: permissions,
		IsActive:    true,
	}

	err := s.permissionGroupRepo.Create(ctx, group)
	if err != nil {
		return nil, err
	}

	return group, nil
}

// SeedDefaultPermissionGroups creates the default permission groups if they don't exist.
func (s *PermissionService) SeedDefaultPermissionGroups(ctx context.Context) error {
	groups := []struct {
		name        string
		description string
		permissions []models.Permission
	}{
		{
			name:        "Standard User",
			description: "Basic user permissions for viewing and accessing the system",
			permissions: models.StandardUserPermissions,
		},
		{
			name:        "Application Manager",
			description: "Permissions to manage applications and roles",
			permissions: models.ApplicationManagerPermissions,
		},
		{
			name:        "Workspace Admin",
			description: "Permissions to manage Google Workspace integration",
			permissions: models.WorkspaceAdminPermissions,
		},
		{
			name:        "System Administrator",
			description: "Full system administration permissions",
			permissions: models.SystemAdminPermissions,
		},
	}

	for _, g := range groups {
		// Check if group already exists
		_, err := s.permissionGroupRepo.GetByName(ctx, g.name)
		if err == nil {
			continue // Group already exists
		}

		// Create the group
		_, err = s.CreatePermissionGroup(ctx, g.name, g.description, g.permissions)
		if err != nil {
			return fmt.Errorf("creating permission group %s: %w", g.name, err)
		}
	}

	return nil
}

// MigrateExistingAdmins migrates users with IsAdmin=true to the new permission system.
func (s *PermissionService) MigrateExistingAdmins(ctx context.Context) error {
	// Get system admin group
	systemAdminGroup, err := s.permissionGroupRepo.GetByName(ctx, "System Administrator")
	if err != nil {
		return fmt.Errorf("finding system administrator group: %w", err)
	}

	// Find all admin users
	adminFilter := &repositories.UserFilter{IsActive: boolPtr(true)}
	users, _, err := s.userRepo.List(ctx, adminFilter, 0, 0)
	if err != nil {
		return fmt.Errorf("listing users: %w", err)
	}

	for _, user := range users {
		if !user.IsAdmin {
			continue
		}

		// Check if user is already assigned to system admin group
		userGroups, err := s.userPermissionGroupRepo.GetUserGroups(ctx, user.ID)
		if err != nil {
			continue
		}

		hasSystemAdminGroup := false
		for _, ug := range userGroups {
			if ug.PermissionGroupID == systemAdminGroup.ID && ug.Scope == models.ScopeGlobal {
				hasSystemAdminGroup = true
				break
			}
		}

		if !hasSystemAdminGroup {
			// Assign to system admin group
			err = s.AssignUserToGroupBySystem(ctx, user.ID, systemAdminGroup.ID, models.ScopeGlobal, nil)
			if err != nil {
				return fmt.Errorf("assigning user %s to system admin group: %w", user.ID, err)
			}
		}
	}

	return nil
}

// RevokeExpiredPermissions removes expired permissions and group assignments.
func (s *PermissionService) RevokeExpiredPermissions(ctx context.Context) error {
	// Revoke expired direct permissions
	_, err := s.userPermissionRepo.RevokeExpired(ctx)
	if err != nil {
		return fmt.Errorf("revoking expired permissions: %w", err)
	}

	// Revoke expired group assignments
	_, err = s.userPermissionGroupRepo.RevokeExpired(ctx)
	if err != nil {
		return fmt.Errorf("revoking expired group assignments: %w", err)
	}

	return nil
}

// Helper functions

func (s *PermissionService) createPermissionKey(permission models.Permission, scope models.PermissionScope, resourceID *string) string {
	key := fmt.Sprintf("%s:%s", permission, scope)
	if resourceID != nil {
		key += ":" + *resourceID
	}
	return key
}

func resourceMatches(userResourceID, requiredResourceID *string) bool {
	if userResourceID == nil && requiredResourceID == nil {
		return true
	}
	if userResourceID == nil || requiredResourceID == nil {
		return false
	}
	return *userResourceID == *requiredResourceID
}

func boolPtr(b bool) *bool {
	return &b
}