package repositories

import (
	"context"

	"github.com/yourorg/gatekeeper/internal/models"
	"gorm.io/gorm"
)

// Pagination represents pagination parameters
type Pagination struct {
	Offset int
	Limit  int
}

type AutoProvisioningRepository interface {
	// Group Application Mappings
	CreateMapping(ctx context.Context, mapping *models.GroupApplicationMapping) error
	GetMapping(ctx context.Context, id string) (*models.GroupApplicationMapping, error)
	UpdateMapping(ctx context.Context, id string, mapping *models.GroupApplicationMapping) error
	DeleteMapping(ctx context.Context, id string) error
	ListMappings(ctx context.Context, filter *models.MappingFilter, pagination *Pagination) ([]*models.GroupApplicationMapping, int64, error)
	GetMappingsByGroup(ctx context.Context, groupID string) ([]*models.GroupApplicationMapping, error)
	GetMappingsByApplication(ctx context.Context, applicationID string) ([]*models.GroupApplicationMapping, error)
	GetActiveMappings(ctx context.Context) ([]*models.GroupApplicationMapping, error)

	// Provisioning Rules
	CreateRule(ctx context.Context, rule *models.ProvisioningRule) error
	GetRule(ctx context.Context, id string) (*models.ProvisioningRule, error)
	UpdateRule(ctx context.Context, id string, rule *models.ProvisioningRule) error
	DeleteRule(ctx context.Context, id string) error
	ListRules(ctx context.Context, pagination *Pagination) ([]*models.ProvisioningRule, int64, error)
	GetActiveRules(ctx context.Context) ([]*models.ProvisioningRule, error)

	// Provisioning Jobs
	CreateJob(ctx context.Context, job *models.ProvisioningJob) error
	GetJob(ctx context.Context, id string) (*models.ProvisioningJob, error)
	UpdateJob(ctx context.Context, id string, job *models.ProvisioningJob) error
	ListJobs(ctx context.Context, filter *models.ProvisioningJobFilter, pagination *Pagination) ([]*models.ProvisioningJob, int64, error)
	GetRunningJobs(ctx context.Context) ([]*models.ProvisioningJob, error)
	GetJobsByTrigger(ctx context.Context, triggerType, triggerResourceID string) ([]*models.ProvisioningJob, error)

	// Provisioning Events
	CreateEvent(ctx context.Context, event *models.ProvisioningEvent) error
	CreateEvents(ctx context.Context, events []*models.ProvisioningEvent) error
	GetEvent(ctx context.Context, id string) (*models.ProvisioningEvent, error)
	ListEvents(ctx context.Context, filter *models.ProvisioningEventFilter, pagination *Pagination) ([]*models.ProvisioningEvent, int64, error)
	GetEventsByJob(ctx context.Context, jobID string) ([]*models.ProvisioningEvent, error)
	GetEventsByMapping(ctx context.Context, mappingID string) ([]*models.ProvisioningEvent, error)

	// Analytics and Stats
	GetMappingStats(ctx context.Context) (*models.MappingStats, error)
	GetJobStats(ctx context.Context, days int) (*models.JobStats, error)
}

type autoProvisioningRepository struct {
	db *gorm.DB
}

func NewAutoProvisioningRepository(db *gorm.DB) AutoProvisioningRepository {
	return &autoProvisioningRepository{db: db}
}

// Group Application Mappings

func (r *autoProvisioningRepository) CreateMapping(ctx context.Context, mapping *models.GroupApplicationMapping) error {
	return r.db.WithContext(ctx).Create(mapping).Error
}

func (r *autoProvisioningRepository) GetMapping(ctx context.Context, id string) (*models.GroupApplicationMapping, error) {
	var mapping models.GroupApplicationMapping
	err := r.db.WithContext(ctx).
		Preload("WorkspaceGroup").
		Preload("Application").
		Preload("Role").
		Preload("Creator").
		First(&mapping, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &mapping, nil
}

func (r *autoProvisioningRepository) UpdateMapping(ctx context.Context, id string, mapping *models.GroupApplicationMapping) error {
	return r.db.WithContext(ctx).Model(&models.GroupApplicationMapping{}).Where("id = ?", id).Updates(mapping).Error
}

func (r *autoProvisioningRepository) DeleteMapping(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.GroupApplicationMapping{}, "id = ?", id).Error
}

func (r *autoProvisioningRepository) ListMappings(ctx context.Context, filter *models.MappingFilter, pagination *Pagination) ([]*models.GroupApplicationMapping, int64, error) {
	var mappings []*models.GroupApplicationMapping
	var total int64

	query := r.db.WithContext(ctx).Model(&models.GroupApplicationMapping{})

	// Apply filters
	if filter != nil {
		if filter.ApplicationID != nil {
			query = query.Where("application_id = ?", *filter.ApplicationID)
		}
		if filter.WorkspaceGroupID != nil {
			query = query.Where("workspace_group_id = ?", *filter.WorkspaceGroupID)
		}
		if filter.IsActive != nil {
			query = query.Where("is_active = ?", *filter.IsActive)
		}
		if filter.AutoCreateRole != nil {
			query = query.Where("auto_create_role = ?", *filter.AutoCreateRole)
		}
	}

	// Count total
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Apply pagination and preloads
	query = query.
		Preload("WorkspaceGroup").
		Preload("Application").
		Preload("Role").
		Preload("Creator").
		Order("created_at DESC")

	if pagination != nil {
		query = query.Offset(pagination.Offset).Limit(pagination.Limit)
	}

	err = query.Find(&mappings).Error
	return mappings, total, err
}

func (r *autoProvisioningRepository) GetMappingsByGroup(ctx context.Context, groupID string) ([]*models.GroupApplicationMapping, error) {
	var mappings []*models.GroupApplicationMapping
	err := r.db.WithContext(ctx).
		Where("workspace_group_id = ? AND is_active = true", groupID).
		Preload("Application").
		Preload("Role").
		Find(&mappings).Error
	return mappings, err
}

func (r *autoProvisioningRepository) GetMappingsByApplication(ctx context.Context, applicationID string) ([]*models.GroupApplicationMapping, error) {
	var mappings []*models.GroupApplicationMapping
	err := r.db.WithContext(ctx).
		Where("application_id = ? AND is_active = true", applicationID).
		Preload("WorkspaceGroup").
		Preload("Role").
		Find(&mappings).Error
	return mappings, err
}

func (r *autoProvisioningRepository) GetActiveMappings(ctx context.Context) ([]*models.GroupApplicationMapping, error) {
	var mappings []*models.GroupApplicationMapping
	err := r.db.WithContext(ctx).
		Where("is_active = true").
		Preload("WorkspaceGroup").
		Preload("Application").
		Preload("Role").
		Find(&mappings).Error
	return mappings, err
}

// Provisioning Rules

func (r *autoProvisioningRepository) CreateRule(ctx context.Context, rule *models.ProvisioningRule) error {
	return r.db.WithContext(ctx).Create(rule).Error
}

func (r *autoProvisioningRepository) GetRule(ctx context.Context, id string) (*models.ProvisioningRule, error) {
	var rule models.ProvisioningRule
	err := r.db.WithContext(ctx).
		Preload("Creator").
		First(&rule, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &rule, nil
}

func (r *autoProvisioningRepository) UpdateRule(ctx context.Context, id string, rule *models.ProvisioningRule) error {
	return r.db.WithContext(ctx).Model(&models.ProvisioningRule{}).Where("id = ?", id).Updates(rule).Error
}

func (r *autoProvisioningRepository) DeleteRule(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.ProvisioningRule{}, "id = ?", id).Error
}

func (r *autoProvisioningRepository) ListRules(ctx context.Context, pagination *Pagination) ([]*models.ProvisioningRule, int64, error) {
	var rules []*models.ProvisioningRule
	var total int64

	query := r.db.WithContext(ctx).Model(&models.ProvisioningRule{})

	// Count total
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Apply pagination and preloads
	query = query.
		Preload("Creator").
		Order("priority ASC, created_at DESC")

	if pagination != nil {
		query = query.Offset(pagination.Offset).Limit(pagination.Limit)
	}

	err = query.Find(&rules).Error
	return rules, total, err
}

func (r *autoProvisioningRepository) GetActiveRules(ctx context.Context) ([]*models.ProvisioningRule, error) {
	var rules []*models.ProvisioningRule
	err := r.db.WithContext(ctx).
		Where("is_active = true").
		Order("priority ASC").
		Find(&rules).Error
	return rules, err
}

// Provisioning Jobs

func (r *autoProvisioningRepository) CreateJob(ctx context.Context, job *models.ProvisioningJob) error {
	return r.db.WithContext(ctx).Create(job).Error
}

func (r *autoProvisioningRepository) GetJob(ctx context.Context, id string) (*models.ProvisioningJob, error) {
	var job models.ProvisioningJob
	err := r.db.WithContext(ctx).
		Preload("Executor").
		First(&job, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *autoProvisioningRepository) UpdateJob(ctx context.Context, id string, job *models.ProvisioningJob) error {
	return r.db.WithContext(ctx).Model(&models.ProvisioningJob{}).Where("id = ?", id).Updates(job).Error
}

func (r *autoProvisioningRepository) ListJobs(ctx context.Context, filter *models.ProvisioningJobFilter, pagination *Pagination) ([]*models.ProvisioningJob, int64, error) {
	var jobs []*models.ProvisioningJob
	var total int64

	query := r.db.WithContext(ctx).Model(&models.ProvisioningJob{})

	// Apply filters
	if filter != nil {
		if filter.JobType != nil {
			query = query.Where("job_type = ?", *filter.JobType)
		}
		if filter.Status != nil {
			query = query.Where("status = ?", *filter.Status)
		}
		if filter.TriggerType != nil {
			query = query.Where("trigger_type = ?", *filter.TriggerType)
		}
		if filter.ExecutedBy != nil {
			query = query.Where("executed_by = ?", *filter.ExecutedBy)
		}
	}

	// Count total
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Apply pagination and preloads
	query = query.
		Preload("Executor").
		Order("started_at DESC")

	if pagination != nil {
		query = query.Offset(pagination.Offset).Limit(pagination.Limit)
	}

	err = query.Find(&jobs).Error
	return jobs, total, err
}

func (r *autoProvisioningRepository) GetRunningJobs(ctx context.Context) ([]*models.ProvisioningJob, error) {
	var jobs []*models.ProvisioningJob
	err := r.db.WithContext(ctx).
		Where("status IN ?", []string{"pending", "running"}).
		Find(&jobs).Error
	return jobs, err
}

func (r *autoProvisioningRepository) GetJobsByTrigger(ctx context.Context, triggerType, triggerResourceID string) ([]*models.ProvisioningJob, error) {
	var jobs []*models.ProvisioningJob
	query := r.db.WithContext(ctx).Where("trigger_type = ?", triggerType)

	if triggerResourceID != "" {
		query = query.Where("trigger_resource_id = ?", triggerResourceID)
	}

	err := query.Order("started_at DESC").Find(&jobs).Error
	return jobs, err
}

// Provisioning Events

func (r *autoProvisioningRepository) CreateEvent(ctx context.Context, event *models.ProvisioningEvent) error {
	return r.db.WithContext(ctx).Create(event).Error
}

func (r *autoProvisioningRepository) CreateEvents(ctx context.Context, events []*models.ProvisioningEvent) error {
	if len(events) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&events).Error
}

func (r *autoProvisioningRepository) GetEvent(ctx context.Context, id string) (*models.ProvisioningEvent, error) {
	var event models.ProvisioningEvent
	err := r.db.WithContext(ctx).
		Preload("Job").
		Preload("Mapping").
		Preload("User").
		Preload("Role").
		Preload("Application").
		Preload("WorkspaceGroup").
		First(&event, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &event, nil
}

func (r *autoProvisioningRepository) ListEvents(ctx context.Context, filter *models.ProvisioningEventFilter, pagination *Pagination) ([]*models.ProvisioningEvent, int64, error) {
	var events []*models.ProvisioningEvent
	var total int64

	query := r.db.WithContext(ctx).Model(&models.ProvisioningEvent{})

	// Apply filters
	if filter != nil {
		if filter.JobID != nil {
			query = query.Where("job_id = ?", *filter.JobID)
		}
		if filter.MappingID != nil {
			query = query.Where("mapping_id = ?", *filter.MappingID)
		}
		if filter.EventType != nil {
			query = query.Where("event_type = ?", *filter.EventType)
		}
		if filter.ApplicationID != nil {
			query = query.Where("application_id = ?", *filter.ApplicationID)
		}
		if filter.WorkspaceGroupID != nil {
			query = query.Where("workspace_group_id = ?", *filter.WorkspaceGroupID)
		}
		if filter.UserID != nil {
			query = query.Where("user_id = ?", *filter.UserID)
		}
		if filter.Success != nil {
			query = query.Where("success = ?", *filter.Success)
		}
	}

	// Count total
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Apply pagination and preloads
	query = query.
		Preload("Job").
		Preload("Mapping").
		Preload("User").
		Preload("Role").
		Preload("Application").
		Preload("WorkspaceGroup").
		Order("created_at DESC")

	if pagination != nil {
		query = query.Offset(pagination.Offset).Limit(pagination.Limit)
	}

	err = query.Find(&events).Error
	return events, total, err
}

func (r *autoProvisioningRepository) GetEventsByJob(ctx context.Context, jobID string) ([]*models.ProvisioningEvent, error) {
	var events []*models.ProvisioningEvent
	err := r.db.WithContext(ctx).
		Where("job_id = ?", jobID).
		Preload("User").
		Preload("Role").
		Preload("Application").
		Preload("WorkspaceGroup").
		Order("created_at ASC").
		Find(&events).Error
	return events, err
}

func (r *autoProvisioningRepository) GetEventsByMapping(ctx context.Context, mappingID string) ([]*models.ProvisioningEvent, error) {
	var events []*models.ProvisioningEvent
	err := r.db.WithContext(ctx).
		Where("mapping_id = ?", mappingID).
		Preload("Job").
		Preload("User").
		Preload("Role").
		Order("created_at DESC").
		Find(&events).Error
	return events, err
}

// Analytics and Stats

func (r *autoProvisioningRepository) GetMappingStats(ctx context.Context) (*models.MappingStats, error) {
	var stats models.MappingStats

	// Total mappings
	err := r.db.WithContext(ctx).Model(&models.GroupApplicationMapping{}).Count(&stats.TotalMappings).Error
	if err != nil {
		return nil, err
	}

	// Active mappings
	err = r.db.WithContext(ctx).Model(&models.GroupApplicationMapping{}).Where("is_active = true").Count(&stats.ActiveMappings).Error
	if err != nil {
		return nil, err
	}

	// Auto-create role mappings
	err = r.db.WithContext(ctx).Model(&models.GroupApplicationMapping{}).Where("auto_create_role = true").Count(&stats.AutoCreateMappings).Error
	if err != nil {
		return nil, err
	}

	return &stats, nil
}

func (r *autoProvisioningRepository) GetJobStats(ctx context.Context, days int) (*models.JobStats, error) {
	var stats models.JobStats

	// Base query for time range
	baseQuery := r.db.WithContext(ctx).Model(&models.ProvisioningJob{})
	if days > 0 {
		baseQuery = baseQuery.Where("started_at >= NOW() - INTERVAL ? DAY", days)
	}

	// Total jobs
	err := baseQuery.Count(&stats.TotalJobs).Error
	if err != nil {
		return nil, err
	}

	// Completed jobs
	err = baseQuery.Where("status = 'completed'").Count(&stats.CompletedJobs).Error
	if err != nil {
		return nil, err
	}

	// Failed jobs
	err = baseQuery.Where("status = 'failed'").Count(&stats.FailedJobs).Error
	if err != nil {
		return nil, err
	}

	// Sum provisioned users
	var result struct {
		TotalProvisioned  int64
		TotalRemoved      int64
		TotalRolesCreated int64
	}

	err = baseQuery.Select(
		"COALESCE(SUM(assigned_users), 0) as total_provisioned, " +
			"COALESCE(SUM(removed_users), 0) as total_removed, " +
			"COALESCE(SUM(created_roles), 0) as total_roles_created",
	).Scan(&result).Error
	if err != nil {
		return nil, err
	}

	stats.TotalProvisioned = result.TotalProvisioned
	stats.TotalRemoved = result.TotalRemoved
	stats.TotalRolesCreated = result.TotalRolesCreated

	return &stats, nil
}

// Add the missing stats types to models
