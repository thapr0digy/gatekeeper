package repositories

import (
	"context"
	"time"

	"github.com/yourorg/gatekeeper/internal/models"
	"gorm.io/gorm"
)

// WorkspaceGroupFilter contains filters for listing workspace groups.
type WorkspaceGroupFilter struct {
	Email     string
	IsActive  *bool
	GroupType string
}

// WorkspaceOrgUnitFilter contains filters for listing workspace organizational units.
type WorkspaceOrgUnitFilter struct {
	ParentOrgUnitID *string
	IsActive        *bool
	OrgUnitPath     string
}

// WorkspaceGroupRepository defines the interface for workspace group data access.
type WorkspaceGroupRepository interface {
	Create(ctx context.Context, group *models.WorkspaceGroup) error
	GetByID(ctx context.Context, id string) (*models.WorkspaceGroup, error)
	GetByEmail(ctx context.Context, email string) (*models.WorkspaceGroup, error)
	GetByGoogleGroupID(ctx context.Context, googleGroupID string) (*models.WorkspaceGroup, error)
	Update(ctx context.Context, group *models.WorkspaceGroup) error
	List(ctx context.Context, filter *WorkspaceGroupFilter, page, perPage int) ([]*models.WorkspaceGroup, int64, error)
	Delete(ctx context.Context, id string) error
	BulkCreate(ctx context.Context, groups []*models.WorkspaceGroup) error
	BulkUpdate(ctx context.Context, groups []*models.WorkspaceGroup) error
	GetGroupsForUser(ctx context.Context, userID string) ([]*models.WorkspaceGroup, error)
	SyncLastUpdated(ctx context.Context, groupIDs []string) error
}

// WorkspaceGroupMemberRepository defines the interface for workspace group member data access.
type WorkspaceGroupMemberRepository interface {
	Create(ctx context.Context, member *models.WorkspaceGroupMember) error
	GetByID(ctx context.Context, id string) (*models.WorkspaceGroupMember, error)
	GetByGroupAndUser(ctx context.Context, groupID, userID string) (*models.WorkspaceGroupMember, error)
	Update(ctx context.Context, member *models.WorkspaceGroupMember) error
	Delete(ctx context.Context, id string) error
	BulkCreate(ctx context.Context, members []*models.WorkspaceGroupMember) error
	BulkDelete(ctx context.Context, memberIDs []string) error
	ListByGroup(ctx context.Context, groupID string) ([]*models.WorkspaceGroupMember, error)
	ListByUser(ctx context.Context, userID string) ([]*models.WorkspaceGroupMember, error)
	DeleteByGroup(ctx context.Context, groupID string) error
}

// WorkspaceOrgUnitRepository defines the interface for workspace organizational unit data access.
type WorkspaceOrgUnitRepository interface {
	Create(ctx context.Context, orgUnit *models.WorkspaceOrgUnit) error
	GetByID(ctx context.Context, id string) (*models.WorkspaceOrgUnit, error)
	GetByGoogleOrgUnitID(ctx context.Context, googleOrgUnitID string) (*models.WorkspaceOrgUnit, error)
	GetByPath(ctx context.Context, orgUnitPath string) (*models.WorkspaceOrgUnit, error)
	Update(ctx context.Context, orgUnit *models.WorkspaceOrgUnit) error
	List(ctx context.Context, filter *WorkspaceOrgUnitFilter, page, perPage int) ([]*models.WorkspaceOrgUnit, int64, error)
	Delete(ctx context.Context, id string) error
	BulkCreate(ctx context.Context, orgUnits []*models.WorkspaceOrgUnit) error
	BulkUpdate(ctx context.Context, orgUnits []*models.WorkspaceOrgUnit) error
	GetChildren(ctx context.Context, parentID string) ([]*models.WorkspaceOrgUnit, error)
	GetRootOrgUnits(ctx context.Context) ([]*models.WorkspaceOrgUnit, error)
}

// WorkspaceSyncStatusRepository defines the interface for workspace sync status data access.
type WorkspaceSyncStatusRepository interface {
	Create(ctx context.Context, syncStatus *models.WorkspaceSyncStatus) error
	GetByID(ctx context.Context, id string) (*models.WorkspaceSyncStatus, error)
	Update(ctx context.Context, syncStatus *models.WorkspaceSyncStatus) error
	GetLatestByType(ctx context.Context, syncType models.WorkspaceSyncType) (*models.WorkspaceSyncStatus, error)
	GetActive(ctx context.Context) ([]*models.WorkspaceSyncStatus, error)
	List(ctx context.Context, page, perPage int) ([]*models.WorkspaceSyncStatus, int64, error)
	MarkStaleAsFailed(ctx context.Context, reason string) (int64, error)
}

// workspaceGroupRepository implements WorkspaceGroupRepository using GORM.
type workspaceGroupRepository struct {
	db *gorm.DB
}

// NewWorkspaceGroupRepository creates a new WorkspaceGroupRepository.
func NewWorkspaceGroupRepository(db *gorm.DB) WorkspaceGroupRepository {
	return &workspaceGroupRepository{db: db}
}

func (r *workspaceGroupRepository) Create(ctx context.Context, group *models.WorkspaceGroup) error {
	return r.db.WithContext(ctx).Create(group).Error
}

func (r *workspaceGroupRepository) GetByID(ctx context.Context, id string) (*models.WorkspaceGroup, error) {
	var group models.WorkspaceGroup
	err := r.db.WithContext(ctx).
		Preload("Members").
		Preload("Members.User").
		First(&group, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &group, nil
}

func (r *workspaceGroupRepository) GetByEmail(ctx context.Context, email string) (*models.WorkspaceGroup, error) {
	var group models.WorkspaceGroup
	err := r.db.WithContext(ctx).
		Preload("Members").
		Preload("Members.User").
		First(&group, "email = ?", email).Error
	if err != nil {
		return nil, err
	}
	return &group, nil
}

func (r *workspaceGroupRepository) GetByGoogleGroupID(ctx context.Context, googleGroupID string) (*models.WorkspaceGroup, error) {
	var group models.WorkspaceGroup
	err := r.db.WithContext(ctx).
		Preload("Members").
		Preload("Members.User").
		First(&group, "google_group_id = ?", googleGroupID).Error
	if err != nil {
		return nil, err
	}
	return &group, nil
}

func (r *workspaceGroupRepository) Update(ctx context.Context, group *models.WorkspaceGroup) error {
	return r.db.WithContext(ctx).Save(group).Error
}

func (r *workspaceGroupRepository) List(ctx context.Context, filter *WorkspaceGroupFilter, page, perPage int) ([]*models.WorkspaceGroup, int64, error) {
	var groups []*models.WorkspaceGroup
	var total int64
	query := r.db.WithContext(ctx).Model(&models.WorkspaceGroup{})

	if filter != nil {
		if filter.Email != "" {
			query = query.Where("email = ?", filter.Email)
		}
		if filter.IsActive != nil {
			query = query.Where("is_active = ?", *filter.IsActive)
		}
		if filter.GroupType != "" {
			query = query.Where("group_type = ?", filter.GroupType)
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

	err := query.Preload("Members").Find(&groups).Error
	return groups, total, err
}

func (r *workspaceGroupRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.WorkspaceGroup{}, "id = ?", id).Error
}

func (r *workspaceGroupRepository) BulkCreate(ctx context.Context, groups []*models.WorkspaceGroup) error {
	if len(groups) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(groups, 100).Error
}

func (r *workspaceGroupRepository) BulkUpdate(ctx context.Context, groups []*models.WorkspaceGroup) error {
	if len(groups) == 0 {
		return nil
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, group := range groups {
			if err := tx.Save(group).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *workspaceGroupRepository) GetGroupsForUser(ctx context.Context, userID string) ([]*models.WorkspaceGroup, error) {
	var groups []*models.WorkspaceGroup
	err := r.db.WithContext(ctx).
		Joins("JOIN workspace_group_members ON workspace_groups.id = workspace_group_members.group_id").
		Where("workspace_group_members.user_id = ?", userID).
		Find(&groups).Error
	return groups, err
}

func (r *workspaceGroupRepository) SyncLastUpdated(ctx context.Context, groupIDs []string) error {
	if len(groupIDs) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).
		Model(&models.WorkspaceGroup{}).
		Where("id IN ?", groupIDs).
		Update("last_synced_at", "CURRENT_TIMESTAMP").Error
}

// workspaceGroupMemberRepository implements WorkspaceGroupMemberRepository using GORM.
type workspaceGroupMemberRepository struct {
	db *gorm.DB
}

// NewWorkspaceGroupMemberRepository creates a new WorkspaceGroupMemberRepository.
func NewWorkspaceGroupMemberRepository(db *gorm.DB) WorkspaceGroupMemberRepository {
	return &workspaceGroupMemberRepository{db: db}
}

func (r *workspaceGroupMemberRepository) Create(ctx context.Context, member *models.WorkspaceGroupMember) error {
	return r.db.WithContext(ctx).Create(member).Error
}

func (r *workspaceGroupMemberRepository) GetByID(ctx context.Context, id string) (*models.WorkspaceGroupMember, error) {
	var member models.WorkspaceGroupMember
	err := r.db.WithContext(ctx).
		Preload("Group").
		Preload("User").
		First(&member, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &member, nil
}

func (r *workspaceGroupMemberRepository) GetByGroupAndUser(ctx context.Context, groupID, userID string) (*models.WorkspaceGroupMember, error) {
	var member models.WorkspaceGroupMember
	err := r.db.WithContext(ctx).
		Preload("Group").
		Preload("User").
		First(&member, "group_id = ? AND user_id = ?", groupID, userID).Error
	if err != nil {
		return nil, err
	}
	return &member, nil
}

func (r *workspaceGroupMemberRepository) Update(ctx context.Context, member *models.WorkspaceGroupMember) error {
	return r.db.WithContext(ctx).Save(member).Error
}

func (r *workspaceGroupMemberRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.WorkspaceGroupMember{}, "id = ?", id).Error
}

func (r *workspaceGroupMemberRepository) BulkCreate(ctx context.Context, members []*models.WorkspaceGroupMember) error {
	if len(members) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(members, 100).Error
}

func (r *workspaceGroupMemberRepository) BulkDelete(ctx context.Context, memberIDs []string) error {
	if len(memberIDs) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Delete(&models.WorkspaceGroupMember{}, "id IN ?", memberIDs).Error
}

func (r *workspaceGroupMemberRepository) ListByGroup(ctx context.Context, groupID string) ([]*models.WorkspaceGroupMember, error) {
	var members []*models.WorkspaceGroupMember
	err := r.db.WithContext(ctx).
		Preload("User").
		Where("group_id = ?", groupID).
		Find(&members).Error
	return members, err
}

func (r *workspaceGroupMemberRepository) ListByUser(ctx context.Context, userID string) ([]*models.WorkspaceGroupMember, error) {
	var members []*models.WorkspaceGroupMember
	err := r.db.WithContext(ctx).
		Preload("Group").
		Where("user_id = ?", userID).
		Find(&members).Error
	return members, err
}

func (r *workspaceGroupMemberRepository) DeleteByGroup(ctx context.Context, groupID string) error {
	return r.db.WithContext(ctx).Delete(&models.WorkspaceGroupMember{}, "group_id = ?", groupID).Error
}

// workspaceOrgUnitRepository implements WorkspaceOrgUnitRepository using GORM.
type workspaceOrgUnitRepository struct {
	db *gorm.DB
}

// NewWorkspaceOrgUnitRepository creates a new WorkspaceOrgUnitRepository.
func NewWorkspaceOrgUnitRepository(db *gorm.DB) WorkspaceOrgUnitRepository {
	return &workspaceOrgUnitRepository{db: db}
}

func (r *workspaceOrgUnitRepository) Create(ctx context.Context, orgUnit *models.WorkspaceOrgUnit) error {
	return r.db.WithContext(ctx).Create(orgUnit).Error
}

func (r *workspaceOrgUnitRepository) GetByID(ctx context.Context, id string) (*models.WorkspaceOrgUnit, error) {
	var orgUnit models.WorkspaceOrgUnit
	err := r.db.WithContext(ctx).
		Preload("ParentOrgUnit").
		Preload("ChildOrgUnits").
		Preload("Users").
		First(&orgUnit, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &orgUnit, nil
}

func (r *workspaceOrgUnitRepository) GetByGoogleOrgUnitID(ctx context.Context, googleOrgUnitID string) (*models.WorkspaceOrgUnit, error) {
	var orgUnit models.WorkspaceOrgUnit
	err := r.db.WithContext(ctx).
		Preload("ParentOrgUnit").
		Preload("ChildOrgUnits").
		First(&orgUnit, "google_org_unit_id = ?", googleOrgUnitID).Error
	if err != nil {
		return nil, err
	}
	return &orgUnit, nil
}

func (r *workspaceOrgUnitRepository) GetByPath(ctx context.Context, orgUnitPath string) (*models.WorkspaceOrgUnit, error) {
	var orgUnit models.WorkspaceOrgUnit
	err := r.db.WithContext(ctx).
		Preload("ParentOrgUnit").
		Preload("ChildOrgUnits").
		First(&orgUnit, "org_unit_path = ?", orgUnitPath).Error
	if err != nil {
		return nil, err
	}
	return &orgUnit, nil
}

func (r *workspaceOrgUnitRepository) Update(ctx context.Context, orgUnit *models.WorkspaceOrgUnit) error {
	return r.db.WithContext(ctx).Save(orgUnit).Error
}

func (r *workspaceOrgUnitRepository) List(ctx context.Context, filter *WorkspaceOrgUnitFilter, page, perPage int) ([]*models.WorkspaceOrgUnit, int64, error) {
	var orgUnits []*models.WorkspaceOrgUnit
	var total int64
	query := r.db.WithContext(ctx).Model(&models.WorkspaceOrgUnit{})

	if filter != nil {
		if filter.ParentOrgUnitID != nil {
			query = query.Where("parent_org_unit_id = ?", *filter.ParentOrgUnitID)
		}
		if filter.IsActive != nil {
			query = query.Where("is_active = ?", *filter.IsActive)
		}
		if filter.OrgUnitPath != "" {
			query = query.Where("org_unit_path LIKE ?", filter.OrgUnitPath+"%")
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

	err := query.Preload("ParentOrgUnit").Find(&orgUnits).Error
	return orgUnits, total, err
}

func (r *workspaceOrgUnitRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.WorkspaceOrgUnit{}, "id = ?", id).Error
}

func (r *workspaceOrgUnitRepository) BulkCreate(ctx context.Context, orgUnits []*models.WorkspaceOrgUnit) error {
	if len(orgUnits) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(orgUnits, 100).Error
}

func (r *workspaceOrgUnitRepository) BulkUpdate(ctx context.Context, orgUnits []*models.WorkspaceOrgUnit) error {
	if len(orgUnits) == 0 {
		return nil
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, orgUnit := range orgUnits {
			if err := tx.Save(orgUnit).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *workspaceOrgUnitRepository) GetChildren(ctx context.Context, parentID string) ([]*models.WorkspaceOrgUnit, error) {
	var orgUnits []*models.WorkspaceOrgUnit
	err := r.db.WithContext(ctx).
		Where("parent_org_unit_id = ?", parentID).
		Find(&orgUnits).Error
	return orgUnits, err
}

func (r *workspaceOrgUnitRepository) GetRootOrgUnits(ctx context.Context) ([]*models.WorkspaceOrgUnit, error) {
	var orgUnits []*models.WorkspaceOrgUnit
	err := r.db.WithContext(ctx).
		Where("parent_org_unit_id IS NULL").
		Find(&orgUnits).Error
	return orgUnits, err
}

// workspaceSyncStatusRepository implements WorkspaceSyncStatusRepository using GORM.
type workspaceSyncStatusRepository struct {
	db *gorm.DB
}

// NewWorkspaceSyncStatusRepository creates a new WorkspaceSyncStatusRepository.
func NewWorkspaceSyncStatusRepository(db *gorm.DB) WorkspaceSyncStatusRepository {
	return &workspaceSyncStatusRepository{db: db}
}

func (r *workspaceSyncStatusRepository) Create(ctx context.Context, syncStatus *models.WorkspaceSyncStatus) error {
	return r.db.WithContext(ctx).Create(syncStatus).Error
}

func (r *workspaceSyncStatusRepository) GetByID(ctx context.Context, id string) (*models.WorkspaceSyncStatus, error) {
	var syncStatus models.WorkspaceSyncStatus
	err := r.db.WithContext(ctx).
		Preload("Trigger").
		First(&syncStatus, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &syncStatus, nil
}

func (r *workspaceSyncStatusRepository) Update(ctx context.Context, syncStatus *models.WorkspaceSyncStatus) error {
	return r.db.WithContext(ctx).Save(syncStatus).Error
}

func (r *workspaceSyncStatusRepository) GetLatestByType(ctx context.Context, syncType models.WorkspaceSyncType) (*models.WorkspaceSyncStatus, error) {
	var syncStatus models.WorkspaceSyncStatus
	err := r.db.WithContext(ctx).
		Preload("Trigger").
		Where("sync_type = ?", syncType).
		Order("started_at DESC").
		First(&syncStatus).Error
	if err != nil {
		return nil, err
	}
	return &syncStatus, nil
}

func (r *workspaceSyncStatusRepository) GetActive(ctx context.Context) ([]*models.WorkspaceSyncStatus, error) {
	var syncStatuses []*models.WorkspaceSyncStatus
	err := r.db.WithContext(ctx).
		Preload("Trigger").
		Where("status IN ?", []models.WorkspaceSyncStatusEnum{models.SyncStatusPending, models.SyncStatusRunning}).
		Find(&syncStatuses).Error
	return syncStatuses, err
}

func (r *workspaceSyncStatusRepository) List(ctx context.Context, page, perPage int) ([]*models.WorkspaceSyncStatus, int64, error) {
	var syncStatuses []*models.WorkspaceSyncStatus
	var total int64
	query := r.db.WithContext(ctx).Model(&models.WorkspaceSyncStatus{})

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	if page > 0 && perPage > 0 {
		offset := (page - 1) * perPage
		query = query.Offset(offset).Limit(perPage)
	}

	err := query.Preload("Trigger").Order("started_at DESC").Find(&syncStatuses).Error
	return syncStatuses, total, err
}

func (r *workspaceSyncStatusRepository) MarkStaleAsFailed(ctx context.Context, reason string) (int64, error) {
	now := time.Now()
	result := r.db.WithContext(ctx).
		Model(&models.WorkspaceSyncStatus{}).
		Where("status IN ?", []models.WorkspaceSyncStatusEnum{models.SyncStatusPending, models.SyncStatusRunning}).
		Updates(map[string]interface{}{
			"status":        models.SyncStatusFailed,
			"error_message": reason,
			"completed_at":  now,
		})
	return result.RowsAffected, result.Error
}
