package repositories

import (
	"context"

	"github.com/yourorg/gatekeeper/internal/models"
	"gorm.io/gorm"
)

// RoleRepository defines the interface for role data access.
type RoleRepository interface {
	Create(ctx context.Context, role *models.Role) error
	GetByID(ctx context.Context, id string) (*models.Role, error)
	GetByName(ctx context.Context, name string) (*models.Role, error)
	Update(ctx context.Context, role *models.Role) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, applicationID string) ([]*models.Role, error)
	AssignToUser(ctx context.Context, userID, roleID, grantedBy string) error
	AssignToUserBySystem(ctx context.Context, userID, roleID string) error
	RevokeFromUser(ctx context.Context, userID, roleID string) error
	GetUserRoles(ctx context.Context, userID string) ([]*models.Role, error)

	// Terraform sync methods
	GetByTerraformKey(ctx context.Context, terraformKey string) (*models.Role, error)
	GetByExternalResourceID(ctx context.Context, provider, externalResourceID string) (*models.Role, error)
	GetByProvider(ctx context.Context, provider string) ([]*models.Role, error)
}

// roleRepository implements RoleRepository using GORM.
type roleRepository struct {
	db *gorm.DB
}

// NewRoleRepository creates a new RoleRepository.
func NewRoleRepository(db *gorm.DB) RoleRepository {
	return &roleRepository{db: db}
}

func (r *roleRepository) Create(ctx context.Context, role *models.Role) error {
	return r.db.WithContext(ctx).Create(role).Error
}

func (r *roleRepository) GetByID(ctx context.Context, id string) (*models.Role, error) {
	var role models.Role
	err := r.db.WithContext(ctx).
		Preload("Application").
		First(&role, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) GetByName(ctx context.Context, name string) (*models.Role, error) {
	var role models.Role
	err := r.db.WithContext(ctx).First(&role, "name = ?", name).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) Update(ctx context.Context, role *models.Role) error {
	return r.db.WithContext(ctx).Save(role).Error
}

func (r *roleRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.Role{}, "id = ?", id).Error
}

func (r *roleRepository) List(ctx context.Context, applicationID string) ([]*models.Role, error) {
	var roles []*models.Role
	query := r.db.WithContext(ctx).Where("is_active = ?", true)
	if applicationID != "" {
		query = query.Where("application_id = ?", applicationID)
	}
	err := query.Preload("Application").Find(&roles).Error
	return roles, err
}

func (r *roleRepository) AssignToUser(ctx context.Context, userID, roleID, grantedBy string) error {
	userRole := &models.UserRole{
		UserID:    userID,
		RoleID:    roleID,
		GrantedBy: &grantedBy,
		IsActive:  true,
	}
	return r.db.WithContext(ctx).Create(userRole).Error
}

func (r *roleRepository) AssignToUserBySystem(ctx context.Context, userID, roleID string) error {
	var existing models.UserRole
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND role_id = ?", userID, roleID).
		First(&existing).Error
	if err == nil {
		if existing.IsActive {
			return nil // Already assigned and active
		}
		return r.db.WithContext(ctx).Model(&existing).Update("is_active", true).Error
	}

	userRole := &models.UserRole{
		UserID:    userID,
		RoleID:    roleID,
		GrantedBy: nil, // System operations have no granter
		IsActive:  true,
	}
	return r.db.WithContext(ctx).Create(userRole).Error
}

func (r *roleRepository) RevokeFromUser(ctx context.Context, userID, roleID string) error {
	return r.db.WithContext(ctx).
		Model(&models.UserRole{}).
		Where("user_id = ? AND role_id = ?", userID, roleID).
		Update("is_active", false).Error
}

func (r *roleRepository) GetUserRoles(ctx context.Context, userID string) ([]*models.Role, error) {
	var roles []*models.Role
	err := r.db.WithContext(ctx).
		Joins("JOIN user_roles ON user_roles.role_id = roles.id").
		Joins("JOIN applications ON applications.id = roles.application_id").
		Where("user_roles.user_id = ? AND user_roles.is_active = ?", userID, true).
		Where("applications.app_type != ?", models.AppTypeGoogleWorkspace).
		Preload("Application").
		Find(&roles).Error
	return roles, err
}

// Terraform sync methods
func (r *roleRepository) GetByTerraformKey(ctx context.Context, terraformKey string) (*models.Role, error) {
	var role models.Role
	err := r.db.WithContext(ctx).
		Preload("Application").
		First(&role, "terraform_key = ?", terraformKey).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) GetByExternalResourceID(ctx context.Context, provider, externalResourceID string) (*models.Role, error) {
	var role models.Role
	err := r.db.WithContext(ctx).
		Joins("LEFT JOIN applications ON applications.id = roles.application_id").
		Where("roles.external_resource_id = ? AND applications.app_type = ?", externalResourceID, provider).
		Preload("Application").
		First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) GetByProvider(ctx context.Context, provider string) ([]*models.Role, error) {
	var roles []*models.Role
	err := r.db.WithContext(ctx).
		Joins("LEFT JOIN applications ON applications.id = roles.application_id").
		Where("applications.app_type = ?", provider).
		Preload("Application").
		Find(&roles).Error
	return roles, err
}
