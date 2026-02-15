package repositories

import (
	"context"

	"github.com/yourorg/gatekeeper/internal/models"
	"gorm.io/gorm"
)

// ApplicationGroupMappingRepository defines the interface for application group mapping data access.
type ApplicationGroupMappingRepository interface {
	Create(ctx context.Context, mapping *models.ApplicationGroupMapping) error
	GetByID(ctx context.Context, id string) (*models.ApplicationGroupMapping, error)
	GetByApplicationRole(ctx context.Context, applicationID, roleID string) (*models.ApplicationGroupMapping, error)
	ListAll(ctx context.Context) ([]*models.ApplicationGroupMapping, error)
	ListByApplication(ctx context.Context, applicationID string) ([]*models.ApplicationGroupMapping, error)
	ListByGroupEmail(ctx context.Context, groupEmail string) ([]*models.ApplicationGroupMapping, error)
	Update(ctx context.Context, mapping *models.ApplicationGroupMapping) error
	Delete(ctx context.Context, id string) error
}

type applicationGroupMappingRepository struct {
	db *gorm.DB
}

// NewApplicationGroupMappingRepository creates a new ApplicationGroupMappingRepository.
func NewApplicationGroupMappingRepository(db *gorm.DB) ApplicationGroupMappingRepository {
	return &applicationGroupMappingRepository{db: db}
}

func (r *applicationGroupMappingRepository) Create(ctx context.Context, mapping *models.ApplicationGroupMapping) error {
	return r.db.WithContext(ctx).Create(mapping).Error
}

func (r *applicationGroupMappingRepository) GetByID(ctx context.Context, id string) (*models.ApplicationGroupMapping, error) {
	var mapping models.ApplicationGroupMapping
	err := r.db.WithContext(ctx).
		Preload("Application").
		Preload("Role").
		First(&mapping, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &mapping, nil
}

func (r *applicationGroupMappingRepository) GetByApplicationRole(ctx context.Context, applicationID, roleID string) (*models.ApplicationGroupMapping, error) {
	var mapping models.ApplicationGroupMapping
	err := r.db.WithContext(ctx).
		Where("application_id = ? AND role_id = ?", applicationID, roleID).
		First(&mapping).Error
	if err != nil {
		return nil, err
	}
	return &mapping, nil
}

func (r *applicationGroupMappingRepository) ListAll(ctx context.Context) ([]*models.ApplicationGroupMapping, error) {
	var mappings []*models.ApplicationGroupMapping
	err := r.db.WithContext(ctx).
		Preload("Application").
		Preload("Role").
		Find(&mappings).Error
	return mappings, err
}

func (r *applicationGroupMappingRepository) ListByApplication(ctx context.Context, applicationID string) ([]*models.ApplicationGroupMapping, error) {
	var mappings []*models.ApplicationGroupMapping
	err := r.db.WithContext(ctx).
		Preload("Role").
		Where("application_id = ?", applicationID).
		Find(&mappings).Error
	return mappings, err
}

func (r *applicationGroupMappingRepository) ListByGroupEmail(ctx context.Context, groupEmail string) ([]*models.ApplicationGroupMapping, error) {
	var mappings []*models.ApplicationGroupMapping
	err := r.db.WithContext(ctx).
		Preload("Application").
		Preload("Role").
		Where("google_group_email = ?", groupEmail).
		Find(&mappings).Error
	return mappings, err
}

func (r *applicationGroupMappingRepository) Update(ctx context.Context, mapping *models.ApplicationGroupMapping) error {
	return r.db.WithContext(ctx).Save(mapping).Error
}

func (r *applicationGroupMappingRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.ApplicationGroupMapping{}, "id = ?", id).Error
}
