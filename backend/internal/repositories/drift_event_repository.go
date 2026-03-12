package repositories

import (
	"context"
	"time"

	"github.com/yourorg/gatekeeper/internal/models"

	"gorm.io/gorm"
)

type DriftEventRepository interface {
	Create(ctx context.Context, event *models.DriftEvent) error
	GetByID(ctx context.Context, id string) (*models.DriftEvent, error)
	Update(ctx context.Context, event *models.DriftEvent) error
	List(ctx context.Context, filter *models.DriftEventFilter, limit, offset int) ([]*models.DriftEvent, int64, error)
	CountByStatus(ctx context.Context) (map[string]int64, error)
	CountWithFilter(ctx context.Context, filter *models.DriftEventFilter) (int64, error)
	HasOpenEvent(ctx context.Context, externalUser, externalResource string) (bool, error)
	GetLastScanTime(ctx context.Context) (*time.Time, error)
}

type driftEventRepository struct {
	db *gorm.DB
}

func NewDriftEventRepository(db *gorm.DB) DriftEventRepository {
	return &driftEventRepository{db: db}
}

func (r *driftEventRepository) Create(ctx context.Context, event *models.DriftEvent) error {
	return r.db.WithContext(ctx).Create(event).Error
}

func (r *driftEventRepository) GetByID(ctx context.Context, id string) (*models.DriftEvent, error) {
	var event models.DriftEvent
	err := r.db.WithContext(ctx).
		Preload("Role").
		Preload("Application").
		First(&event, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &event, nil
}

func (r *driftEventRepository) Update(ctx context.Context, event *models.DriftEvent) error {
	return r.db.WithContext(ctx).Save(event).Error
}

func (r *driftEventRepository) List(ctx context.Context, filter *models.DriftEventFilter, limit, offset int) ([]*models.DriftEvent, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.DriftEvent{})

	if filter != nil {
		if filter.Status != "" {
			query = query.Where("remediation_status = ?", filter.Status)
		}
		if filter.Provider != "" {
			query = query.Where("provider = ?", filter.Provider)
		}
		if filter.DriftType != "" {
			query = query.Where("drift_type = ?", filter.DriftType)
		}
		if filter.StartDate != nil {
			query = query.Where("detected_at >= ?", *filter.StartDate)
		}
		if filter.EndDate != nil {
			query = query.Where("detected_at <= ?", *filter.EndDate)
		}
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var events []*models.DriftEvent
	err := query.
		Preload("Role").
		Preload("Application").
		Order("detected_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&events).Error
	return events, total, err
}

func (r *driftEventRepository) CountByStatus(ctx context.Context) (map[string]int64, error) {
	type result struct {
		Status string
		Count  int64
	}
	var results []result
	err := r.db.WithContext(ctx).
		Model(&models.DriftEvent{}).
		Select("remediation_status as status, count(*) as count").
		Group("remediation_status").
		Find(&results).Error
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64)
	for _, r := range results {
		counts[r.Status] = r.Count
	}
	return counts, nil
}

func (r *driftEventRepository) CountWithFilter(ctx context.Context, filter *models.DriftEventFilter) (int64, error) {
	query := r.db.WithContext(ctx).Model(&models.DriftEvent{})
	if filter != nil {
		if filter.Status != "" {
			query = query.Where("remediation_status = ?", filter.Status)
		}
		if filter.Provider != "" {
			query = query.Where("provider = ?", filter.Provider)
		}
		if filter.DriftType != "" {
			query = query.Where("drift_type = ?", filter.DriftType)
		}
		if filter.StartDate != nil {
			query = query.Where("detected_at >= ?", *filter.StartDate)
		}
		if filter.EndDate != nil {
			query = query.Where("detected_at <= ?", *filter.EndDate)
		}
	}
	var count int64
	err := query.Count(&count).Error
	return count, err
}

func (r *driftEventRepository) HasOpenEvent(ctx context.Context, externalUser, externalResource string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.DriftEvent{}).
		Where("external_user = ? AND external_resource = ? AND remediation_status = ?",
			externalUser, externalResource, models.DriftStatusPending).
		Count(&count).Error
	return count > 0, err
}

func (r *driftEventRepository) GetLastScanTime(ctx context.Context) (*time.Time, error) {
	// Query audit logs for the most recent drift scan run, which is logged
	// even when zero drift is detected (unlike drift_events which only exist
	// when drift is found).
	var auditLog models.AuditLog
	err := r.db.WithContext(ctx).
		Where("action = ?", string(models.AuditActionDriftScanRun)).
		Order("created_at DESC").
		First(&auditLog).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &auditLog.CreatedAt, nil
}
