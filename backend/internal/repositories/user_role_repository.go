package repositories

import (
	"context"
	"time"

	"github.com/yourorg/gatekeeper/internal/models"
	"gorm.io/gorm"
)

// UserRoleRepository defines the interface for user role data access.
type UserRoleRepository interface {
	Create(ctx context.Context, userRole *models.UserRole) error
	GetByID(ctx context.Context, id string) (*models.UserRole, error)
	Update(ctx context.Context, userRole *models.UserRole) error
	GetByUserAndRole(ctx context.Context, userID, roleID string) (*models.UserRole, error)
	GetActiveByUser(ctx context.Context, userID string) ([]*models.UserRole, error)
	GetActiveByRole(ctx context.Context, roleID string) ([]*models.UserRole, error)
	GetExpired(ctx context.Context) ([]*models.UserRole, error)
	GetByBaseAssignment(ctx context.Context, baseAssignmentID string) ([]*models.UserRole, error)
	DeactivateExpired(ctx context.Context, id string) error
	UpdateProvisioningStatus(ctx context.Context, userID, roleID, status string) error
	GetActiveCountByUserAndApp(ctx context.Context, userID, appID, excludeRoleID string) (int64, error)
}

// userRoleRepository implements UserRoleRepository using GORM.
type userRoleRepository struct {
	db *gorm.DB
}

// NewUserRoleRepository creates a new UserRoleRepository.
func NewUserRoleRepository(db *gorm.DB) UserRoleRepository {
	return &userRoleRepository{db: db}
}

func (r *userRoleRepository) Create(ctx context.Context, userRole *models.UserRole) error {
	return r.db.WithContext(ctx).Create(userRole).Error
}

func (r *userRoleRepository) GetByID(ctx context.Context, id string) (*models.UserRole, error) {
	var userRole models.UserRole
	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("Role").
		Preload("Role.Application").
		First(&userRole, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &userRole, nil
}

func (r *userRoleRepository) Update(ctx context.Context, userRole *models.UserRole) error {
	return r.db.WithContext(ctx).Save(userRole).Error
}

func (r *userRoleRepository) GetByUserAndRole(ctx context.Context, userID, roleID string) (*models.UserRole, error) {
	var userRole models.UserRole
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND role_id = ? AND is_active = ?", userID, roleID, true).
		First(&userRole).Error
	if err != nil {
		return nil, err
	}
	return &userRole, nil
}

func (r *userRoleRepository) GetActiveByUser(ctx context.Context, userID string) ([]*models.UserRole, error) {
	var userRoles []*models.UserRole
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND is_active = ?", userID, true).
		Preload("Role").
		Preload("Role.Application").
		Find(&userRoles).Error
	return userRoles, err
}

func (r *userRoleRepository) GetActiveByRole(ctx context.Context, roleID string) ([]*models.UserRole, error) {
	var userRoles []*models.UserRole
	err := r.db.WithContext(ctx).
		Where("role_id = ? AND is_active = ?", roleID, true).
		Preload("User").
		Find(&userRoles).Error
	return userRoles, err
}

// GetExpired returns all active user roles that have expired.
func (r *userRoleRepository) GetExpired(ctx context.Context) ([]*models.UserRole, error) {
	var userRoles []*models.UserRole
	err := r.db.WithContext(ctx).
		Where("is_active = ? AND expires_at IS NOT NULL AND expires_at <= ?", true, time.Now()).
		Preload("User").
		Preload("Role").
		Preload("Role.Application").
		Find(&userRoles).Error
	return userRoles, err
}

func (r *userRoleRepository) GetByBaseAssignment(ctx context.Context, baseAssignmentID string) ([]*models.UserRole, error) {
	var userRoles []*models.UserRole
	err := r.db.WithContext(ctx).
		Where("base_assignment_id = ? AND is_active = ?", baseAssignmentID, true).
		Find(&userRoles).Error
	return userRoles, err
}

// DeactivateExpired marks an expired user role as inactive.
func (r *userRoleRepository) DeactivateExpired(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&models.UserRole{}).
		Where("id = ?", id).
		Update("is_active", false).Error
}

// GetActiveCountByUserAndApp counts active roles a user has in an application, excluding a specific role.
func (r *userRoleRepository) GetActiveCountByUserAndApp(ctx context.Context, userID, appID, excludeRoleID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.UserRole{}).
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Where("user_roles.user_id = ? AND roles.application_id = ? AND user_roles.is_active = ? AND user_roles.role_id != ?",
			userID, appID, true, excludeRoleID).
		Count(&count).Error
	return count, err
}

// UpdateProvisioningStatus updates the provisioning status for a user-role pair.
func (r *userRoleRepository) UpdateProvisioningStatus(ctx context.Context, userID, roleID, status string) error {
	return r.db.WithContext(ctx).
		Model(&models.UserRole{}).
		Where("user_id = ? AND role_id = ? AND is_active = ?", userID, roleID, true).
		Update("provisioning_status", status).Error
}
