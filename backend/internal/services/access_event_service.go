package services

import (
	"context"
	"fmt"
	"log"

	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
)

// AccessEventService defines the interface for access event handling.
// Phase 1: Direct implementation calls Terraform synchronously.
// Phase 2: Swap to NATS-based implementation without changing calling code.
type AccessEventService interface {
	PublishGranted(ctx context.Context, userID, roleID, applicationID string) error
	PublishRevoked(ctx context.Context, userID, roleID, applicationID string) error
	PublishExpired(ctx context.Context, userID, roleID, applicationID string) error
}

// TerraformGroupService defines the interface for group membership operations via Terraform.
type TerraformGroupService interface {
	AddUserToGroup(ctx context.Context, userEmail, groupEmail string) error
	RemoveUserFromGroup(ctx context.Context, userEmail, groupEmail string) error
}

// directAccessEventService implements AccessEventService with direct Terraform calls.
type directAccessEventService struct {
	userRepo    repositories.UserRepository
	mappingRepo repositories.ApplicationGroupMappingRepository
	tfGroupSvc  TerraformGroupService
	auditRepo   repositories.AuditLogRepository
}

// NewDirectAccessEventService creates a direct (non-event) implementation of AccessEventService.
func NewDirectAccessEventService(
	userRepo repositories.UserRepository,
	mappingRepo repositories.ApplicationGroupMappingRepository,
	tfGroupSvc TerraformGroupService,
	auditRepo repositories.AuditLogRepository,
) AccessEventService {
	return &directAccessEventService{
		userRepo:    userRepo,
		mappingRepo: mappingRepo,
		tfGroupSvc:  tfGroupSvc,
		auditRepo:   auditRepo,
	}
}

func (s *directAccessEventService) PublishGranted(ctx context.Context, userID, roleID, applicationID string) error {
	mapping, err := s.mappingRepo.GetByApplicationRole(ctx, applicationID, roleID)
	if err != nil {
		return fmt.Errorf("no group mapping for application %s role %s: %w", applicationID, roleID, err)
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user not found %s: %w", userID, err)
	}

	if err := s.tfGroupSvc.AddUserToGroup(ctx, user.Email, mapping.GoogleGroupEmail); err != nil {
		return fmt.Errorf("failed to add %s to group %s: %w", user.Email, mapping.GoogleGroupEmail, err)
	}

	s.audit(ctx, &userID, models.AuditActionGroupAccessGranted, user.Email, mapping.GoogleGroupEmail, applicationID, roleID)
	return nil
}

func (s *directAccessEventService) PublishRevoked(ctx context.Context, userID, roleID, applicationID string) error {
	mapping, err := s.mappingRepo.GetByApplicationRole(ctx, applicationID, roleID)
	if err != nil {
		return fmt.Errorf("no group mapping for application %s role %s: %w", applicationID, roleID, err)
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user not found %s: %w", userID, err)
	}

	if err := s.tfGroupSvc.RemoveUserFromGroup(ctx, user.Email, mapping.GoogleGroupEmail); err != nil {
		return fmt.Errorf("failed to remove %s from group %s: %w", user.Email, mapping.GoogleGroupEmail, err)
	}

	s.audit(ctx, &userID, models.AuditActionGroupAccessRevoked, user.Email, mapping.GoogleGroupEmail, applicationID, roleID)
	return nil
}

func (s *directAccessEventService) PublishExpired(ctx context.Context, userID, roleID, applicationID string) error {
	mapping, err := s.mappingRepo.GetByApplicationRole(ctx, applicationID, roleID)
	if err != nil {
		return fmt.Errorf("no group mapping for application %s role %s: %w", applicationID, roleID, err)
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user not found %s: %w", userID, err)
	}

	if err := s.tfGroupSvc.RemoveUserFromGroup(ctx, user.Email, mapping.GoogleGroupEmail); err != nil {
		return fmt.Errorf("failed to remove %s from group %s: %w", user.Email, mapping.GoogleGroupEmail, err)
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
