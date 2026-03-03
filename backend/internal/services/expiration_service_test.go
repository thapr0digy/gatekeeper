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

type mockUserRoleRepo struct{ mock.Mock }

func (m *mockUserRoleRepo) Create(ctx context.Context, ur *models.UserRole) error {
	return m.Called(ctx, ur).Error(0)
}
func (m *mockUserRoleRepo) GetByID(ctx context.Context, id string) (*models.UserRole, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.UserRole), args.Error(1)
}
func (m *mockUserRoleRepo) Update(ctx context.Context, ur *models.UserRole) error {
	return m.Called(ctx, ur).Error(0)
}
func (m *mockUserRoleRepo) GetByUserAndRole(ctx context.Context, userID, roleID string) (*models.UserRole, error) {
	args := m.Called(ctx, userID, roleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.UserRole), args.Error(1)
}
func (m *mockUserRoleRepo) GetActiveByUser(ctx context.Context, userID string) ([]*models.UserRole, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]*models.UserRole), args.Error(1)
}
func (m *mockUserRoleRepo) GetActiveByRole(ctx context.Context, roleID string) ([]*models.UserRole, error) {
	args := m.Called(ctx, roleID)
	return args.Get(0).([]*models.UserRole), args.Error(1)
}
func (m *mockUserRoleRepo) GetExpired(ctx context.Context) ([]*models.UserRole, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*models.UserRole), args.Error(1)
}
func (m *mockUserRoleRepo) GetByBaseAssignment(ctx context.Context, id string) ([]*models.UserRole, error) {
	args := m.Called(ctx, id)
	return args.Get(0).([]*models.UserRole), args.Error(1)
}
func (m *mockUserRoleRepo) DeactivateExpired(ctx context.Context, id string) error {
	return m.Called(ctx, id).Error(0)
}
func (m *mockUserRoleRepo) UpdateProvisioningStatus(ctx context.Context, userID, roleID, status string) error {
	return m.Called(ctx, userID, roleID, status).Error(0)
}
func (m *mockUserRoleRepo) GetActiveCountByUserAndApp(ctx context.Context, userID, appID, excludeRoleID string) (int64, error) {
	args := m.Called(ctx, userID, appID, excludeRoleID)
	return args.Get(0).(int64), args.Error(1)
}

type mockAuditRepo struct{ mock.Mock }

func (m *mockAuditRepo) Create(ctx context.Context, log *models.AuditLog) error {
	return m.Called(ctx, log).Error(0)
}
func (m *mockAuditRepo) GetByID(ctx context.Context, id string) (*models.AuditLog, error) {
	return nil, nil
}
func (m *mockAuditRepo) List(ctx context.Context, filter *repositories.AuditLogFilter, limit, offset int) ([]*models.AuditLog, int64, error) {
	return nil, 0, nil
}
func (m *mockAuditRepo) GetByUser(ctx context.Context, userID string, limit int) ([]*models.AuditLog, error) {
	return nil, nil
}
func (m *mockAuditRepo) GetByResource(ctx context.Context, resourceType models.ResourceType, resourceID string) ([]*models.AuditLog, error) {
	return nil, nil
}
func (m *mockAuditRepo) CountByActions(_ context.Context, _ []models.AuditAction, _ *time.Time) (map[models.AuditAction]int64, error) {
	return nil, nil
}

type mockAccessEventSvc struct{ mock.Mock }

func (m *mockAccessEventSvc) PublishGranted(ctx context.Context, userID, roleID, appID string) error {
	return m.Called(ctx, userID, roleID, appID).Error(0)
}
func (m *mockAccessEventSvc) PublishRevoked(ctx context.Context, userID, roleID, appID string) error {
	return m.Called(ctx, userID, roleID, appID).Error(0)
}
func (m *mockAccessEventSvc) PublishExpired(ctx context.Context, userID, roleID, appID string) error {
	return m.Called(ctx, userID, roleID, appID).Error(0)
}

type mockRevocationPublisher struct{ mock.Mock }

func (m *mockRevocationPublisher) PublishRevocation(ctx context.Context, event models.RevocationEvent) error {
	return m.Called(ctx, event).Error(0)
}

func makeTestUserRole() *models.UserRole {
	now := time.Now()
	app := &models.Application{ID: "app-1", Name: "TestApp"}
	role := models.Role{ID: "role-1", Name: "Admin", ApplicationID: "app-1", Application: app}
	return &models.UserRole{
		ID:        "ur-1",
		UserID:    "user-1",
		RoleID:    "role-1",
		ExpiresAt: &now,
		IsActive:  true,
		Role:      role,
		User:      models.User{ID: "user-1", Email: "user@example.com"},
	}
}

func TestProcessExpiredRole_NewAppAccess_PublishesRevocation(t *testing.T) {
	userRoleRepo := &mockUserRoleRepo{}
	auditRepo := &mockAuditRepo{}
	accessEventSvc := &mockAccessEventSvc{}
	publisher := &mockRevocationPublisher{}

	svc := NewExpirationService(userRoleRepo, auditRepo, accessEventSvc)
	svc.SetRevocationPublisher(publisher)
	userRole := makeTestUserRole()

	userRoleRepo.On("DeactivateExpired", mock.Anything, "ur-1").Return(nil)
	auditRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
	userRoleRepo.On("GetActiveCountByUserAndApp", mock.Anything, "user-1", "app-1", "role-1").Return(int64(0), nil)
	publisher.On("PublishRevocation", mock.Anything, mock.MatchedBy(func(event models.RevocationEvent) bool {
		return event.UserID == "user-1" && event.ApplicationID == "app-1" && event.Action == "remove_group"
	})).Return(nil)

	err := svc.processExpiredRole(context.Background(), userRole)
	assert.NoError(t, err)
	publisher.AssertCalled(t, "PublishRevocation", mock.Anything, mock.Anything)
}

func TestProcessExpiredRole_RoleChange_SkipsRevocation(t *testing.T) {
	userRoleRepo := &mockUserRoleRepo{}
	auditRepo := &mockAuditRepo{}
	accessEventSvc := &mockAccessEventSvc{}
	publisher := &mockRevocationPublisher{}

	svc := NewExpirationService(userRoleRepo, auditRepo, accessEventSvc)
	svc.SetRevocationPublisher(publisher)
	userRole := makeTestUserRole()

	userRoleRepo.On("DeactivateExpired", mock.Anything, "ur-1").Return(nil)
	auditRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
	userRoleRepo.On("GetActiveCountByUserAndApp", mock.Anything, "user-1", "app-1", "role-1").Return(int64(1), nil)

	err := svc.processExpiredRole(context.Background(), userRole)
	assert.NoError(t, err)
	publisher.AssertNotCalled(t, "PublishRevocation", mock.Anything, mock.Anything)
}

func TestProcessExpiredRole_NoPublisher_FallsBackToTriggerRevocation(t *testing.T) {
	userRoleRepo := &mockUserRoleRepo{}
	auditRepo := &mockAuditRepo{}
	accessEventSvc := &mockAccessEventSvc{}

	svc := NewExpirationService(userRoleRepo, auditRepo, accessEventSvc)
	userRole := makeTestUserRole()

	userRoleRepo.On("DeactivateExpired", mock.Anything, "ur-1").Return(nil)
	auditRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
	accessEventSvc.On("PublishExpired", mock.Anything, "user-1", "role-1", "app-1").Return(nil)

	err := svc.processExpiredRole(context.Background(), userRole)
	assert.NoError(t, err)
	accessEventSvc.AssertCalled(t, "PublishExpired", mock.Anything, "user-1", "role-1", "app-1")
}
