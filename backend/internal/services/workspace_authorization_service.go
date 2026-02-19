package services

import (
	"context"
	"fmt"
	"log"
	"strings"

	googlews "github.com/yourorg/gatekeeper/internal/integrations/google"
	"github.com/yourorg/gatekeeper/internal/repositories"
)

// WorkspaceAuthorizationService handles Google Workspace group-based authorization.
type WorkspaceAuthorizationService struct {
	wsClient                  *googlews.WorkspaceClient
	workspaceGroupRepo        repositories.WorkspaceGroupRepository
	workspaceGroupMemberRepo  repositories.WorkspaceGroupMemberRepository
	userRepo                  repositories.UserRepository
	adminGroupEmail           string
	groupDomain               string
}

// NewWorkspaceAuthorizationService creates a new workspace authorization service.
func NewWorkspaceAuthorizationService(
	wsClient *googlews.WorkspaceClient,
	workspaceGroupRepo repositories.WorkspaceGroupRepository,
	workspaceGroupMemberRepo repositories.WorkspaceGroupMemberRepository,
	userRepo repositories.UserRepository,
	adminGroupEmail string,
	groupDomain string,
) *WorkspaceAuthorizationService {
	return &WorkspaceAuthorizationService{
		wsClient:                 wsClient,
		workspaceGroupRepo:       workspaceGroupRepo,
		workspaceGroupMemberRepo: workspaceGroupMemberRepo,
		userRepo:                 userRepo,
		adminGroupEmail:          adminGroupEmail,
		groupDomain:              groupDomain,
	}
}

// CheckAdminAccess verifies if a user has admin access via Google Workspace groups.
// It trusts the DB for positive results (fast path) but always verifies negative
// results against the Google API to prevent false denials during sync operations.
func (s *WorkspaceAuthorizationService) CheckAdminAccess(ctx context.Context, userEmail string) (bool, error) {
	if s.adminGroupEmail == "" {
		return false, nil
	}

	// DB fast path: trust "yes" answers from the database
	hasAccess, err := s.checkGroupMembershipFromDB(ctx, userEmail, s.adminGroupEmail)
	if err == nil && hasAccess {
		return true, nil
	}

	// DB said "no" or errored — verify against Google API.
	// This prevents false denials when sync temporarily deletes memberships.
	if s.wsClient != nil {
		return s.checkGroupMembershipFromGoogle(ctx, userEmail, s.adminGroupEmail)
	}

	// No workspace client — trust DB result if we got one without error
	if err == nil {
		return hasAccess, nil
	}

	log.Printf("No workspace client available for admin check, denying access for user %s", userEmail)
	return false, fmt.Errorf("workspace client unavailable for admin verification")
}

// CheckGroupMembership verifies if a user belongs to a specific Google Workspace group.
// Trusts the DB for positive results (fast path) but verifies negative results against
// the Google API to prevent false denials when the DB is temporarily inconsistent.
func (s *WorkspaceAuthorizationService) CheckGroupMembership(ctx context.Context, userEmail, groupEmail string) (bool, error) {
	// DB fast path: trust "yes" answers
	hasAccess, err := s.checkGroupMembershipFromDB(ctx, userEmail, groupEmail)
	if err == nil && hasAccess {
		return true, nil
	}

	// DB said "no" or errored — verify against Google API
	if s.wsClient != nil {
		return s.checkGroupMembershipFromGoogle(ctx, userEmail, groupEmail)
	}

	// No Google client — trust DB result if we got one
	if err == nil {
		return hasAccess, nil
	}

	return false, fmt.Errorf("unable to verify group membership: %w", err)
}

// GetUserWorkspaceGroups returns all Google Workspace groups a user belongs to.
func (s *WorkspaceAuthorizationService) GetUserWorkspaceGroups(ctx context.Context, userID string) ([]string, error) {
	// Get group memberships from database
	memberships, err := s.workspaceGroupMemberRepo.ListByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get group memberships: %w", err)
	}

	groupEmails := make([]string, 0, len(memberships))
	for _, membership := range memberships {
		// Get group details to get email
		group, err := s.workspaceGroupRepo.GetByID(ctx, membership.GroupID)
		if err != nil {
			continue // Skip groups we can't find
		}
		groupEmails = append(groupEmails, group.Email)
	}

	return groupEmails, nil
}

// SyncUserGroupMemberships refreshes a user's group memberships from Google Workspace.
// This is a simplified implementation - production would use the workspace sync service.
func (s *WorkspaceAuthorizationService) SyncUserGroupMemberships(ctx context.Context, userID string) error {
	if s.wsClient == nil {
		return fmt.Errorf("workspace client not available")
	}

	// Get user to get their email
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	// Get all groups the user belongs to from Google Workspace
	// Note: Google Admin API doesn't have a direct "get user groups" method
	// In practice, you would need to list all groups and check membership
	// or maintain this data through the workspace sync service
	log.Printf("Syncing group memberships for user %s (%s) is not fully implemented - use workspace sync service", userID, user.Email)

	return nil // Placeholder - full implementation would sync from Google
}

// checkGroupMembershipFromDB checks group membership using the database.
func (s *WorkspaceAuthorizationService) checkGroupMembershipFromDB(ctx context.Context, userEmail, groupEmail string) (bool, error) {
	// Get user by email
	user, err := s.userRepo.GetByEmail(ctx, userEmail)
	if err != nil {
		return false, fmt.Errorf("user not found: %w", err)
	}

	// Get group by email
	group, err := s.workspaceGroupRepo.GetByEmail(ctx, groupEmail)
	if err != nil {
		return false, fmt.Errorf("group not found: %w", err)
	}

	// Check membership using the correct method name
	_, err = s.workspaceGroupMemberRepo.GetByGroupAndUser(ctx, group.ID, user.ID)
	if err != nil {
		return false, nil // No membership found
	}

	return true, nil
}

// checkGroupMembershipFromGoogle checks group membership using Google Workspace API.
func (s *WorkspaceAuthorizationService) checkGroupMembershipFromGoogle(ctx context.Context, userEmail, groupEmail string) (bool, error) {
	// Use the correct method name from WorkspaceClient
	isMember, err := s.wsClient.HasGroupMembership(ctx, groupEmail, userEmail)
	if err != nil {
		return false, fmt.Errorf("failed to check group membership via Google API: %w", err)
	}
	return isMember, nil
}

// ResolveGroupEmail resolves a group name to a full email address using the configured domain.
func (s *WorkspaceAuthorizationService) ResolveGroupEmail(groupName string) string {
	if strings.Contains(groupName, "@") {
		return groupName // Already a full email
	}

	if s.groupDomain == "" {
		return groupName // Can't resolve without domain
	}

	return fmt.Sprintf("%s@%s", groupName, s.groupDomain)
}