package repositories

import (
	"context"
	"fmt"

	"github.com/yourorg/gatekeeper/internal/models"
	"gorm.io/gorm"
)

// TerraformResourceRepository defines the interface for terraform resource data access.
type TerraformResourceRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, resource *models.TerraformResource) error
	GetByID(ctx context.Context, id string) (*models.TerraformResource, error)
	Update(ctx context.Context, resource *models.TerraformResource) error
	Delete(ctx context.Context, id string) error

	// Query methods
	GetByTerraformKey(ctx context.Context, provider, terraformKey string) (*models.TerraformResource, error)
	GetByExternalID(ctx context.Context, provider, externalID string) (*models.TerraformResource, error)
	GetByProvider(ctx context.Context, provider string) ([]*models.TerraformResource, error)
	GetByResourceType(ctx context.Context, provider, resourceType string) ([]*models.TerraformResource, error)
	GetAll(ctx context.Context) ([]*models.TerraformResource, error)

	// Sync operations
	GetExistingResourcesByProvider(ctx context.Context, provider string) (map[string]*models.TerraformResource, error)
	CreateBatch(ctx context.Context, resources []*models.TerraformResource) error
	UpdateBatch(ctx context.Context, resources []*models.TerraformResource) error
}

// TerraformSyncOperationRepository defines the interface for sync operation tracking.
type TerraformSyncOperationRepository interface {
	Create(ctx context.Context, operation *models.TerraformSyncOperation) error
	GetByID(ctx context.Context, id string) (*models.TerraformSyncOperation, error)
	Update(ctx context.Context, operation *models.TerraformSyncOperation) error
	GetLatest(ctx context.Context, provider *string) (*models.TerraformSyncOperation, error)
	GetLatestByProvider(ctx context.Context, provider string) (*models.TerraformSyncOperation, error)
	List(ctx context.Context, limit int) ([]*models.TerraformSyncOperation, error)
}

// terraformResourceRepository implements TerraformResourceRepository using GORM.
type terraformResourceRepository struct {
	db *gorm.DB
}

// NewTerraformResourceRepository creates a new TerraformResourceRepository.
func NewTerraformResourceRepository(db *gorm.DB) TerraformResourceRepository {
	return &terraformResourceRepository{db: db}
}

func (r *terraformResourceRepository) Create(ctx context.Context, resource *models.TerraformResource) error {
	return r.db.WithContext(ctx).Create(resource).Error
}

func (r *terraformResourceRepository) GetByID(ctx context.Context, id string) (*models.TerraformResource, error) {
	var resource models.TerraformResource
	err := r.db.WithContext(ctx).
		Preload("ParentResource").
		Preload("ChildResources").
		First(&resource, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &resource, nil
}

func (r *terraformResourceRepository) Update(ctx context.Context, resource *models.TerraformResource) error {
	return r.db.WithContext(ctx).Save(resource).Error
}

func (r *terraformResourceRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.TerraformResource{}, "id = ?", id).Error
}

func (r *terraformResourceRepository) GetByTerraformKey(ctx context.Context, provider, terraformKey string) (*models.TerraformResource, error) {
	var resource models.TerraformResource
	err := r.db.WithContext(ctx).
		Preload("ParentResource").
		Where("provider = ? AND terraform_key = ?", provider, terraformKey).
		First(&resource).Error
	if err != nil {
		return nil, err
	}
	return &resource, nil
}

func (r *terraformResourceRepository) GetByExternalID(ctx context.Context, provider, externalID string) (*models.TerraformResource, error) {
	var resource models.TerraformResource
	err := r.db.WithContext(ctx).
		Preload("ParentResource").
		Where("provider = ? AND external_id = ?", provider, externalID).
		First(&resource).Error
	if err != nil {
		return nil, err
	}
	return &resource, nil
}

func (r *terraformResourceRepository) GetByProvider(ctx context.Context, provider string) ([]*models.TerraformResource, error) {
	var resources []*models.TerraformResource
	err := r.db.WithContext(ctx).
		Where("provider = ?", provider).
		Preload("ParentResource").
		Order("created_at ASC").
		Find(&resources).Error
	return resources, err
}

func (r *terraformResourceRepository) GetByResourceType(ctx context.Context, provider, resourceType string) ([]*models.TerraformResource, error) {
	var resources []*models.TerraformResource
	err := r.db.WithContext(ctx).
		Where("provider = ? AND resource_type = ?", provider, resourceType).
		Preload("ParentResource").
		Order("created_at ASC").
		Find(&resources).Error
	return resources, err
}

func (r *terraformResourceRepository) GetAll(ctx context.Context) ([]*models.TerraformResource, error) {
	var resources []*models.TerraformResource
	err := r.db.WithContext(ctx).
		Preload("ParentResource").
		Order("provider ASC, resource_type ASC, created_at ASC").
		Find(&resources).Error
	return resources, err
}

func (r *terraformResourceRepository) GetExistingResourcesByProvider(ctx context.Context, provider string) (map[string]*models.TerraformResource, error) {
	resources, err := r.GetByProvider(ctx, provider)
	if err != nil {
		return nil, err
	}

	resourceMap := make(map[string]*models.TerraformResource)
	for _, resource := range resources {
		resourceMap[resource.TerraformKey] = resource
	}
	return resourceMap, nil
}

func (r *terraformResourceRepository) CreateBatch(ctx context.Context, resources []*models.TerraformResource) error {
	if len(resources) == 0 {
		return nil
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, resource := range resources {
			if err := tx.Create(resource).Error; err != nil {
				return fmt.Errorf("failed to create resource %s: %w", resource.TerraformKey, err)
			}
		}
		return nil
	})
}

func (r *terraformResourceRepository) UpdateBatch(ctx context.Context, resources []*models.TerraformResource) error {
	if len(resources) == 0 {
		return nil
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, resource := range resources {
			if err := tx.Save(resource).Error; err != nil {
				return fmt.Errorf("failed to update resource %s: %w", resource.TerraformKey, err)
			}
		}
		return nil
	})
}

// terraformSyncOperationRepository implements TerraformSyncOperationRepository using GORM.
type terraformSyncOperationRepository struct {
	db *gorm.DB
}

// NewTerraformSyncOperationRepository creates a new TerraformSyncOperationRepository.
func NewTerraformSyncOperationRepository(db *gorm.DB) TerraformSyncOperationRepository {
	return &terraformSyncOperationRepository{db: db}
}

func (r *terraformSyncOperationRepository) Create(ctx context.Context, operation *models.TerraformSyncOperation) error {
	return r.db.WithContext(ctx).Create(operation).Error
}

func (r *terraformSyncOperationRepository) GetByID(ctx context.Context, id string) (*models.TerraformSyncOperation, error) {
	var operation models.TerraformSyncOperation
	err := r.db.WithContext(ctx).First(&operation, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &operation, nil
}

func (r *terraformSyncOperationRepository) Update(ctx context.Context, operation *models.TerraformSyncOperation) error {
	return r.db.WithContext(ctx).Save(operation).Error
}

func (r *terraformSyncOperationRepository) GetLatest(ctx context.Context, provider *string) (*models.TerraformSyncOperation, error) {
	var operation models.TerraformSyncOperation
	query := r.db.WithContext(ctx)

	if provider != nil {
		query = query.Where("provider = ?", *provider)
	}

	err := query.Order("started_at DESC").First(&operation).Error
	if err != nil {
		return nil, err
	}
	return &operation, nil
}

func (r *terraformSyncOperationRepository) GetLatestByProvider(ctx context.Context, provider string) (*models.TerraformSyncOperation, error) {
	var operation models.TerraformSyncOperation
	result := r.db.WithContext(ctx).
		Where("provider = ?", provider).
		Order("started_at DESC").
		First(&operation)
	if result.Error != nil {
		return nil, result.Error
	}
	return &operation, nil
}

func (r *terraformSyncOperationRepository) List(ctx context.Context, limit int) ([]*models.TerraformSyncOperation, error) {
	var operations []*models.TerraformSyncOperation
	query := r.db.WithContext(ctx).Order("started_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&operations).Error
	return operations, err
}
