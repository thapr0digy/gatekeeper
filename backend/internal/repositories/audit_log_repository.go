package repositories

import (
	"context"
	"time"

	"github.com/yourorg/gatekeeper/internal/models"
	"gorm.io/gorm"
)

// AuditLogFilter contains filters for listing audit logs.
type AuditLogFilter struct {
	UserID       *string
	Action       models.AuditAction
	ResourceType models.ResourceType
	ResourceID   *string
	StartDate    *time.Time
	EndDate      *time.Time
}

// AuditLogRepository defines the interface for audit log data access.
type AuditLogRepository interface {
	Create(ctx context.Context, log *models.AuditLog) error
	GetByID(ctx context.Context, id string) (*models.AuditLog, error)
	List(ctx context.Context, filter *AuditLogFilter, limit, offset int) ([]*models.AuditLog, int64, error)
	CountByActions(ctx context.Context, actions []models.AuditAction, since *time.Time) (map[models.AuditAction]int64, error)
	GetByUser(ctx context.Context, userID string, limit int) ([]*models.AuditLog, error)
	GetByResource(ctx context.Context, resourceType models.ResourceType, resourceID string) ([]*models.AuditLog, error)
}

// auditLogRepository implements AuditLogRepository using GORM.
type auditLogRepository struct {
	db *gorm.DB
}

// NewAuditLogRepository creates a new AuditLogRepository.
func NewAuditLogRepository(db *gorm.DB) AuditLogRepository {
	return &auditLogRepository{db: db}
}

func (r *auditLogRepository) Create(ctx context.Context, log *models.AuditLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

func (r *auditLogRepository) GetByID(ctx context.Context, id string) (*models.AuditLog, error) {
	var log models.AuditLog
	err := r.db.WithContext(ctx).
		Preload("User").
		First(&log, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &log, nil
}

func (r *auditLogRepository) List(ctx context.Context, filter *AuditLogFilter, limit, offset int) ([]*models.AuditLog, int64, error) {
	var logs []*models.AuditLog
	var total int64

	query := r.db.WithContext(ctx).Model(&models.AuditLog{})

	if filter != nil {
		if filter.UserID != nil {
			query = query.Where("user_id = ?", *filter.UserID)
		}
		if filter.Action != "" {
			query = query.Where("action = ?", filter.Action)
		}
		if filter.ResourceType != "" {
			query = query.Where("resource_type = ?", filter.ResourceType)
		}
		if filter.ResourceID != nil {
			query = query.Where("resource_id = ?", *filter.ResourceID)
		}
		if filter.StartDate != nil {
			query = query.Where("created_at >= ?", *filter.StartDate)
		}
		if filter.EndDate != nil {
			query = query.Where("created_at <= ?", *filter.EndDate)
		}
	}

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	err := query.
		Preload("User").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&logs).Error

	return logs, total, err
}

func (r *auditLogRepository) CountByActions(ctx context.Context, actions []models.AuditAction, since *time.Time) (map[models.AuditAction]int64, error) {
	type actionCount struct {
		Action models.AuditAction
		Count  int64
	}

	query := r.db.WithContext(ctx).
		Model(&models.AuditLog{}).
		Select("action, COUNT(*) as count").
		Where("action IN ?", actions).
		Group("action")

	if since != nil {
		query = query.Where("created_at >= ?", *since)
	}

	var results []actionCount
	if err := query.Find(&results).Error; err != nil {
		return nil, err
	}

	counts := make(map[models.AuditAction]int64, len(results))
	for _, r := range results {
		counts[r.Action] = r.Count
	}
	return counts, nil
}

func (r *auditLogRepository) GetByUser(ctx context.Context, userID string, limit int) ([]*models.AuditLog, error) {
	var logs []*models.AuditLog
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&logs).Error
	return logs, err
}

func (r *auditLogRepository) GetByResource(ctx context.Context, resourceType models.ResourceType, resourceID string) ([]*models.AuditLog, error) {
	var logs []*models.AuditLog
	err := r.db.WithContext(ctx).
		Preload("User").
		Where("resource_type = ? AND resource_id = ?", resourceType, resourceID).
		Order("created_at DESC").
		Find(&logs).Error
	return logs, err
}
