package services

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
)

// ExpirationService handles automatic expiration of access.
type ExpirationService struct {
	userRoleRepo repositories.UserRoleRepository
	auditLogRepo repositories.AuditLogRepository
	tfService    *TerraformService

	interval time.Duration
	stopCh   chan struct{}
	wg       sync.WaitGroup
	running  bool
	mu       sync.Mutex
}

// NewExpirationService creates a new ExpirationService.
func NewExpirationService(
	userRoleRepo repositories.UserRoleRepository,
	auditLogRepo repositories.AuditLogRepository,
	tfService *TerraformService,
) *ExpirationService {
	return &ExpirationService{
		userRoleRepo: userRoleRepo,
		auditLogRepo: auditLogRepo,
		tfService:    tfService,
		interval:     5 * time.Minute, // Run every 5 minutes
		stopCh:       make(chan struct{}),
	}
}

// Start begins the background expiration job.
func (s *ExpirationService) Start() {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return
	}
	s.running = true
	s.mu.Unlock()

	s.wg.Add(1)
	go s.run()
	log.Printf("Access expiration service started (interval: %v)", s.interval)
}

// Stop gracefully stops the background expiration job.
func (s *ExpirationService) Stop() {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return
	}
	s.running = false
	s.mu.Unlock()

	close(s.stopCh)
	s.wg.Wait()
	log.Println("Access expiration service stopped")
}

// run executes the expiration job loop.
func (s *ExpirationService) run() {
	defer s.wg.Done()

	// Run immediately on start
	s.expireAccess()

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.expireAccess()
		case <-s.stopCh:
			return
		}
	}
}

// expireAccess finds and expires all overdue access.
func (s *ExpirationService) expireAccess() {
	ctx := context.Background()

	// Find all expired but still active user roles
	expiredRoles, err := s.userRoleRepo.GetExpired(ctx)
	if err != nil {
		log.Printf("Error fetching expired roles: %v", err)
		return
	}

	if len(expiredRoles) == 0 {
		return
	}

	log.Printf("Processing %d expired access grants", len(expiredRoles))

	for _, userRole := range expiredRoles {
		if err := s.processExpiredRole(ctx, userRole); err != nil {
			log.Printf("Error processing expired role %s: %v", userRole.ID, err)
			continue
		}
	}
}

// processExpiredRole handles a single expired user role.
func (s *ExpirationService) processExpiredRole(ctx context.Context, userRole *models.UserRole) error {
	// Mark as inactive
	if err := s.userRoleRepo.DeactivateExpired(ctx, userRole.ID); err != nil {
		return err
	}

	// Create audit log
	metadata := map[string]interface{}{
		"user_id":        userRole.UserID,
		"role_id":        userRole.RoleID,
		"expired_at":     userRole.ExpiresAt,
		"access_source":  userRole.AccessSource,
	}

	if userRole.Role.Application != nil {
		metadata["application_id"] = userRole.Role.ApplicationID
		metadata["application_name"] = userRole.Role.Application.Name
	}

	auditLog := models.NewAuditLog(
		&userRole.UserID,
		models.AuditActionRoleExpired,
		models.ResourceTypeRole,
		&userRole.RoleID,
	).WithMetadata(metadata)

	if err := s.auditLogRepo.Create(ctx, auditLog); err != nil {
		log.Printf("Failed to create audit log for expired role %s: %v", userRole.ID, err)
	}

	// Trigger revocation if applicable
	if userRole.Role.Application != nil {
		s.triggerRevocation(ctx, userRole)
	}

	log.Printf("Expired access: user=%s role=%s app=%s",
		userRole.UserID,
		userRole.Role.Name,
		userRole.Role.ApplicationID,
	)

	return nil
}

// triggerRevocation initiates access revocation for the expired role.
func (s *ExpirationService) triggerRevocation(ctx context.Context, userRole *models.UserRole) {
	if s.tfService == nil {
		return
	}

	app := userRole.Role.Application
	if app == nil {
		return
	}

	// For now, just log the revocation trigger
	// The actual Terraform/GitHub/Okta revocation would be handled by the TerraformService
	log.Printf("Triggering revocation for user=%s app=%s (%s)",
		userRole.UserID,
		app.Name,
		app.AppType,
	)

	// TODO: Integrate with TerraformService for actual revocation
	// This would generate a Terraform plan to remove the user's access
}

// ExpireAccessManually expires a specific user role immediately.
func (s *ExpirationService) ExpireAccessManually(ctx context.Context, userRoleID string) error {
	userRole, err := s.userRoleRepo.GetByID(ctx, userRoleID)
	if err != nil {
		return err
	}

	if !userRole.IsActive {
		return nil // Already inactive
	}

	return s.processExpiredRole(ctx, userRole)
}

// GetExpirationStats returns statistics about upcoming expirations.
type ExpirationStats struct {
	ExpiringIn24Hours int       `json:"expiring_in_24_hours"`
	ExpiringIn7Days   int       `json:"expiring_in_7_days"`
	TotalActive       int       `json:"total_active"`
	LastRunAt         time.Time `json:"last_run_at,omitempty"`
}

// GetStats returns expiration statistics (for admin dashboard).
func (s *ExpirationService) GetStats(ctx context.Context) (*ExpirationStats, error) {
	// This would require additional repository methods
	// For now, return placeholder
	return &ExpirationStats{}, nil
}

// SetInterval updates the expiration check interval (for testing).
func (s *ExpirationService) SetInterval(d time.Duration) {
	s.interval = d
}

// ExpirationNotification represents a notification about expiring access.
type ExpirationNotification struct {
	UserID        string    `json:"user_id"`
	UserEmail     string    `json:"user_email"`
	RoleID        string    `json:"role_id"`
	RoleName      string    `json:"role_name"`
	ApplicationID string    `json:"application_id"`
	AppName       string    `json:"app_name"`
	ExpiresAt     time.Time `json:"expires_at"`
	HoursRemaining float64  `json:"hours_remaining"`
}

// GetUpcomingExpirations returns access grants expiring within the given duration.
// This can be used to send warning notifications to users.
func (s *ExpirationService) GetUpcomingExpirations(ctx context.Context, within time.Duration) ([]ExpirationNotification, error) {
	// This would require a new repository method to query by expiration window
	// For now, return empty
	return []ExpirationNotification{}, nil
}

// MarshalJSON for ExpirationNotification.
func (n ExpirationNotification) MarshalJSON() ([]byte, error) {
	type Alias ExpirationNotification
	return json.Marshal(&struct {
		Alias
	}{
		Alias: (Alias)(n),
	})
}
