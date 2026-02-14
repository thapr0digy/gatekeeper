package repositories

import (
	"context"

	"github.com/yourorg/gatekeeper/internal/models"
	"gorm.io/gorm"
)

// UserFilter contains filters for listing users.
type UserFilter struct {
	Department string
	IsActive   *bool
	ManagerID  *string
}

// UserRepository defines the interface for user data access.
type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByID(ctx context.Context, id string) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	GetByGoogleID(ctx context.Context, googleID string) (*models.User, error)
	GetByRipplingID(ctx context.Context, ripplingID string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	List(ctx context.Context, filter *UserFilter, page, perPage int) ([]*models.User, int64, error)
	GetDirectReports(ctx context.Context, managerID string) ([]*models.User, error)
	Deactivate(ctx context.Context, id string) error
	Activate(ctx context.Context, id string) error
}

// userRepository implements UserRepository using GORM.
type userRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new UserRepository.
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *userRepository) GetByID(ctx context.Context, id string) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).
		Preload("Manager").
		First(&user, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).First(&user, "email = ?", email).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetByGoogleID(ctx context.Context, googleID string) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).First(&user, "google_id = ?", googleID).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetByRipplingID(ctx context.Context, ripplingID string) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).First(&user, "rippling_id = ?", ripplingID).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) Update(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Save(user).Error
}

func (r *userRepository) List(ctx context.Context, filter *UserFilter, page, perPage int) ([]*models.User, int64, error) {
	var users []*models.User
	var total int64
	query := r.db.WithContext(ctx).Model(&models.User{})

	if filter != nil {
		if filter.Department != "" {
			query = query.Where("department = ?", filter.Department)
		}
		if filter.IsActive != nil {
			query = query.Where("is_active = ?", *filter.IsActive)
		}
		if filter.ManagerID != nil {
			query = query.Where("manager_id = ?", *filter.ManagerID)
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

	err := query.Find(&users).Error
	return users, total, err
}

func (r *userRepository) GetDirectReports(ctx context.Context, managerID string) ([]*models.User, error) {
	var users []*models.User
	err := r.db.WithContext(ctx).
		Where("manager_id = ?", managerID).
		Find(&users).Error
	return users, err
}

func (r *userRepository) Deactivate(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", id).
		Update("is_active", false).Error
}

func (r *userRepository) Activate(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", id).
		Update("is_active", true).Error
}
