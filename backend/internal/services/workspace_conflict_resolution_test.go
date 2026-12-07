package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
)

// Mock repositories for testing
type MockConflictRepository struct {
	mock.Mock
}

func (m *MockConflictRepository) Create(ctx context.Context, conflict *models.WorkspaceConflict) error {
	args := m.Called(ctx, conflict)
	return args.Error(0)
}

func (m *MockConflictRepository) GetByID(ctx context.Context, id string) (*models.WorkspaceConflict, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*models.WorkspaceConflict), args.Error(1)
}

func (m *MockConflictRepository) Update(ctx context.Context, conflict *models.WorkspaceConflict) error {
	args := m.Called(ctx, conflict)
	return args.Error(0)
}

func (m *MockConflictRepository) List(ctx context.Context, filter *repositories.WorkspaceConflictFilter, page, perPage int) ([]*models.WorkspaceConflict, int64, error) {
	args := m.Called(ctx, filter, page, perPage)
	return args.Get(0).([]*models.WorkspaceConflict), args.Get(1).(int64), args.Error(2)
}

func (m *MockConflictRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockConflictRepository) BulkCreate(ctx context.Context, conflicts []*models.WorkspaceConflict) error {
	args := m.Called(ctx, conflicts)
	return args.Error(0)
}

func (m *MockConflictRepository) GetByResourceID(ctx context.Context, resourceType models.WorkspaceDeltaResourceType, resourceID string) ([]*models.WorkspaceConflict, error) {
	args := m.Called(ctx, resourceType, resourceID)
	return args.Get(0).([]*models.WorkspaceConflict), args.Error(1)
}

func (m *MockConflictRepository) GetPendingConflicts(ctx context.Context) ([]*models.WorkspaceConflict, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*models.WorkspaceConflict), args.Error(1)
}

func (m *MockConflictRepository) GetConflictsForAutoResolution(ctx context.Context) ([]*models.WorkspaceConflict, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*models.WorkspaceConflict), args.Error(1)
}

func (m *MockConflictRepository) GetConflictsForRetry(ctx context.Context) ([]*models.WorkspaceConflict, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*models.WorkspaceConflict), args.Error(1)
}

func (m *MockConflictRepository) GetEscalatedConflicts(ctx context.Context) ([]*models.WorkspaceConflict, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*models.WorkspaceConflict), args.Error(1)
}

func (m *MockConflictRepository) GetCriticalConflicts(ctx context.Context) ([]*models.WorkspaceConflict, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*models.WorkspaceConflict), args.Error(1)
}

func (m *MockConflictRepository) GetConflictsSummary(ctx context.Context, syncStatusID string) (map[models.WorkspaceConflictSeverity]int, error) {
	args := m.Called(ctx, syncStatusID)
	return args.Get(0).(map[models.WorkspaceConflictSeverity]int), args.Error(1)
}

func (m *MockConflictRepository) MarkConflictsForRetry(ctx context.Context, conflictIDs []string) error {
	args := m.Called(ctx, conflictIDs)
	return args.Error(0)
}

func (m *MockConflictRepository) BulkUpdateResolutionStatus(ctx context.Context, conflictIDs []string, status models.WorkspaceConflictResolutionStatus) error {
	args := m.Called(ctx, conflictIDs, status)
	return args.Error(0)
}

func (m *MockConflictRepository) GetConflictTrends(ctx context.Context, resourceType models.WorkspaceDeltaResourceType, since time.Time) ([]*repositories.ConflictTrend, error) {
	args := m.Called(ctx, resourceType, since)
	return args.Get(0).([]*repositories.ConflictTrend), args.Error(1)
}

func (m *MockConflictRepository) GetResolutionMetrics(ctx context.Context, since time.Time) (*repositories.ConflictResolutionMetrics, error) {
	args := m.Called(ctx, since)
	return args.Get(0).(*repositories.ConflictResolutionMetrics), args.Error(1)
}

type MockConflictRuleRepository struct {
	mock.Mock
}

func (m *MockConflictRuleRepository) Create(ctx context.Context, rule *models.WorkspaceConflictRule) error {
	args := m.Called(ctx, rule)
	return args.Error(0)
}

func (m *MockConflictRuleRepository) GetByID(ctx context.Context, id string) (*models.WorkspaceConflictRule, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*models.WorkspaceConflictRule), args.Error(1)
}

func (m *MockConflictRuleRepository) Update(ctx context.Context, rule *models.WorkspaceConflictRule) error {
	args := m.Called(ctx, rule)
	return args.Error(0)
}

func (m *MockConflictRuleRepository) List(ctx context.Context, filter *repositories.WorkspaceConflictRuleFilter, page, perPage int) ([]*models.WorkspaceConflictRule, int64, error) {
	args := m.Called(ctx, filter, page, perPage)
	return args.Get(0).([]*models.WorkspaceConflictRule), args.Get(1).(int64), args.Error(2)
}

func (m *MockConflictRuleRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockConflictRuleRepository) GetApplicableRules(ctx context.Context, conflict *models.WorkspaceConflict) ([]*models.WorkspaceConflictRule, error) {
	args := m.Called(ctx, conflict)
	return args.Get(0).([]*models.WorkspaceConflictRule), args.Error(1)
}

func (m *MockConflictRuleRepository) GetActiveRules(ctx context.Context) ([]*models.WorkspaceConflictRule, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*models.WorkspaceConflictRule), args.Error(1)
}

func (m *MockConflictRuleRepository) UpdateRuleStatistics(ctx context.Context, ruleID string, success bool) error {
	args := m.Called(ctx, ruleID, success)
	return args.Error(0)
}

type MockConflictNotificationRepository struct {
	mock.Mock
}

func (m *MockConflictNotificationRepository) Create(ctx context.Context, notification *models.WorkspaceConflictNotification) error {
	args := m.Called(ctx, notification)
	return args.Error(0)
}

func (m *MockConflictNotificationRepository) GetByID(ctx context.Context, id string) (*models.WorkspaceConflictNotification, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*models.WorkspaceConflictNotification), args.Error(1)
}

func (m *MockConflictNotificationRepository) Update(ctx context.Context, notification *models.WorkspaceConflictNotification) error {
	args := m.Called(ctx, notification)
	return args.Error(0)
}

func (m *MockConflictNotificationRepository) List(ctx context.Context, filter *repositories.WorkspaceConflictNotificationFilter, page, perPage int) ([]*models.WorkspaceConflictNotification, int64, error) {
	args := m.Called(ctx, filter, page, perPage)
	return args.Get(0).([]*models.WorkspaceConflictNotification), args.Get(1).(int64), args.Error(2)
}

func (m *MockConflictNotificationRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockConflictNotificationRepository) BulkCreate(ctx context.Context, notifications []*models.WorkspaceConflictNotification) error {
	args := m.Called(ctx, notifications)
	return args.Error(0)
}

func (m *MockConflictNotificationRepository) GetPendingNotifications(ctx context.Context) ([]*models.WorkspaceConflictNotification, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*models.WorkspaceConflictNotification), args.Error(1)
}

func (m *MockConflictNotificationRepository) GetFailedNotificationsForRetry(ctx context.Context) ([]*models.WorkspaceConflictNotification, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*models.WorkspaceConflictNotification), args.Error(1)
}

func (m *MockConflictNotificationRepository) MarkNotificationsAsDelivered(ctx context.Context, notificationIDs []string) error {
	args := m.Called(ctx, notificationIDs)
	return args.Error(0)
}

func (m *MockConflictNotificationRepository) GetUnreadNotifications(ctx context.Context, recipientID string) ([]*models.WorkspaceConflictNotification, error) {
	args := m.Called(ctx, recipientID)
	return args.Get(0).([]*models.WorkspaceConflictNotification), args.Error(1)
}

// Additional mock repositories needed for the service

type MockSyncStatusRepository struct {
	mock.Mock
}

func (m *MockSyncStatusRepository) Create(ctx context.Context, syncStatus *models.WorkspaceSyncStatus) error {
	args := m.Called(ctx, syncStatus)
	return args.Error(0)
}
func (m *MockSyncStatusRepository) GetByID(ctx context.Context, id string) (*models.WorkspaceSyncStatus, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*models.WorkspaceSyncStatus), args.Error(1)
}
func (m *MockSyncStatusRepository) Update(ctx context.Context, syncStatus *models.WorkspaceSyncStatus) error {
	args := m.Called(ctx, syncStatus)
	return args.Error(0)
}
func (m *MockSyncStatusRepository) GetLatestByType(ctx context.Context, syncType models.WorkspaceSyncType) (*models.WorkspaceSyncStatus, error) {
	args := m.Called(ctx, syncType)
	return args.Get(0).(*models.WorkspaceSyncStatus), args.Error(1)
}
func (m *MockSyncStatusRepository) GetActive(ctx context.Context) ([]*models.WorkspaceSyncStatus, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*models.WorkspaceSyncStatus), args.Error(1)
}
func (m *MockSyncStatusRepository) List(ctx context.Context, page, perPage int) ([]*models.WorkspaceSyncStatus, int64, error) {
	args := m.Called(ctx, page, perPage)
	return args.Get(0).([]*models.WorkspaceSyncStatus), args.Get(1).(int64), args.Error(2)
}
func (m *MockSyncStatusRepository) MarkStaleAsFailed(ctx context.Context, reason string) (int64, error) {
	args := m.Called(ctx, reason)
	return args.Get(0).(int64), args.Error(1)
}

type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *models.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}
func (m *MockUserRepository) GetByID(ctx context.Context, id string) (*models.User, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*models.User), args.Error(1)
}
func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	args := m.Called(ctx, email)
	return args.Get(0).(*models.User), args.Error(1)
}
func (m *MockUserRepository) GetByGoogleID(ctx context.Context, googleID string) (*models.User, error) {
	args := m.Called(ctx, googleID)
	return args.Get(0).(*models.User), args.Error(1)
}
func (m *MockUserRepository) Update(ctx context.Context, user *models.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}
func (m *MockUserRepository) List(ctx context.Context, filter *repositories.UserFilter, page, perPage int) ([]*models.User, int64, error) {
	args := m.Called(ctx, filter, page, perPage)
	return args.Get(0).([]*models.User), args.Get(1).(int64), args.Error(2)
}
func (m *MockUserRepository) GetDirectReports(ctx context.Context, managerID string) ([]*models.User, error) {
	args := m.Called(ctx, managerID)
	return args.Get(0).([]*models.User), args.Error(1)
}
func (m *MockUserRepository) Deactivate(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}
func (m *MockUserRepository) Activate(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

type MockGroupRepository struct {
	mock.Mock
}

func (m *MockGroupRepository) Create(ctx context.Context, group *models.WorkspaceGroup) error {
	args := m.Called(ctx, group)
	return args.Error(0)
}
func (m *MockGroupRepository) GetByID(ctx context.Context, id string) (*models.WorkspaceGroup, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*models.WorkspaceGroup), args.Error(1)
}
func (m *MockGroupRepository) GetByEmail(ctx context.Context, email string) (*models.WorkspaceGroup, error) {
	args := m.Called(ctx, email)
	return args.Get(0).(*models.WorkspaceGroup), args.Error(1)
}
func (m *MockGroupRepository) GetByGoogleGroupID(ctx context.Context, googleGroupID string) (*models.WorkspaceGroup, error) {
	args := m.Called(ctx, googleGroupID)
	return args.Get(0).(*models.WorkspaceGroup), args.Error(1)
}
func (m *MockGroupRepository) Update(ctx context.Context, group *models.WorkspaceGroup) error {
	args := m.Called(ctx, group)
	return args.Error(0)
}
func (m *MockGroupRepository) List(ctx context.Context, filter *repositories.WorkspaceGroupFilter, page, perPage int) ([]*models.WorkspaceGroup, int64, error) {
	args := m.Called(ctx, filter, page, perPage)
	return args.Get(0).([]*models.WorkspaceGroup), args.Get(1).(int64), args.Error(2)
}
func (m *MockGroupRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}
func (m *MockGroupRepository) BulkCreate(ctx context.Context, groups []*models.WorkspaceGroup) error {
	args := m.Called(ctx, groups)
	return args.Error(0)
}
func (m *MockGroupRepository) BulkUpdate(ctx context.Context, groups []*models.WorkspaceGroup) error {
	args := m.Called(ctx, groups)
	return args.Error(0)
}
func (m *MockGroupRepository) GetGroupsForUser(ctx context.Context, userID string) ([]*models.WorkspaceGroup, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]*models.WorkspaceGroup), args.Error(1)
}
func (m *MockGroupRepository) SyncLastUpdated(ctx context.Context, groupIDs []string) error {
	args := m.Called(ctx, groupIDs)
	return args.Error(0)
}

type MockOrgUnitRepository struct {
	mock.Mock
}

func (m *MockOrgUnitRepository) Create(ctx context.Context, orgUnit *models.WorkspaceOrgUnit) error {
	args := m.Called(ctx, orgUnit)
	return args.Error(0)
}
func (m *MockOrgUnitRepository) GetByID(ctx context.Context, id string) (*models.WorkspaceOrgUnit, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*models.WorkspaceOrgUnit), args.Error(1)
}
func (m *MockOrgUnitRepository) GetByGoogleOrgUnitID(ctx context.Context, googleOrgUnitID string) (*models.WorkspaceOrgUnit, error) {
	args := m.Called(ctx, googleOrgUnitID)
	return args.Get(0).(*models.WorkspaceOrgUnit), args.Error(1)
}
func (m *MockOrgUnitRepository) GetByPath(ctx context.Context, orgUnitPath string) (*models.WorkspaceOrgUnit, error) {
	args := m.Called(ctx, orgUnitPath)
	return args.Get(0).(*models.WorkspaceOrgUnit), args.Error(1)
}
func (m *MockOrgUnitRepository) Update(ctx context.Context, orgUnit *models.WorkspaceOrgUnit) error {
	args := m.Called(ctx, orgUnit)
	return args.Error(0)
}
func (m *MockOrgUnitRepository) List(ctx context.Context, filter *repositories.WorkspaceOrgUnitFilter, page, perPage int) ([]*models.WorkspaceOrgUnit, int64, error) {
	args := m.Called(ctx, filter, page, perPage)
	return args.Get(0).([]*models.WorkspaceOrgUnit), args.Get(1).(int64), args.Error(2)
}
func (m *MockOrgUnitRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}
func (m *MockOrgUnitRepository) BulkCreate(ctx context.Context, orgUnits []*models.WorkspaceOrgUnit) error {
	args := m.Called(ctx, orgUnits)
	return args.Error(0)
}
func (m *MockOrgUnitRepository) BulkUpdate(ctx context.Context, orgUnits []*models.WorkspaceOrgUnit) error {
	args := m.Called(ctx, orgUnits)
	return args.Error(0)
}
func (m *MockOrgUnitRepository) GetChildren(ctx context.Context, parentID string) ([]*models.WorkspaceOrgUnit, error) {
	args := m.Called(ctx, parentID)
	return args.Get(0).([]*models.WorkspaceOrgUnit), args.Error(1)
}
func (m *MockOrgUnitRepository) GetRootOrgUnits(ctx context.Context) ([]*models.WorkspaceOrgUnit, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*models.WorkspaceOrgUnit), args.Error(1)
}

func TestWorkspaceConflictResolutionService_DetectConflicts(t *testing.T) {
	// Setup
	ctx := context.Background()
	mockConflictRepo := &MockConflictRepository{}
	mockRuleRepo := &MockConflictRuleRepository{}
	mockNotificationRepo := &MockConflictNotificationRepository{}
	mockSyncStatusRepo := &MockSyncStatusRepository{}
	mockUserRepo := &MockUserRepository{}
	mockGroupRepo := &MockGroupRepository{}
	mockOrgUnitRepo := &MockOrgUnitRepository{}

	service := NewWorkspaceConflictResolutionService(
		mockConflictRepo,
		mockRuleRepo,
		mockNotificationRepo,
		mockSyncStatusRepo,
		mockUserRepo,
		mockGroupRepo,
		mockOrgUnitRepo,
	)

	// Test data
	options := &ConflictDetectionOptions{
		SyncStatusID:    "test-sync-status-id",
		ResourceType:    models.DeltaResourceTypeGroups,
		CheckHierarchy:  true,
		CheckDuplicates: true,
		MaxConflicts:    10,
	}

	// Group field detection lists every group; an empty workspace has none.
	mockGroupRepo.On("List", ctx, &repositories.WorkspaceGroupFilter{}, 0, 0).
		Return([]*models.WorkspaceGroup{}, int64(0), nil)

	// Execute
	conflicts, err := service.DetectConflicts(ctx, options)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, conflicts, "no conflicts must be an empty list, not nil, so the API returns [] rather than null")
	assert.Len(t, conflicts, 0)

	// Nothing detected means nothing is saved.
	mockGroupRepo.AssertExpectations(t)
	mockConflictRepo.AssertNotCalled(t, "BulkCreate", mock.Anything, mock.Anything)
}

func TestWorkspaceConflictResolutionService_ProcessAutomaticConflictResolution(t *testing.T) {
	// Setup
	ctx := context.Background()
	mockConflictRepo := &MockConflictRepository{}
	mockRuleRepo := &MockConflictRuleRepository{}
	mockNotificationRepo := &MockConflictNotificationRepository{}
	mockSyncStatusRepo := &MockSyncStatusRepository{}
	mockUserRepo := &MockUserRepository{}
	mockGroupRepo := &MockGroupRepository{}
	mockOrgUnitRepo := &MockOrgUnitRepository{}

	service := NewWorkspaceConflictResolutionService(
		mockConflictRepo,
		mockRuleRepo,
		mockNotificationRepo,
		mockSyncStatusRepo,
		mockUserRepo,
		mockGroupRepo,
		mockOrgUnitRepo,
	)

	// Test data - create a low-severity conflict that can be auto-resolved
	conflict := &models.WorkspaceConflict{
		ID:               "conflict-1",
		SyncStatusID:     "sync-1",
		ResourceType:     models.DeltaResourceTypeGroups,
		ResourceID:       "group-1",
		ConflictType:     models.ConflictTypeFieldMismatch,
		Severity:         models.ConflictSeverityLow,
		ResolutionStatus: models.ConflictResolutionStatusPending,
		ErrorCount:       0,
		EscalationLevel:  0,
	}

	rule := &models.WorkspaceConflictRule{
		ID:           "rule-1",
		Name:         "Auto-resolve field mismatch",
		ConflictType: models.ConflictTypeFieldMismatch,
		Strategy:     models.ResolutionStrategyLastWriteWins,
		Priority:     1,
		IsActive:     true,
		MaxSeverity:  models.ConflictSeverityMedium,
	}

	// Mock expectations
	mockConflictRepo.On("GetConflictsForAutoResolution", ctx).Return([]*models.WorkspaceConflict{conflict}, nil)
	mockRuleRepo.On("GetApplicableRules", ctx, conflict).Return([]*models.WorkspaceConflictRule{rule}, nil)
	mockRuleRepo.On("UpdateRuleStatistics", ctx, rule.ID, mock.AnythingOfType("bool")).Return(nil)
	mockConflictRepo.On("Update", ctx, mock.AnythingOfType("*models.WorkspaceConflict")).Return(nil)

	// Execute
	result, err := service.ProcessAutomaticConflictResolution(ctx)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 1, result.TotalConflicts)
	assert.True(t, result.Duration > 0)

	// Verify mock expectations
	mockConflictRepo.AssertExpectations(t)
	mockRuleRepo.AssertExpectations(t)
}

func TestWorkspaceConflictResolutionService_EscalateConflict(t *testing.T) {
	// Setup
	ctx := context.Background()
	mockConflictRepo := &MockConflictRepository{}
	mockRuleRepo := &MockConflictRuleRepository{}
	mockNotificationRepo := &MockConflictNotificationRepository{}
	mockSyncStatusRepo := &MockSyncStatusRepository{}
	mockUserRepo := &MockUserRepository{}
	mockGroupRepo := &MockGroupRepository{}
	mockOrgUnitRepo := &MockOrgUnitRepository{}

	service := NewWorkspaceConflictResolutionService(
		mockConflictRepo,
		mockRuleRepo,
		mockNotificationRepo,
		mockSyncStatusRepo,
		mockUserRepo,
		mockGroupRepo,
		mockOrgUnitRepo,
	)

	// Test data
	conflictID := "conflict-1"
	userID := "user-1"
	reason := "Manual escalation for review"

	conflict := &models.WorkspaceConflict{
		ID:               conflictID,
		SyncStatusID:     "sync-1",
		ResourceType:     models.DeltaResourceTypeGroups,
		ResourceID:       "group-1",
		ConflictType:     models.ConflictTypeFieldMismatch,
		Severity:         models.ConflictSeverityHigh,
		ResolutionStatus: models.ConflictResolutionStatusPending,
	}

	// Mock expectations
	mockConflictRepo.On("GetByID", ctx, conflictID).Return(conflict, nil)
	mockConflictRepo.On("Update", ctx, mock.MatchedBy(func(c *models.WorkspaceConflict) bool {
		return c.ResolutionStatus == models.ConflictResolutionStatusEscalated &&
			c.EscalationReason == reason &&
			c.EscalatedBy != nil && *c.EscalatedBy == userID
	})).Return(nil)
	mockNotificationRepo.On("BulkCreate", ctx, mock.AnythingOfType("[]*models.WorkspaceConflictNotification")).Return(nil)

	// Execute
	err := service.EscalateConflict(ctx, conflictID, &userID, reason)

	// Assert
	assert.NoError(t, err)

	// Verify mock expectations
	mockConflictRepo.AssertExpectations(t)
	mockNotificationRepo.AssertExpectations(t)
}

func TestWorkspaceConflictResolutionService_ResolveConflicts(t *testing.T) {
	// Setup
	ctx := context.Background()
	mockConflictRepo := &MockConflictRepository{}
	mockRuleRepo := &MockConflictRuleRepository{}
	mockNotificationRepo := &MockConflictNotificationRepository{}
	mockSyncStatusRepo := &MockSyncStatusRepository{}
	mockUserRepo := &MockUserRepository{}
	mockGroupRepo := &MockGroupRepository{}
	mockOrgUnitRepo := &MockOrgUnitRepository{}

	service := NewWorkspaceConflictResolutionService(
		mockConflictRepo,
		mockRuleRepo,
		mockNotificationRepo,
		mockSyncStatusRepo,
		mockUserRepo,
		mockGroupRepo,
		mockOrgUnitRepo,
	)

	// Test data
	conflictID := "conflict-1"
	userID := "user-1"

	conflict := &models.WorkspaceConflict{
		ID:               conflictID,
		SyncStatusID:     "sync-1",
		ResourceType:     models.DeltaResourceTypeGroups,
		ResourceID:       "group-1",
		ConflictType:     models.ConflictTypeFieldMismatch,
		Severity:         models.ConflictSeverityLow,
		ResolutionStatus: models.ConflictResolutionStatusPending,
		ConflictData:     `{"source1":{"name":"Group A","timestamp":"2023-01-01T00:00:00Z"},"source2":{"name":"Group B","timestamp":"2023-01-02T00:00:00Z"}}`,
	}

	options := &ConflictResolutionOptions{
		Strategy:    models.ResolutionStrategyLastWriteWins,
		AutoResolve: false,
		UserID:      &userID,
	}

	// Mock expectations
	mockConflictRepo.On("GetByID", ctx, conflictID).Return(conflict, nil)
	mockConflictRepo.On("Update", ctx, mock.MatchedBy(func(c *models.WorkspaceConflict) bool {
		return c.ResolutionStatus == models.ConflictResolutionStatusProcessing
	})).Return(nil)
	mockConflictRepo.On("Update", ctx, mock.MatchedBy(func(c *models.WorkspaceConflict) bool {
		return c.ResolutionStatus == models.ConflictResolutionStatusResolved
	})).Return(nil)
	// Last write wins applies the newer source (source2) to the stored group.
	mockGroupRepo.On("GetByGoogleGroupID", ctx, "group-1").
		Return(&models.WorkspaceGroup{GoogleGroupID: "group-1", Name: "Group A"}, nil)
	mockGroupRepo.On("Update", ctx, mock.MatchedBy(func(g *models.WorkspaceGroup) bool {
		return g.Name == "Group B"
	})).Return(nil)

	// Execute
	results, err := service.ResolveConflicts(ctx, []string{conflictID}, options)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, results)
	assert.Len(t, results, 1)
	assert.Equal(t, conflictID, results[0].ConflictID)
	assert.Equal(t, models.ResolutionStrategyLastWriteWins, results[0].Strategy)
	assert.True(t, results[0].Success, results[0].ErrorMessage)
	assert.Equal(t, models.ConflictResolutionStatusResolved, results[0].ResolutionStatus)

	// Verify mock expectations
	mockConflictRepo.AssertExpectations(t)
	mockGroupRepo.AssertExpectations(t)
}

func TestWorkspaceConflict_ShouldAutoResolve(t *testing.T) {
	tests := []struct {
		name     string
		conflict *models.WorkspaceConflict
		expected bool
	}{
		{
			name: "Low severity, not escalated, low error count",
			conflict: &models.WorkspaceConflict{
				Severity:         models.ConflictSeverityLow,
				ResolutionStatus: models.ConflictResolutionStatusPending,
				EscalationLevel:  0,
				ErrorCount:       1,
			},
			expected: true,
		},
		{
			name: "High severity",
			conflict: &models.WorkspaceConflict{
				Severity:         models.ConflictSeverityHigh,
				ResolutionStatus: models.ConflictResolutionStatusPending,
				EscalationLevel:  0,
				ErrorCount:       1,
			},
			expected: false,
		},
		{
			name: "Escalated",
			conflict: &models.WorkspaceConflict{
				Severity:         models.ConflictSeverityLow,
				ResolutionStatus: models.ConflictResolutionStatusEscalated,
				EscalationLevel:  1,
				ErrorCount:       1,
			},
			expected: false,
		},
		{
			name: "High error count",
			conflict: &models.WorkspaceConflict{
				Severity:         models.ConflictSeverityLow,
				ResolutionStatus: models.ConflictResolutionStatusPending,
				EscalationLevel:  0,
				ErrorCount:       5,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.conflict.ShouldAutoResolve()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestWorkspaceConflictRule_CanApplyToConflict(t *testing.T) {
	tests := []struct {
		name     string
		rule     *models.WorkspaceConflictRule
		conflict *models.WorkspaceConflict
		expected bool
	}{
		{
			name: "Matching conflict type and severity within limit",
			rule: &models.WorkspaceConflictRule{
				IsActive:     true,
				ConflictType: models.ConflictTypeFieldMismatch,
				ResourceType: models.DeltaResourceTypeGroups,
				MaxSeverity:  models.ConflictSeverityMedium,
			},
			conflict: &models.WorkspaceConflict{
				ConflictType: models.ConflictTypeFieldMismatch,
				ResourceType: models.DeltaResourceTypeGroups,
				Severity:     models.ConflictSeverityLow,
			},
			expected: true,
		},
		{
			name: "Inactive rule",
			rule: &models.WorkspaceConflictRule{
				IsActive:     false,
				ConflictType: models.ConflictTypeFieldMismatch,
				ResourceType: models.DeltaResourceTypeGroups,
				MaxSeverity:  models.ConflictSeverityMedium,
			},
			conflict: &models.WorkspaceConflict{
				ConflictType: models.ConflictTypeFieldMismatch,
				ResourceType: models.DeltaResourceTypeGroups,
				Severity:     models.ConflictSeverityLow,
			},
			expected: false,
		},
		{
			name: "Different conflict type",
			rule: &models.WorkspaceConflictRule{
				IsActive:     true,
				ConflictType: models.ConflictTypeFieldMismatch,
				ResourceType: models.DeltaResourceTypeGroups,
				MaxSeverity:  models.ConflictSeverityMedium,
			},
			conflict: &models.WorkspaceConflict{
				ConflictType: models.ConflictTypeDuplicate,
				ResourceType: models.DeltaResourceTypeGroups,
				Severity:     models.ConflictSeverityLow,
			},
			expected: false,
		},
		{
			name: "Severity exceeds limit",
			rule: &models.WorkspaceConflictRule{
				IsActive:     true,
				ConflictType: models.ConflictTypeFieldMismatch,
				ResourceType: models.DeltaResourceTypeGroups,
				MaxSeverity:  models.ConflictSeverityLow,
			},
			conflict: &models.WorkspaceConflict{
				ConflictType: models.ConflictTypeFieldMismatch,
				ResourceType: models.DeltaResourceTypeGroups,
				Severity:     models.ConflictSeverityMedium,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.rule.CanApplyToConflict(tt.conflict)
			assert.Equal(t, tt.expected, result)
		})
	}
}
