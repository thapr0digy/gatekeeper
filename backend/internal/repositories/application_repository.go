package repositories

import (
	"context"

	"github.com/yourorg/gatekeeper/internal/models"
	"gorm.io/gorm"
)

// ApplicationFilter contains filters for listing applications.
type ApplicationFilter struct {
	AppType          models.AppType
	ExcludeAppTypes  []models.AppType
	RequiresApproval *bool
	OwnerID          *string
}

// ApplicationRepository defines the interface for application data access.
type ApplicationRepository interface {
	Create(ctx context.Context, app *models.Application) error
	GetByID(ctx context.Context, id string) (*models.Application, error)
	GetByExternalID(ctx context.Context, externalID string) (*models.Application, error)
	Update(ctx context.Context, app *models.Application) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filter *ApplicationFilter) ([]*models.Application, error)
	GetByOwner(ctx context.Context, ownerID string) ([]*models.Application, error)
	GetByType(ctx context.Context, appType string) ([]*models.Application, error)
}

// applicationRepository implements ApplicationRepository using GORM.
type applicationRepository struct {
	db *gorm.DB
}

// NewApplicationRepository creates a new ApplicationRepository.
func NewApplicationRepository(db *gorm.DB) ApplicationRepository {
	return &applicationRepository{db: db}
}

func (r *applicationRepository) Create(ctx context.Context, app *models.Application) error {
	return r.db.WithContext(ctx).Create(app).Error
}

func (r *applicationRepository) GetByID(ctx context.Context, id string) (*models.Application, error) {
	var app models.Application
	err := r.db.WithContext(ctx).
		Preload("Owners").
		Preload("Roles").
		First(&app, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (r *applicationRepository) GetByExternalID(ctx context.Context, externalID string) (*models.Application, error) {
	var app models.Application
	err := r.db.WithContext(ctx).First(&app, "external_id = ?", externalID).Error
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (r *applicationRepository) Update(ctx context.Context, app *models.Application) error {
	return r.db.WithContext(ctx).Save(app).Error
}

func (r *applicationRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("application_id = ?", id).Delete(&models.Role{}).Error; err != nil {
			return err
		}
		return tx.Delete(&models.Application{}, "id = ?", id).Error
	})
}

func (r *applicationRepository) List(ctx context.Context, filter *ApplicationFilter) ([]*models.Application, error) {
	var apps []*models.Application
	query := r.db.WithContext(ctx).Where("is_active = ?", true)

	if filter != nil {
		if filter.AppType != "" {
			query = query.Where("app_type = ?", filter.AppType)
		}
		if len(filter.ExcludeAppTypes) > 0 {
			query = query.Where("app_type NOT IN ?", filter.ExcludeAppTypes)
		}
		if filter.RequiresApproval != nil {
			query = query.Where("requires_approval = ?", *filter.RequiresApproval)
		}
		if filter.OwnerID != nil {
			query = query.Where("? = ANY(owner_ids)", *filter.OwnerID)
		}
	}

	err := query.Find(&apps).Error
	return apps, err
}

func (r *applicationRepository) GetByOwner(ctx context.Context, ownerID string) ([]*models.Application, error) {
	var apps []*models.Application
	err := r.db.WithContext(ctx).
		Where("? = ANY(owner_ids)", ownerID).
		Find(&apps).Error
	return apps, err
}

func (r *applicationRepository) GetByType(ctx context.Context, appType string) ([]*models.Application, error) {
	var apps []*models.Application
	err := r.db.WithContext(ctx).
		Where("app_type = ? AND is_active = ?", appType, true).
		Preload("Owners").
		Find(&apps).Error
	return apps, err
}
