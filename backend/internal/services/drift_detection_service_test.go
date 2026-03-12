package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-github/v57/github"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
)

// --- Mock: DriftEventRepository ---

type mockDriftEventRepo struct{ mock.Mock }

func (m *mockDriftEventRepo) Create(ctx context.Context, event *models.DriftEvent) error {
	return m.Called(ctx, event).Error(0)
}
func (m *mockDriftEventRepo) GetByID(ctx context.Context, id string) (*models.DriftEvent, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.DriftEvent), args.Error(1)
}
func (m *mockDriftEventRepo) Update(ctx context.Context, event *models.DriftEvent) error {
	return m.Called(ctx, event).Error(0)
}
func (m *mockDriftEventRepo) List(ctx context.Context, filter *models.DriftEventFilter, limit, offset int) ([]*models.DriftEvent, int64, error) {
	args := m.Called(ctx, filter, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*models.DriftEvent), args.Get(1).(int64), args.Error(2)
}
func (m *mockDriftEventRepo) CountByStatus(ctx context.Context) (map[string]int64, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]int64), args.Error(1)
}
func (m *mockDriftEventRepo) CountWithFilter(ctx context.Context, filter *models.DriftEventFilter) (int64, error) {
	args := m.Called(ctx, filter)
	return args.Get(0).(int64), args.Error(1)
}
func (m *mockDriftEventRepo) HasOpenEvent(ctx context.Context, externalUser, externalResource string) (bool, error) {
	args := m.Called(ctx, externalUser, externalResource)
	return args.Bool(0), args.Error(1)
}
func (m *mockDriftEventRepo) GetLastScanTime(ctx context.Context) (*time.Time, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*time.Time), args.Error(1)
}

// --- Mock: ApplicationGroupMappingRepository ---

type mockMappingRepo struct{ mock.Mock }

func (m *mockMappingRepo) Create(ctx context.Context, mapping *models.ApplicationGroupMapping) error {
	return m.Called(ctx, mapping).Error(0)
}
func (m *mockMappingRepo) GetByID(ctx context.Context, id string) (*models.ApplicationGroupMapping, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ApplicationGroupMapping), args.Error(1)
}
func (m *mockMappingRepo) GetByApplicationRole(ctx context.Context, applicationID, roleID string) (*models.ApplicationGroupMapping, error) {
	args := m.Called(ctx, applicationID, roleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ApplicationGroupMapping), args.Error(1)
}
func (m *mockMappingRepo) ListAll(ctx context.Context) ([]*models.ApplicationGroupMapping, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.ApplicationGroupMapping), args.Error(1)
}
func (m *mockMappingRepo) ListByApplication(ctx context.Context, applicationID string) ([]*models.ApplicationGroupMapping, error) {
	args := m.Called(ctx, applicationID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.ApplicationGroupMapping), args.Error(1)
}
func (m *mockMappingRepo) ListByGroupEmail(ctx context.Context, groupEmail string) ([]*models.ApplicationGroupMapping, error) {
	args := m.Called(ctx, groupEmail)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.ApplicationGroupMapping), args.Error(1)
}
func (m *mockMappingRepo) Update(ctx context.Context, mapping *models.ApplicationGroupMapping) error {
	return m.Called(ctx, mapping).Error(0)
}
func (m *mockMappingRepo) Delete(ctx context.Context, id string) error {
	return m.Called(ctx, id).Error(0)
}

// --- Mock: WorkspaceGroupRepository ---

type mockGroupRepo struct{ mock.Mock }

func (m *mockGroupRepo) Create(ctx context.Context, group *models.WorkspaceGroup) error {
	return m.Called(ctx, group).Error(0)
}
func (m *mockGroupRepo) GetByID(ctx context.Context, id string) (*models.WorkspaceGroup, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.WorkspaceGroup), args.Error(1)
}
func (m *mockGroupRepo) GetByEmail(ctx context.Context, email string) (*models.WorkspaceGroup, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.WorkspaceGroup), args.Error(1)
}
func (m *mockGroupRepo) GetByGoogleGroupID(ctx context.Context, googleGroupID string) (*models.WorkspaceGroup, error) {
	args := m.Called(ctx, googleGroupID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.WorkspaceGroup), args.Error(1)
}
func (m *mockGroupRepo) Update(ctx context.Context, group *models.WorkspaceGroup) error {
	return m.Called(ctx, group).Error(0)
}
func (m *mockGroupRepo) List(ctx context.Context, filter *repositories.WorkspaceGroupFilter, page, perPage int) ([]*models.WorkspaceGroup, int64, error) {
	args := m.Called(ctx, filter, page, perPage)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*models.WorkspaceGroup), args.Get(1).(int64), args.Error(2)
}
func (m *mockGroupRepo) Delete(ctx context.Context, id string) error {
	return m.Called(ctx, id).Error(0)
}
func (m *mockGroupRepo) BulkCreate(ctx context.Context, groups []*models.WorkspaceGroup) error {
	return m.Called(ctx, groups).Error(0)
}
func (m *mockGroupRepo) BulkUpdate(ctx context.Context, groups []*models.WorkspaceGroup) error {
	return m.Called(ctx, groups).Error(0)
}
func (m *mockGroupRepo) GetGroupsForUser(ctx context.Context, userID string) ([]*models.WorkspaceGroup, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.WorkspaceGroup), args.Error(1)
}
func (m *mockGroupRepo) SyncLastUpdated(ctx context.Context, groupIDs []string) error {
	return m.Called(ctx, groupIDs).Error(0)
}

/// --- Mock: WorkspaceGroupMemberRepository ---

type mockGroupMemberRepo struct{ mock.Mock }

func (m *mockGroupMemberRepo) Create(ctx context.Context, member *models.WorkspaceGroupMember) error {
	return m.Called(ctx, member).Error(0)
}
func (m *mockGroupMemberRepo) GetByID(ctx context.Context, id string) (*models.WorkspaceGroupMember, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.WorkspaceGroupMember), args.Error(1)
}
func (m *mockGroupMemberRepo) GetByGroupAndUser(ctx context.Context, groupID, userID string) (*models.WorkspaceGroupMember, error) {
	args := m.Called(ctx, groupID, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.WorkspaceGroupMember), args.Error(1)
}
func (m *mockGroupMemberRepo) Update(ctx context.Context, member *models.WorkspaceGroupMember) error {
	return m.Called(ctx, member).Error(0)
}
func (m *mockGroupMemberRepo) Delete(ctx context.Context, id string) error {
	return m.Called(ctx, id).Error(0)
}
func (m *mockGroupMemberRepo) BulkCreate(ctx context.Context, members []*models.WorkspaceGroupMember) error {
	return m.Called(ctx, members).Error(0)
}
func (m *mockGroupMemberRepo) BulkDelete(ctx context.Context, memberIDs []string) error {
	return m.Called(ctx, memberIDs).Error(0)
}
func (m *mockGroupMemberRepo) ListByGroup(ctx context.Context, groupID string) ([]*models.WorkspaceGroupMember, error) {
	args := m.Called(ctx, groupID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.WorkspaceGroupMember), args.Error(1)
}
func (m *mockGroupMemberRepo) ListByUser(ctx context.Context, userID string) ([]*models.WorkspaceGroupMember, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.WorkspaceGroupMember), args.Error(1)
}
func (m *mockGroupMemberRepo) DeleteByGroup(ctx context.Context, groupID string) error {
	return m.Called(ctx, groupID).Error(0)
}

// --- Tests ---

func TestGithubUsernameSet_EmptySlice(t *testing.T) {
	result := githubUsernameSet(nil)
	assert.Empty(t, result)

	result = githubUsernameSet([]*github.User{})
	assert.Empty(t, result)
}

func TestGithubUsernameSet_LowercasesLogins(t *testing.T) {
	users := []*github.User{
		{Login: github.String("Alice")},
		{Login: github.String("BOB")},
		{Login: github.String("charlie")},
	}

	result := githubUsernameSet(users)

	assert.Len(t, result, 3)
	assert.True(t, result["alice"])
	assert.True(t, result["bob"])
	assert.True(t, result["charlie"])
	assert.False(t, result["Alice"], "original casing should not be present")
}

func TestGithubUsernameSet_SkipsNilLogin(t *testing.T) {
	users := []*github.User{
		{Login: github.String("valid-user")},
		{Login: nil},
		{Login: github.String("another-user")},
	}

	result := githubUsernameSet(users)

	assert.Len(t, result, 2)
	assert.True(t, result["valid-user"])
	assert.True(t, result["another-user"])
}

func TestGetSummary_Success(t *testing.T) {
	driftEventRepo := &mockDriftEventRepo{}
	mappingRepo := &mockMappingRepo{}
	groupRepo := &mockGroupRepo{}
	groupMemberRepo := &mockGroupMemberRepo{}
	auditRepo := &mockAuditRepo{}

	svc := NewDriftDetectionService(
		DriftDetectionConfig{},
		driftEventRepo,
		mappingRepo,
		groupRepo,
		groupMemberRepo,
		auditRepo,
		nil,
	)

	statusCounts := map[string]int64{
		"pending":  5,
		"removed":  3,
		"approved": 2,
		"ignored":  1,
	}
	lastScan := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)

	driftEventRepo.On("CountByStatus", mock.Anything).Return(statusCounts, nil)
	driftEventRepo.On("GetLastScanTime", mock.Anything).Return(&lastScan, nil)
	driftEventRepo.On("CountWithFilter", mock.Anything, mock.AnythingOfType("*models.DriftEventFilter")).
		Return(int64(2), nil)

	summary, err := svc.GetSummary(context.Background())

	assert.NoError(t, err)
	assert.NotNil(t, summary)
	assert.Equal(t, int64(5), summary.TotalPending)
	assert.Equal(t, int64(3), summary.TotalRemoved)
	assert.Equal(t, int64(2), summary.TotalApproved)
	assert.Equal(t, int64(1), summary.TotalIgnored)
	assert.Equal(t, int64(2), summary.PendingLast24h)
	assert.Equal(t, &lastScan, summary.LastScanAt)

	driftEventRepo.AssertExpectations(t)
}

func TestGetSummary_CountByStatusError(t *testing.T) {
	driftEventRepo := &mockDriftEventRepo{}
	mappingRepo := &mockMappingRepo{}
	groupRepo := &mockGroupRepo{}
	groupMemberRepo := &mockGroupMemberRepo{}
	auditRepo := &mockAuditRepo{}

	svc := NewDriftDetectionService(
		DriftDetectionConfig{},
		driftEventRepo,
		mappingRepo,
		groupRepo,
		groupMemberRepo,
		auditRepo,
		nil,
	)

	driftEventRepo.On("CountByStatus", mock.Anything).Return(nil, errors.New("database connection lost"))

	summary, err := svc.GetSummary(context.Background())

	assert.Error(t, err)
	assert.Nil(t, summary)
	assert.Contains(t, err.Error(), "database connection lost")
}

func TestGetSummary_GetLastScanTimeError(t *testing.T) {
	driftEventRepo := &mockDriftEventRepo{}
	mappingRepo := &mockMappingRepo{}
	groupRepo := &mockGroupRepo{}
	groupMemberRepo := &mockGroupMemberRepo{}
	auditRepo := &mockAuditRepo{}

	svc := NewDriftDetectionService(
		DriftDetectionConfig{},
		driftEventRepo,
		mappingRepo,
		groupRepo,
		groupMemberRepo,
		auditRepo,
		nil,
	)

	statusCounts := map[string]int64{"pending": 1}
	driftEventRepo.On("CountByStatus", mock.Anything).Return(statusCounts, nil)
	driftEventRepo.On("GetLastScanTime", mock.Anything).Return(nil, errors.New("query failed"))

	summary, err := svc.GetSummary(context.Background())

	assert.Error(t, err)
	assert.Nil(t, summary)
	assert.Contains(t, err.Error(), "query failed")
}

func TestGetSummary_CountWithFilterError(t *testing.T) {
	driftEventRepo := &mockDriftEventRepo{}
	mappingRepo := &mockMappingRepo{}
	groupRepo := &mockGroupRepo{}
	groupMemberRepo := &mockGroupMemberRepo{}
	auditRepo := &mockAuditRepo{}

	svc := NewDriftDetectionService(
		DriftDetectionConfig{},
		driftEventRepo,
		mappingRepo,
		groupRepo,
		groupMemberRepo,
		auditRepo,
		nil,
	)

	statusCounts := map[string]int64{"pending": 1}
	lastScan := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)

	driftEventRepo.On("CountByStatus", mock.Anything).Return(statusCounts, nil)
	driftEventRepo.On("GetLastScanTime", mock.Anything).Return(&lastScan, nil)
	driftEventRepo.On("CountWithFilter", mock.Anything, mock.Anything).
		Return(int64(0), errors.New("count failed"))

	summary, err := svc.GetSummary(context.Background())

	assert.Error(t, err)
	assert.Nil(t, summary)
	assert.Contains(t, err.Error(), "count failed")
}

func TestNewDriftDetectionService_DefaultInterval(t *testing.T) {
	svc := NewDriftDetectionService(
		DriftDetectionConfig{ScanInterval: 0},
		&mockDriftEventRepo{},
		&mockMappingRepo{},
		&mockGroupRepo{},
		&mockGroupMemberRepo{},
		&mockAuditRepo{},
		nil,
	)

	assert.Equal(t, 1*time.Hour, svc.config.ScanInterval)
}

func TestNewDriftDetectionService_CustomInterval(t *testing.T) {
	customInterval := 30 * time.Minute

	svc := NewDriftDetectionService(
		DriftDetectionConfig{ScanInterval: customInterval, GitHubOrg: "myorg"},
		&mockDriftEventRepo{},
		&mockMappingRepo{},
		&mockGroupRepo{},
		&mockGroupMemberRepo{},
		&mockAuditRepo{},
		nil,
	)

	assert.Equal(t, customInterval, svc.config.ScanInterval)
	assert.Equal(t, "myorg", svc.config.GitHubOrg)
}
