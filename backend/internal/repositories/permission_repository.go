package repositories

import (
	"context"

	"github.com/yourorg/gatekeeper/internal/models"
	"gorm.io/gorm"
)

// UserPermissionFilter contains filters for listing user permissions.
type UserPermissionFilter struct {
	UserID     string
	Permission models.Permission
	Scope      models.PermissionScope
	ResourceID *string
	IsActive   *bool
	IsExpired  *bool
}

// PermissionGroupFilter contains filters for listing permission groups.
type PermissionGroupFilter struct {
	Name     string
	IsActive *bool
}

// UserPermissionRepository defines the interface for user permission data access.
type UserPermissionRepository interface {
	Create(ctx context.Context, permission *models.UserPermission) error
	GetByID(ctx context.Context, id string) (*models.UserPermission, error)
	Update(ctx context.Context, permission *models.UserPermission) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filter *UserPermissionFilter, page, perPage int) ([]*models.UserPermission, int64, error)
	GetUserPermissions(ctx context.Context, userID string) ([]*models.UserPermission, error)
	HasPermission(ctx context.Context, userID string, permission models.Permission, scope models.PermissionScope, resourceID *string) (bool, error)
	RevokeExpired(ctx context.Context) (int64, error)
	BulkCreate(ctx context.Context, permissions []*models.UserPermission) error
	RevokeUserPermissions(ctx context.Context, userID string, permissions []models.Permission) error
}

// PermissionGroupRepository defines the interface for permission group data access.
type PermissionGroupRepository interface {
	Create(ctx context.Context, group *models.PermissionGroup) error
	GetByID(ctx context.Context, id string) (*models.PermissionGroup, error)
	GetByName(ctx context.Context, name string) (*models.PermissionGroup, error)
	Update(ctx context.Context, group *models.PermissionGroup) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filter *PermissionGroupFilter, page, perPage int) ([]*models.PermissionGroup, int64, error)
	GetAllActive(ctx context.Context) ([]*models.PermissionGroup, error)
}

// UserPermissionGroupRepository defines the interface for user permission group assignments.
type UserPermissionGroupRepository interface {
	Create(ctx context.Context, assignment *models.UserPermissionGroup) error
	GetByID(ctx context.Context, id string) (*models.UserPermissionGroup, error)
	Update(ctx context.Context, assignment *models.UserPermissionGroup) error
	Delete(ctx context.Context, id string) error
	GetUserGroups(ctx context.Context, userID string) ([]*models.UserPermissionGroup, error)
	AssignUserToGroup(ctx context.Context, userID, groupID string, scope models.PermissionScope, resourceID *string, grantedBy string) error
	AssignUserToGroupBySystem(ctx context.Context, userID, groupID string, scope models.PermissionScope, resourceID *string) error
	RemoveUserFromGroup(ctx context.Context, userID, groupID string, scope models.PermissionScope, resourceID *string) error
	RevokeExpired(ctx context.Context) (int64, error)
}

// userPermissionRepository implements UserPermissionRepository using GORM.
type userPermissionRepository struct {
	db *gorm.DB
}

// NewUserPermissionRepository creates a new UserPermissionRepository.
func NewUserPermissionRepository(db *gorm.DB) UserPermissionRepository {
	return &userPermissionRepository{db: db}
}

func (r *userPermissionRepository) Create(ctx context.Context, permission *models.UserPermission) error {
	return r.db.WithContext(ctx).Create(permission).Error
}

func (r *userPermissionRepository) GetByID(ctx context.Context, id string) (*models.UserPermission, error) {
	var permission models.UserPermission
	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("Granter").
		First(&permission, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &permission, nil
}

func (r *userPermissionRepository) Update(ctx context.Context, permission *models.UserPermission) error {
	return r.db.WithContext(ctx).Save(permission).Error
}

func (r *userPermissionRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.UserPermission{}, "id = ?", id).Error
}

func (r *userPermissionRepository) List(ctx context.Context, filter *UserPermissionFilter, page, perPage int) ([]*models.UserPermission, int64, error) {
	var permissions []*models.UserPermission
	var total int64
	query := r.db.WithContext(ctx).Model(&models.UserPermission{})

	if filter != nil {
		if filter.UserID != "" {
			query = query.Where("user_id = ?", filter.UserID)
		}
		if filter.Permission != "" {
			query = query.Where("permission = ?", filter.Permission)
		}
		if filter.Scope != "" {
			query = query.Where("scope = ?", filter.Scope)
		}
		if filter.ResourceID != nil {
			query = query.Where("resource_id = ?", *filter.ResourceID)
		}
		if filter.IsActive != nil {
			query = query.Where("is_active = ?", *filter.IsActive)
		}
		if filter.IsExpired != nil {
			if *filter.IsExpired {
				query = query.Where("expires_at IS NOT NULL AND expires_at < CURRENT_TIMESTAMP")
			} else {
				query = query.Where("expires_at IS NULL OR expires_at > CURRENT_TIMESTAMP")
			}
		}
	}

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	if page > 0 && perPage > 0 {
		offset := (page - 1) * perPage
		query = query.Offset(offset).Limit(perPage)
	}

	err := query.Preload("User").Preload("Granter").Find(&permissions).Error
	return permissions, total, err
}

func (r *userPermissionRepository) GetUserPermissions(ctx context.Context, userID string) ([]*models.UserPermission, error) {
	var permissions []*models.UserPermission
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND is_active = true", userID).
		Where("expires_at IS NULL OR expires_at > CURRENT_TIMESTAMP").
		Find(&permissions).Error
	return permissions, err
}

func (r *userPermissionRepository) HasPermission(ctx context.Context, userID string, permission models.Permission, scope models.PermissionScope, resourceID *string) (bool, error) {
	var count int64
	query := r.db.WithContext(ctx).Model(&models.UserPermission{}).
		Where("user_id = ? AND permission = ? AND scope = ? AND is_active = true", userID, permission, scope).
		Where("expires_at IS NULL OR expires_at > CURRENT_TIMESTAMP")

	if resourceID != nil {
		query = query.Where("resource_id = ?", *resourceID)
	} else {
		query = query.Where("resource_id IS NULL")
	}

	err := query.Count(&count).Error
	return count > 0, err
}

func (r *userPermissionRepository) RevokeExpired(ctx context.Context) (int64, error) {
	result := r.db.WithContext(ctx).
		Model(&models.UserPermission{}).
		Where("expires_at IS NOT NULL AND expires_at < CURRENT_TIMESTAMP AND is_active = true").
		Update("is_active", false)
	return result.RowsAffected, result.Error
}

func (r *userPermissionRepository) BulkCreate(ctx context.Context, permissions []*models.UserPermission) error {
	if len(permissions) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(permissions, 100).Error
}

func (r *userPermissionRepository) RevokeUserPermissions(ctx context.Context, userID string, permissions []models.Permission) error {
	if len(permissions) == 0 {
		return nil
	}

	permissionStrings := make([]string, len(permissions))
	for i, p := range permissions {
		permissionStrings[i] = string(p)
	}

	return r.db.WithContext(ctx).
		Model(&models.UserPermission{}).
		Where("user_id = ? AND permission IN ? AND is_active = true", userID, permissionStrings).
		Update("is_active", false).Error
}

// permissionGroupRepository implements PermissionGroupRepository using GORM.
type permissionGroupRepository struct {
	db *gorm.DB
}

// NewPermissionGroupRepository creates a new PermissionGroupRepository.
func NewPermissionGroupRepository(db *gorm.DB) PermissionGroupRepository {
	return &permissionGroupRepository{db: db}
}

func (r *permissionGroupRepository) Create(ctx context.Context, group *models.PermissionGroup) error {
	return r.db.WithContext(ctx).Create(group).Error
}

func (r *permissionGroupRepository) GetByID(ctx context.Context, id string) (*models.PermissionGroup, error) {
	var group models.PermissionGroup
	err := r.db.WithContext(ctx).First(&group, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &group, nil
}

func (r *permissionGroupRepository) GetByName(ctx context.Context, name string) (*models.PermissionGroup, error) {
	var group models.PermissionGroup
	err := r.db.WithContext(ctx).First(&group, "name = ?", name).Error
	if err != nil {
		return nil, err
	}
	return &group, nil
}

func (r *permissionGroupRepository) Update(ctx context.Context, group *models.PermissionGroup) error {
	return r.db.WithContext(ctx).Save(group).Error
}

func (r *permissionGroupRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.PermissionGroup{}, "id = ?", id).Error
}

func (r *permissionGroupRepository) List(ctx context.Context, filter *PermissionGroupFilter, page, perPage int) ([]*models.PermissionGroup, int64, error) {
	var groups []*models.PermissionGroup
	var total int64
	query := r.db.WithContext(ctx).Model(&models.PermissionGroup{})

	if filter != nil {
		if filter.Name != "" {
			query = query.Where("name ILIKE ?", "%"+filter.Name+"%")
		}
		if filter.IsActive != nil {
			query = query.Where("is_active = ?", *filter.IsActive)
		}
	}

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	if page > 0 && perPage > 0 {
		offset := (page - 1) * perPage
		query = query.Offset(offset).Limit(perPage)
	}

	err := query.Find(&groups).Error
	return groups, total, err
}

func (r *permissionGroupRepository) GetAllActive(ctx context.Context) ([]*models.PermissionGroup, error) {
	var groups []*models.PermissionGroup
	err := r.db.WithContext(ctx).Where("is_active = true").Find(&groups).Error
	return groups, err
}

// userPermissionGroupRepository implements UserPermissionGroupRepository using GORM.
type userPermissionGroupRepository struct {
	db *gorm.DB
}

// NewUserPermissionGroupRepository creates a new UserPermissionGroupRepository.
func NewUserPermissionGroupRepository(db *gorm.DB) UserPermissionGroupRepository {
	return &userPermissionGroupRepository{db: db}
}

func (r *userPermissionGroupRepository) Create(ctx context.Context, assignment *models.UserPermissionGroup) error {
	return r.db.WithContext(ctx).Create(assignment).Error
}

func (r *userPermissionGroupRepository) GetByID(ctx context.Context, id string) (*models.UserPermissionGroup, error) {
	var assignment models.UserPermissionGroup
	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("PermissionGroup").
		Preload("Granter").
		First(&assignment, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &assignment, nil
}

func (r *userPermissionGroupRepository) Update(ctx context.Context, assignment *models.UserPermissionGroup) error {
	return r.db.WithContext(ctx).Save(assignment).Error
}

func (r *userPermissionGroupRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.UserPermissionGroup{}, "id = ?", id).Error
}

func (r *userPermissionGroupRepository) GetUserGroups(ctx context.Context, userID string) ([]*models.UserPermissionGroup, error) {
	var assignments []*models.UserPermissionGroup
	err := r.db.WithContext(ctx).
		Preload("PermissionGroup").
		Where("user_id = ? AND is_active = true", userID).
		Where("expires_at IS NULL OR expires_at > CURRENT_TIMESTAMP").
		Find(&assignments).Error
	return assignments, err
}

func (r *userPermissionGroupRepository) AssignUserToGroup(ctx context.Context, userID, groupID string, scope models.PermissionScope, resourceID *string, grantedBy string) error {
	assignment := &models.UserPermissionGroup{
		UserID:            userID,
		PermissionGroupID: groupID,
		Scope:             scope,
		ResourceID:        resourceID,
		GrantedBy:         &grantedBy,
		IsActive:          true,
	}
	return r.Create(ctx, assignment)
}

func (r *userPermissionGroupRepository) AssignUserToGroupBySystem(ctx context.Context, userID, groupID string, scope models.PermissionScope, resourceID *string) error {
	assignment := &models.UserPermissionGroup{
		UserID:            userID,
		PermissionGroupID: groupID,
		Scope:             scope,
		ResourceID:        resourceID,
		GrantedBy:         nil, // System operations have no granter
		IsActive:          true,
	}
	return r.Create(ctx, assignment)
}

func (r *userPermissionGroupRepository) RemoveUserFromGroup(ctx context.Context, userID, groupID string, scope models.PermissionScope, resourceID *string) error {
	query := r.db.WithContext(ctx).
		Model(&models.UserPermissionGroup{}).
		Where("user_id = ? AND permission_group_id = ? AND scope = ? AND is_active = true", userID, groupID, scope)

	if resourceID != nil {
		query = query.Where("resource_id = ?", *resourceID)
	} else {
		query = query.Where("resource_id IS NULL")
	}

	return query.Update("is_active", false).Error
}

func (r *userPermissionGroupRepository) RevokeExpired(ctx context.Context) (int64, error) {
	result := r.db.WithContext(ctx).
		Model(&models.UserPermissionGroup{}).
		Where("expires_at IS NOT NULL AND expires_at < CURRENT_TIMESTAMP AND is_active = true").
		Update("is_active", false)
	return result.RowsAffected, result.Error
}
