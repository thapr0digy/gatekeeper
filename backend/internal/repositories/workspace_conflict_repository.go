package repositories

import (
	"context"
	"time"

	"github.com/yourorg/gatekeeper/internal/models"
	"gorm.io/gorm"
)

// WorkspaceConflictFilter contains filters for listing workspace conflicts.
type WorkspaceConflictFilter struct {
	SyncStatusID     string
	ResourceType     models.WorkspaceDeltaResourceType
	ResourceID       string
	ConflictType     models.WorkspaceConflictType
	Severity         models.WorkspaceConflictSeverity
	ResolutionStatus models.WorkspaceConflictResolutionStatus
	AutoResolution   *bool
	DetectedAfter    *time.Time
	DetectedBefore   *time.Time
	EscalationLevel  *int
	ResolvedBy       string
}

// WorkspaceConflictRuleFilter contains filters for listing conflict resolution rules.
type WorkspaceConflictRuleFilter struct {
	ResourceType models.WorkspaceDeltaResourceType
	ConflictType models.WorkspaceConflictType
	Strategy     models.WorkspaceConflictResolutionStrategy
	IsActive     *bool
	MaxSeverity  models.WorkspaceConflictSeverity
	CreatedBy    string
}

// WorkspaceConflictNotificationFilter contains filters for listing conflict notifications.
type WorkspaceConflictNotificationFilter struct {
	ConflictID       string
	RecipientID      string
	NotificationType models.WorkspaceConflictNotificationType
	Status           models.WorkspaceConflictNotificationStatus
	SentAfter        *time.Time
	Unread           *bool
}

// WorkspaceConflictRepository defines the interface for workspace conflict data access.
type WorkspaceConflictRepository interface {
	Create(ctx context.Context, conflict *models.WorkspaceConflict) error
	GetByID(ctx context.Context, id string) (*models.WorkspaceConflict, error)
	Update(ctx context.Context, conflict *models.WorkspaceConflict) error
	List(ctx context.Context, filter *WorkspaceConflictFilter, page, perPage int) ([]*models.WorkspaceConflict, int64, error)
	Delete(ctx context.Context, id string) error
	BulkCreate(ctx context.Context, conflicts []*models.WorkspaceConflict) error

	// Conflict detection and resolution methods
	GetByResourceID(ctx context.Context, resourceType models.WorkspaceDeltaResourceType, resourceID string) ([]*models.WorkspaceConflict, error)
	GetPendingConflicts(ctx context.Context) ([]*models.WorkspaceConflict, error)
	GetConflictsForAutoResolution(ctx context.Context) ([]*models.WorkspaceConflict, error)
	GetConflictsForRetry(ctx context.Context) ([]*models.WorkspaceConflict, error)
	GetEscalatedConflicts(ctx context.Context) ([]*models.WorkspaceConflict, error)
	GetCriticalConflicts(ctx context.Context) ([]*models.WorkspaceConflict, error)
	GetConflictsSummary(ctx context.Context, syncStatusID string) (map[models.WorkspaceConflictSeverity]int, error)
	MarkConflictsForRetry(ctx context.Context, conflictIDs []string) error
	BulkUpdateResolutionStatus(ctx context.Context, conflictIDs []string, status models.WorkspaceConflictResolutionStatus) error

	// Conflict analytics
	GetConflictTrends(ctx context.Context, resourceType models.WorkspaceDeltaResourceType, since time.Time) ([]*ConflictTrend, error)
	GetResolutionMetrics(ctx context.Context, since time.Time) (*ConflictResolutionMetrics, error)
}

// WorkspaceConflictRuleRepository defines the interface for conflict resolution rule data access.
type WorkspaceConflictRuleRepository interface {
	Create(ctx context.Context, rule *models.WorkspaceConflictRule) error
	GetByID(ctx context.Context, id string) (*models.WorkspaceConflictRule, error)
	Update(ctx context.Context, rule *models.WorkspaceConflictRule) error
	List(ctx context.Context, filter *WorkspaceConflictRuleFilter, page, perPage int) ([]*models.WorkspaceConflictRule, int64, error)
	Delete(ctx context.Context, id string) error

	// Rule application methods
	GetApplicableRules(ctx context.Context, conflict *models.WorkspaceConflict) ([]*models.WorkspaceConflictRule, error)
	GetActiveRules(ctx context.Context) ([]*models.WorkspaceConflictRule, error)
	UpdateRuleStatistics(ctx context.Context, ruleID string, success bool) error
}

// WorkspaceConflictNotificationRepository defines the interface for conflict notification data access.
type WorkspaceConflictNotificationRepository interface {
	Create(ctx context.Context, notification *models.WorkspaceConflictNotification) error
	GetByID(ctx context.Context, id string) (*models.WorkspaceConflictNotification, error)
	Update(ctx context.Context, notification *models.WorkspaceConflictNotification) error
	List(ctx context.Context, filter *WorkspaceConflictNotificationFilter, page, perPage int) ([]*models.WorkspaceConflictNotification, int64, error)
	Delete(ctx context.Context, id string) error
	BulkCreate(ctx context.Context, notifications []*models.WorkspaceConflictNotification) error

	// Notification delivery methods
	GetPendingNotifications(ctx context.Context) ([]*models.WorkspaceConflictNotification, error)
	GetFailedNotificationsForRetry(ctx context.Context) ([]*models.WorkspaceConflictNotification, error)
	MarkNotificationsAsDelivered(ctx context.Context, notificationIDs []string) error
	GetUnreadNotifications(ctx context.Context, recipientID string) ([]*models.WorkspaceConflictNotification, error)
}

// ConflictTrend represents conflict trend data for analytics.
type ConflictTrend struct {
	Date         time.Time                        `json:"date"`
	ConflictType models.WorkspaceConflictType     `json:"conflict_type"`
	Count        int                              `json:"count"`
	Severity     models.WorkspaceConflictSeverity `json:"severity"`
}

// ConflictResolutionMetrics represents resolution performance metrics.
type ConflictResolutionMetrics struct {
	TotalConflicts     int64                                              `json:"total_conflicts"`
	ResolvedConflicts  int64                                              `json:"resolved_conflicts"`
	PendingConflicts   int64                                              `json:"pending_conflicts"`
	EscalatedConflicts int64                                              `json:"escalated_conflicts"`
	AutoResolutionRate float64                                            `json:"auto_resolution_rate"`
	ResolutionTimes    map[models.WorkspaceConflictSeverity]time.Duration `json:"resolution_times"`
	FailureRate        float64                                            `json:"failure_rate"`
}

// workspaceConflictRepository implements WorkspaceConflictRepository using GORM.
type workspaceConflictRepository struct {
	db *gorm.DB
}

// NewWorkspaceConflictRepository creates a new WorkspaceConflictRepository.
func NewWorkspaceConflictRepository(db *gorm.DB) WorkspaceConflictRepository {
	return &workspaceConflictRepository{db: db}
}

func (r *workspaceConflictRepository) Create(ctx context.Context, conflict *models.WorkspaceConflict) error {
	return r.db.WithContext(ctx).Create(conflict).Error
}

func (r *workspaceConflictRepository) GetByID(ctx context.Context, id string) (*models.WorkspaceConflict, error) {
	var conflict models.WorkspaceConflict
	err := r.db.WithContext(ctx).
		Preload("SyncStatus").
		Preload("ResolverUser").
		Preload("EscalatorUser").
		First(&conflict, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &conflict, nil
}

func (r *workspaceConflictRepository) Update(ctx context.Context, conflict *models.WorkspaceConflict) error {
	return r.db.WithContext(ctx).Save(conflict).Error
}

func (r *workspaceConflictRepository) List(ctx context.Context, filter *WorkspaceConflictFilter, page, perPage int) ([]*models.WorkspaceConflict, int64, error) {
	var conflicts []*models.WorkspaceConflict
	var total int64
	query := r.db.WithContext(ctx).Model(&models.WorkspaceConflict{})

	if filter != nil {
		r.applyConflictFilter(query, filter)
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

	err := query.
		Preload("SyncStatus").
		Preload("ResolverUser").
		Preload("EscalatorUser").
		Order("detected_at DESC").
		Find(&conflicts).Error
	return conflicts, total, err
}

func (r *workspaceConflictRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.WorkspaceConflict{}, "id = ?", id).Error
}

func (r *workspaceConflictRepository) BulkCreate(ctx context.Context, conflicts []*models.WorkspaceConflict) error {
	if len(conflicts) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(conflicts, 100).Error
}

func (r *workspaceConflictRepository) GetByResourceID(ctx context.Context, resourceType models.WorkspaceDeltaResourceType, resourceID string) ([]*models.WorkspaceConflict, error) {
	var conflicts []*models.WorkspaceConflict
	err := r.db.WithContext(ctx).
		Where("resource_type = ? AND resource_id = ?", resourceType, resourceID).
		Order("detected_at DESC").
		Find(&conflicts).Error
	return conflicts, err
}

func (r *workspaceConflictRepository) GetPendingConflicts(ctx context.Context) ([]*models.WorkspaceConflict, error) {
	var conflicts []*models.WorkspaceConflict
	err := r.db.WithContext(ctx).
		Where("resolution_status = ?", models.ConflictResolutionStatusPending).
		Order("severity DESC, detected_at ASC").
		Find(&conflicts).Error
	return conflicts, err
}

func (r *workspaceConflictRepository) GetConflictsForAutoResolution(ctx context.Context) ([]*models.WorkspaceConflict, error) {
	var conflicts []*models.WorkspaceConflict
	err := r.db.WithContext(ctx).
		Where("resolution_status = ? AND severity = ? AND error_count < 3",
			models.ConflictResolutionStatusPending, models.ConflictSeverityLow).
		Where("escalation_level = 0").
		Order("detected_at ASC").
		Find(&conflicts).Error
	return conflicts, err
}

func (r *workspaceConflictRepository) GetConflictsForRetry(ctx context.Context) ([]*models.WorkspaceConflict, error) {
	var conflicts []*models.WorkspaceConflict
	now := time.Now()
	err := r.db.WithContext(ctx).
		Where("resolution_status IN ? AND next_retry_at < ? AND retry_count < 5",
			[]models.WorkspaceConflictResolutionStatus{
				models.ConflictResolutionStatusFailed,
				models.ConflictResolutionStatusPending,
			}, now).
		Order("next_retry_at ASC").
		Find(&conflicts).Error
	return conflicts, err
}

func (r *workspaceConflictRepository) GetEscalatedConflicts(ctx context.Context) ([]*models.WorkspaceConflict, error) {
	var conflicts []*models.WorkspaceConflict
	err := r.db.WithContext(ctx).
		Where("resolution_status = ?", models.ConflictResolutionStatusEscalated).
		Order("escalation_level DESC, escalated_at DESC").
		Find(&conflicts).Error
	return conflicts, err
}

func (r *workspaceConflictRepository) GetCriticalConflicts(ctx context.Context) ([]*models.WorkspaceConflict, error) {
	var conflicts []*models.WorkspaceConflict
	err := r.db.WithContext(ctx).
		Where("severity = ? AND resolution_status != ?",
			models.ConflictSeverityCritical, models.ConflictResolutionStatusResolved).
		Order("detected_at DESC").
		Find(&conflicts).Error
	return conflicts, err
}

func (r *workspaceConflictRepository) GetConflictsSummary(ctx context.Context, syncStatusID string) (map[models.WorkspaceConflictSeverity]int, error) {
	var results []struct {
		Severity models.WorkspaceConflictSeverity
		Count    int
	}

	err := r.db.WithContext(ctx).
		Model(&models.WorkspaceConflict{}).
		Where("sync_status_id = ?", syncStatusID).
		Select("severity, COUNT(*) as count").
		Group("severity").
		Find(&results).Error

	if err != nil {
		return nil, err
	}

	summary := make(map[models.WorkspaceConflictSeverity]int)
	for _, result := range results {
		summary[result.Severity] = result.Count
	}

	return summary, nil
}

func (r *workspaceConflictRepository) MarkConflictsForRetry(ctx context.Context, conflictIDs []string) error {
	if len(conflictIDs) == 0 {
		return nil
	}
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&models.WorkspaceConflict{}).
		Where("id IN ?", conflictIDs).
		Updates(map[string]any{
			"resolution_status": models.ConflictResolutionStatusPending,
			"next_retry_at":     now,
			"last_error":        "",
		}).Error
}

func (r *workspaceConflictRepository) BulkUpdateResolutionStatus(ctx context.Context, conflictIDs []string, status models.WorkspaceConflictResolutionStatus) error {
	if len(conflictIDs) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).
		Model(&models.WorkspaceConflict{}).
		Where("id IN ?", conflictIDs).
		Update("resolution_status", status).Error
}

func (r *workspaceConflictRepository) GetConflictTrends(ctx context.Context, resourceType models.WorkspaceDeltaResourceType, since time.Time) ([]*ConflictTrend, error) {
	var trends []*ConflictTrend
	query := r.db.WithContext(ctx).
		Model(&models.WorkspaceConflict{}).
		Select("DATE(detected_at) as date, conflict_type, severity, COUNT(*) as count").
		Where("detected_at > ?", since).
		Group("DATE(detected_at), conflict_type, severity").
		Order("date ASC")

	if resourceType != "" {
		query = query.Where("resource_type = ?", resourceType)
	}

	err := query.Find(&trends).Error
	return trends, err
}

func (r *workspaceConflictRepository) GetResolutionMetrics(ctx context.Context, since time.Time) (*ConflictResolutionMetrics, error) {
	metrics := &ConflictResolutionMetrics{
		ResolutionTimes: make(map[models.WorkspaceConflictSeverity]time.Duration),
	}

	// Get total conflicts
	err := r.db.WithContext(ctx).
		Model(&models.WorkspaceConflict{}).
		Where("detected_at > ?", since).
		Count(&metrics.TotalConflicts).Error
	if err != nil {
		return nil, err
	}

	// Get resolved conflicts count
	var resolved int64
	err = r.db.WithContext(ctx).
		Model(&models.WorkspaceConflict{}).
		Where("detected_at > ? AND resolution_status = ?", since, models.ConflictResolutionStatusResolved).
		Count(&resolved).Error
	if err != nil {
		return nil, err
	}
	metrics.ResolvedConflicts = resolved

	// Get pending conflicts count
	var pending int64
	err = r.db.WithContext(ctx).
		Model(&models.WorkspaceConflict{}).
		Where("detected_at > ? AND resolution_status = ?", since, models.ConflictResolutionStatusPending).
		Count(&pending).Error
	if err != nil {
		return nil, err
	}
	metrics.PendingConflicts = pending

	// Get escalated conflicts count
	var escalated int64
	err = r.db.WithContext(ctx).
		Model(&models.WorkspaceConflict{}).
		Where("detected_at > ? AND resolution_status = ?", since, models.ConflictResolutionStatusEscalated).
		Count(&escalated).Error
	if err != nil {
		return nil, err
	}
	metrics.EscalatedConflicts = escalated

	// Calculate auto-resolution rate
	var autoResolved int64
	err = r.db.WithContext(ctx).
		Model(&models.WorkspaceConflict{}).
		Where("detected_at > ? AND resolution_status = ? AND auto_resolution = ?",
			since, models.ConflictResolutionStatusResolved, true).
		Count(&autoResolved).Error
	if err != nil {
		return nil, err
	}

	if metrics.TotalConflicts > 0 {
		metrics.AutoResolutionRate = float64(autoResolved) / float64(metrics.TotalConflicts) * 100.0
	}

	// Calculate failure rate
	var failed int64
	err = r.db.WithContext(ctx).
		Model(&models.WorkspaceConflict{}).
		Where("detected_at > ? AND resolution_status = ?", since, models.ConflictResolutionStatusFailed).
		Count(&failed).Error
	if err != nil {
		return nil, err
	}

	if metrics.TotalConflicts > 0 {
		metrics.FailureRate = float64(failed) / float64(metrics.TotalConflicts) * 100.0
	}

	return metrics, nil
}

func (r *workspaceConflictRepository) applyConflictFilter(query *gorm.DB, filter *WorkspaceConflictFilter) {
	if filter.SyncStatusID != "" {
		query.Where("sync_status_id = ?", filter.SyncStatusID)
	}
	if filter.ResourceType != "" {
		query.Where("resource_type = ?", filter.ResourceType)
	}
	if filter.ResourceID != "" {
		query.Where("resource_id = ?", filter.ResourceID)
	}
	if filter.ConflictType != "" {
		query.Where("conflict_type = ?", filter.ConflictType)
	}
	if filter.Severity != "" {
		query.Where("severity = ?", filter.Severity)
	}
	if filter.ResolutionStatus != "" {
		query.Where("resolution_status = ?", filter.ResolutionStatus)
	}
	if filter.AutoResolution != nil {
		query.Where("auto_resolution = ?", *filter.AutoResolution)
	}
	if filter.DetectedAfter != nil {
		query.Where("detected_at > ?", *filter.DetectedAfter)
	}
	if filter.DetectedBefore != nil {
		query.Where("detected_at < ?", *filter.DetectedBefore)
	}
	if filter.EscalationLevel != nil {
		query.Where("escalation_level = ?", *filter.EscalationLevel)
	}
	if filter.ResolvedBy != "" {
		query.Where("resolved_by = ?", filter.ResolvedBy)
	}
}

// workspaceConflictRuleRepository implements WorkspaceConflictRuleRepository using GORM.
type workspaceConflictRuleRepository struct {
	db *gorm.DB
}

// NewWorkspaceConflictRuleRepository creates a new WorkspaceConflictRuleRepository.
func NewWorkspaceConflictRuleRepository(db *gorm.DB) WorkspaceConflictRuleRepository {
	return &workspaceConflictRuleRepository{db: db}
}

func (r *workspaceConflictRuleRepository) Create(ctx context.Context, rule *models.WorkspaceConflictRule) error {
	return r.db.WithContext(ctx).Create(rule).Error
}

func (r *workspaceConflictRuleRepository) GetByID(ctx context.Context, id string) (*models.WorkspaceConflictRule, error) {
	var rule models.WorkspaceConflictRule
	err := r.db.WithContext(ctx).
		Preload("Creator").
		First(&rule, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &rule, nil
}

func (r *workspaceConflictRuleRepository) Update(ctx context.Context, rule *models.WorkspaceConflictRule) error {
	return r.db.WithContext(ctx).Save(rule).Error
}

func (r *workspaceConflictRuleRepository) List(ctx context.Context, filter *WorkspaceConflictRuleFilter, page, perPage int) ([]*models.WorkspaceConflictRule, int64, error) {
	var rules []*models.WorkspaceConflictRule
	var total int64
	query := r.db.WithContext(ctx).Model(&models.WorkspaceConflictRule{})

	if filter != nil {
		r.applyRuleFilter(query, filter)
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

	err := query.
		Preload("Creator").
		Order("priority DESC, created_at DESC").
		Find(&rules).Error
	return rules, total, err
}

func (r *workspaceConflictRuleRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.WorkspaceConflictRule{}, "id = ?", id).Error
}

func (r *workspaceConflictRuleRepository) GetApplicableRules(ctx context.Context, conflict *models.WorkspaceConflict) ([]*models.WorkspaceConflictRule, error) {
	var rules []*models.WorkspaceConflictRule
	query := r.db.WithContext(ctx).
		Where("is_active = ? AND conflict_type = ?", true, conflict.ConflictType).
		Order("priority DESC")

	// Filter by resource type if rule specifies it
	if conflict.ResourceType != "" {
		query = query.Where("resource_type = '' OR resource_type = ?", conflict.ResourceType)
	}

	// Filter by severity constraint
	query = query.Where("max_severity = '' OR max_severity = ? OR ? = ANY(ARRAY['low', 'medium', 'high', 'critical'])",
		conflict.Severity, conflict.Severity)

	err := query.Find(&rules).Error
	return rules, err
}

func (r *workspaceConflictRuleRepository) GetActiveRules(ctx context.Context) ([]*models.WorkspaceConflictRule, error) {
	var rules []*models.WorkspaceConflictRule
	err := r.db.WithContext(ctx).
		Where("is_active = ?", true).
		Order("priority DESC").
		Find(&rules).Error
	return rules, err
}

func (r *workspaceConflictRuleRepository) UpdateRuleStatistics(ctx context.Context, ruleID string, success bool) error {
	updates := map[string]any{
		"last_applied_at": time.Now(),
	}

	if success {
		updates["success_count"] = gorm.Expr("success_count + 1")
	} else {
		updates["failure_count"] = gorm.Expr("failure_count + 1")
	}

	return r.db.WithContext(ctx).
		Model(&models.WorkspaceConflictRule{}).
		Where("id = ?", ruleID).
		Updates(updates).Error
}

func (r *workspaceConflictRuleRepository) applyRuleFilter(query *gorm.DB, filter *WorkspaceConflictRuleFilter) {
	if filter.ResourceType != "" {
		query.Where("resource_type = ?", filter.ResourceType)
	}
	if filter.ConflictType != "" {
		query.Where("conflict_type = ?", filter.ConflictType)
	}
	if filter.Strategy != "" {
		query.Where("strategy = ?", filter.Strategy)
	}
	if filter.IsActive != nil {
		query.Where("is_active = ?", *filter.IsActive)
	}
	if filter.MaxSeverity != "" {
		query.Where("max_severity = ?", filter.MaxSeverity)
	}
	if filter.CreatedBy != "" {
		query.Where("created_by = ?", filter.CreatedBy)
	}
}

// workspaceConflictNotificationRepository implements WorkspaceConflictNotificationRepository using GORM.
type workspaceConflictNotificationRepository struct {
	db *gorm.DB
}

// NewWorkspaceConflictNotificationRepository creates a new WorkspaceConflictNotificationRepository.
func NewWorkspaceConflictNotificationRepository(db *gorm.DB) WorkspaceConflictNotificationRepository {
	return &workspaceConflictNotificationRepository{db: db}
}

func (r *workspaceConflictNotificationRepository) Create(ctx context.Context, notification *models.WorkspaceConflictNotification) error {
	return r.db.WithContext(ctx).Create(notification).Error
}

func (r *workspaceConflictNotificationRepository) GetByID(ctx context.Context, id string) (*models.WorkspaceConflictNotification, error) {
	var notification models.WorkspaceConflictNotification
	err := r.db.WithContext(ctx).
		Preload("Conflict").
		Preload("Recipient").
		First(&notification, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &notification, nil
}

func (r *workspaceConflictNotificationRepository) Update(ctx context.Context, notification *models.WorkspaceConflictNotification) error {
	return r.db.WithContext(ctx).Save(notification).Error
}

func (r *workspaceConflictNotificationRepository) List(ctx context.Context, filter *WorkspaceConflictNotificationFilter, page, perPage int) ([]*models.WorkspaceConflictNotification, int64, error) {
	var notifications []*models.WorkspaceConflictNotification
	var total int64
	query := r.db.WithContext(ctx).Model(&models.WorkspaceConflictNotification{})

	if filter != nil {
		r.applyNotificationFilter(query, filter)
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

	err := query.
		Preload("Conflict").
		Preload("Recipient").
		Order("created_at DESC").
		Find(&notifications).Error
	return notifications, total, err
}

func (r *workspaceConflictNotificationRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.WorkspaceConflictNotification{}, "id = ?", id).Error
}

func (r *workspaceConflictNotificationRepository) BulkCreate(ctx context.Context, notifications []*models.WorkspaceConflictNotification) error {
	if len(notifications) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(notifications, 100).Error
}

func (r *workspaceConflictNotificationRepository) GetPendingNotifications(ctx context.Context) ([]*models.WorkspaceConflictNotification, error) {
	var notifications []*models.WorkspaceConflictNotification
	err := r.db.WithContext(ctx).
		Where("status = ?", models.NotificationStatusPending).
		Order("created_at ASC").
		Find(&notifications).Error
	return notifications, err
}

func (r *workspaceConflictNotificationRepository) GetFailedNotificationsForRetry(ctx context.Context) ([]*models.WorkspaceConflictNotification, error) {
	var notifications []*models.WorkspaceConflictNotification
	err := r.db.WithContext(ctx).
		Where("status = ? AND delivery_attempts < 3", models.NotificationStatusFailed).
		Order("created_at ASC").
		Find(&notifications).Error
	return notifications, err
}

func (r *workspaceConflictNotificationRepository) MarkNotificationsAsDelivered(ctx context.Context, notificationIDs []string) error {
	if len(notificationIDs) == 0 {
		return nil
	}
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&models.WorkspaceConflictNotification{}).
		Where("id IN ?", notificationIDs).
		Updates(map[string]any{
			"status":            models.NotificationStatusSent,
			"sent_at":           now,
			"delivery_attempts": gorm.Expr("delivery_attempts + 1"),
		}).Error
}

func (r *workspaceConflictNotificationRepository) GetUnreadNotifications(ctx context.Context, recipientID string) ([]*models.WorkspaceConflictNotification, error) {
	var notifications []*models.WorkspaceConflictNotification
	err := r.db.WithContext(ctx).
		Where("recipient_id = ? AND status IN ?", recipientID,
			[]models.WorkspaceConflictNotificationStatus{
				models.NotificationStatusSent,
				models.NotificationStatusPending,
			}).
		Order("created_at DESC").
		Find(&notifications).Error
	return notifications, err
}

func (r *workspaceConflictNotificationRepository) applyNotificationFilter(query *gorm.DB, filter *WorkspaceConflictNotificationFilter) {
	if filter.ConflictID != "" {
		query.Where("conflict_id = ?", filter.ConflictID)
	}
	if filter.RecipientID != "" {
		query.Where("recipient_id = ?", filter.RecipientID)
	}
	if filter.NotificationType != "" {
		query.Where("notification_type = ?", filter.NotificationType)
	}
	if filter.Status != "" {
		query.Where("status = ?", filter.Status)
	}
	if filter.SentAfter != nil {
		query.Where("sent_at > ?", *filter.SentAfter)
	}
	if filter.Unread != nil && *filter.Unread {
		query.Where("status IN ?", []models.WorkspaceConflictNotificationStatus{
			models.NotificationStatusSent,
			models.NotificationStatusPending,
		})
	}
}
