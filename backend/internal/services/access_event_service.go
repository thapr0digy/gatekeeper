package services

import (
	"context"
	"fmt"
	"log"

	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
)

// AccessEventService defines the interface for access event handling.
type AccessEventService interface {
	PublishGranted(ctx context.Context, userID, roleID, applicationID string) error
	PublishRevoked(ctx context.Context, userID, roleID, applicationID string) error
	PublishExpired(ctx context.Context, userID, roleID, applicationID string) error
}

// TerraformGroupService defines the interface for group membership operations.
type TerraformGroupService interface {
	AddUserToGroup(ctx context.Context, userEmail, groupEmail string) error
	RemoveUserFromGroup(ctx context.Context, userEmail, groupEmail string) error
}

// logOnlyGroupService implements TerraformGroupService by logging pending
// provisioning operations and creating audit entries. IT fulfills these
// operations manually in Google Workspace.
type logOnlyGroupService struct {
	auditRepo repositories.AuditLogRepository
}

// NewLogOnlyGroupService creates a TerraformGroupService that only logs
// provisioning requests without executing terraform apply.
func NewLogOnlyGroupService(auditRepo repositories.AuditLogRepository) TerraformGroupService {
	return &logOnlyGroupService{auditRepo: auditRepo}
}

func (s *logOnlyGroupService) AddUserToGroup(ctx context.Context, userEmail, groupEmail string) error {
	log.Printf("Pending group provisioning: add %s to %s (awaiting IT fulfillment)", userEmail, groupEmail)

	entry := models.NewAuditLog(nil, models.AuditActionGroupProvisioningPending, models.ResourceTypeGroupMembership, nil).
		WithMetadata(map[string]any{
			"operation":   "add",
			"user_email":  userEmail,
			"group_email": groupEmail,
		})
	if err := s.auditRepo.Create(ctx, entry); err != nil {
		log.Printf("Failed to create provisioning audit log: %v", err)
	}
	return nil
}

func (s *logOnlyGroupService) RemoveUserFromGroup(ctx context.Context, userEmail, groupEmail string) error {
	log.Printf("Pending group provisioning: remove %s from %s (awaiting IT fulfillment)", userEmail, groupEmail)

	entry := models.NewAuditLog(nil, models.AuditActionGroupProvisioningPending, models.ResourceTypeGroupMembership, nil).
		WithMetadata(map[string]any{
			"operation":   "remove",
			"user_email":  userEmail,
			"group_email": groupEmail,
		})
	if err := s.auditRepo.Create(ctx, entry); err != nil {
		log.Printf("Failed to create provisioning audit log: %v", err)
	}
	return nil
}

// directAccessEventService implements AccessEventService with group service calls
// and provisioning status tracking.
type directAccessEventService struct {
	userRepo     repositories.UserRepository
	mappingRepo  repositories.ApplicationGroupMappingRepository
	tfGroupSvc   TerraformGroupService
	auditRepo    repositories.AuditLogRepository
	userRoleRepo repositories.UserRoleRepository
}

// NewDirectAccessEventService creates a direct (non-event) implementation of AccessEventService.
func NewDirectAccessEventService(
	userRepo repositories.UserRepository,
	mappingRepo repositories.ApplicationGroupMappingRepository,
	tfGroupSvc TerraformGroupService,
	auditRepo repositories.AuditLogRepository,
	userRoleRepo repositories.UserRoleRepository,
) AccessEventService {
	return &directAccessEventService{
		userRepo:     userRepo,
		mappingRepo:  mappingRepo,
		tfGroupSvc:   tfGroupSvc,
		auditRepo:    auditRepo,
		userRoleRepo: userRoleRepo,
	}
}

// mappingFor returns the group mapping for an application role. found is false
// when the role has no mapping, which is expected: not every application is
// group-backed. Any other lookup failure is returned, so a database error never
// silently skips a group change (a skipped revoke would leave the user in the group).
func (s *directAccessEventService) mappingFor(ctx context.Context, applicationID, roleID string) (mapping *models.ApplicationGroupMapping, found bool, err error) {
	mapping, err = s.mappingRepo.GetByApplicationRole(ctx, applicationID, roleID)
	if repositories.IsNotFound(err) {
		log.Printf("No group mapping for application %s role %s, skipping group change", applicationID, roleID)
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("failed to look up group mapping for application %s role %s: %w", applicationID, roleID, err)
	}
	return mapping, true, nil
}

func (s *directAccessEventService) PublishGranted(ctx context.Context, userID, roleID, applicationID string) error {
	mapping, found, err := s.mappingFor(ctx, applicationID, roleID)
	if err != nil || !found {
		return err
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user not found %s: %w", userID, err)
	}

	if err := s.tfGroupSvc.AddUserToGroup(ctx, user.Email, mapping.GoogleGroupEmail); err != nil {
		return fmt.Errorf("failed to add %s to group %s: %w", user.Email, mapping.GoogleGroupEmail, err)
	}

	if err := s.userRoleRepo.UpdateProvisioningStatus(ctx, userID, roleID, "pending_add"); err != nil {
		log.Printf("Failed to update provisioning status for user %s role %s: %v", userID, roleID, err)
	}

	s.audit(ctx, &userID, models.AuditActionGroupAccessGranted, user.Email, mapping.GoogleGroupEmail, applicationID, roleID)
	return nil
}

func (s *directAccessEventService) PublishRevoked(ctx context.Context, userID, roleID, applicationID string) error {
	mapping, found, err := s.mappingFor(ctx, applicationID, roleID)
	if err != nil || !found {
		return err
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user not found %s: %w", userID, err)
	}

	if err := s.tfGroupSvc.RemoveUserFromGroup(ctx, user.Email, mapping.GoogleGroupEmail); err != nil {
		return fmt.Errorf("failed to remove %s from group %s: %w", user.Email, mapping.GoogleGroupEmail, err)
	}

	if err := s.userRoleRepo.UpdateProvisioningStatus(ctx, userID, roleID, "pending_remove"); err != nil {
		log.Printf("Failed to update provisioning status for user %s role %s: %v", userID, roleID, err)
	}

	s.audit(ctx, &userID, models.AuditActionGroupAccessRevoked, user.Email, mapping.GoogleGroupEmail, applicationID, roleID)
	return nil
}

func (s *directAccessEventService) PublishExpired(ctx context.Context, userID, roleID, applicationID string) error {
	mapping, found, err := s.mappingFor(ctx, applicationID, roleID)
	if err != nil || !found {
		return err
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user not found %s: %w", userID, err)
	}

	if err := s.tfGroupSvc.RemoveUserFromGroup(ctx, user.Email, mapping.GoogleGroupEmail); err != nil {
		return fmt.Errorf("failed to remove %s from group %s: %w", user.Email, mapping.GoogleGroupEmail, err)
	}

	if err := s.userRoleRepo.UpdateProvisioningStatus(ctx, userID, roleID, "pending_remove"); err != nil {
		log.Printf("Failed to update provisioning status for user %s role %s: %v", userID, roleID, err)
	}

	s.audit(ctx, &userID, models.AuditActionGroupAccessExpired, user.Email, mapping.GoogleGroupEmail, applicationID, roleID)
	return nil
}

func (s *directAccessEventService) audit(ctx context.Context, userID *string, action models.AuditAction, email, groupEmail, appID, roleID string) {
	if s.auditRepo == nil {
		return
	}
	entry := models.NewAuditLog(userID, action, models.ResourceTypeGroupMembership, nil).
		WithMetadata(map[string]any{
			"user_email":         email,
			"google_group_email": groupEmail,
			"application_id":     appID,
			"role_id":            roleID,
		})
	if err := s.auditRepo.Create(ctx, entry); err != nil {
		log.Printf("Failed to create audit log for %s: %v", action, err)
	}
}
